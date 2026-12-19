// Package store persists Oryn settings in a local SQLite database.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"focusflow/internal/model"
)

// Store wraps the SQLite database.
type Store struct {
	mu   sync.Mutex
	db   *sql.DB
	path string
}

// DefaultPath returns %APPDATA%\Oryn\oryn.db.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Oryn", "oryn.db"), nil
}

// Open opens (and creates if necessary) the database at path.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	dsn := "file:" + filepath.ToSlash(path) + "?_busy_timeout=4000&_journal_mode=WAL&_foreign_keys=on"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// A single connection keeps write ordering deterministic and avoids
	// SQLITE_BUSY between our own goroutines.
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	s := &Store{db: db, path: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

// Path returns the database file path.
func (s *Store) Path() string { return s.path }

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS widgets (
			id TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			align TEXT NOT NULL,
			position INTEGER NOT NULL,
			size TEXT NOT NULL,
			visible INTEGER NOT NULL,
			config TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS pinned_apps (
			app_id TEXT PRIMARY KEY,
			position INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS shortcuts (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			target TEXT NOT NULL,
			args TEXT NOT NULL DEFAULT '',
			icon TEXT NOT NULL DEFAULT '',
			position INTEGER NOT NULL
		);`,
		`INSERT OR IGNORE INTO meta(key, value) VALUES ('schema_version', '1');`,
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("migrate database: %w", err)
		}
	}
	return tx.Commit()
}

// LoadResult is returned by Load.
type LoadResult struct {
	Config    model.Config
	Pinned    []string
	Shortcuts []model.CustomShortcut
	FirstRun  bool
}

type storedWidget struct {
	ID      string            `json:"id"`
	Type    string            `json:"type"`
	Align   string            `json:"align"`
	Order   int               `json:"order"`
	Size    string            `json:"size"`
	Visible bool              `json:"visible"`
	Config  map[string]string `json:"config"`
}

// Load reads the full persisted state. Missing keys fall back to defaults.
func (s *Store) Load() (LoadResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := LoadResult{Config: model.DefaultConfig()}
	if s.db == nil {
		return res, errors.New("store is closed")
	}

	var initVal string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key='initialized'`).Scan(&initVal)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		res.FirstRun = true
	case err != nil:
		return res, err
	}

	// Section settings are merged over defaults so newly added fields keep
	// sensible values after upgrades.
	sections := []struct {
		key string
		dst any
	}{
		{"general", &res.Config.General},
		{"panel", &res.Config.Panel},
		{"appearance", &res.Config.Appearance},
	}
	for _, sec := range sections {
		var raw string
		err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, sec.key).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return res, err
		}
		if err := json.Unmarshal([]byte(raw), sec.dst); err != nil {
			return res, fmt.Errorf("decode setting %q: %w", sec.key, err)
		}
	}

	// Widgets.
	widgetRows, err := s.db.Query(`SELECT id, type, align, position, size, visible, config FROM widgets ORDER BY position`)
	if err == nil {
		widgets := make([]model.WidgetConfig, 0)
		for widgetRows.Next() {
			var (
				pos     int
				visible int
				cfgJSON string
				typ     string
				align   string
				size    string
				wid     string
			)
			if err := widgetRows.Scan(&wid, &typ, &align, &pos, &size, &visible, &cfgJSON); err != nil {
				widgetRows.Close()
				return res, err
			}
			w := model.WidgetConfig{ID: wid, Type: typ, Align: align, Order: pos, Size: size, Visible: visible != 0}
			if cfgJSON != "" && cfgJSON != "null" {
				_ = json.Unmarshal([]byte(cfgJSON), &w.Config)
			}
			widgets = append(widgets, w)
		}
		if err := widgetRows.Err(); err != nil {
			widgetRows.Close()
			return res, err
		}
		widgetRows.Close()
		if len(widgets) > 0 || !res.FirstRun {
			res.Config.Widgets = widgets
		}
	} else {
		return res, err
	}

	// One-time upgrade seed: existing bars get the Now Playing widget. The
	// meta marker remembers the seed was offered, so removing the widget in
	// the Control Room never brings it back.
	var seededMedia string
	err = s.db.QueryRow(`SELECT value FROM meta WHERE key='media_widget_seeded'`).Scan(&seededMedia)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if !res.FirstRun {
			hasMedia := false
			order := 0
			for _, w := range res.Config.Widgets {
				if w.Type == model.WidgetMedia {
					hasMedia = true
				}
				if w.Align == model.AlignCenter && w.Order >= order {
					order = w.Order + 1
				}
			}
			if !hasMedia {
				w := model.WidgetConfig{
					ID: "w-media", Type: model.WidgetMedia, Align: model.AlignCenter,
					Order: order, Size: model.SizeRegular, Visible: true,
				}
				res.Config.Widgets = append(res.Config.Widgets, w)
				if _, err := s.db.Exec(`INSERT OR IGNORE INTO widgets(id, type, align, position, size, visible, config)
					VALUES(?, ?, ?, ?, ?, ?, ?)`, w.ID, w.Type, w.Align, w.Order, w.Size, 1, "null"); err != nil {
					return res, err
				}
			}
		}
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO meta(key, value) VALUES('media_widget_seeded', '1')`); err != nil {
			return res, err
		}
	case err != nil:
		return res, err
	}

	// Pinned apps.
	pinRows, err := s.db.Query(`SELECT app_id FROM pinned_apps ORDER BY position`)
	if err != nil {
		return res, err
	}
	for pinRows.Next() {
		var id string
		if err := pinRows.Scan(&id); err != nil {
			pinRows.Close()
			return res, err
		}
		res.Pinned = append(res.Pinned, id)
	}
	if err := pinRows.Err(); err != nil {
		pinRows.Close()
		return res, err
	}
	pinRows.Close()

	// Custom shortcuts.
	scRows, err := s.db.Query(`SELECT id, name, target, args, icon FROM shortcuts ORDER BY position`)
	if err != nil {
		return res, err
	}
	for scRows.Next() {
		var sc model.CustomShortcut
		if err := scRows.Scan(&sc.ID, &sc.Name, &sc.Target, &sc.Args, &sc.Icon); err != nil {
			scRows.Close()
			return res, err
		}
		res.Shortcuts = append(res.Shortcuts, sc)
	}
	if err := scRows.Err(); err != nil {
		scRows.Close()
		return res, err
	}
	scRows.Close()

	model.Normalize(&res.Config)
	return res, nil
}

// SaveConfig writes the configuration and removes the first-run marker.
func (s *Store) SaveConfig(cfg model.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return errors.New("store is closed")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	sections := []struct {
		key string
		val any
	}{
		{"general", cfg.General},
		{"panel", cfg.Panel},
		{"appearance", cfg.Appearance},
	}
	now := time.Now().Format(time.RFC3339)
	for _, sec := range sections {
		raw, err := json.Marshal(sec.val)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO settings(key, value) VALUES(?, ?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value`, sec.key, string(raw)); err != nil {
			return err
		}
	}
	// Replace widgets atomically.
	if _, err := tx.Exec(`DELETE FROM widgets`); err != nil {
		return err
	}
	for _, w := range cfg.Widgets {
		raw, err := json.Marshal(w.Config)
		if err != nil {
			return err
		}
		vis := 0
		if w.Visible {
			vis = 1
		}
		if _, err := tx.Exec(`INSERT INTO widgets(id, type, align, position, size, visible, config)
			VALUES(?, ?, ?, ?, ?, ?, ?)`, w.ID, w.Type, w.Align, w.Order, w.Size, vis, string(raw)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO meta(key, value) VALUES('initialized', ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, now); err != nil {
		return err
	}
	return tx.Commit()
}

// SavePinned stores the ordered pinned app ids.
func (s *Store) SavePinned(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return errors.New("store is closed")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM pinned_apps`); err != nil {
		return err
	}
	for i, id := range ids {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO pinned_apps(app_id, position) VALUES(?, ?)`, id, i); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveShortcuts stores custom shortcuts in order.
func (s *Store) SaveShortcuts(items []model.CustomShortcut) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return errors.New("store is closed")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM shortcuts`); err != nil {
		return err
	}
	for i, sc := range items {
		if _, err := tx.Exec(`INSERT INTO shortcuts(id, name, target, args, icon, position)
			VALUES(?, ?, ?, ?, ?, ?)`, sc.ID, sc.Name, sc.Target, sc.Args, sc.Icon, i); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Reset wipes all user data and marks the database as fresh.
func (s *Store) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return errors.New("store is closed")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"settings", "widgets", "pinned_apps", "shortcuts"} {
		if _, err := tx.Exec(`DELETE FROM ` + table); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM meta WHERE key='initialized'`); err != nil {
		return err
	}
	return tx.Commit()
}
