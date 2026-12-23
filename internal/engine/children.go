package engine

import (
	"context"
	"log/slog"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

const (
	childSingBox = "singbox"
	childTor     = "tor"
)

// liveChildren maps a running *exec.Cmd to the flag set when OzeVPN kills it. It is separate
// from Manager.mu so the goroutine waiting on a child never has to take that lock.
var liveChildren sync.Map

// trackChild registers a just started child and returns its Wait, which records how it ended.
func trackChild(name string, cmd *exec.Cmd) (wait func() error) {
	started := time.Now()
	killed := new(atomic.Bool)
	liveChildren.Store(cmd, killed)
	return func() error {
		err := cmd.Wait()
		liveChildren.Delete(cmd)
		code := -1
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		}
		level, cause := slog.LevelWarn, "unexpected"
		if killed.Load() {
			level, cause = slog.LevelInfo, "expected"
		}
		slog.Log(context.Background(), level, "child_exit", "child", name, "cause", cause, "exit_code", code,
			"uptime_s", int64(time.Since(started).Seconds()))
		return err
	}
}

// killChild ends a child on purpose (stop, reload, restart).
func killChild(cmd *exec.Cmd) {
	v, tracked := liveChildren.Load(cmd)
	if tracked {
		// Before Kill: Wait may return as soon as the process is gone.
		v.(*atomic.Bool).Store(true)
	}
	// Kill fails when the process already ended by itself, so that exit was not ours.
	if err := cmd.Process.Kill(); err != nil && tracked {
		v.(*atomic.Bool).Store(false)
	}
}
