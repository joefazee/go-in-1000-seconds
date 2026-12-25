package main

import "testing"

func TestBoarding(t *testing.T) {
	tests := map[int]string{0: "full", 9: "last call", 10: "open"}
	for seats, want := range tests {
		if got := Boarding(seats); got != want {
			t.Errorf("Boarding(%d) = %q, want %q", seats, got, want)
		}
	}
}
