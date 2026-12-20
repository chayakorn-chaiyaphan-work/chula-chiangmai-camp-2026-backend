package main

import "testing"

func TestIncident(t *testing.T) {
	var state incident
	for n, ok := range []bool{false, false, true, false, false, false, false, false, false, true, false, false, false, true, true, false, false, false} {
		want := n == 5 || n == 17
		if state.observe(ok) != want {
			t.Fatal(n)
		}
		if want {
			state.sent = true
		}
	}
}
