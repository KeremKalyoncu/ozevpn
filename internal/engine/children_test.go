package engine

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestChildHelper is not a test: it is the process the exit-cause tests start.
func TestChildHelper(t *testing.T) {
	switch os.Getenv("OZEVPN_CHILD_HELPER") {
	case "crash":
		os.Exit(3)
	case "sleep":
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
}

func TestChildExitCause(t *testing.T) {
	for _, c := range []struct {
		mode, want string
		kill       bool
	}{
		{"crash", "cause=unexpected exit_code=3", false},
		{"sleep", "cause=expected", true},
	} {
		t.Run(c.mode, func(t *testing.T) {
			var buf bytes.Buffer
			prev := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
			defer slog.SetDefault(prev)

			cmd := exec.Command(os.Args[0], "-test.run=^TestChildHelper$")
			cmd.Env = append(os.Environ(), "OZEVPN_CHILD_HELPER="+c.mode)
			cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			wait := trackChild(childSingBox, cmd)
			if c.kill {
				killChild(cmd)
			}
			_ = wait()
			if got := buf.String(); !strings.Contains(got, "msg=child_exit child=singbox "+c.want) {
				t.Fatalf("log = %q", got)
			}
		})
	}
}
