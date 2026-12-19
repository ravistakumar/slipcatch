// Adapted from throwline internal/replay/procgroup_unix.go (Apache-2.0, same owner): the process
// group and its kill on time-out.

//go:build unix

package runner

import (
	"os"
	"os/exec"
	"syscall"
)

// ownProcessGroup puts the shell in a process group of its own, so that a time-out stops the
// program it starts and everything that program starts.
func ownProcessGroup(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}

// killProcessGroup stops anything the run left behind.
func killProcessGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}

// signalOf returns the name of the signal that ended the process, or "".
func signalOf(ps *os.ProcessState) string {
	if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return ws.Signal().String()
	}
	return ""
}
