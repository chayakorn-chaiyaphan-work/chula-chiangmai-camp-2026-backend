package camp

import "testing"

func TestInvalidateAfterScoreChange(t *testing.T) {
	var s scoreEvents
	a, b := s.listen().next, s.listen().next
	s.notify("scores")
	for _, ch := range []<-chan struct{}{a, b} {
		select {
		case <-ch:
		default:
			t.Fatal("missed event")
		}
	}
	select {
	case <-s.listen().next:
		t.Fatal("replayed stale event")
	default:
	}
}

func TestEventTopicsAndMissedChanges(t *testing.T) {
	var s scoreEvents
	start := s.listen()
	for path, want := range map[string]string{
		"/admin/score-batches": "scores", "/admin/announcements": "news",
		"/admin/activities/:id": "schedule", "/admin/faculty-reveal": "faculty",
		"/admin/submissions/:id/approve": "approval", "/admin/settings": "settings",
		"/admin/groups/:id/mentor": "groups", "/admin/submissions/:id/reject": "special",
		"/admin/preview-log/:event/:role": "",
	} {
		if got := eventTopic(path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
	s.notify("settings")
	s.notify("scores")
	if current := s.listen(); current.id != start.id+2 || current.topic != "scores" {
		t.Fatal("missed changes undetectable")
	}
}
