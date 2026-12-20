package camp

import (
	"bufio"
	"github.com/gofiber/fiber/v3"
	"strconv"
	"sync"
	"time"
)

// Send resource names only. Authenticated queries enforce visibility.
func eventTopic(path string) string {
	switch path {
	case "/admin/activities", "/admin/activities/:id", "/admin/activities/import":
		return "schedule"
	case "/staff/special-activities", "/staff/special-activities/:id", "/staff/special-activities/:id/open", "/staff/special-activities/:id/close",
		"/admin/special-activities/:id", "/admin/special-activities/:id/extend", "/admin/submissions/:id/reject", "/admin/submissions/:id/allow-resubmit":
		return "special"
	case "/admin/announcements", "/admin/announcements/:id":
		return "news"
	case "/admin/faculty-results/:participantId", "/admin/faculty-reveal", "/admin/faculty-reveal/now":
		return "faculty"
	case "/admin/score-batches", "/admin/scores/:id/reverse", "/admin/groups/:id/score-adjustments":
		return "scores"
	case "/admin/submissions/:id/approve":
		return "approval"
	case "/admin/groups/:id", "/admin/groups", "/admin/groups/:id/mentor", "/admin/participants/:id/move":
		return "groups"
	case "/admin/settings", "/admin/camp/close", "/admin/imports/:id/commit":
		return "settings"
	}
	return ""
}

type change struct {
	next  chan struct{}
	id    int64
	topic string
}

type scoreEvents struct {
	mu      sync.Mutex
	current change
}

func (s *scoreEvents) listen() change {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current.next == nil {
		s.current = change{next: make(chan struct{}), id: time.Now().UnixNano()}
	}
	return s.current
}
func (s *scoreEvents) notify(topic string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current.next != nil {
		close(s.current.next)
		s.current = change{make(chan struct{}), s.current.id + 1, topic}
	}
}

func (s *scoreEvents) stream(c fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-store")
	c.Set("X-Accel-Buffering", "no")
	state := s.listen()
	last, err := strconv.ParseInt(c.Get("Last-Event-ID"), 10, 64)
	catchUp := err == nil && last != state.id
	return c.SendStreamWriter(func(w *bufio.Writer) {
		tick := time.NewTicker(12 * time.Second)
		defer tick.Stop()
		end := time.NewTimer(48 * time.Second)
		defer end.Stop()
		w.WriteString("retry: 1500\n")
		send := func(topic string) {
			w.WriteString("id: " + strconv.FormatInt(state.id, 10) + "\ndata: " + topic + "\n\n")
		}
		if catchUp {
			send("settings")
		} else {
			send("ready")
		}
		for w.Flush() == nil {
			select {
			case <-state.next:
				previous := state.id
				state = s.listen()
				// A slow subscriber may have missed multiple different categories.
				if state.id != previous+1 {
					send("settings")
				} else {
					send(state.topic)
				}
			case <-tick.C:
				w.WriteString(": ping\n\n")
			case <-end.C:
				return
			}
		}
	})
}
