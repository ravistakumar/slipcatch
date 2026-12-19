//go:build linux

package runner

import (
	"os"
	"os/exec"
	"syscall"
)

// netnsAttr asks for a new user namespace, which maps this user to itself, a new network
// namespace, which has only a loopback interface, that is down, and a new process namespace. The
// child has no network, and when the program (process 1 there) ends, the kernel kills every
// process it left, also one that called setsid (SPEC A16).
func netnsAttr(attr *syscall.SysProcAttr) {
	uid, gid := os.Getuid(), os.Getgid()
	attr.Cloneflags |= syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET | syscall.CLONE_NEWPID
	attr.UidMappings = []syscall.SysProcIDMap{{ContainerID: uid, HostID: uid, Size: 1}}
	attr.GidMappings = []syscall.SysProcIDMap{{ContainerID: gid, HostID: gid, Size: 1}}
	attr.GidMappingsEnableSetgroups = false
}

// ProbeNetns starts /bin/sh in a new user, network and process namespace once and reports whether the
// kernel allowed it. Some distributions restrict unprivileged user namespaces.
func ProbeNetns() Netns {
	cmd := exec.Command("/bin/sh", "-c", "exit 0")
	cmd.Env = []string{}
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	netnsAttr(cmd.SysProcAttr)
	if err := cmd.Run(); err != nil {
		return Netns{Why: "the kernel refused a new user, network and process namespace (" + err.Error() + "); tools run with this machine's network, and run refuses care: yes cases"}
	}
	return Netns{Available: true, Why: "each run gets a new user, network and process namespace with no network"}
}
