//go:build windows

package platform

import (
	"sync"
	"unsafe"
)

const (
	abmNew      = 0x00000000
	abmRemove   = 0x00000001
	abmQueryPos = 0x00000002
	abmSetPos   = 0x00000003
	abeLeft     = 0
	abeTop      = 1
	abeRight    = 2
	abeBottom   = 3
)

type appBarData struct {
	CbSize          uint32
	Hwnd            uintptr
	CallbackMessage uint32
	Edge            uint32
	Rc              RectWin
	LParam          uintptr
}

// AppBar reserves desktop work area for the panel using the documented Shell
// appbar API. The registration is removed automatically by the Shell if the
// process exits unexpectedly.
type AppBar struct {
	mu         sync.Mutex
	hwnd       uintptr
	registered bool
}

// NewAppBar creates an appbar reservation helper for hwnd.
func NewAppBar(hwnd uintptr) *AppBar {
	return &AppBar{hwnd: hwnd}
}

// Set reserves a strip along edge ("top" or "bottom") of monitor using height
// pixels. Passing an empty edge or height <= 0 unregisters the reservation.
func (a *AppBar) Set(edge string, monitor Monitor, height int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.registered {
		data := appBarData{CbSize: uint32(unsafe.Sizeof(appBarData{})), Hwnd: a.hwnd}
		procSHAppBarMessage.Call(abmRemove, uintptr(unsafe.Pointer(&data)))
		a.registered = false
	}
	if a.hwnd == 0 || height <= 0 || (edge != "top" && edge != "bottom") {
		return nil
	}
	data := appBarData{
		CbSize:          uint32(unsafe.Sizeof(appBarData{})),
		Hwnd:            a.hwnd,
		CallbackMessage: 0x8000 + 81, // WM_APP + 81
	}
	if edge == "bottom" {
		data.Edge = abeBottom
	} else {
		data.Edge = abeTop
	}
	procSHAppBarMessage.Call(abmNew, uintptr(unsafe.Pointer(&data)))
	a.registered = true

	data.Rc = RectWin{
		Left: int32(monitor.X), Top: int32(monitor.Y),
		Right: int32(monitor.X + monitor.Width), Bottom: int32(monitor.Y + monitor.Height),
	}
	procSHAppBarMessage.Call(abmQueryPos, uintptr(unsafe.Pointer(&data)))
	if edge == "bottom" {
		data.Rc.Top = data.Rc.Bottom - int32(height)
	} else {
		data.Rc.Bottom = data.Rc.Top + int32(height)
	}
	data.LParam = 1 // TRUE: reserve space
	procSHAppBarMessage.Call(abmSetPos, uintptr(unsafe.Pointer(&data)))
	return nil
}

// Remove releases the reservation if registered.
func (a *AppBar) Remove() {
	_ = a.Set("", Monitor{}, 0)
}
