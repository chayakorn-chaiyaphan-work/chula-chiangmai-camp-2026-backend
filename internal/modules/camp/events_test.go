package camp

import "testing"

func TestInvalidateAfterScoreChange(t *testing.T) {
	var s scoreEvents
	a, b := s.listen(), s.listen()
	s.notify()
	for _, ch := range []<-chan struct{}{a, b} {
		select {
		case <-ch:
		default:
			t.Fatal("missed event")
		}
	}
	select {
	case <-s.listen():
		t.Fatal("replayed stale event")
	default:
	}
}
