//go:build windows

package platform

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procCreateMutexW        = kernel32.NewProc("CreateMutexW")
	procCreateNamedPipeW    = kernel32.NewProc("CreateNamedPipeW")
	procConnectNamedPipe    = kernel32.NewProc("ConnectNamedPipe")
	procDisconnectNamedPipe = kernel32.NewProc("DisconnectNamedPipe")
	procCreateFileW         = kernel32.NewProc("CreateFileW")
	procReadFile            = kernel32.NewProc("ReadFile")
	procWriteFile           = kernel32.NewProc("WriteFile")
	procFlushFileBuffers    = kernel32.NewProc("FlushFileBuffers")
)

const (
	pipeAccessDuplex   = 0x00000003
	pipeTypeByte       = 0x00000000
	pipeReadModeByte   = 0x00000000
	pipeWait           = 0x00000000
	pipeUnlimited      = 255
	genericWrite       = 0x40000000
	openExisting       = 3
	invalidHandleValue = ^uintptr(0)
	errorAlreadyExists = 183
	errorPipeConnected = 535
	errorFileNotFound  = 2
)

// Instance is a single-instance guard with a named-pipe command channel.
type Instance struct {
	mu       windows.Handle
	name     string
	pipe     windows.Handle
	onMsg    func(string)
	stop     chan struct{}
	done     chan struct{}
	stopOnce sync.Once
	closed   atomic.Bool
}

// AcquireInstance tries to become the primary instance. If another instance
// already owns the mutex, acquired is false and the caller can notify it with
// SendInstanceMessage.
func AcquireInstance(id string, onMessage func(string)) (*Instance, bool, error) {
	mutexName := `Local\FocusFlowMutex-` + id
	muName := u16Ptr(mutexName)
	// Proc.Call returns the GetLastError value captured right after the call.
	// Reading it through a separate GetLastError syscall is unreliable in Go.
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(muName)))
	if h == 0 {
		return nil, false, fmt.Errorf("CreateMutexW failed: %v", callErr)
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		procCloseHandle.Call(h)
		return nil, false, nil
	}
	inst := &Instance{
		mu:    windows.Handle(h),
		name:  `\\.\pipe\FocusFlowPipe-` + id,
		onMsg: onMessage,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	pipe, err := createPipe(inst.name)
	if err != nil {
		procCloseHandle.Call(h)
		return nil, false, err
	}
	inst.pipe = windows.Handle(pipe)
	go inst.serve()
	return inst, true, nil
}

func createPipe(name string) (uintptr, error) {
	pn := u16Ptr(name)
	h, _, err := procCreateNamedPipeW.Call(uintptr(unsafe.Pointer(pn)),
		pipeAccessDuplex, pipeTypeByte|pipeReadModeByte|pipeWait, pipeUnlimited, 4096, 4096, 0, 0)
	if h == 0 || h == invalidHandleValue {
		return 0, fmt.Errorf("CreateNamedPipeW failed: %w", err)
	}
	return h, nil
}

func (in *Instance) serve() {
	defer close(in.done)
	buf := make([]byte, 512)
	for {
		select {
		case <-in.stop:
			return
		default:
		}
		connected, _, callErr := procConnectNamedPipe.Call(uintptr(in.pipe), 0)
		// ERROR_PIPE_CONNECTED (0 return + 535) is the normal path: a client
		// connected between CreateNamedPipe and ConnectNamedPipe.
		if connected == 0 && callErr != syscall.Errno(errorPipeConnected) {
			select {
			case <-in.stop:
				return
			default:
				// Pipe handle was closed or failed; try to recreate once.
				procCloseHandle.Call(uintptr(in.pipe))
				if in.closed.Load() {
					return
				}
				if h, err := createPipe(in.name); err == nil {
					in.pipe = windows.Handle(h)
					continue
				}
				return
			}
		}
		var n uint32
		procReadFile.Call(uintptr(in.pipe), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)), 0)
		if n > 0 && in.onMsg != nil {
			in.onMsg(string(buf[:n]))
		}
		procDisconnectNamedPipe.Call(uintptr(in.pipe))
	}
}

// Release closes the pipe and mutex, allowing a new instance to start.
func (in *Instance) Release() {
	if in == nil {
		return
	}
	in.stopOnce.Do(func() {
		in.closed.Store(true)
		close(in.stop)
		// Closing a synchronous named-pipe handle while serve() is blocked in
		// ConnectNamedPipe can block the closing thread. Wake the server with
		// a throwaway client connection first so it observes stop and exits.
		in.wakeServer()
		select {
		case <-in.done:
		case <-time.After(500 * time.Millisecond):
		}
		if in.pipe != 0 {
			procCloseHandle.Call(uintptr(in.pipe))
		}
		if in.mu != 0 {
			procCloseHandle.Call(uintptr(in.mu))
		}
	})
}

// wakeServer makes a short-lived client connection so a serve goroutine
// waiting in ConnectNamedPipe returns immediately.
func (in *Instance) wakeServer() {
	pn := u16Ptr(in.name)
	for attempt := 0; attempt < 30; attempt++ {
		h, _, _ := procCreateFileW.Call(uintptr(unsafe.Pointer(pn)), genericWrite, 0, 0, openExisting, 0, 0)
		if h != 0 && h != invalidHandleValue {
			procCloseHandle.Call(h)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// SendInstanceMessage sends a short command ("settings", "ping") to the
// primary instance. It retries briefly while the server pipe is starting.
func SendInstanceMessage(id, msg string) error {
	name := `\\.\pipe\FocusFlowPipe-` + id
	pn := u16Ptr(name)
	var lastErr error
	for attempt := 0; attempt < 25; attempt++ {
		h, _, err := procCreateFileW.Call(uintptr(unsafe.Pointer(pn)), genericWrite, 0, 0, openExisting, 0, 0)
		if h != 0 && h != invalidHandleValue {
			data := []byte(msg)
			var written uint32
			procWriteFile.Call(h, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written)), 0)
			procFlushFileBuffers.Call(h)
			procCloseHandle.Call(h)
			return nil
		}
		lastErr = err
		time.Sleep(60 * time.Millisecond)
	}
	if lastErr == nil {
		lastErr = errors.New("pipe unavailable")
	}
	return fmt.Errorf("notify running instance: %w", lastErr)
}

// Ensure syscall import used in all build variants.
var _ = syscall.Errno(0)
