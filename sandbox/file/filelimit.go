package file

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func SandboxFileLimit(pid int, numberHigh uint64, numberMax uint64, sizeHigh uint64, sizeMax uint64) error {
	err := unix.Prlimit(pid, unix.RLIMIT_FSIZE, &unix.Rlimit{Cur: sizeHigh, Max: sizeMax}, nil)
	if err != nil {
		return fmt.Errorf("fail to set filesize limit %w", err)
	}

	err = unix.Prlimit(pid, unix.RLIMIT_NOFILE, &unix.Rlimit{Cur: numberHigh, Max: numberMax}, nil)
	if err != nil {
		return fmt.Errorf("fail to set file number limit %w", err)
	}

	return nil
}
