//go:build !darwin

package network

import "context"

func systemRoutes(context.Context) ([]Candidate, error) { return nil, errUnsupported }
