//go:build windows

package wailsapp

import (
	"math"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"focusflow/internal/model"
	"focusflow/internal/platform"
)

func windowHWND(w *application.WebviewWindow) uintptr {
	if w == nil {
		return 0
	}
	return uintptr(w.NativeWindow())
}

// panelRect computes the panel window rectangle in physical pixels.
func panelRect(cfg model.Config) (platform.Rect, int) {
	mons := platform.EnumerateMonitors()
	mon := platform.SelectMonitor(mons, cfg.Panel.Monitor)
	sc := mon.Scale
	if sc <= 0 {
		sc = 1
	}
	h := int(math.Round(float64(cfg.Panel.Height) * sc))
	if h < 24 {
		h = int(math.Round(24 * sc))
	}
	if cfg.Panel.Floating {
		margin := int(math.Round(float64(cfg.Panel.FloatMargin) * sc))
		w := int(math.Round(float64(mon.Width) * float64(cfg.Panel.WidthPercent) / 100))
		maxW := mon.Width - 2*margin
		if maxW < 360 {
			maxW = mon.Width
		}
		if w > maxW {
			w = maxW
		}
		if w < 360 {
			w = 360
		}
		x := mon.X + (mon.Width-w)/2
		y := mon.Y + margin
		if cfg.Panel.Edge == "bottom" {
			y = mon.Y + mon.Height - margin - h
		}
		radius := 0
		if cfg.Appearance.Radius > 0 {
			radius = int(math.Round(float64(cfg.Appearance.Radius) * sc))
			if radius > h/2 {
				radius = h / 2
			}
		}
		return platform.Rect{X: x, Y: y, W: w, H: h}, radius
	}
	y := mon.Y
	if cfg.Panel.Edge == "bottom" {
		y = mon.Y + mon.Height - h
	}
	return platform.Rect{X: mon.X, Y: y, W: mon.Width, H: h}, 0
}

// popupRect anchors a popup below (or above) the panel on the target monitor.
// Sizes are given in device-independent pixels.
func popupRect(cfg model.Config, kind string, wDip, hDip int) (platform.Rect, int) {
	mons := platform.EnumerateMonitors()
	mon := platform.SelectMonitor(mons, cfg.Panel.Monitor)
	sc := mon.Scale
	if sc <= 0 {
		sc = 1
	}
	pr, _ := panelRect(cfg)
	w := int(math.Round(float64(wDip) * sc))
	h := int(math.Round(float64(hDip) * sc))
	gap := int(math.Round(8 * sc))
	x := pr.X + int(math.Round(8*sc))
	if kind != "launcher" {
		x = pr.X + pr.W - w - int(math.Round(8*sc))
	}
	y := pr.Y + pr.H + gap
	if cfg.Panel.Edge == "bottom" {
		y = pr.Y - h - gap
	}
	if x < mon.X+8 {
		x = mon.X + 8
	}
	if x+w > mon.X+mon.Width-8 {
		x = mon.X + mon.Width - w - 8
	}
	if y < mon.Y+4 {
		y = mon.Y + 4
	}
	if y+h > mon.Y+mon.Height-4 {
		y = mon.Y + mon.Height - h - 4
	}
	radius := int(math.Round(22 * sc))
	return platform.Rect{X: x, Y: y, W: w, H: h}, radius
}

// ApplyGeometry re-places the panel natively in physical pixel coordinates.
func (s *FocusService) ApplyGeometry() {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	if hwnd := windowHWND(s.panelWin); hwnd != 0 {
		r, radius := panelRect(cfg)
		platform.PlaceWindow(hwnd, platform.WindowOptions{
			Rect: r, Topmost: cfg.Panel.AlwaysOnTop, RadiusPx: radius,
			Show: true, Activate: false, RoundCorners: radius > 0, Shadow: true,
		})
	}
}

// WaitForWindows waits until Wails has created the native windows, then places
// them with Win32 so the panel lands at the top of the monitor in physical px.
// Geometry is re-applied while Wails finishes its initial show/placement pass.
func (s *FocusService) WaitForWindows() {
	for i := 0; i < 100; i++ {
		if windowHWND(s.panelWin) != 0 {
			for _, delay := range []time.Duration{0, 120 * time.Millisecond, 300 * time.Millisecond, 600 * time.Millisecond, 1200 * time.Millisecond} {
				if delay > 0 {
					time.Sleep(delay)
				}
				s.ApplyGeometry()
			}
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
}

func (s *FocusService) placePopup(kind string) {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	wd, hd := 520, 636
	switch kind {
	case "quick":
		wd, hd = 420, 760
	case "calendar":
		wd, hd = 380, 512
	}
	if hwnd := windowHWND(s.popupWin); hwnd != 0 {
		r, radius := popupRect(cfg, kind, wd, hd)
		platform.PlaceWindow(hwnd, platform.WindowOptions{
			Rect: r, Topmost: true, RadiusPx: radius,
			Show: true, Activate: true, RoundCorners: true, Shadow: true,
		})
	}
}
