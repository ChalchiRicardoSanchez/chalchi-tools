package cli

import (
	"context"
	"errors"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/config"
)

// ErrTerminated is the cancellation cause for a handled Unix SIGTERM.
var ErrTerminated = errors.New("terminated")
var errOutput = errors.New("output failed")

func failure(err error) (int, string) {
	switch {
	case errors.Is(err, ErrTerminated):
		return 143, "terminated"
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return 130, "interrupted"
	case errors.Is(err, errUsage):
		return 2, "invalid_arguments"
	case errors.Is(err, config.ErrInvalid):
		return 2, "invalid_config"
	case errors.Is(err, errOutput):
		return 1, "output_failed"
	case errors.Is(err, config.ErrRead):
		return 1, "config_read_failed"
	default:
		return 1, "operation_failed"
	}
}
