//go:build windows

package platform

import (
	"errors"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	procEnumWindows           = user32.NewProc("EnumWindows")
	procGetWindowTextLengthW  = user32.NewProc("GetWindowTextLengthW")
	procGetWindow             = user32.NewProc("GetWindow")
	procIsIconic              = user32.NewProc("IsIconic")
	procSwitchToThisWindow    = user32.NewProc("SwitchToThisWindow")
	procDwmGetWindowAttribute = dwmapi.NewProc("DwmGetWindowAttribute")
)

const (
	gwOwner            = 4
	dwmwaCloaked       = 14
	windowCycleSession = 15 * time.Second
	foregroundPollRate = 80 * time.Millisecond
)

var (
	enumWindowsMu  sync.Mutex
	enumWindowsOut []uintptr
	enumWindowsCB  = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		enumWindowsOut = append(enumWindowsOut, hwnd)
		return 1
	})

	windowCycle windowCycleState
)

type windowCycleState struct {
	mu             sync.Mutex
	ring           []uintptr
	current        uintptr
	stamp          time.Time
	lastForeground uintptr
	trackerOnce    sync.Once
}

func indexOfWindow(list []uintptr, hwnd uintptr) int {
	for i, h := range list {
		if h == hwnd {
			return i
		}
	}
	return -1
}

// cycleEligibleWindows lists switchable top-level application windows in
// Z-order, skipping Oryn's own windows, tool windows, cloaked UWP shells,
// owned dialogs and untitled windows.
func cycleEligibleWindows() []uintptr {
	enumWindowsMu.Lock()
	enumWindowsOut = enumWindowsOut[:0]
	procEnumWindows.Call(enumWindowsCB, 0)
	all := append([]uintptr(nil), enumWindowsOut...)
	enumWindowsMu.Unlock()

	self := CurrentProcessID()
	out := make([]uintptr, 0, len(all))
	for _, hwnd := range all {
		if isCycleCandidate(hwnd, self) {
			out = append(out, hwnd)
		}
	}
	return out
}

func isCycleCandidate(hwnd uintptr, selfPID uint32) bool {
	if hwnd == 0 {
		return false
	}
	if r, _, _ := procIsWindowVisible.Call(hwnd); r == 0 {
		return false
	}
	var pid uint32
	procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || pid == selfPID {
		return false
	}
	ex := getWindowLong(hwnd, gwlExStyle)
	if ex&wsExTool != 0 && ex&wsExAppWindow == 0 {
		return false
	}
	if ex&wsExNoAct != 0 {
		return false
	}
	if owner, _, _ := procGetWindow.Call(hwnd, gwOwner); owner != 0 && ex&wsExAppWindow == 0 {
		return false
	}
	if n, _, _ := procGetWindowTextLengthW.Call(hwnd); n == 0 {
		return false
	}
	var cloaked uint32
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked)); hr == 0 && cloaked != 0 {
		return false
	}
	rect := WindowRect(hwnd)
	if rect.W <= 0 || rect.H <= 0 {
		return false
	}
	return true
}

// trackForeground remembers the most recent switchable foreground window that
// is not owned by Oryn. Clicking the panel moves focus to Oryn, so this is the
// anchor for choosing the next/previous window.
func (st *windowCycleState) trackForeground() {
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if fg == st.lastForeground {
		return
	}
	if isCycleCandidate(fg, CurrentProcessID()) {
		st.lastForeground = fg
	}
}

func (st *windowCycleState) startTracker() {
	st.trackerOnce.Do(func() {
		go func() {
			st.trackForeground()
			ticker := time.NewTicker(foregroundPollRate)
			defer ticker.Stop()
			for range ticker.C {
				st.trackForeground()
			}
		}()
	})
}

// StartWindowTracker begins remembering the last non-Oryn foreground window so
// window cycling can anchor on it after the panel itself takes focus.
func StartWindowTracker() { windowCycle.startTracker() }

func activateCycleWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	}
	procSetForegroundWindow.Call(hwnd)
	if fg, _, _ := procGetForegroundWindow.Call(); fg != hwnd {
		// Foreground-lock fallback: same path Explorer uses for Alt+Tab.
		procSwitchToThisWindow.Call(hwnd, 1)
	}
}

// cycleTarget picks the next window to focus and returns the updated ring.
// eligible lists switchable windows in Z-order. An ongoing cycle keeps
// prevRing's order (pruning closed windows and appending newly opened ones);
// a fresh cycle walks eligible, anchored at activeIdx. When no active window
// is known (-1), the first eligible window is chosen.
func cycleTarget(eligible, prevRing []uintptr, prevCurrent uintptr, continueSession bool, activeIdx, dir int) ([]uintptr, uintptr) {
	if len(eligible) == 0 {
		return nil, 0
	}
	if continueSession && len(prevRing) > 0 {
		ring := make([]uintptr, 0, len(eligible))
		seen := make(map[uintptr]bool, len(eligible))
		for _, h := range prevRing {
			if !seen[h] && indexOfWindow(eligible, h) >= 0 {
				ring = append(ring, h)
				seen[h] = true
			}
		}
		for _, h := range eligible {
			if !seen[h] {
				ring = append(ring, h)
				seen[h] = true
			}
		}
		if cur := indexOfWindow(ring, prevCurrent); cur >= 0 {
			return ring, ring[(cur+dir+len(ring))%len(ring)]
		}
	}
	ring := append([]uintptr(nil), eligible...)
	if activeIdx < 0 {
		return ring, ring[0]
	}
	return ring, ring[(activeIdx+dir+len(ring))%len(ring)]
}

// SwitchWindow cycles focus through open application windows. dir > 0 selects
// the next window, dir < 0 the previous one, and dir == 0 opens Task View.
func SwitchWindow(dir int) error {
	if dir == 0 {
		return OpenTaskView()
	}
	if dir < 0 {
		dir = -1
	} else {
		dir = 1
	}

	windowCycle.startTracker()

	windowCycle.mu.Lock()
	defer windowCycle.mu.Unlock()
	st := &windowCycle

	eligible := cycleEligibleWindows()
	if len(eligible) == 0 {
		return errors.New("no open application windows to switch to")
	}

	now := time.Now()

	// Anchor on the window the user was using before clicking the panel: the
	// live foreground if it is a switchable app window, otherwise the last
	// switchable foreground window the tracker saw.
	activeIdx := -1
	if fg, _, _ := procGetForegroundWindow.Call(); fg != 0 {
		if i := indexOfWindow(eligible, fg); i >= 0 {
			activeIdx = i
			st.lastForeground = fg
		}
	}
	if activeIdx < 0 && st.lastForeground != 0 {
		activeIdx = indexOfWindow(eligible, st.lastForeground)
	}
	activeHwnd := uintptr(0)
	if activeIdx >= 0 {
		activeHwnd = eligible[activeIdx]
	} else if st.current != 0 && now.Sub(st.stamp) < windowCycleSession {
		if i := indexOfWindow(eligible, st.current); i >= 0 {
			activeIdx = i
			activeHwnd = st.current
		}
	}

	continueSession := activeHwnd != 0 && activeHwnd == st.current &&
		len(st.ring) > 0 && now.Sub(st.stamp) < windowCycleSession &&
		indexOfWindow(eligible, st.current) >= 0

	ring, target := cycleTarget(eligible, st.ring, st.current, continueSession, activeIdx, dir)
	if target == 0 {
		return errors.New("no open application windows to switch to")
	}
	st.ring = ring
	st.current = target
	st.lastForeground = target
	st.stamp = now
	activateCycleWindow(target)
	return nil
}
