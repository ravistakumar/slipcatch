//go:build linux

package runner

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// killLeftovers stops every process that still has the run's HOME in its environment: a child
// that left the run's process group (setsid, a double fork) outlives the group kill otherwise
// (SPEC A16). It reads /proc/<pid>/environ, which a process of the same user can read. Not
// caught: a process that cleared or changed its HOME, or one started after the scan.
func killLeftovers(r root) {
	marks := homeMarks(r)
	self := os.Getpid()
	for pass := 0; pass < 2; pass++ {
		paths, _ := filepath.Glob("/proc/[0-9]*/environ")
		killed := false
		for _, p := range paths {
			pid, err := strconv.Atoi(filepath.Base(filepath.Dir(p)))
			if err != nil || pid == self {
				continue
			}
			env, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			for _, m := range marks {
				if bytes.HasPrefix(env, m[1:]) || bytes.Contains(env, m) {
					_ = syscall.Kill(pid, syscall.SIGKILL)
					killed = true
					break
				}
			}
		}
		if !killed {
			return
		}
	}
}

// homeMarks returns "\x00HOME=<root>/home\x00" for the root as given and with links resolved.
func homeMarks(r root) [][]byte {
	var out [][]byte
	for _, d := range []string{r.dir, r.real} {
		out = append(out, []byte("\x00HOME="+filepath.Join(d, "home")+"\x00"))
	}
	return out
}
