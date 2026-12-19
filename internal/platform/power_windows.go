//go:build windows

package platform

import "unsafe"

// BatteryStatus describes the system power state.
type BatteryStatus struct {
	Present     bool    `json:"present"`
	Percent     int     `json:"percent"`
	Charging    bool    `json:"charging"`
	OnAC        bool    `json:"onAC"`
	NoBattery   bool    `json:"noBattery"`
	TimeLeftMin int     `json:"timeLeftMin"`
	Full        bool    `json:"full"`
	Supported   bool    `json:"supported"`
	HasLevel    bool    `json:"hasLevel"`
	Level       float64 `json:"level"`
}

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

// QueryBattery returns the current battery / AC state via GetSystemPowerStatus.
func QueryBattery() BatteryStatus {
	var s systemPowerStatus
	r, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&s)))
	if r == 0 {
		return BatteryStatus{}
	}
	st := BatteryStatus{Supported: true}
	st.OnAC = s.ACLineStatus == 1
	noBattery := s.BatteryFlag&128 != 0 || s.BatteryFlag == 255
	st.NoBattery = noBattery
	st.Present = !noBattery && s.BatteryLifePercent != 255
	if s.BatteryLifePercent <= 100 {
		st.Percent = int(s.BatteryLifePercent)
		st.HasLevel = true
		st.Level = float64(st.Percent) / 100.0
	}
	if noBattery {
		st.Percent = 100
		st.HasLevel = true
		st.Level = 1
	}
	st.Charging = s.BatteryFlag&8 != 0
	st.Full = st.OnAC && !st.Charging && st.Percent >= 99
	if s.BatteryLifeTime != 0xFFFFFFFF && s.BatteryFlag&128 == 0 {
		st.TimeLeftMin = int(s.BatteryLifeTime / 60)
	}
	return st
}
