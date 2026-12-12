//go:build !unix

package main

import "os"

var handledSignals = []os.Signal{os.Interrupt}
