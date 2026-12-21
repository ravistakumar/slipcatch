//go:build !unix

package runner

import (
	"context"
	"errors"
	"time"
)

// UlimitScript is documented in exec_unix.go.
const UlimitScript = `ulimit -t 20 && ulimit -f 20480 && exec "$@"`

type execResult struct {
	out, errw *capture
	exit      int
	signal    string
	timedOut  bool
	dur       time.Duration
	overLimit string
}

func killLeftovers(root) {}

// execOnce refuses: slipcatch runs tools only on macOS and Linux.
func execOnce(context.Context, root, []string, []string, bool, time.Duration, int, bool) (execResult, error) {
	return execResult{}, errors.New("slipcatch runs tools only on macOS and Linux")
}
