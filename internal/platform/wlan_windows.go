//go:build windows

package platform

import (
	"syscall"
	"unsafe"
)

var (
	wlanapi             = syscall.NewLazyDLL("wlanapi.dll")
	procWlanOpenHandle  = wlanapi.NewProc("WlanOpenHandle")
	procWlanCloseHandle = wlanapi.NewProc("WlanCloseHandle")
	procWlanEnumIfaces  = wlanapi.NewProc("WlanEnumInterfaces")
	procWlanQueryIface  = wlanapi.NewProc("WlanQueryInterface")
	procWlanFreeMemory  = wlanapi.NewProc("WlanFreeMemory")
)

// WifiStatus describes the wireless adapter state.
type WifiStatus struct {
	Supported bool   `json:"supported"`
	Connected bool   `json:"connected"`
	SSID      string `json:"ssid"`
	Adapter   string `json:"adapter"`
	Signal    int    `json:"signal"` // 0..100
	State     string `json:"state"`
	HasWLAN   bool   `json:"hasWlan"`
}

type wlanInterfaceInfo struct {
	GUID        GUID
	Description [256]uint16
	State       uint32
}

const (
	wlanClientVersion       = 2
	wlanOpcodeCurrentConn   = 7
	wlanInterfaceStateConn  = 1
	wlanInterfaceStateAdhoc = 2

	// WLAN_CONNECTION_ATTRIBUTES (all fields naturally aligned):
	//   0   WLAN_INTERFACE_STATE        isState
	//   4   WLAN_CONNECTION_MODE        wlanConnectionMode
	//   8   WCHAR                       strProfileName[256]   (512 bytes)
	//   520 DOT11_SSID                  dot11Ssid (uSSIDLength + ucSSID[32])
	//   556 DOT11_BSS_TYPE              dot11BssType
	//   560 DOT11_MAC_ADDRESS           dot11Bssid[6]
	//   566 (2 bytes padding)
	//   568 DOT11_PHY_TYPE              dot11PhyType
	//   572 ULONG                       uDot11PhyIndex
	//   576 WLAN_SIGNAL_QUALITY         wlanSignalQuality
	//   580 ULONG                       ulRxRate
	//   584 ULONG                       ulTxRate
	//   588 WLAN_SECURITY_ATTRIBUTES    wlanSecurityAttributes
	// Total: 592 bytes.
	wlanConnSSIDLenOff    = 520
	wlanConnSSIDOff       = 524
	wlanConnSignalOff     = 576
	wlanConnProfileOff    = 8
	wlanConnAttributesMin = 592
)

// QueryWiFi reports Wi-Fi connection details using the native WLAN API.
func QueryWiFi() WifiStatus {
	st := WifiStatus{}
	if procWlanOpenHandle.Find() != nil {
		st.State = "WLAN API unavailable"
		return st
	}
	var negotiated uint32
	var handle uintptr
	r, _, _ := procWlanOpenHandle.Call(wlanClientVersion, 0, uintptr(unsafe.Pointer(&negotiated)), uintptr(unsafe.Pointer(&handle)))
	if r != 0 || handle == 0 {
		st.State = "WLAN service unavailable"
		return st
	}
	defer procWlanCloseHandle.Call(handle, 0)
	st.Supported = true

	var listPtr uintptr
	r, _, _ = procWlanEnumIfaces.Call(handle, 0, uintptr(unsafe.Pointer(&listPtr)))
	if r != 0 || listPtr == 0 {
		st.State = "Unable to enumerate adapters"
		return st
	}
	defer procWlanFreeMemory.Call(listPtr)

	// WLAN_INTERFACE_INFO_LIST: dwNumberOfItems, dwIndex, InterfaceInfo[1]
	num := *(*uint32)(unsafe.Pointer(listPtr))
	if num == 0 {
		st.State = "No wireless adapter"
		return st
	}
	st.HasWLAN = true
	const infoSize = 532 // 16 GUID + 512 description + 4 state
	var chosen *wlanInterfaceInfo
	for i := uint32(0); i < num; i++ {
		info := (*wlanInterfaceInfo)(unsafe.Pointer(listPtr + 8 + uintptr(i)*infoSize))
		if info.State == wlanInterfaceStateConn || info.State == wlanInterfaceStateAdhoc {
			chosen = info
			break
		}
		if chosen == nil {
			chosen = info
		}
	}
	st.Adapter = utf16ToString(chosen.Description[:])
	st.State = wlanStateName(chosen.State)
	if chosen.State != wlanInterfaceStateConn && chosen.State != wlanInterfaceStateAdhoc {
		return st
	}

	var dataSize uint32
	var data uintptr
	r, _, _ = procWlanQueryIface.Call(handle, uintptr(unsafe.Pointer(&chosen.GUID)), wlanOpcodeCurrentConn, 0,
		uintptr(unsafe.Pointer(&dataSize)), uintptr(unsafe.Pointer(&data)), 0)
	if r != 0 || data == 0 {
		return st
	}
	defer procWlanFreeMemory.Call(data)
	if dataSize < wlanConnAttributesMin {
		return st
	}
	ssidLen := *(*uint32)(unsafe.Pointer(data + wlanConnSSIDLenOff))
	if ssidLen > 32 {
		ssidLen = 32
	}
	ssidBytes := make([]byte, ssidLen)
	for i := uint32(0); i < ssidLen; i++ {
		ssidBytes[i] = *(*byte)(unsafe.Pointer(data + wlanConnSSIDOff + uintptr(i)))
	}
	st.SSID = string(ssidBytes)
	st.Signal = int(*(*uint32)(unsafe.Pointer(data + wlanConnSignalOff)))
	if st.Signal > 100 {
		st.Signal = 100
	}
	st.Connected = true
	if st.SSID == "" {
		// Profile name fallback when the SSID is hidden or unavailable.
		var prof [256]uint16
		for i := 0; i < 256; i++ {
			prof[i] = *(*uint16)(unsafe.Pointer(data + wlanConnProfileOff + uintptr(i)*2))
		}
		st.SSID = utf16ToString(prof[:])
	}
	return st
}

func wlanStateName(s uint32) string {
	switch s {
	case 0:
		return "Not ready"
	case 1:
		return "Connected"
	case 2:
		return "Ad-hoc"
	case 3:
		return "Disconnecting"
	case 4:
		return "Disconnected"
	case 5:
		return "Associating"
	case 6:
		return "Discovering"
	case 7:
		return "Authenticating"
	default:
		return "Unknown"
	}
}
