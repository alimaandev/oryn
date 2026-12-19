//go:build windows

package platform

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	powrprof = windows.NewLazySystemDLL("powrprof.dll")
	advapi32 = windows.NewLazySystemDLL("advapi32.dll")

	procExitWindowsEx           = user32.NewProc("ExitWindowsEx")
	procSendInput               = user32.NewProc("SendInput")
	procGetCurrentProcess       = kernel32.NewProc("GetCurrentProcess")
	procSetSuspendState         = powrprof.NewProc("SetSuspendState")
	procOpenProcessToken        = advapi32.NewProc("OpenProcessToken")
	procLookupPrivilegeValueW   = advapi32.NewProc("LookupPrivilegeValueW")
	procAdjustTokenPrivileges   = advapi32.NewProc("AdjustTokenPrivileges")
)

// LaunchCommand starts a target with ShellExecuteW. target may be an
// executable, document, .lnk shortcut or URI. It returns immediately.
func LaunchCommand(target, args, workdir string) error {
	if strings.TrimSpace(target) == "" {
		return errors.New("empty launch target")
	}
	verb := u16Ptr("open")
	file := u16Ptr(target)
	var params, dir *uint16
	if args != "" {
		params = u16Ptr(args)
	}
	if workdir != "" {
		dir = u16Ptr(workdir)
	}
	r, _, err := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)), uintptr(unsafe.Pointer(dir)), 1 /* SW_SHOWNORMAL */)
	if r <= 32 {
		return fmt.Errorf("ShellExecute failed for %q (%d): %v", target, r, err)
	}
	return nil
}

// OpenSettingsPage opens a Windows Settings page. Supported pages: wifi,
// bluetooth, display, sound, network, power.
func OpenSettingsPage(page string) error {
	uri := "ms-settings:"
	switch page {
	case "wifi":
		uri = "ms-settings:network-wifi"
	case "network":
		uri = "ms-settings:network"
	case "bluetooth":
		uri = "ms-settings:bluetooth"
	case "display":
		uri = "ms-settings:display"
	case "sound":
		uri = "ms-settings:sound"
	case "power":
		uri = "ms-settings:powersleep"
	default:
		if strings.HasPrefix(page, "ms-settings:") || strings.HasPrefix(page, "ms-") {
			uri = page
		}
	}
	return LaunchCommand(uri, "", "")
}

// OpenFolder opens a directory in File Explorer.
func OpenFolder(path string) error {
	return LaunchCommand("explorer.exe", `"`+path+`"`, "")
}

// OpenURL opens an http(s) URL in the default browser.
func OpenURL(url string) error {
	return LaunchCommand(url, "", "")
}

type luid struct {
	LowPart  uint32
	HighPart int32
}

type tokenPrivileges struct {
	PrivilegeCount uint32
	Luid           luid
	Attributes     uint32
}

func enableShutdownPrivilege() {
	const (
		tokenAdjustPrivileges = 0x0020
		tokenQuery            = 0x0008
		sePrivilegeEnabled    = 0x00000002
	)
	proc, _, _ := procGetCurrentProcess.Call()
	var token uintptr
	r, _, _ := procOpenProcessToken.Call(proc, tokenAdjustPrivileges|tokenQuery, uintptr(unsafe.Pointer(&token)))
	if r == 0 {
		return
	}
	defer procCloseHandle.Call(token)
	var l luid
	name := u16Ptr("SeShutdownPrivilege")
	r, _, _ = procLookupPrivilegeValueW.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&l)))
	if r == 0 {
		return
	}
	tp := tokenPrivileges{PrivilegeCount: 1, Luid: l, Attributes: sePrivilegeEnabled}
	procAdjustTokenPrivileges.Call(token, 0, uintptr(unsafe.Pointer(&tp)), 0, 0, 0)
}

// LockWorkStation locks the current session.
func LockWorkStation() error {
	r, _, err := procLockWorkStation.Call()
	if r == 0 {
		return fmt.Errorf("lock workstation: %w", err)
	}
	return nil
}

// SleepSystem suspends the machine to RAM.
func SleepSystem() error {
	enableShutdownPrivilege()
	r, _, err := procSetSuspendState.Call(0, 0, 0)
	if r == 0 {
		return fmt.Errorf("sleep: %w", err)
	}
	return nil
}

const (
	ewxLogoff      = 0x00000000
	ewxShutdown    = 0x00000008
	ewxReboot      = 0x00000002
	ewxForceIfHung = 0x00000010
	ewxReasonApp   = 0x80000000 | 0x00040000 | 0x00000004
)

func exitWindows(flags uint32) error {
	enableShutdownPrivilege()
	r, _, err := procExitWindowsEx.Call(uintptr(flags), uintptr(ewxReasonApp))
	if r == 0 {
		return fmt.Errorf("power action failed: %w", err)
	}
	return nil
}

// SignOut logs the current user out.
func SignOut() error { return exitWindows(ewxLogoff | ewxForceIfHung) }

// Restart restarts Windows.
func RestartWindows() error { return exitWindows(ewxReboot | ewxForceIfHung) }

// ShutdownWindows powers the machine off.
func ShutdownWindows() error { return exitWindows(ewxShutdown | ewxForceIfHung) }

type keybdInput struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type winInput struct {
	Type uint32
	_    uint32
	Ki   keybdInput
	_    [8]byte
}

const (
	vkLWin      = 0x5B
	vkLControl  = 0xA2
	vkLeft      = 0x25
	vkRight     = 0x27
	vkTab       = 0x09
	keyevtKeyUp = 0x0002
	keyevtExt   = 0x0001
)

func sendKeys(keys ...uint16) error {
	inputs := make([]winInput, 0, len(keys)*2)
	extended := func(vk uint16) bool { return vk == vkLeft || vk == vkRight }
	for _, vk := range keys {
		flags := uint32(0)
		if extended(vk) {
			flags |= keyevtExt
		}
		inputs = append(inputs, winInput{Type: 1, Ki: keybdInput{WVk: vk, DwFlags: flags}})
	}
	for i := len(keys) - 1; i >= 0; i-- {
		vk := keys[i]
		flags := uint32(keyevtKeyUp)
		if extended(vk) {
			flags |= keyevtExt
		}
		inputs = append(inputs, winInput{Type: 1, Ki: keybdInput{WVk: vk, DwFlags: flags}})
	}
	if len(inputs) == 0 {
		return nil
	}
	r, _, err := procSendInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(winInput{}))
	if int(r) != len(inputs) {
		return fmt.Errorf("SendInput failed: %w", err)
	}
	return nil
}

// OpenTaskView opens Windows Task View (Win+Tab).
func OpenTaskView() error { return sendKeys(vkLWin, vkTab) }

// SwitchVirtualDesktop moves to the next (delta=+1) or previous (delta=-1)
// Windows virtual desktop using the standard Win+Ctrl+Arrow shortcut.
func SwitchVirtualDesktop(delta int) error {
	if delta >= 0 {
		return sendKeys(vkLWin, vkLControl, vkRight)
	}
	return sendKeys(vkLWin, vkLControl, vkLeft)
}

// --- Startup (HKCU Run) ---

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValueName = "FocusFlow"

// StartupCommand returns the quoted command registered for autostart.
func StartupCommand() (string, error) {
	exe, err := executablePath()
	if err != nil {
		return "", err
	}
	return `"` + exe + `" --autostart`, nil
}

func executablePath() (string, error) {
	buf := make([]uint16, 1024)
	n, _, err := procGetModuleFileNameW.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return "", fmt.Errorf("GetModuleFileNameW failed: %w", err)
	}
	return syscall.UTF16ToString(buf[:n]), nil
}

// IsStartupEnabled reports whether the current executable is registered to
// launch when the user signs in.
func IsStartupEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	val, _, err := k.GetStringValue(runValueName)
	if err != nil {
		return false
	}
	want, err := StartupCommand()
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(val), strings.TrimSpace(want))
}

// SetStartup enables or disables launching FocusFlow when the user signs in.
func SetStartup(enabled bool) error {
	if !enabled {
		k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		if err := k.DeleteValue(runValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	cmd, err := StartupCommand()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(runValueName, cmd)
}
