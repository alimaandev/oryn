// Package media polls the Windows System Media Transport Controls (SMTC) for
// the active Now Playing session and pushes changes to subscribers.
package media

import (
	"sync"
	"time"

	"focusflow/internal/platform"
)

const pollInterval = 1200 * time.Millisecond

// Service owns the polling loop and pushes media snapshots to subscribers.
type Service struct {
	mu   sync.RWMutex
	snap platform.MediaStatus
	subs map[int]func(platform.MediaStatus)
	next int

	ctrl    *platform.MediaController
	actions chan string
	stop    chan struct{}
	done    chan struct{}

	closeOnce sync.Once
}

// New starts the media monitoring service. Call Close when shutting down.
func New() *Service {
	ctrl := platform.NewMediaController()
	s := &Service{
		ctrl:    ctrl,
		subs:    map[int]func(platform.MediaStatus){},
		actions: make(chan string, 4),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
	// Prime the initial snapshot so the first state payload already carries it.
	if st, ok := ctrl.Poll(2500 * time.Millisecond); ok {
		s.snap = st
	}
	go s.loop()
	return s
}

// Snapshot returns the latest media state.
func (s *Service) Snapshot() platform.MediaStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

// Subscribe registers a callback for future updates. Callbacks run on a
// background goroutine; UI code must marshal to the UI thread itself. The
// returned function unsubscribes.
func (s *Service) Subscribe(fn func(platform.MediaStatus)) func() {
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

// Action queues a transport action ("toggle", "next", "prev", "play", "pause").
func (s *Service) Action(action string) {
	switch action {
	case "toggle", "next", "prev", "play", "pause":
	default:
		return
	}
	select {
	case s.actions <- action:
	case <-s.stop:
	default:
	}
}

func (s *Service) loop() {
	defer close(s.done)
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case action := <-s.actions:
			if st, ok := s.ctrl.Action(action, 4*time.Second); ok {
				s.set(st)
			}
		case <-ticker.C:
			if st, ok := s.ctrl.Poll(3 * time.Second); ok {
				s.set(st)
			}
		}
	}
}

func (s *Service) set(st platform.MediaStatus) {
	s.mu.Lock()
	if s.snap == st {
		s.mu.Unlock()
		return
	}
	s.snap = st
	cbs := make([]func(platform.MediaStatus), 0, len(s.subs))
	for _, fn := range s.subs {
		cbs = append(cbs, fn)
	}
	cp := st
	s.mu.Unlock()

	for _, fn := range cbs {
		fn(cp)
	}
}

// Close stops the polling loop and releases the WinRT worker.
func (s *Service) Close() {
	s.closeOnce.Do(func() {
		close(s.stop)
		select {
		case <-s.done:
		case <-time.After(4 * time.Second):
		}
		if s.ctrl != nil {
			s.ctrl.Close()
		}
	})
}
