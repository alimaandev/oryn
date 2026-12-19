//go:build windows

package platform

import (
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// MemoryStatus describes physical memory usage.
type MemoryStatus struct {
	TotalBytes uint64  `json:"totalBytes"`
	UsedBytes  uint64  `json:"usedBytes"`
	Percent    float64 `json:"percent"`
}

// NetworkStatus describes aggregate throughput and connectivity.
type NetworkStatus struct {
	RxBytesPerSec  float64 `json:"rxBytesPerSec"`
	TxBytesPerSec  float64 `json:"txBytesPerSec"`
	Connected      bool    `json:"connected"`
	InterfaceCount int     `json:"interfaceCount"`
}

// ResourceSample combines CPU, memory and network readings.
type ResourceSample struct {
	CPU     float64
	Memory  MemoryStatus
	Network NetworkStatus
}

type fileTime struct {
	Low  uint32
	High uint32
}

func (f fileTime) u64() uint64 { return uint64(f.High)<<32 | uint64(f.Low) }

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// ResourceSampler measures CPU, memory and network deltas over time.
type ResourceSampler struct {
	mu       sync.Mutex
	primed   bool
	prevIdle uint64
	prevKern uint64
	prevUser uint64
	prevRx   uint64
	prevTx   uint64
	prevTime time.Time
}

// NewResourceSampler creates a sampler primed with the current counters.
func NewResourceSampler() *ResourceSampler {
	s := &ResourceSampler{}
	s.Sample() // prime counters; first returned sample is discarded
	return s
}

// Sample returns utilisation since the previous call.
func (s *ResourceSampler) Sample() ResourceSample {
	s.mu.Lock()
	defer s.mu.Unlock()

	var out ResourceSample
	now := time.Now()

	// CPU via GetSystemTimes.
	var idle, kern, user fileTime
	if r, _, _ := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kern)), uintptr(unsafe.Pointer(&user))); r != 0 {
		i, k, u := idle.u64(), kern.u64(), user.u64()
		if s.primed {
			// GetSystemTimes counts idle time inside kernel time, so busy time is
			// (kernel - idle) + user and total time is kernel + user.
			di := float64(i - s.prevIdle)
			dt := float64((k - s.prevKern) + (u - s.prevUser))
			if dt > 0 && di >= 0 && di <= dt {
				pct := (dt - di) / dt * 100
				if pct < 0 {
					pct = 0
				} else if pct > 100 {
					pct = 100
				}
				out.CPU = pct
			}
		}
		s.prevIdle, s.prevKern, s.prevUser = i, k, u
	}

	// Memory via GlobalMemoryStatusEx.
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	if r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms))); r != 0 {
		used := ms.TotalPhys - ms.AvailPhys
		pct := 0.0
		if ms.TotalPhys > 0 {
			pct = float64(used) / float64(ms.TotalPhys) * 100
		}
		out.Memory = MemoryStatus{TotalBytes: ms.TotalPhys, UsedBytes: used, Percent: pct}
	}

	// Network totals via GetIfTable2Ex.
	var rx, tx uint64
	ifaceCount := 0
	var table *windows.MibIfTable2
	if err := windows.GetIfTable2Ex(0, &table); err == nil && table != nil {
		rows := unsafe.Slice(&table.Table[0], int(table.NumEntries))
		for i := range rows {
			row := &rows[i]
			if row.OperStatus != uint32(windows.IfOperStatusUp) {
				continue
			}
			if row.InterfaceAndOperStatusFlags&0x01 == 0 { // hardware interface
				continue
			}
			if row.InterfaceAndOperStatusFlags&0x02 != 0 { // filter interface
				continue
			}
			if row.Type == 24 || row.Type == 131 { // loopback, tunnel
				continue
			}
			rx += row.InOctets
			tx += row.OutOctets
			ifaceCount++
		}
		windows.FreeMibTable(unsafe.Pointer(table))
	}
	if s.primed && !s.prevTime.IsZero() {
		dt := now.Sub(s.prevTime).Seconds()
		if dt > 0.25 {
			if rx >= s.prevRx {
				out.Network.RxBytesPerSec = float64(rx-s.prevRx) / dt
			}
			if tx >= s.prevTx {
				out.Network.TxBytesPerSec = float64(tx-s.prevTx) / dt
			}
		}
	}
	out.Network.Connected = ifaceCount > 0
	out.Network.InterfaceCount = ifaceCount
	s.prevRx, s.prevTx, s.prevTime = rx, tx, now
	s.primed = true
	return out
}
