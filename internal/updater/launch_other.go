//go:build !windows

package updater

import "os/exec"

// Launch starts the replacement instance.
func Launch(exe string, args []string) (*exec.Cmd, error) {
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}
