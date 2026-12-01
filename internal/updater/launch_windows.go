//go:build windows

package updater

import (
	"os/exec"
	"syscall"
)

const (
	createBreakawayFromJob = 0x01000000
	createNewProcessGroup  = 0x00000200
)

// Launch starts the replacement instance so that it outlives this process. It first asks to break
// away from any job object (some launchers kill the whole job when the parent exits) and retries
// without that flag when the job forbids breakaway.
func Launch(exe string, args []string) (*exec.Cmd, error) {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createBreakawayFromJob | createNewProcessGroup}
	if err := cmd.Start(); err == nil {
		return cmd, nil
	}
	cmd = exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}
