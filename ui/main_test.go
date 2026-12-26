package main

import (
	"bytes"
	"os"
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

func TestIconIsTheCurrentBrandPicture(t *testing.T) {
	brand, err := os.ReadFile("../assets/mascot-ui.png")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(brand, icon) {
		t.Fatal("ui/icon.png differs from assets/mascot-ui.png: copy it again")
	}
}
