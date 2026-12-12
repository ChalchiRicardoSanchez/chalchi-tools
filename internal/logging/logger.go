// Package logging emits fixed diagnostic events, never user input or raw errors.
package logging

import (
	"io"
	"log/slog"
)

// Success accepts no arbitrary attributes. Only the level and event are public.
func Success(out io.Writer, level string) {
	if level != "debug" {
		return
	}
	h := slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.LevelKey, slog.MessageKey:
				return a
			default:
				return slog.Attr{}
			}
		},
	})
	slog.New(h).Debug("command_completed")
}
