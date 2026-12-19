//go:build windows

package platform

/*
#include "volume_helpers.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

// VolumeStatus is the default audio endpoint's master volume state.
type VolumeStatus struct {
	Supported bool    `json:"supported"`
	Level     float64 `json:"level"` // 0..1
	Muted     bool    `json:"muted"`
	Error     string  `json:"error,omitempty"`
}

type volReq struct {
	fn   func(*volumeEndpoint)
	done chan struct{}
}

// VolumeController owns a COM apartment thread that talks to the Windows
// Core Audio default render endpoint.
type VolumeController struct {
	ch         chan volReq
	stop       chan struct{}
	done       chan struct{}
	closeOnce  sync.Once
	closed     chan struct{}
}

type volumeEndpoint struct {
	enumerator uintptr
	iface      uintptr // IAudioEndpointVolume
	lastErr    error
	coInit     bool
}

var (
	clsidMMDeviceEnumerator = mustGUID("BCDE0395-E52F-467C-8E3D-C4579291692E")
	iidIMMDeviceEnumerator  = mustGUID("A95664D2-9614-4F35-A746-DE8DB63617E6")
	iidIAudioEndpointVolume = mustGUID("5CDF2C82-841E-4546-9722-0CF74078229A")
)

// NewVolumeController starts the Core Audio worker thread.
func NewVolumeController() *VolumeController {
	v := &VolumeController{
		ch:     make(chan volReq, 16),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
		closed: make(chan struct{}),
	}
	go v.loop()
	return v
}

func (v *VolumeController) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(v.done)

	ep := &volumeEndpoint{}
	// COINIT_APARTMENTTHREADED = 0x2
	hr, _, _ := procCoInitializeEx.Call(0, 2)
	if int32(uint32(hr)) >= 0 {
		ep.coInit = true
	}
	ep.connect()
	defer func() {
		if ep.iface != 0 {
			comRelease(ep.iface)
		}
		if ep.enumerator != 0 {
			comRelease(ep.enumerator)
		}
		if ep.coInit {
			procCoUninitialize.Call()
		}
	}()

	for {
		select {
		case <-v.stop:
			return
		case req := <-v.ch:
			if ep.iface == 0 {
				ep.connect()
			}
			req.fn(ep)
			close(req.done)
		}
	}
}

func (ep *volumeEndpoint) connect() {
	if ep.enumerator == 0 {
		var enumerator uintptr
		hr, _, _ := procCoCreateInstance.Call(
			uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 23 /* CLSCTX_ALL */,
			uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enumerator)))
		if err := hresult(hr); err != nil || enumerator == 0 {
			ep.lastErr = fmt.Errorf("CoCreateInstance(MMDeviceEnumerator): %v", err)
			return
		}
		ep.enumerator = enumerator
	}
	var device uintptr
	// GetDefaultAudioEndpoint(eRender=0, eConsole=0)
	hr := comCall(ep.enumerator, 4, 0, 0, uintptr(unsafe.Pointer(&device)))
	if err := hresult(hr); err != nil || device == 0 {
		ep.lastErr = fmt.Errorf("no default audio output: %v", err)
		return
	}
	var iface uintptr
	// IMMDevice::Activate(iid, CLSCTX_ALL, nil, &iface)
	hr = comCall(device, 3, uintptr(unsafe.Pointer(&iidIAudioEndpointVolume)), 23, 0, uintptr(unsafe.Pointer(&iface)))
	comRelease(device)
	if err := hresult(hr); err != nil || iface == 0 {
		ep.lastErr = fmt.Errorf("activate endpoint volume: %v", err)
		return
	}
	ep.iface = iface
	ep.lastErr = nil
}

func (v *VolumeController) do(fn func(*volumeEndpoint)) bool {
	select {
	case <-v.stop:
		return false
	default:
	}
	req := volReq{fn: fn, done: make(chan struct{})}
	select {
	case v.ch <- req:
	case <-v.stop:
		return false
	}
	select {
	case <-req.done:
		return true
	case <-v.stop:
		return false
	}
}

// Get returns the current master volume.
func (v *VolumeController) Get() VolumeStatus {
	var st VolumeStatus
	if v == nil {
		return st
	}
	ok := v.do(func(ep *volumeEndpoint) {
		if ep.iface == 0 {
			st.Error = errString(ep.lastErr)
			return
		}
		var level float32
		var mute int32
		hr := comCall(ep.iface, 9 /* GetMasterVolumeLevelScalar */, uintptr(unsafe.Pointer(&level)))
		if err := hresult(hr); err != nil {
			st.Error = errString(err)
			return
		}
		hr = comCall(ep.iface, 15 /* GetMute */, uintptr(unsafe.Pointer(&mute)))
		if err := hresult(hr); err != nil {
			st.Error = errString(err)
			return
		}
		st.Supported = true
		st.Level = float64(level)
		st.Muted = mute != 0
	})
	if !ok {
		st.Error = "volume service stopped"
	}
	return st
}

// SetLevel sets the master volume (0..1).
func (v *VolumeController) SetLevel(level float64) error {
	if v == nil {
		return errors.New("volume service unavailable")
	}
	level = clamp01(level)
	var outErr error
	ok := v.do(func(ep *volumeEndpoint) {
		if ep.iface == 0 {
			outErr = ep.lastErr
			if outErr == nil {
				outErr = errors.New("no audio output device")
			}
			return
		}
		hr := C.ff_set_master_volume_scalar(unsafe.Pointer(ep.iface), C.float(level))
		outErr = hresult(uintptr(uint32(hr)))
	})
	if !ok {
		return errors.New("volume service stopped")
	}
	return outErr
}

// SetMute mutes or unmutes the default output.
func (v *VolumeController) SetMute(muted bool) error {
	if v == nil {
		return errors.New("volume service unavailable")
	}
	var outErr error
	arg := uintptr(0)
	if muted {
		arg = 1
	}
	ok := v.do(func(ep *volumeEndpoint) {
		if ep.iface == 0 {
			outErr = ep.lastErr
			if outErr == nil {
				outErr = errors.New("no audio output device")
			}
			return
		}
		hr := comCall(ep.iface, 14 /* SetMute */, arg, 0)
		outErr = hresult(hr)
	})
	if !ok {
		return errors.New("volume service stopped")
	}
	return outErr
}

// Close stops the worker thread and releases COM resources.
func (v *VolumeController) Close() {
	if v == nil {
		return
	}
	v.closeOnce.Do(func() {
		close(v.stop)
		select {
		case <-v.done:
		case <-time.After(1500 * time.Millisecond):
		}
	})
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func errString(err error) string {
	if err == nil {
		return "unknown audio error"
	}
	return err.Error()
}
