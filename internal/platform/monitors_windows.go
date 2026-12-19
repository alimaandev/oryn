//go:build windows

package platform

import (
	"sort"
	"sync"
	"syscall"
	"unsafe"
)

// Monitor describes a physical display in physical pixels.
type Monitor struct {
	Device   string  `json:"device"`
	Label    string  `json:"label"`
	X        int     `json:"x"`
	Y        int     `json:"y"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	WorkX    int     `json:"workX"`
	WorkY    int     `json:"workY"`
	WorkW    int     `json:"workW"`
	WorkH    int     `json:"workH"`
	Primary  bool    `json:"primary"`
	Index    int     `json:"index"`
	DPI      int     `json:"dpi"`
	Scale    float64 `json:"scale"`
	IsRemote bool    `json:"isRemote"`
}

// Bounds returns the monitor bounds as a Rect.
func (m Monitor) Bounds() Rect {
	return Rect{X: m.X, Y: m.Y, W: m.Width, H: m.Height}
}

// WorkArea returns the monitor work area as a Rect.
func (m Monitor) WorkArea() Rect {
	return Rect{X: m.WorkX, Y: m.WorkY, W: m.WorkW, H: m.WorkH}
}

type monitorInfoExW struct {
	CbSize    uint32
	RcMonitor RectWin
	RcWork    RectWin
	DwFlags   uint32
	SzDevice  [32]uint16
}

var (
	enumMu       sync.Mutex
	enumMonitors []Monitor
	enumCallback = syscall.NewCallback(enumMonitorProc)

	shcore                    = syscall.NewLazyDLL("shcore.dll")
	procGetDpiForMonitor      = shcore.NewProc("GetDpiForMonitor")
	procSetProcessDpiAwareness = shcore.NewProc("SetProcessDpiAwareness")
)

const (
	monitorInfoPrimaryF = 0x00000001
	monitorInfoRemoteF  = 0x00000004
	smCxScreen          = 0
	smCyScreen          = 1
	mdTEffectiveDPI     = 0
)

func enumMonitorProc(hmon uintptr, hdc uintptr, lprc uintptr, lparam uintptr) uintptr {
	var mi monitorInfoExW
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	r, _, _ := procGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi)))
	if r == 0 {
		return 1
	}
	dpi := 96
	if procGetDpiForMonitor.Find() == nil {
		var dx, dy uint32
		hr, _, _ := procGetDpiForMonitor.Call(hmon, mdTEffectiveDPI, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy)))
		if hr == 0 && dx >= 72 && dx <= 960 {
			dpi = int(dx)
		}
	}
	mon := Monitor{
		Device: utf16ToString(mi.SzDevice[:]),
		X:      int(mi.RcMonitor.Left), Y: int(mi.RcMonitor.Top),
		Width:  int(mi.RcMonitor.Right - mi.RcMonitor.Left),
		Height: int(mi.RcMonitor.Bottom - mi.RcMonitor.Top),
		WorkX:  int(mi.RcWork.Left), WorkY: int(mi.RcWork.Top),
		WorkW:  int(mi.RcWork.Right - mi.RcWork.Left),
		WorkH:  int(mi.RcWork.Bottom - mi.RcWork.Top),
		Primary: mi.DwFlags&monitorInfoPrimaryF != 0,
		IsRemote: mi.DwFlags&monitorInfoRemoteF != 0,
		DPI: dpi, Scale: float64(dpi) / 96.0,
	}
	enumMonitors = append(enumMonitors, mon)
	return 1
}

// EnumerateMonitors returns all displays in physical pixels, ordered left to
// right with the primary display first on ties.
func EnumerateMonitors() []Monitor {
	enumMu.Lock()
	enumMonitors = nil
	enumMu.Unlock()

	procEnumDisplayMonitors.Call(0, 0, enumCallback, 0)

	enumMu.Lock()
	out := append([]Monitor(nil), enumMonitors...)
	enumMu.Unlock()

	if len(out) == 0 {
		// Extremely defensive fallback.
		w, _, _ := procGetSystemMetrics.Call(smCxScreen)
		h, _, _ := procGetSystemMetrics.Call(smCyScreen)
		if w == 0 || h == 0 {
			w, h = 1920, 1080
		}
		out = []Monitor{{
			Device: `\\.\DISPLAY1`, X: 0, Y: 0, Width: int(w), Height: int(h),
			WorkX: 0, WorkY: 0, WorkW: int(w), WorkH: int(h), Primary: true,
			DPI: 96, Scale: 1,
		}}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Primary != out[j].Primary {
			return out[i].Primary
		}
		if out[i].X != out[j].X {
			return out[i].X < out[j].X
		}
		return out[i].Y < out[j].Y
	})
	for i := range out {
		out[i].Index = i + 1
		label := "Display " + itoa(i+1)
		if out[i].Primary {
			label += " · Primary"
		}
		out[i].Label = label
	}
	return out
}

// SelectMonitor picks the monitor referenced by key ("primary" or device name).
func SelectMonitor(monitors []Monitor, key string) Monitor {
	if len(monitors) == 0 {
		return Monitor{Device: "primary", Width: 1920, Height: 1080, WorkW: 1920, WorkH: 1080, Primary: true, Index: 1, DPI: 96, Scale: 1, Label: "Display 1"}
	}
	if key != "" && key != "primary" {
		for _, m := range monitors {
			if m.Device == key {
				return m
			}
		}
	}
	for _, m := range monitors {
		if m.Primary {
			return m
		}
	}
	return monitors[0]
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
