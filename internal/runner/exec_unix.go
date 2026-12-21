//go:build unix

package runner

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// UlimitScript is the fixed script /bin/sh runs before the program: it limits CPU time to 20
// seconds and the size of files written to 20480 blocks, then replaces itself with the program.
// Each limit has a ulimit call of its own: dash, which is /bin/sh on Debian and Ubuntu, takes one
// limit a call and refuses two ("too many arguments"). A limit that cannot be set ends the script
// before the program runs. The program and its arguments are the script's positional parameters,
// never part of its text.
const UlimitScript = limitCommands + ` && exec "$@"`

// limitCommands are the limits alone, as UlimitScript sets them.
const limitCommands = `ulimit -t 20 && ulimit -f 20480`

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

// limitsProblem says why this process cannot give a run its limits, or returns "". It runs the
// limit commands alone, once: they fail when the caller already has a lower hard limit, which only
// root may raise. The wrapper would then end before the program starts, and its exit status and
// message would pass for the tool's: a case that expects exit 1 and any stderr would even pass
// its control. So execOnce starts nothing then.
var limitsProblem = sync.OnceValue(func() string {
	ctx, cancel := context.WithTimeout(context.Background(), WallLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, Shell, "-c", limitCommands)
	cmd.Env = []string{}
	out, err := cmd.CombinedOutput()
	if err == nil {
		return ""
	}
	return fmt.Sprintf("the limits of a run cannot be set here (%s -c '%s': %v: %s); start slipcatch from a shell whose own limits are no lower",
		Shell, limitCommands, err, firstLine(out))
})

// execOnce runs argv (a program name found on env's PATH, then its arguments) in r's work/ folder
// with stdin from /dev/null, the environment env, a wall limit, its own process group, and the
// network namespace when netns is set. With merged, stdout and stderr share one pipe. It starts
// nothing when the limits cannot be set (limitsProblem).
func execOnce(ctx context.Context, r root, env, argv []string, merged bool, limit time.Duration, max int, netns bool) (execResult, error) {
	if why := limitsProblem(); why != "" {
		return execResult{}, errors.New(why)
	}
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
