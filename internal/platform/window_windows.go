//go:build windows

package platform

import (
	"errors"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

const (
	gwlStyle   = 0xFFFFFFF0 // -16
	gwlExStyle = 0xFFFFFFEC // -20

	wsPopup       = 0x80000000
	wsVisible     = 0x10000000
	wsClipSiblings = 0x04000000
	wsClipChildren = 0x02000000
	wsCaption     = 0x00C00000
	wsThickFrame  = 0x00040000
	wsMinBox      = 0x00020000
	wsMaxBox      = 0x00010000
	wsSysMenu     = 0x00080000

	wsExTopmost  = 0x00000008
	wsExTool     = 0x00000080
	wsExAppWindow = 0x00040000
	wsExNoAct    = 0x08000000
	wsExWindowEdge = 0x00000100
	wsExClientEdge = 0x00000200

	hwndTopmost    = ^uintptr(0) // (HWND)-1
	hwndNotTopmost = ^uintptr(1) // (HWND)-2

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040
	swpNoOwnerZOrder = 0x0200

	swHide          = 0
	swShowNoActivate = 4
	swShow          = 5
	swMinimize      = 6
	swRestore       = 9

	wmNCLButtonDown = 0x00A1
	htCaption       = 2

	dwmwaWindowCornerPreference = 33
	dwmwaSystemBackdropType     = 38
	dwmwaUseImmersiveDarkMode   = 20
	dwmwaNCRenderingPolicy      = 2
	dwmwcpDoNotRound            = 1
	dwmwcpRound                 = 2
)

// NativeHandle returns the Win32 HWND behind a Fyne window. The window's
// canvas must have been created (calling w.Canvas() creates it if needed).
func NativeHandle(w fyne.Window) (uintptr, error) {
	if w == nil {
		return 0, errors.New("nil window")
	}
	_ = w.Canvas()
	native, ok := w.(driver.NativeWindow)
	if !ok {
		return 0, errors.New("window does not expose native handle")
	}
	var hwnd uintptr
	native.RunNative(func(ctx any) {
		if c, ok := ctx.(driver.WindowsWindowContext); ok {
			hwnd = c.HWND
		}
	})
	if hwnd == 0 {
		return 0, errors.New("native window handle unavailable")
	}
	return hwnd, nil
}

// ConfigurePanelWindow turns a Fyne window into a borderless, non-activating
// tool window suitable for a desktop panel. It returns the HWND.
func ConfigurePanelWindow(w fyne.Window) (uintptr, error) {
	hwnd, err := NativeHandle(w)
	if err != nil {
		return 0, err
	}
	style := getWindowLong(hwnd, gwlStyle)
	style &^= uintptr(wsCaption | wsThickFrame | wsMinBox | wsMaxBox | wsSysMenu | wsVisible)
	style |= wsPopup | wsClipChildren | wsClipSiblings
	ex := getWindowLong(hwnd, gwlExStyle)
	ex &^= uintptr(wsExAppWindow | wsExWindowEdge | wsExClientEdge)
	ex |= wsExTool | wsExNoAct
	setWindowLong(hwnd, gwlStyle, style)
	setWindowLong(hwnd, gwlExStyle, ex)
	return hwnd, nil
}

// ConfigurePopupWindow turns a Fyne window into a borderless, topmost tool
// window that can receive keyboard focus.
func ConfigurePopupWindow(w fyne.Window) (uintptr, error) {
	hwnd, err := NativeHandle(w)
	if err != nil {
		return 0, err
	}
	style := getWindowLong(hwnd, gwlStyle)
	style &^= uintptr(wsCaption | wsThickFrame | wsMinBox | wsMaxBox | wsSysMenu | wsVisible)
	style |= wsPopup | wsClipChildren | wsClipSiblings
	ex := getWindowLong(hwnd, gwlExStyle)
	ex &^= uintptr(wsExAppWindow | wsExNoAct | wsExWindowEdge | wsExClientEdge)
	ex |= wsExTool | wsExTopmost
	setWindowLong(hwnd, gwlStyle, style)
	setWindowLong(hwnd, gwlExStyle, ex)
	return hwnd, nil
}

// ConfigureAppWindow turns a Fyne window into a borderless application window
// that appears in Alt+Tab and the taskbar.
func ConfigureAppWindow(w fyne.Window) (uintptr, error) {
	hwnd, err := NativeHandle(w)
	if err != nil {
		return 0, err
	}
	style := getWindowLong(hwnd, gwlStyle)
	style &^= uintptr(wsCaption | wsThickFrame | wsMinBox | wsMaxBox | wsSysMenu | wsVisible)
	style |= wsPopup | wsClipChildren | wsClipSiblings
	ex := getWindowLong(hwnd, gwlExStyle)
	ex &^= uintptr(wsExTool | wsExNoAct | wsExTopmost | wsExWindowEdge | wsExClientEdge)
	ex |= wsExAppWindow
	setWindowLong(hwnd, gwlStyle, style)
	setWindowLong(hwnd, gwlExStyle, ex)
	dark := int32(1)
	procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&dark)), 4)
	return hwnd, nil
}

// WindowOptions controls native placement.
type WindowOptions struct {
	Rect         Rect
	Topmost      bool
	RadiusPx     int // physical corner radius; 0 for square corners
	Show         bool
	Activate     bool
	RoundCorners bool // hint to DWM (works even when Region is used)
	Shadow       bool
}

// PlaceWindow positions a borderless native window and applies its shape.
func PlaceWindow(hwnd uintptr, opt WindowOptions) {
	if hwnd == 0 {
		return
	}
	ex := getWindowLong(hwnd, gwlExStyle)
	var insertAfter uintptr = hwndNotTopmost
	if opt.Topmost {
		insertAfter = hwndTopmost
		ex |= wsExTopmost
	} else {
		ex &^= uintptr(wsExTopmost)
	}
	setWindowLong(hwnd, gwlExStyle, ex)

	// Shape the window with an exact rounded region. DWM still composites a
	// soft shadow for shaped top-level popup windows on Windows 11.
	if opt.RadiusPx > 0 {
		d := 2 * opt.RadiusPx
		rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(opt.Rect.W+1), uintptr(opt.Rect.H+1), uintptr(d), uintptr(d))
		if rgn != 0 {
			procSetWindowRgn.Call(hwnd, rgn, 1)
		}
	} else {
		procSetWindowRgn.Call(hwnd, 0, 1)
	}

	// Ask DWM for rounded corners/shadow semantics where available.
	if opt.RoundCorners || opt.RadiusPx > 0 {
		pref := int32(dwmwcpRound)
		procDwmSetWindowAttribute.Call(hwnd, dwmwaWindowCornerPreference, uintptr(unsafe.Pointer(&pref)), 4)
	}
	if opt.Shadow {
		// Non-client rendering enabled gives shaped popups a subtle DWM shadow.
		policy := int32(2) // DWMNCRP_ENABLED
		procDwmSetWindowAttribute.Call(hwnd, dwmwaNCRenderingPolicy, uintptr(unsafe.Pointer(&policy)), 4)
	}

	flags := uintptr(swpNoOwnerZOrder | swpFrameChanged)
	if !opt.Activate {
		flags |= swpNoActivate
	}
	if opt.Show {
		flags |= swpShowWindow
	}
	procSetWindowPos.Call(hwnd, insertAfter,
		uintptr(opt.Rect.X), uintptr(opt.Rect.Y), uintptr(opt.Rect.W), uintptr(opt.Rect.H), flags)
	if opt.Activate {
		procSetForegroundWindow.Call(hwnd)
	}
}

// MoveResize moves/resizes a window without changing Z-order or activation.
func MoveResize(hwnd uintptr, r Rect) {
	if hwnd == 0 {
		return
	}
	procSetWindowPos.Call(hwnd, 0, uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H),
		swpNoZOrder|swpNoActivate|swpNoOwnerZOrder)
}

// SetTopmost toggles topmost Z-order.
func SetTopmost(hwnd uintptr, topmost bool) {
	if hwnd == 0 {
		return
	}
	ex := getWindowLong(hwnd, gwlExStyle)
	var after uintptr = hwndNotTopmost
	if topmost {
		ex |= wsExTopmost
		after = hwndTopmost
	} else {
		ex &^= uintptr(wsExTopmost)
	}
	setWindowLong(hwnd, gwlExStyle, ex)
	procSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpNoOwnerZOrder)
}

// ApplyWindowRegion updates only the window region radius/size.
func ApplyWindowRegion(hwnd uintptr, w, h, radiusPx int) {
	if hwnd == 0 {
		return
	}
	if radiusPx > 0 {
		d := 2 * radiusPx
		rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(d), uintptr(d))
		if rgn != 0 {
			procSetWindowRgn.Call(hwnd, rgn, 1)
		}
		return
	}
	procSetWindowRgn.Call(hwnd, 0, 1)
}

// ShowNoActivate shows a window without stealing focus.
func ShowNoActivate(hwnd uintptr) {
	if hwnd != 0 {
		procShowWindow.Call(hwnd, swShowNoActivate)
	}
}

// HideWindow hides a window.
func HideWindow(hwnd uintptr) {
	if hwnd != 0 {
		procShowWindow.Call(hwnd, swHide)
	}
}

// MinimizeWindow minimizes a window.
func MinimizeWindow(hwnd uintptr) {
	if hwnd != 0 {
		procShowWindow.Call(hwnd, swMinimize)
	}
}

// RestoreAndFocus brings a window to the foreground.
func RestoreAndFocus(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swRestore)
	procSetForegroundWindow.Call(hwnd)
}

// FocusWindow asks Windows to focus hwnd.
func FocusWindow(hwnd uintptr) {
	if hwnd != 0 {
		procSetForegroundWindow.Call(hwnd)
	}
}

// IsForeground reports whether hwnd is the foreground window.
func IsForeground(hwnd uintptr) bool {
	fg, _, _ := procGetForegroundWindow.Call()
	return fg == hwnd
}

// ForegroundWindow returns the current foreground HWND.
func ForegroundWindow() uintptr {
	fg, _, _ := procGetForegroundWindow.Call()
	return fg
}

// WindowRect returns the physical screen rectangle of hwnd.
func WindowRect(hwnd uintptr) Rect {
	var r RectWin
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return Rect{X: int(r.Left), Y: int(r.Top), W: int(r.Right - r.Left), H: int(r.Bottom - r.Top)}
}

// CursorPos returns the physical mouse cursor position.
func CursorPos() (int, int) {
	var p PointWin
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return int(p.X), int(p.Y)
}

// LeftButtonDown reports whether the primary mouse button is currently held.
func LeftButtonDown() bool {
	r, _, _ := procGetAsyncKeyState.Call(0x01)
	return r&0x8000 != 0
}

// IsWindowVisible reports whether hwnd is visible.
func IsWindowVisible(hwnd uintptr) bool {
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

// BeginWindowDrag starts a native title bar drag. Call from a MouseDown handler.
func BeginWindowDrag(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	procReleaseCapture.Call()
	procSendMessageW.Call(hwnd, wmNCLButtonDown, htCaption, 0)
}

// MinimizeWindowAsync posts a minimize request to the window's queue.
func MinimizeWindowAsync(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	const wmSysCommand = 0x0112
	const scMinimize = 0xF020
	procPostMessageW.Call(hwnd, wmSysCommand, scMinimize, 0)
}
