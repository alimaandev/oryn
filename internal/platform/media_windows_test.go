//go:build windows

package platform

import "testing"

func TestFriendlyMediaApp(t *testing.T) {
	cases := map[string]string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`: "Chrome",
		"chrome.exe":  "Chrome",
		"Spotify.exe": "Spotify",
		"SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify":          "Spotify",
		"Microsoft.ZuneMusic_8wekyb3d8bbwe!Microsoft.ZuneMusic": "Media Player",
		"Microsoft.ZuneVideo_8wekyb3d8bbwe!Microsoft.ZuneVideo": "Movies & TV",
		`C:\Program Files\Mozilla Firefox\firefox.exe`:          "Firefox",
		"308046B0AF4A39CB":                      "Firefox",
		`C:\Program Files\VideoLAN\VLC\vlc.exe`: "VLC",
	}
	for in, want := range cases {
		if got := friendlyMediaApp(in); got != want {
			t.Errorf("friendlyMediaApp(%q) = %q, want %q", in, got, want)
		}
	}
	if got := friendlyMediaApp(""); got != "" {
		t.Errorf("friendlyMediaApp(\"\") = %q, want empty", got)
	}
}

func TestMediaTimeRange(t *testing.T) {
	pos, dur := mediaTimeRange(0, 20000000, 5000000) // 0..2s at 0.5s
	if pos != 0.5 || dur != 2 {
		t.Fatalf("mediaTimeRange = (%v, %v), want (0.5, 2)", pos, dur)
	}

	// Non-zero StartTime is subtracted from both position and duration.
	pos, dur = mediaTimeRange(10000000, 210000000, 110000000) // 1s..21s at 11s
	if pos != 10 || dur != 20 {
		t.Fatalf("mediaTimeRange offset = (%v, %v), want (10, 20)", pos, dur)
	}

	// Position clamps to the range.
	pos, dur = mediaTimeRange(0, 10000000, 50000000)
	if pos != 1 || dur != 1 {
		t.Fatalf("mediaTimeRange clamp = (%v, %v), want (1, 1)", pos, dur)
	}

	// Unknown/invalid timelines report zero.
	if pos, dur = mediaTimeRange(0, 0, 123); pos != 0 || dur != 0 {
		t.Fatalf("mediaTimeRange empty = (%v, %v), want (0, 0)", pos, dur)
	}
	if pos, dur = mediaTimeRange(500, 100, 50); pos != 0 || dur != 0 {
		t.Fatalf("mediaTimeRange inverted = (%v, %v), want (0, 0)", pos, dur)
	}
}
