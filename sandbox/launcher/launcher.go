package launcher

import (
	"fmt"
	"os"
	"syscall"

	"github.com/OUENWEI/mygobox/sandbox/hardening"
	"github.com/OUENWEI/mygobox/sandbox/seccomp"
)

func init() {
	if os.Getenv("MYGOBOX_LAUNCHER") != "1" {
		return
	}
	if err := Exec(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "mygobox launcher:", err)
		os.Exit(126)
	}
	os.Exit(127)
}

// Exec applies no_new_privs, drops capabilities, optionally installs seccomp,
// and replaces the current process with args[0].
func Exec(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing executable")
	}
	if err := hardening.NoNewPrivs(); err != nil {
		return err
	}
	if err := hardening.DropCaps(); err != nil {
		return err
	}
	if os.Getenv("MYGOBOX_NO_SECCOMP") != "1" {
		if err := seccomp.Install(); err != nil {
			return err
		}
	}
	return syscall.Exec(args[0], args, os.Environ())
}
