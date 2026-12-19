package model

import (
	"math"
	"strconv"
	"strings"
)

// IsValidHex reports whether s is a #RGB or #RRGGBB colour.
func IsValidHex(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 4 && s[0] == '#' {
		for _, c := range s[1:] {
			if !isHexDigit(byte(c)) {
				return false
			}
		}
		return true
	}
	if len(s) == 7 && s[0] == '#' {
		for i := 1; i < 7; i++ {
			if !isHexDigit(s[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// NormalizeHex converts #RGB/#RRGGBB to upper-case #RRGGBB. Invalid input
// returns the empty string.
func NormalizeHex(s string) string {
	s = strings.TrimSpace(s)
	if !IsValidHex(s) {
		return ""
	}
	if len(s) == 4 {
		s = "#" + string([]byte{s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	return strings.ToUpper(s)
}

// HexToRGB parses a hex colour into 0-255 components.
func HexToRGB(s string) (r, g, b uint8, ok bool) {
	s = NormalizeHex(s)
	if s == "" {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), true
}

// RelativeLuminance returns WCAG relative luminance for a hex colour.
func RelativeLuminance(s string) float64 {
	r, g, b, ok := HexToRGB(s)
	if !ok {
		return 0
	}
	lin := func(c uint8) float64 {
		v := float64(c) / 255.0
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// ClampInt clamps v to [lo, hi].
func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ClampFloat clamps v to [lo, hi].
func ClampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
