package file

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func SetCoreLimit(pid int, high uint64, max uint64) error {
	err := unix.Prlimit(pid, unix.RLIMIT_CORE, &unix.Rlimit{Cur: high, Max: max}, nil)
	if err != nil {
		return fmt.Errorf("SetCoreLimit: failed to set core limit: %w", err)
	}

	return nil
}
