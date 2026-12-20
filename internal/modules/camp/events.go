package camp

import (
	"bufio"
	"github.com/gofiber/fiber/v3"
	"sync"
	"sync/atomic"
	"time"
)

// Broadcast only invalidations. The normal authenticated queries apply visibility rules.
type scoreEvents struct {
	mu               sync.Mutex
	next             chan struct{}
	settingsRevision atomic.Uint64
}

func (s *scoreEvents) listen() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.next == nil {
		s.next = make(chan struct{})
	}
	return s.next
}
func (s *scoreEvents) notify() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.next != nil {
		close(s.next)
		s.next = nil
	}
}
func (s *scoreEvents) stream(c fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-store")
	c.Set("X-Accel-Buffering", "no")
	revision := s.settingsRevision.Load()
	changed := s.listen()
	return c.SendStreamWriter(func(w *bufio.Writer) {
		tick := time.NewTicker(12 * time.Second)
		defer tick.Stop()
		end := time.NewTimer(48 * time.Second)
		defer end.Stop()
		w.WriteString("retry: 1500\n: connected\n\n")
		for w.Flush() == nil {
			select {
			case <-changed:
				changed = s.listen()
				if latest := s.settingsRevision.Load(); latest != revision {
					revision = latest
					w.WriteString("data: settings\n\n")
				} else {
					w.WriteString("data: refresh\n\n")
				}
			case <-tick.C:
				w.WriteString(": ping\n\n")
			case <-end.C:
				return
			}
		}
	})
}
