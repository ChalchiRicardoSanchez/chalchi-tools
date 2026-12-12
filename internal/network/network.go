package network

import (
	"context"
	"net"
)

func System() Engine {
	return Engine{
		Interfaces: net.Interfaces,
		Addresses:  func(i net.Interface) ([]net.Addr, error) { return i.Addrs() },
		Routes:     systemRoutes,
	}
}

// Inspect runs the requested operations independently. Parent cancellation
// supersedes both successful and partial reports.
func (e Engine) Inspect(ctx context.Context, opts Options) (Result, error) {
	var r Result
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if opts.Local {
		local, code := e.local(ctx, opts)
		r.Local = local
		if code != "" {
			r.Errors = append(r.Errors, Failure{"local", code})
		}
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if opts.Public {
		public, code := e.public(ctx, opts)
		r.Public = public
		if code != "" {
			r.Errors = append(r.Errors, Failure{"public", code})
		}
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return r, nil
}
