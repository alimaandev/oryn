package store

import (
	"path/filepath"
	"testing"

	"focusflow/internal/model"
)

func TestLoadSeedsMediaWidgetOnce(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "oryn.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	// Simulate a pre-upgrade database: an initialized config saved without the
	// Now Playing widget (SaveConfig alone does not run the Load seeding).
	cfg := model.DefaultConfig()
	kept := make([]model.WidgetConfig, 0, len(cfg.Widgets))
	for _, w := range cfg.Widgets {
		if w.Type != model.WidgetMedia {
			kept = append(kept, w)
		}
	}
	cfg.Widgets = kept
	if err := st.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	res, err := st.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	countMedia := func(ws []model.WidgetConfig) int {
		n := 0
		for _, w := range ws {
			if w.Type == model.WidgetMedia {
				n++
				if w.ID != "w-media" || w.Align != model.AlignCenter || w.Order != 1 || !w.Visible {
					t.Errorf("seeded media widget = %+v", w)
				}
			}
		}
		return n
	}
	if got := countMedia(res.Config.Widgets); got != 1 {
		t.Fatalf("media widgets after upgrade load = %d, want 1", got)
	}

	// Loading again must not duplicate it.
	res, err = st.Load()
	if err != nil {
		t.Fatalf("Load 2: %v", err)
	}
	if got := countMedia(res.Config.Widgets); got != 1 {
		t.Fatalf("media widgets after second load = %d, want 1", got)
	}

	// Removing the widget later must stick: the seed was already offered.
	var withoutMedia []model.WidgetConfig
	for _, w := range res.Config.Widgets {
		if w.Type != model.WidgetMedia {
			withoutMedia = append(withoutMedia, w)
		}
	}
	res.Config.Widgets = withoutMedia
	if err := st.SaveConfig(res.Config); err != nil {
		t.Fatalf("SaveConfig without media: %v", err)
	}
	res, err = st.Load()
	if err != nil {
		t.Fatalf("Load 3: %v", err)
	}
	if got := countMedia(res.Config.Widgets); got != 0 {
		t.Fatalf("media widgets after user removal = %d, want 0", got)
	}
}

func TestDefaultConfigIncludesMediaWidget(t *testing.T) {
	cfg := model.DefaultConfig()
	for _, w := range cfg.Widgets {
		if w.Type == model.WidgetMedia {
			if w.ID != "w-media" || w.Align != model.AlignCenter || w.Order != 1 || !w.Visible {
				t.Fatalf("default media widget = %+v", w)
			}
			return
		}
	}
	t.Fatal("DefaultConfig is missing the media widget")
}
