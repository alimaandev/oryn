//go:build windows

package platform

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// BrightnessStatus is the current display brightness when the panel supports
// brightness control through WMI (typically internal laptop panels).
type BrightnessStatus struct {
	Supported bool   `json:"supported"`
	Level     int    `json:"level"` // 0..100
	Error     string `json:"error,omitempty"`
}

type brightReq struct {
	op   string // "get" or "set"
	val  int
	done chan brightResult
}

type brightResult struct {
	status BrightnessStatus
	err    error
}

// BrightnessController talks to root\wmi WmiMonitorBrightness(Methods) on a
// dedicated COM thread.
type BrightnessController struct {
	ch        chan brightReq
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

// NewBrightnessController starts the WMI brightness worker.
func NewBrightnessController() *BrightnessController {
	b := &BrightnessController{
		ch:   make(chan brightReq, 4),
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go b.loop()
	return b
}

func (b *BrightnessController) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(b.done)

	var service *ole.IDispatch
	var initErr error
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		initErr = err
	} else {
		defer ole.CoUninitialize()
		unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
		if err != nil {
			initErr = err
		} else {
			locator, qerr := unknown.QueryInterface(ole.IID_IDispatch)
			unknown.Release()
			if qerr != nil {
				initErr = qerr
			} else {
				defer locator.Release()
				res, cerr := oleutil.CallMethod(locator, "ConnectServer")
				if cerr != nil {
					initErr = cerr
				} else {
					service = res.ToIDispatch()
					if service == nil {
						initErr = errors.New("WMI ConnectServer returned no service")
					} else {
						defer service.Release()
					}
				}
			}
		}
	}

	for {
		select {
		case <-b.stop:
			return
		case req := <-b.ch:
			if initErr != nil {
				req.done <- brightResult{status: BrightnessStatus{Error: initErr.Error()}, err: initErr}
				continue
			}
			switch req.op {
			case "get":
				req.done <- brightGet(service)
			case "set":
				req.done <- brightSet(service, req.val)
			}
		}
	}
}

func brightGet(service *ole.IDispatch) brightResult {
	res, err := oleutil.CallMethod(service, "ExecQuery", "SELECT CurrentBrightness FROM WmiMonitorBrightness")
	if err != nil {
		return brightResult{status: BrightnessStatus{Error: err.Error()}, err: err}
	}
	defer res.Clear()
	disp := res.ToIDispatch()
	if disp == nil {
		err := errors.New("brightness not supported by this display")
		return brightResult{status: BrightnessStatus{Error: err.Error()}, err: err}
	}
	defer disp.Release()
	found := false
	level := 0
	stop := errors.New("done")
	err = oleutil.ForEach(disp, func(v *ole.VARIANT) error {
		obj := v.ToIDispatch()
		if obj == nil {
			return nil
		}
		defer obj.Release()
		prop, perr := oleutil.GetProperty(obj, "CurrentBrightness")
		if perr != nil {
			return perr
		}
		defer prop.Clear()
		if n, ok := variantInt(prop.Value()); ok {
			level = n
			found = true
		}
		return stop
	})
	if err != nil && err != stop {
		return brightResult{status: BrightnessStatus{Error: err.Error()}, err: err}
	}
	if !found {
		err := errors.New("brightness not supported by this display")
		return brightResult{status: BrightnessStatus{Error: err.Error()}, err: err}
	}
	return brightResult{status: BrightnessStatus{Supported: true, Level: modelClamp(level, 0, 100)}}
}

func brightSet(service *ole.IDispatch, level int) brightResult {
	level = modelClamp(level, 0, 100)
	res, err := oleutil.CallMethod(service, "ExecQuery", "SELECT * FROM WmiMonitorBrightnessMethods")
	if err != nil {
		return brightResult{status: BrightnessStatus{Error: err.Error()}, err: err}
	}
	defer res.Clear()
	disp := res.ToIDispatch()
	if disp == nil {
		err := errors.New("brightness not supported by this display")
		return brightResult{status: BrightnessStatus{Error: err.Error()}, err: err}
	}
	defer disp.Release()
	stop := errors.New("done")
	var setErr error
	_ = oleutil.ForEach(disp, func(v *ole.VARIANT) error {
		obj := v.ToIDispatch()
		if obj == nil {
			return nil
		}
		defer obj.Release()
		_, serr := oleutil.CallMethod(obj, "WmiSetBrightness", uint32(1), uint32(level))
		if serr != nil {
			// Retry with a narrower second parameter for providers that expect VT_UI1.
			_, serr = oleutil.CallMethod(obj, "WmiSetBrightness", uint32(1), uint8(level))
		}
		if serr != nil {
			setErr = serr
		}
		return stop
	})
	if setErr != nil {
		return brightResult{status: BrightnessStatus{Error: setErr.Error()}, err: setErr}
	}
	return brightResult{status: BrightnessStatus{Supported: true, Level: level}}
}

func variantInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int8:
		return int(n), true
	case int16:
		return int(n), true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case uint8:
		return int(n), true
	case uint16:
		return int(n), true
	case uint32:
		return int(n), true
	case uint64:
		return int(n), true
	case float32:
		return int(n), true
	case float64:
		return int(n), true
	}
	s := fmt.Sprint(v)
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, len(s) > 0
}

func modelClamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Get reads the current brightness.
func (b *BrightnessController) Get() BrightnessStatus {
	if b == nil {
		return BrightnessStatus{Error: "brightness worker unavailable"}
	}
	req := brightReq{op: "get", done: make(chan brightResult, 1)}
	select {
	case b.ch <- req:
	case <-b.stop:
		return BrightnessStatus{Error: "brightness worker stopped"}
	}
	select {
	case r := <-req.done:
		return r.status
	case <-time.After(6 * time.Second):
		return BrightnessStatus{Error: "brightness query timed out"}
	case <-b.stop:
		return BrightnessStatus{Error: "brightness worker stopped"}
	}
}

// Set changes the brightness (0..100).
func (b *BrightnessController) Set(level int) error {
	if b == nil {
		return errors.New("brightness worker unavailable")
	}
	level = modelClamp(level, 0, 100)
	req := brightReq{op: "set", val: level, done: make(chan brightResult, 1)}
	select {
	case b.ch <- req:
	case <-b.stop:
		return errors.New("brightness worker stopped")
	}
	select {
	case r := <-req.done:
		return r.err
	case <-time.After(6 * time.Second):
		return errors.New("brightness change timed out")
	case <-b.stop:
		return errors.New("brightness worker stopped")
	}
}

// Close stops the WMI worker.
func (b *BrightnessController) Close() {
	if b == nil {
		return
	}
	b.closeOnce.Do(func() {
		close(b.stop)
		select {
		case <-b.done:
		case <-time.After(1500 * time.Millisecond):
		}
	})
}
