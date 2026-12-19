//go:build !linux

package runner

import (
	"runtime"
	"syscall"
)

func netnsAttr(*syscall.SysProcAttr) {}

// ProbeNetns reports that this system has no network sandbox: only Linux has one.
func ProbeNetns() Netns {
	return Netns{Why: "no network sandbox on " + runtime.GOOS + ": tools run with this machine's network; the offline variables are the only guard"}
}
