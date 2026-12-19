// Package sysinfo aggregates the system readings shown in the panel and
// quick settings. Expensive readings are polled slowly, and CPU/memory/network
// sampling only runs while a widget or popup actually needs it.
package sysinfo

import (
	"sync"
	"time"

	"focusflow/internal/platform"
)

// Snapshot is an immutable view of the latest readings.
type Snapshot struct {
	Battery    platform.BatteryStatus    `json:"battery"`
	WiFi       platform.WifiStatus       `json:"wifi"`
	Volume     platform.VolumeStatus     `json:"volume"`
	Brightness platform.BrightnessStatus `json:"brightness"`
	Resources  platform.ResourceSample   `json:"resources"`
	Updated    time.Time                 `json:"updated"`
}

// Service owns the polling loop and pushes snapshots to subscribers.
type Service struct {
	mu   sync.RWMutex
	snap Snapshot
	subs map[int]func(Snapshot)
	next int

	vol    *platform.VolumeController
	bright *platform.BrightnessController
	sample *platform.ResourceSampler

	stop      chan struct{}
	done      chan struct{}
	wake      chan struct{}
	brightReq chan platform.BrightnessStatus
	closeOnce sync.Once

	fastMu      sync.Mutex
	fastSources map[string]bool

	// owned by the loop goroutine
	brightPending bool
}

// New starts the monitoring service. Call Close when shutting down.
func New() *Service {
	s := &Service{
		subs:        map[int]func(Snapshot){},
		stop:        make(chan struct{}),
		done:        make(chan struct{}),
		wake:        make(chan struct{}, 1),
		brightReq:   make(chan platform.BrightnessStatus, 1),
		fastSources: map[string]bool{},
		sample:      platform.NewResourceSampler(),
	}
	go s.loop()
	return s
}

// Snapshot returns the latest readings.
func (s *Service) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

// Subscribe registers a callback for future updates. Callbacks run on
// background goroutines; UI code must marshal to the UI thread itself. The
// returned function unsubscribes.
func (s *Service) Subscribe(fn func(Snapshot)) func() {
	s.mu.Lock()
	id := s.next
	s.next++
	s.subs[id] = fn
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.subs, id)
			s.mu.Unlock()
		})
	}
}

func (s *Service) notify(snapshot Snapshot) {
	s.mu.RLock()
	cbs := make([]func(Snapshot), 0, len(s.subs))
	for _, fn := range s.subs {
		cbs = append(cbs, fn)
	}
	s.mu.RUnlock()
	for _, fn := range cbs {
		fn(snapshot)
	}
}

// update mutates the snapshot and notifies subscribers.
func (s *Service) update(fn func(*Snapshot)) {
	s.mu.Lock()
	fn(&s.snap)
	s.snap.Updated = time.Now()
	cp := s.snap
	s.mu.Unlock()
	s.notify(cp)
}

// SetFastSource turns fast CPU/memory/network sampling on or off for a named
// consumer (for example "popup" or "panel"). Sampling runs only while at least
// one consumer requests it.
func (s *Service) SetFastSource(name string, on bool) {
	s.fastMu.Lock()
	cur := s.fastSources[name]
	if on == cur {
		s.fastMu.Unlock()
		return
	}
	if on {
		s.fastSources[name] = true
	} else {
		delete(s.fastSources, name)
	}
	s.fastMu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Service) isFast() bool {
	s.fastMu.Lock()
	defer s.fastMu.Unlock()
	return len(s.fastSources) > 0
}

func (s *Service) loop() {
	defer close(s.done)
	defer s.bright.Close()

	s.vol = platform.NewVolumeController()
	defer s.vol.Close()

	// Initial readings.
	batt := platform.QueryBattery()
	wifi := platform.QueryWiFi()
	vol := s.vol.Get()
	s.update(func(sn *Snapshot) {
		sn.Battery = batt
		sn.WiFi = wifi
		sn.Volume = vol
	})
	s.requestBrightness()

	volT := time.NewTicker(2 * time.Second)
	defer volT.Stop()
	wifiT := time.NewTicker(5 * time.Second)
	defer wifiT.Stop()
	battT := time.NewTicker(15 * time.Second)
	defer battT.Stop()
	brightT := time.NewTicker(60 * time.Second)
	defer brightT.Stop()
	resT := time.NewTicker(1500 * time.Millisecond)
	defer resT.Stop()

	var fastCh <-chan time.Time
	if s.isFast() {
		fastCh = resT.C
	}

	for {
		select {
		case <-s.stop:
			return
		case <-s.wake:
			if s.isFast() {
				fastCh = resT.C
				// Take an immediate reading so a freshly opened popup does not
				// show stale numbers for a full interval.
				r := s.sample.Sample()
				s.update(func(sn *Snapshot) { sn.Resources = r })
			} else {
				fastCh = nil
			}
		case <-volT.C:
			v := s.vol.Get()
			s.update(func(sn *Snapshot) { sn.Volume = v })
		case <-wifiT.C:
			w := platform.QueryWiFi()
			s.update(func(sn *Snapshot) { sn.WiFi = w })
		case <-battT.C:
			b := platform.QueryBattery()
			s.update(func(sn *Snapshot) { sn.Battery = b })
		case <-brightT.C:
			s.requestBrightness()
		case <-fastCh:
			if !s.isFast() {
				fastCh = nil
				continue
			}
			r := s.sample.Sample()
			s.update(func(sn *Snapshot) { sn.Resources = r })
		case st := <-s.brightReq:
			s.brightPending = false
			s.update(func(sn *Snapshot) { sn.Brightness = st })
		}
	}
}

func (s *Service) requestBrightness() {
	if s.brightPending {
		return
	}
	s.brightPending = true
	go func() {
		st := s.bright.Get()
		select {
		case s.brightReq <- st:
		case <-s.stop:
		}
	}()
}

// SetVolume applies a new master volume (0..1). The change is reflected
// optimistically and reconciled with the audio endpoint afterwards.
func (s *Service) SetVolume(level float64) {
	if level < 0 {
		level = 0
	} else if level > 1 {
		level = 1
	}
	s.update(func(sn *Snapshot) {
		if sn.Volume.Supported {
			sn.Volume.Level = level
			sn.Volume.Muted = false
		}
	})
	go func() {
		if err := s.vol.SetLevel(level); err != nil {
			v := s.vol.Get()
			v.Error = err.Error()
			s.update(func(sn *Snapshot) { sn.Volume = v })
			return
		}
		v := s.vol.Get()
		s.update(func(sn *Snapshot) { sn.Volume = v })
	}()
}

// ToggleMute flips mute on the default output.
func (s *Service) ToggleMute() {
	s.mu.Lock()
	want := !s.snap.Volume.Muted
	s.mu.Unlock()
	s.update(func(sn *Snapshot) { sn.Volume.Muted = want })
	go func() {
		if err := s.vol.SetMute(want); err != nil {
			v := s.vol.Get()
			v.Error = err.Error()
			s.update(func(sn *Snapshot) { sn.Volume = v })
			return
		}
		v := s.vol.Get()
		s.update(func(sn *Snapshot) { sn.Volume = v })
	}()
}

// SetBrightness applies a display brightness level (0..100) through WMI.
func (s *Service) SetBrightness(level int) {
	if level < 0 {
		level = 0
	} else if level > 100 {
		level = 100
	}
	s.update(func(sn *Snapshot) {
		if sn.Brightness.Supported {
			sn.Brightness.Level = level
		}
	})
	go func() {
		if err := s.bright.Set(level); err != nil {
			s.update(func(sn *Snapshot) {
				sn.Brightness.Supported = false
				sn.Brightness.Error = err.Error()
			})
			return
		}
		s.update(func(sn *Snapshot) {
			sn.Brightness.Supported = true
			sn.Brightness.Level = level
			sn.Brightness.Error = ""
		})
	}()
}

// RefreshWiFi forces an immediate wireless query.
func (s *Service) RefreshWiFi() {
	go func() {
		w := platform.QueryWiFi()
		s.update(func(sn *Snapshot) { sn.WiFi = w })
	}()
}

// RefreshVolume forces an immediate volume query.
func (s *Service) RefreshVolume() {
	go func() {
		v := s.vol.Get()
		s.update(func(sn *Snapshot) { sn.Volume = v })
	}()
}

// Close stops the loop and releases COM/WMI workers.
func (s *Service) Close() {
	s.closeOnce.Do(func() {
		close(s.stop)
		select {
		case <-s.done:
		case <-time.After(3 * time.Second):
		}
	})
}
