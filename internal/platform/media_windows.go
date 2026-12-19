//go:build windows

package platform

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// MediaStatus is the current Now Playing state reported by the Windows
// System Media Transport Controls (SMTC) for the active media session.
type MediaStatus struct {
	Supported       bool    `json:"supported"`
	Available       bool    `json:"available"`
	Playing         bool    `json:"playing"`
	Title           string  `json:"title"`
	Artist          string  `json:"artist"`
	Album           string  `json:"album"`
	SourceApp       string  `json:"sourceApp"`
	SourceAppName   string  `json:"sourceAppName"`
	CanPlay         bool    `json:"canPlay"`
	CanPause        bool    `json:"canPause"`
	CanNext         bool    `json:"canNext"`
	CanPrev         bool    `json:"canPrev"`
	CanToggle       bool    `json:"canToggle"`
	PositionSeconds float64 `json:"positionSeconds"`
	DurationSeconds float64 `json:"durationSeconds"`
	Error           string  `json:"error,omitempty"`
}

var (
	combase                    = windows.NewLazySystemDLL("combase.dll")
	procRoInitialize           = combase.NewProc("RoInitialize")
	procRoUninitialize         = combase.NewProc("RoUninitialize")
	procRoGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString    = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString    = combase.NewProc("WindowsDeleteString")
	procWindowsGetStringRawBuf = combase.NewProc("WindowsGetStringRawBuffer")

	iidSMTCMgrStatics      = mustGUID("2050C4EE-11A0-57DE-AED7-C97C70338245")
	iidAsyncInfo           = mustGUID("00000036-0000-0000-C000-000000000046")
	smtcManagerClass       = "Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager"
	smtcPlaybackStatusPlay = int32(4)
)

const (
	asyncStarted  = int32(0)
	asyncComplete = int32(1)

	// Media transport vtable slots on IGlobalSystemMediaTransportControlsSession.
	smcSourceAppID    = 6
	smcMediaPropsOp   = 7
	smcTimelineProps  = 8
	smcPlaybackInfo   = 9
	smcTryPlay        = 10
	smcTryPause       = 11
	smcTrySkipNext    = 16
	smcTrySkipPrev    = 17
	smcTryTogglePause = 20

	// IAsyncInfo is a WinRT interface (IInspectable-derived): get_Id=6,
	// get_Status=7, get_ErrorCode=8, Cancel=9, Close=10.
	asyncQueryInterface = 0
	asyncGetStatus      = 7
	asyncGetResults     = 8
)

// ---- WinRT helpers ---------------------------------------------------------

func hstringFromString(s string) (uintptr, error) {
	u16, err := syscall.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var h uintptr
	hr, _, _ := procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&h)),
	)
	if err := hresult(hr); err != nil {
		return 0, err
	}
	return h, nil
}

func hstringToString(h uintptr) string {
	if h == 0 {
		return ""
	}
	var n uint32
	p, _, _ := procWindowsGetStringRawBuf.Call(h, uintptr(unsafe.Pointer(&n)))
	if p == 0 || n == 0 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), int(n)))
}

// comHString reads an HSTRING-returning getter at vtable slot idx.
func comHString(pp uintptr, idx int) string {
	if pp == 0 {
		return ""
	}
	var h uintptr
	hr := comCall(pp, idx, uintptr(unsafe.Pointer(&h)))
	if int32(uint32(hr)) < 0 || h == 0 {
		return ""
	}
	defer procWindowsDeleteString.Call(h)
	return hstringToString(h)
}

// comBool reads a bool-returning getter at vtable slot idx (WinRT bool is 1 byte).
func comBool(pp uintptr, idx int) bool {
	if pp == 0 {
		return false
	}
	var b byte
	hr := comCall(pp, idx, uintptr(unsafe.Pointer(&b)))
	return int32(uint32(hr)) >= 0 && b != 0
}

// waitAsync polls an IAsyncOperation until it completes, is canceled/fails or
// the timeout elapses. It returns true only when results are ready.
func waitAsync(op uintptr, timeout time.Duration) bool {
	if op == 0 {
		return false
	}
	var info uintptr
	hr := comCall(op, asyncQueryInterface,
		uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(&info)))
	if int32(uint32(hr)) < 0 || info == 0 {
		return false
	}
	defer comRelease(info)

	deadline := time.Now().Add(timeout)
	for {
		var status int32
		hr := comCall(info, asyncGetStatus, uintptr(unsafe.Pointer(&status)))
		if int32(uint32(hr)) < 0 {
			return false
		}
		switch status {
		case asyncComplete:
			return true
		case asyncStarted:
			if time.Now().After(deadline) {
				return false
			}
			time.Sleep(4 * time.Millisecond)
		default:
			return false
		}
	}
}

// mediaTimeRange converts SMTC timeline values (100 ns ticks) into clamped
// position/duration seconds.
func mediaTimeRange(startTicks, endTicks, posTicks int64) (position, duration float64) {
	dur := endTicks - startTicks
	if dur <= 0 {
		return 0, 0
	}
	pos := posTicks - startTicks
	if pos < 0 {
		pos = 0
	}
	if pos > dur {
		pos = dur
	}
	return float64(pos) / 1e7, float64(dur) / 1e7
}

// friendlyMediaApp turns a SourceAppUserModelId (exe path, AUMID or packaged
// app id) into a compact display name for the UI.
func friendlyMediaApp(aumid string) string {
	s := strings.TrimSpace(aumid)
	if s == "" {
		return ""
	}
	if i := strings.LastIndex(s, "!"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexAny(s, `\/`); i >= 0 {
		s = s[i+1:]
	}
	s = strings.ToLower(s)
	s = strings.TrimSuffix(s, ".exe")
	if i := strings.Index(s, "_"); i > 0 {
		s = s[:i]
	}
	if name, ok := mediaAppNames[s]; ok {
		return name
	}
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

var mediaAppNames = map[string]string{
	"chrome":                   "Chrome",
	"google chrome":            "Chrome",
	"msedge":                   "Edge",
	"microsoft edge":           "Edge",
	"firefox":                  "Firefox",
	"308046b0af4a39cb":         "Firefox",
	"brave":                    "Brave",
	"brave browser":            "Brave",
	"opera":                    "Opera",
	"opera gx":                 "Opera GX",
	"vivaldi":                  "Vivaldi",
	"spotify":                  "Spotify",
	"spotifyab.spotifymusic":   "Spotify",
	"microsoft.zunemusic":      "Media Player",
	"zunemusic":                "Media Player",
	"microsoft.zunevideo":      "Movies & TV",
	"wmplayer":                 "Windows Media Player",
	"applemusic":               "Apple Music",
	"appleinc.applemusicwin":   "Apple Music",
	"amazonmusic":              "Amazon Music",
	"amazon music":             "Amazon Music",
	"tidal":                    "TIDAL",
	"musicbee":                 "MusicBee",
	"foobar2000":               "foobar2000",
	"vlc":                      "VLC",
	"code":                     "VS Code",
	"msedgewebview2":           "Web App",
	"microsoft.windowscommuni": "Mail",
}

// ---- Worker -----------------------------------------------------------------

type mediaRequest struct {
	action string // empty = poll only
	reply  chan mediaReply
}

type mediaReply struct {
	status MediaStatus
	ok     bool
}

// MediaController owns a dedicated MTA thread that talks to the Windows SMTC
// session manager and executes transport actions.
type MediaController struct {
	reqs      chan mediaRequest
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

// NewMediaController starts the SMTC worker thread.
func NewMediaController() *MediaController {
	c := &MediaController{
		reqs: make(chan mediaRequest, 4),
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
	go c.loop()
	return c
}

func (c *MediaController) loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(c.done)

	w := &mediaWorker{}
	hr, _, _ := procRoInitialize.Call(1) // RO_INIT_MULTITHREADED
	if int32(uint32(hr)) >= 0 {
		w.roInit = true
		defer procRoUninitialize.Call()
	} else if uint32(hr) != 0x80010106 { // RPC_E_CHANGED_MODE
		w.roErr = hresult(hr)
	}
	defer w.release()

	for {
		select {
		case <-c.stop:
			return
		case req := <-c.reqs:
			ok := true
			if req.action != "" {
				ok = w.action(req.action)
				// Give the player a moment to publish its new transport state.
				time.Sleep(70 * time.Millisecond)
			}
			reply := mediaReply{status: w.poll(), ok: ok}
			select {
			case req.reply <- reply:
			case <-c.stop:
				return
			}
		}
	}
}

// Poll asks the worker for a fresh snapshot. It returns false when the worker
// did not answer within timeout.
func (c *MediaController) Poll(timeout time.Duration) (MediaStatus, bool) {
	return c.do("", timeout)
}

// Action performs a transport action ("play", "pause", "toggle", "next",
// "prev") and returns the refreshed snapshot along with whether the player
// accepted the action.
func (c *MediaController) Action(action string, timeout time.Duration) (MediaStatus, bool) {
	return c.do(action, timeout)
}

func (c *MediaController) do(action string, timeout time.Duration) (MediaStatus, bool) {
	reply := make(chan mediaReply, 1)
	req := mediaRequest{action: action, reply: reply}
	select {
	case c.reqs <- req:
	case <-c.done:
		return MediaStatus{}, false
	case <-time.After(timeout):
		return MediaStatus{}, false
	}
	select {
	case r := <-reply:
		return r.status, true
	case <-c.done:
		return MediaStatus{}, false
	case <-time.After(timeout):
		return MediaStatus{}, false
	}
}

// Close stops the worker thread and waits for it to release WinRT resources.
func (c *MediaController) Close() {
	c.closeOnce.Do(func() {
		close(c.stop)
		select {
		case <-c.done:
		case <-time.After(4 * time.Second):
		}
	})
}

type mediaWorker struct {
	roInit bool
	roErr  error

	mgr     uintptr
	lastErr string
}

func (w *mediaWorker) release() {
	if w.mgr != 0 {
		comRelease(w.mgr)
		w.mgr = 0
	}
}

func (w *mediaWorker) ensureManager() bool {
	if w.mgr != 0 {
		return true
	}
	if w.roErr != nil {
		w.lastErr = w.roErr.Error()
		return false
	}

	classH, err := hstringFromString(smtcManagerClass)
	if err != nil {
		w.lastErr = err.Error()
		return false
	}
	var factory uintptr
	hr, _, _ := procRoGetActivationFactory.Call(
		classH,
		uintptr(unsafe.Pointer(&iidSMTCMgrStatics)),
		uintptr(unsafe.Pointer(&factory)),
	)
	procWindowsDeleteString.Call(classH)
	if err := hresult(hr); err != nil || factory == 0 {
		w.lastErr = fmt.Sprintf("RoGetActivationFactory: %v", err)
		return false
	}
	defer comRelease(factory)

	var op uintptr
	hr = comCall(factory, 6 /* RequestAsync */, uintptr(unsafe.Pointer(&op)))
	if err := hresult(hr); err != nil || op == 0 {
		w.lastErr = fmt.Sprintf("SMTC RequestAsync: %v", err)
		return false
	}
	defer comRelease(op)

	if !waitAsync(op, 2500*time.Millisecond) {
		w.lastErr = "SMTC RequestAsync timed out"
		return false
	}
	var mgr uintptr
	hr = comCall(op, asyncGetResults, uintptr(unsafe.Pointer(&mgr)))
	if err := hresult(hr); err != nil || mgr == 0 {
		w.lastErr = fmt.Sprintf("SMTC session manager: %v", err)
		return false
	}
	w.mgr = mgr
	w.lastErr = ""
	return true
}

func (w *mediaWorker) poll() MediaStatus {
	if !w.ensureManager() {
		return MediaStatus{Supported: false, Error: w.lastErr}
	}

	st := MediaStatus{Supported: true}

	var session uintptr
	hr := comCall(w.mgr, 6 /* GetCurrentSession */, uintptr(unsafe.Pointer(&session)))
	if err := hresult(hr); err != nil || session == 0 {
		if err != nil {
			// The manager can go stale after Explorer restarts; retry next poll.
			w.release()
			st.Error = fmt.Sprintf("SMTC GetCurrentSession: %v", err)
		}
		return st
	}
	defer comRelease(session)
	st.Available = true

	st.SourceApp = comHString(session, smcSourceAppID)
	st.SourceAppName = friendlyMediaApp(st.SourceApp)

	// Playback state and which transport buttons the player supports.
	var info uintptr
	if hr := comCall(session, smcPlaybackInfo, uintptr(unsafe.Pointer(&info))); int32(uint32(hr)) >= 0 && info != 0 {
		var status int32
		if hr := comCall(info, 7 /* PlaybackStatus */, uintptr(unsafe.Pointer(&status))); int32(uint32(hr)) >= 0 {
			st.Playing = status == smtcPlaybackStatusPlay
		}
		var controls uintptr
		if hr := comCall(info, 6 /* Controls */, uintptr(unsafe.Pointer(&controls))); int32(uint32(hr)) >= 0 && controls != 0 {
			st.CanPlay = comBool(controls, 6)
			st.CanPause = comBool(controls, 7)
			st.CanNext = comBool(controls, 12)
			st.CanPrev = comBool(controls, 13)
			st.CanToggle = comBool(controls, 16)
			comRelease(controls)
		}
		comRelease(info)
	}

	// Timeline (position/duration) in 100 ns ticks.
	var tl uintptr
	if hr := comCall(session, smcTimelineProps, uintptr(unsafe.Pointer(&tl))); int32(uint32(hr)) >= 0 && tl != 0 {
		var start, end, pos int64
		h1 := comCall(tl, 6 /* StartTime */, uintptr(unsafe.Pointer(&start)))
		h2 := comCall(tl, 7 /* EndTime */, uintptr(unsafe.Pointer(&end)))
		h3 := comCall(tl, 10 /* Position */, uintptr(unsafe.Pointer(&pos)))
		comRelease(tl)
		if int32(uint32(h1)) >= 0 && int32(uint32(h2)) >= 0 && int32(uint32(h3)) >= 0 {
			st.PositionSeconds, st.DurationSeconds = mediaTimeRange(start, end, pos)
		}
	}

	// Track metadata (async).
	var op uintptr
	if hr := comCall(session, smcMediaPropsOp, uintptr(unsafe.Pointer(&op))); int32(uint32(hr)) >= 0 && op != 0 {
		if waitAsync(op, 1200*time.Millisecond) {
			var props uintptr
			if hr := comCall(op, asyncGetResults, uintptr(unsafe.Pointer(&props))); int32(uint32(hr)) >= 0 && props != 0 {
				title := strings.TrimSpace(comHString(props, 6))
				subtitle := strings.TrimSpace(comHString(props, 7))
				albumArtist := strings.TrimSpace(comHString(props, 8))
				artist := strings.TrimSpace(comHString(props, 9))
				album := strings.TrimSpace(comHString(props, 10))
				if artist == "" {
					artist = albumArtist
				}
				if artist == "" {
					artist = subtitle
				}
				st.Title = title
				st.Artist = artist
				st.Album = album
				comRelease(props)
			}
		}
		comRelease(op)
	}

	return st
}

func (w *mediaWorker) action(kind string) bool {
	if !w.ensureManager() {
		return false
	}
	var session uintptr
	hr := comCall(w.mgr, 6 /* GetCurrentSession */, uintptr(unsafe.Pointer(&session)))
	if err := hresult(hr); err != nil || session == 0 {
		if err != nil {
			w.release()
		}
		return false
	}
	defer comRelease(session)

	run := func(idx int) (bool, bool) {
		var op uintptr
		hr := comCall(session, idx, uintptr(unsafe.Pointer(&op)))
		if int32(uint32(hr)) < 0 || op == 0 {
			return false, false
		}
		defer comRelease(op)
		if !waitAsync(op, 1500*time.Millisecond) {
			return false, false
		}
		var ok byte
		hr = comCall(op, asyncGetResults, uintptr(unsafe.Pointer(&ok)))
		return int32(uint32(hr)) >= 0 && ok != 0, true
	}

	switch kind {
	case "toggle":
		if ok, called := run(smcTryTogglePause); called && ok {
			return true
		}
		// Some legacy players do not implement toggle; fall back to play/pause.
		var playing bool
		var info uintptr
		if hr := comCall(session, smcPlaybackInfo, uintptr(unsafe.Pointer(&info))); int32(uint32(hr)) >= 0 && info != 0 {
			var status int32
			if hr := comCall(info, 7, uintptr(unsafe.Pointer(&status))); int32(uint32(hr)) >= 0 {
				playing = status == smtcPlaybackStatusPlay
			}
			comRelease(info)
		}
		if playing {
			ok, _ := run(smcTryPause)
			return ok
		}
		ok, _ := run(smcTryPlay)
		return ok
	case "play":
		ok, _ := run(smcTryPlay)
		return ok
	case "pause":
		ok, _ := run(smcTryPause)
		return ok
	case "next":
		ok, _ := run(smcTrySkipNext)
		return ok
	case "prev":
		ok, _ := run(smcTrySkipPrev)
		return ok
	}
	return false
}
