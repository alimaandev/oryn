//go:build windows

package platform

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestCycleTargetFresh(t *testing.T) {
	a, b, c := uintptr(1), uintptr(2), uintptr(3)
	eligible := []uintptr{a, b, c}

	// Unknown active window: land on the first eligible window.
	ring, target := cycleTarget(eligible, nil, 0, false, -1, 1)
	if target != a {
		t.Fatalf("fresh next without anchor = %d, want %d", target, a)
	}
	if !reflect.DeepEqual(ring, eligible) {
		t.Fatalf("ring = %v, want %v", ring, eligible)
	}
	_, target = cycleTarget(eligible, nil, 0, false, -1, -1)
	if target != a {
		t.Fatalf("fresh prev without anchor = %d, want %d", target, a)
	}

	// Active window is b.
	_, target = cycleTarget(eligible, nil, 0, false, 1, 1)
	if target != c {
		t.Fatalf("next from active b = %d, want %d", target, c)
	}
	_, target = cycleTarget(eligible, nil, 0, false, 1, -1)
	if target != a {
		t.Fatalf("prev from active b = %d, want %d", target, a)
	}
}

func TestCycleTargetContinuesRing(t *testing.T) {
	a, b, c := uintptr(10), uintptr(20), uintptr(30)
	ring := []uintptr{a, b, c}

	// Even though activation reorders the live Z-order ([b, a, c]), the saved
	// ring keeps cycling a -> b -> c -> a.
	next, target := cycleTarget([]uintptr{b, a, c}, ring, b, true, 0, 1)
	if target != c {
		t.Fatalf("next = %d, want %d", target, c)
	}
	if !reflect.DeepEqual(next, ring) {
		t.Fatalf("ring = %v, want %v", next, ring)
	}
	_, target = cycleTarget([]uintptr{b, a, c}, ring, b, true, 0, -1)
	if target != a {
		t.Fatalf("prev = %d, want %d", target, a)
	}
}

func TestCycleTargetPrunesAndAppends(t *testing.T) {
	a, b, c, d := uintptr(1), uintptr(2), uintptr(3), uintptr(4)
	ring := []uintptr{a, b, c}

	// c closed, d opened: keep relative order and append d.
	next, target := cycleTarget([]uintptr{b, a, d}, ring, b, true, 0, 1)
	if want := []uintptr{a, b, d}; !reflect.DeepEqual(next, want) {
		t.Fatalf("ring = %v, want %v", next, want)
	}
	if target != d {
		t.Fatalf("next = %d, want %d", target, d)
	}
}

func TestCycleTargetSingleWindow(t *testing.T) {
	a := uintptr(7)
	_, target := cycleTarget([]uintptr{a}, nil, 0, false, -1, 1)
	if target != a {
		t.Fatalf("target = %d, want %d", target, a)
	}
}

func TestWinInputLayout(t *testing.T) {
	// INPUT on 64-bit Windows is 40 bytes: DWORD type + padding + 32-byte union.
	if unsafe.Sizeof(winInput{}) != 40 {
		t.Fatalf("sizeof(winInput) = %d, want 40", unsafe.Sizeof(winInput{}))
	}
	if unsafe.Offsetof(winInput{}.Ki) != 8 {
		t.Fatalf("offsetof(Ki) = %d, want 8", unsafe.Offsetof(winInput{}.Ki))
	}
}
