//go:build unix

package runner

import (
	"context"
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// UlimitScript is the fixed script /bin/sh runs before the program: it limits CPU time to 20
// seconds and the size of files written to 20480 blocks, then replaces itself with the program.
// Each limit has a ulimit call of its own: dash, which is /bin/sh on Debian and Ubuntu, takes one
// limit a call and refuses two ("too many arguments"). A limit that cannot be set ends the script
// before the program runs. The program and its arguments are the script's positional parameters,
// never part of its text.
const UlimitScript = `ulimit -t 20 && ulimit -f 20480 && exec "$@"`

// Shell is the shell that applies the limits.
const Shell = "/bin/sh"

// WaitDelay is how long a run may hold its pipes open after it is killed.
const WaitDelay = time.Second

// execResult is what one execution gave.
type execResult struct {
	out, errw *capture // errw is nil for a merged run
	exit      int      // -1 when killed by a signal
	signal    string
	timedOut  bool
	dur       time.Duration
	overLimit string // why the run passed WorkLimit, or ""
}

// execOnce runs argv (a program name found on env's PATH, then its arguments) in r's work/ folder
// with stdin from /dev/null, the environment env, a wall limit, its own process group, and the
// network namespace when netns is set. With merged, stdout and stderr share one pipe.
func execOnce(ctx context.Context, r root, env, argv []string, merged bool, limit time.Duration, max int, netns bool) (execResult, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, Shell, append([]string{"-c", UlimitScript, "sh"}, argv...)...)
	cmd.Dir = r.work()
	cmd.Env = env
	res := execResult{out: newCapture(max)}
	if merged {
		cmd.Stdout, cmd.Stderr = res.out, res.out // the same writer: os/exec gives both one pipe
	} else {
		res.errw = newCapture(max)
		cmd.Stdout, cmd.Stderr = res.out, res.errw
	}
	cmd.WaitDelay = WaitDelay
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	if netns {
		netnsAttr(cmd.SysProcAttr)
	}
	ownProcessGroup(cmd)
	start := time.Now()
	err := cmd.Run()
	res.dur = time.Since(start)
	killProcessGroup(cmd)
	if cmd.ProcessState == nil {
		if err == nil {
			err = errors.New("the shell did not start")
		}
		return res, err
	}
	res.exit = cmd.ProcessState.ExitCode()
	res.signal = signalOf(cmd.ProcessState)
	res.timedOut = errors.Is(ctx.Err(), context.DeadlineExceeded) && !cmd.ProcessState.Exited()
	return res, nil
}
