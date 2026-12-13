//go:build !darwin || !cgo

package safecopy

import "context"

// A complete descriptor-bound mount identity requires the Darwin adapter.
func readPlatform(context.Context, ReadOptions, *ReadReport) error { return NotSupported }
