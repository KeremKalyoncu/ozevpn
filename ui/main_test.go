package main

import (
	"testing"
	"time"
)

func TestQuitWaitsForTheRunningTask(t *testing.T) {
	left, quits := 3, 0
	quitWhenIdle(func() bool { left--; return left > 0 }, func() { quits++ }, time.Millisecond)
	if left != 0 || quits != 1 {
		t.Fatalf("left %d, quits %d", left, quits)
	}
}
