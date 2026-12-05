package cpu

import (
	"fmt"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func SetCPULimit(pid int, second uint64) error {
	err := unix.Prlimit(pid, unix.RLIMIT_CPU, &unix.Rlimit{Cur: second, Max: second}, nil)
	if err != nil {
		return fmt.Errorf("fail to set cpu limit time : %d;error message : %w", second, err)
	}
	return nil
}

func GetCPUTime(cmd *exec.Cmd) (time.Duration, error) {
	if cmd.ProcessState == nil {
		return 0, fmt.Errorf("process state is nil")
	}
	rusage, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok {
		return 0, fmt.Errorf("fail to get cpu usage ")
	}
	userTime := time.Duration(rusage.Utime.Sec)*time.Second + time.Duration(rusage.Utime.Usec)*time.Microsecond
	sysTime := time.Duration(rusage.Stime.Sec)*time.Second + time.Duration(rusage.Stime.Usec)*time.Microsecond
	return userTime + sysTime, nil
}
