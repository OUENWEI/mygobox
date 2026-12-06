// Package hardening applies the process-level hardening shared by the
// self-launcher and the external seccomp-exec helper.
package hardening

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// DropCaps removes all capability sets from the current process. It must run
// after chroot and before execve of the workload.
func DropCaps() error {
	hdr := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	data := make([]unix.CapUserData, 2)
	if err := unix.Capset(&hdr, &data[0]); err != nil {
		return fmt.Errorf("capset: %w", err)
	}
	// Ambient capabilities survive a normal exec unless explicitly cleared.
	if err := unix.Prctl(unix.PR_CAP_AMBIENT, unix.PR_CAP_AMBIENT_CLEAR_ALL, 0, 0, 0); err != nil && err != unix.EINVAL {
		return fmt.Errorf("clear ambient caps: %w", err)
	}
	return nil
}

// NoNewPrivs prevents gaining privileges through setuid/setgid or file
// capabilities during exec.
func NoNewPrivs() error {
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("no_new_privs: %w", err)
	}
	return nil
}
