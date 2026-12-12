//go:build !darwin

package network

import "testing"

func TestUnsupportedRoutes(t *testing.T) {
	if _, err := systemRoutes(t.Context()); err != errUnsupported {
		t.Fatal(err)
	}
}
