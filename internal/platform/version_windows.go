//go:build windows

package platform

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

// WindowsInfo describes the running Windows version.
type WindowsInfo struct {
	ProductName    string `json:"productName"`
	DisplayVersion string `json:"displayVersion"`
	Build          int    `json:"build"`
	UBR            int    `json:"ubr"`
	Major          int    `json:"major"`
	Minor          int    `json:"minor"`
	VersionString  string `json:"versionString"`
	RoundedCorners bool   `json:"roundedCorners"` // DWM corner support (Win11+)
	MicaSupported  bool   `json:"micaSupported"`   // DWM system backdrop (Win11 22H2+)
}

// WindowsVersion reads the real NT version (not the manifest-shimmed one).
func WindowsVersion() WindowsInfo {
	info := WindowsInfo{ProductName: "Windows", Build: 0}
	var major, minor, build uint32
	procRtlGetNtVersionNumbers.Call(uintptr(unsafe.Pointer(&major)), uintptr(unsafe.Pointer(&minor)), uintptr(unsafe.Pointer(&build)))
	build &= 0xFFFF
	info.Major, info.Minor, info.Build = int(major), int(minor), int(build)

	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if v, _, err := k.GetStringValue("ProductName"); err == nil && v != "" {
			info.ProductName = v
		}
		if v, _, err := k.GetStringValue("DisplayVersion"); err == nil {
			info.DisplayVersion = v
		}
		if _, _, err := k.GetIntegerValue("UBR"); err == nil {
			// handled below to keep type concise
		}
		if ubr, _, err := k.GetIntegerValue("UBR"); err == nil {
			info.UBR = int(ubr)
		}
	}
	// Windows 11 still reports "Windows 10" as ProductName in some builds.
	if info.Build >= 22000 && strings.Contains(info.ProductName, "Windows 10") {
		info.ProductName = strings.Replace(info.ProductName, "Windows 10", "Windows 11", 1)
	}
	ver := fmt.Sprintf("%d.%d.%d", info.Major, info.Minor, info.Build)
	if info.UBR > 0 {
		ver += fmt.Sprintf(".%d", info.UBR)
	}
	info.VersionString = ver
	info.RoundedCorners = info.Build >= 22000
	info.MicaSupported = info.Build >= 22621
	return info
}
