//go:build !amd64 || !linux

package seccomp

import "syscall"

var precompiledAmd64 []syscall.SockFilter
