//go:build windows

// Package platform contains the Windows native integration used by FocusFlow.
// Everything here uses documented Win32, DWM, WMI and Core Audio APIs.
package platform

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Rect is a rectangle in physical screen pixels.
type Rect struct {
	X, Y, W, H int
}

// Right returns X+W.
func (r Rect) Right() int { return r.X + r.W }

// Bottom returns Y+H.
func (r Rect) Bottom() int { return r.Y + r.H }

// Contains reports whether the physical pixel (x, y) lies inside r.
func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (r Rect) String() string {
	return fmt.Sprintf("%dx%d+%d+%d", r.W, r.H, r.X, r.Y)
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")
	ntdll    = windows.NewLazySystemDLL("ntdll.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")

	procGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW     = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos          = user32.NewProc("SetWindowPos")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow   = user32.NewProc("GetForegroundWindow")
	procGetWindowRect         = user32.NewProc("GetWindowRect")
	procGetCursorPos          = user32.NewProc("GetCursorPos")
	procSetWindowRgn          = user32.NewProc("SetWindowRgn")
	procReleaseCapture        = user32.NewProc("ReleaseCapture")
	procSendMessageW          = user32.NewProc("SendMessageW")
	procPostMessageW          = user32.NewProc("PostMessageW")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procSetProcessDPIAware    = user32.NewProc("SetProcessDPIAware")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	procMonitorFromPoint      = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW       = user32.NewProc("GetMonitorInfoW")
	procEnumDisplayMonitors   = user32.NewProc("EnumDisplayMonitors")
	procSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	procGetWindowThreadProcID = user32.NewProc("GetWindowThreadProcessId")
	procMessageBoxW           = user32.NewProc("MessageBoxW")
	procGetAsyncKeyState      = user32.NewProc("GetAsyncKeyState")
	procGetDoubleClickTime    = user32.NewProc("GetDoubleClickTime")
	procFindWindowW           = user32.NewProc("FindWindowW")

	procCreateRoundRectRgn = gdi32.NewProc("CreateRoundRectRgn")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBmp = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
	procGetObjectW         = gdi32.NewProc("GetObjectW")
	procGetDC              = user32.NewProc("GetDC")
	procReleaseDC          = user32.NewProc("ReleaseDC")

	procDwmSetWindowAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	procDwmExtendFrameIntoClient = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procRtlGetNtVersionNumbers = ntdll.NewProc("RtlGetNtVersionNumbers")
	procGetDpiForWindow        = user32.NewProc("GetDpiForWindow")
	procAdjustWindowRectEx     = user32.NewProc("AdjustWindowRectEx")
	procSetLayeredWindowAttrs  = user32.NewProc("SetLayeredWindowAttributes")
	procUpdateLayeredWindow    = user32.NewProc("UpdateLayeredWindow")
	procGetLayeredWindowAttrs  = user32.NewProc("GetLayeredWindowAttributes")
	procLockWorkStation        = user32.NewProc("LockWorkStation")
	procGetSystemPowerStatus   = kernel32.NewProc("GetSystemPowerStatus")
	procGlobalMemoryStatusEx   = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetSystemTimes         = kernel32.NewProc("GetSystemTimes")
	procWaitForSingleObject    = kernel32.NewProc("WaitForSingleObject")
	procOpenProcess            = kernel32.NewProc("OpenProcess")
	procCloseHandle            = kernel32.NewProc("CloseHandle")
	procGetCurrentProcessId    = kernel32.NewProc("GetCurrentProcessId")
	procGetModuleFileNameW     = kernel32.NewProc("GetModuleFileNameW")
	procFindFirstFileW         = kernel32.NewProc("FindFirstFileW")
	procFindClose              = kernel32.NewProc("FindClose")

	procShellExecuteW        = shell32.NewProc("ShellExecuteW")
	procSHGetFileInfoW       = shell32.NewProc("SHGetFileInfoW")
	procSHAppBarMessage      = shell32.NewProc("SHAppBarMessage")
	procExtractIconExW       = shell32.NewProc("ExtractIconExW")
	procExtractIconW         = shell32.NewProc("ExtractIconW")
	procShellNotifyIconW     = shell32.NewProc("Shell_NotifyIconW")
	procCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	procCoInitialize         = ole32.NewProc("CoInitialize")
	procCoUninitialize       = ole32.NewProc("CoUninitialize")
	procCoCreateInstance     = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree        = ole32.NewProc("CoTaskMemFree")
	procGetOpenFileNameW     = comdlg32.NewProc("GetOpenFileNameW")
)

// RectWin is the Win32 RECT.
type RectWin struct {
	Left, Top, Right, Bottom int32
}

// PointWin is the Win32 POINT.
type PointWin struct {
	X, Y int32
}

// GUID is the Win32 GUID.
type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// ParseGUID converts a canonical GUID string into a GUID.
func ParseGUID(s string) (GUID, error) {
	var g GUID
	var d1 uint32
	var d2, d3 uint16
	var d4 [8]byte
	n, err := fmt.Sscanf(s, "%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		&d1, &d2, &d3,
		&d4[0], &d4[1], &d4[2], &d4[3], &d4[4], &d4[5], &d4[6], &d4[7])
	if err != nil || n != 11 {
		return g, fmt.Errorf("invalid GUID %q", s)
	}
	g.Data1 = d1
	g.Data2 = d2
	g.Data3 = d3
	g.Data4 = d4
	return g, nil
}

func mustGUID(s string) GUID {
	g, err := ParseGUID(s)
	if err != nil {
		panic(err)
	}
	return g
}

func hresult(err uintptr) error {
	if int32(uint32(err)) >= 0 {
		return nil
	}
	return fmt.Errorf("HRESULT 0x%08X", uint32(err))
}

// comCall invokes vtable method idx on COM interface pp. Only integer/pointer
// arguments can be passed; floating point parameters need a C helper.
func comCall(pp uintptr, idx int, args ...uintptr) uintptr {
	if pp == 0 {
		return 0x80004003 // E_POINTER
	}
	vtbl := *(*uintptr)(unsafe.Pointer(pp))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	all := make([]uintptr, 0, len(args)+1)
	all = append(all, pp)
	all = append(all, args...)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

func comRelease(pp uintptr) {
	if pp != 0 {
		comCall(pp, 2)
	}
}

func getWindowLong(hwnd uintptr, index int) uintptr {
	v, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(index))
	return v
}

func setWindowLong(hwnd uintptr, index int, value uintptr) uintptr {
	v, _, _ := procSetWindowLongPtrW.Call(hwnd, uintptr(index), value)
	return v
}

func u16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func utf16ToString(buf []uint16) string {
	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(buf[:n])
}

// CurrentProcessID returns the current process id.
func CurrentProcessID() uint32 {
	r, _, _ := procGetCurrentProcessId.Call()
	return uint32(r)
}

// WaitForPID waits until the process with pid exits or the timeout elapses.
func WaitForPID(pid uint32, timeoutMS uint32) bool {
	const synchronize = 0x00100000
	h, _, _ := procOpenProcess.Call(synchronize, 0, uintptr(pid))
	if h == 0 {
		return true // already gone or inaccessible
	}
	defer procCloseHandle.Call(h)
	r, _, _ := procWaitForSingleObject.Call(h, uintptr(timeoutMS))
	return r == 0 || r == 0x80 // WAIT_OBJECT_0 or WAIT_ABANDONED
}

// MessageBox shows a native message box. Used for fatal startup errors.
func MessageBox(title, text string, isError bool) {
	flags := uintptr(0x00000040) // MB_ICONINFORMATION
	if isError {
		flags = 0x00000010 // MB_ICONERROR
	}
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(u16Ptr(text))), uintptr(unsafe.Pointer(u16Ptr(title))), flags)
}

// EnsureDPIAware opts the process into per-monitor DPI awareness v2 so that
// monitor geometry, captures and window placement all use real physical pixels.
// It must be called before any window is created (and before Fyne/GLFW
// initialises). It is safe to call multiple times.
func EnsureDPIAware() {
	if procSetProcessDpiAwarenessContext.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (HANDLE)-4
		const perMonitorAwareV2 = ^uintptr(3)
		if r, _, _ := procSetProcessDpiAwarenessContext.Call(perMonitorAwareV2); r != 0 {
			return
		}
	}
	if procSetProcessDpiAwareness.Find() == nil {
		// PROCESS_PER_MONITOR_DPI_AWARE = 2. S_OK or E_ACCESSDENIED (already set).
		if hr, _, _ := procSetProcessDpiAwareness.Call(2); hr == 0 || uint32(hr) == 0x80070005 {
			return
		}
	}
	procSetProcessDPIAware.Call()
}
