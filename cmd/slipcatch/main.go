// Command slipcatch plants one small slip at a time in another tool's known-good input, runs the
// tool safely, and records what comes back. Run "slipcatch help" for the commands.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ravistakumar/slipcatch/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Main(os.Args[1:], cli.Env{Stdout: os.Stdout, Stderr: os.Stderr, Ctx: ctx})
	stop()
	os.Exit(code)
}
