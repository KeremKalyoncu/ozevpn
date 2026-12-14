//go:build windows

package procutil

import (
	"os/exec"
	"testing"
)

func TestHideWindowSetsAttrOnWindows(t *testing.T) {
	cmd := exec.Command("cmd", "/c", "echo", "ok")
	HideWindow(cmd)
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow {
		t.Fatal("expected SysProcAttr.HideWindow=true on Windows")
	}
}
