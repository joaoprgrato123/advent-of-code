package main

import "testing"

func TestDay1(t *testing.T) {
	got := day1([]int{5, 3, 3, 9, 1, 9, 9})
	want := 9 * 3 * 5 // 9 appears 3x, 3 appears 2x, 5 and 1 tie, larger wins
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
