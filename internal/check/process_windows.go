//go:build windows

package check

import "os/exec"

// setProcessGroup is a no-op on Windows, which has no Unix process groups.
func setProcessGroup(cmd *exec.Cmd) {}

// killProcessGroup terminates the child process. Grandchildren spawned by
// the shell are not tracked on Windows.
func killProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}
