//go:build unix && !linux

package runner

// killLeftovers does nothing here: only the run's process group is stopped. On macOS a child that
// calls setsid (or double-forks into a new session) outlives the run: ps no longer shows another
// process's environment, so the run's HOME cannot find it, and lsof takes about 0.4 s per run.
func killLeftovers(root) {}
