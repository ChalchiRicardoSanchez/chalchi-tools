package main

import (
	"context"
	"io"
	"os"
	"os/signal"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signalContext()
	defer stop()
	return cli.Run(ctx, args, stdout, stderr)
}

// Preserve the first signal as a typed cause without parsing its OS-specific name.
func signalContext() (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(context.Background())
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, handledSignals...)
	go func() {
		select {
		case sig := <-ch:
			if sig == os.Interrupt {
				cancel(context.Canceled)
			} else {
				cancel(cli.ErrTerminated)
			}
		case <-ctx.Done():
		}
	}()
	return ctx, func() {
		signal.Stop(ch)
		cancel(context.Canceled)
	}
}
