//go:build unix

package config

import "syscall"

// Refuse a substituted final symlink and avoid waiting on a substituted FIFO.
const readFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK
