package main

import "testing"

func TestNotifierFallsBackToTheTray(t *testing.T) {
	var card, balloon int
	ok := true
	notify := notifier(func(string, string) bool { card++; return ok }, func(string, string) bool { balloon++; return true })
	if !notify("a", "b") || card != 1 || balloon != 0 {
		t.Fatalf("card %d, balloon %d", card, balloon)
	}
	ok = false
	if !notify("a", "b") || balloon != 1 {
		t.Fatalf("card %d, balloon %d", card, balloon)
	}
}
