//go:build unix

package config

import (
	"syscall"
	"testing"
)

func TestRejectFIFO(t *testing.T) {
	isolate(t)
	if err := syscall.Mkfifo("input", 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), Options{Path: "input"}); err != ErrInvalid {
		t.Fatal(err)
	}
}
