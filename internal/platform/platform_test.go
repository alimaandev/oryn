//go:build windows

package platform

import (
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	// Match the real application: opt into per-monitor DPI awareness before
	// any geometry or capture API is used.
	EnsureDPIAware()
	os.Exit(m.Run())
}

func TestEnumerateMonitors(t *testing.T) {
	ms := EnumerateMonitors()
	if len(ms) == 0 {
		t.Fatal("no monitors")
	}
	for _, m := range ms {
		t.Logf("monitor %+v", m)
		if m.Width <= 0 || m.Height <= 0 {
			t.Errorf("invalid monitor size: %+v", m)
		}
		if m.Scale < 1 {
			t.Errorf("expected physical-pixel geometry with DPI scale >= 1: %+v", m)
		}
	}
	if SelectMonitor(ms, "bogus").Width == 0 {
		t.Error("SelectMonitor fallback failed")
	}
}

func TestPowerWifiResources(t *testing.T) {
	t.Logf("battery: %+v", QueryBattery())
	w := QueryWiFi()
	t.Logf("wifi: %+v", w)
	r := NewResourceSampler()
	time.Sleep(300 * time.Millisecond)
	s := r.Sample()
	t.Logf("resources: %+v", s)
	if s.Memory.TotalBytes == 0 {
		t.Error("memory total is zero")
	}
	s2 := r.Sample()
	time.Sleep(200 * time.Millisecond)
	s3 := r.Sample()
	t.Logf("resources2: %+v", s3)
	_ = s2
}

func TestVolume(t *testing.T) {
	v := NewVolumeController()
	before := v.Get()
	t.Logf("volume before: %+v", before)
	if !before.Supported {
		v.Close()
		t.Skipf("no audio endpoint: %s", before.Error)
	}
	// Restore before closing the controller (deferred calls run LIFO).
	defer func() {
		if err := v.SetLevel(before.Level); err != nil {
			t.Logf("restore volume: %v", err)
		}
		_ = v.SetMute(before.Muted)
		v.Close()
	}()
	target := 0.33
	if before.Level > 0.5 {
		target = 0.27
	} else {
		target = 0.61
	}
	if err := v.SetLevel(target); err != nil {
		t.Fatalf("set volume: %v", err)
	}
	time.Sleep(80 * time.Millisecond)
	after := v.Get()
	t.Logf("volume after: %+v", after)
	if !after.Supported || abs(after.Level-target) > 0.03 {
		t.Fatalf("volume not updated: want %.2f got %+v", target, after)
	}
	if err := v.SetMute(true); err != nil {
		t.Fatalf("mute: %v", err)
	}
	if st := v.Get(); !st.Muted {
		t.Fatalf("expected muted, got %+v", st)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func TestBrightness(t *testing.T) {
	b := NewBrightnessController()
	defer b.Close()
	st := b.Get()
	t.Logf("brightness: %+v", st)
	if st.Supported {
		t.Logf("brightness set: %v", b.Set(st.Level))
	}
}

func TestVersionCaptureIcon(t *testing.T) {
	t.Logf("windows: %+v", WindowsVersion())
	shot, err := CaptureScreen(0, 0, 640, 48)
	if err == nil {
		t.Logf("capture primary monitor check: %v", shot.Bounds())
	}
	if err != nil {
		t.Logf("capture skipped: %v", err)
	} else {
		blur := BoxBlur(shot, 16)
		t.Logf("captured %v blurred %v", shot.Bounds(), blur.Bounds())
		blended := BlendBackdrop(blur, "#1B1C23", 0.72)
		if blended.Bounds().Dx() != 640 || blended.Bounds().Dy() != 48 {
			t.Errorf("unexpected blend bounds: %v", blended.Bounds())
		}
	}
	icon, err := ExtractFileIcon(`C:\Windows\explorer.exe`, true)
	if err != nil {
		t.Logf("icon: %v", err)
	} else {
		t.Logf("icon bounds %v", icon.Bounds())
	}
}
