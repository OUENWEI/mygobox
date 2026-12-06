package cpu

import (
	"context"
	"fmt"
	"github.com/OUENWEI/mygobox/sandbox/cg"
	"github.com/OUENWEI/mygobox/sandbox/public"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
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
func MonitorCPUTime(path string, limit uint64, ctx context.Context, wg *sync.WaitGroup, ch chan<- public.Sign) {
	values := make(map[string]string)
	var err error
	var rawdata string
	ok := false
	wg.Go(func() {
		for {
			values, err = cg.ReadCgroupValues(filepath.Join(path, "cpu.stat"))
			if err != nil {
				return
			}
			rawdata, ok = values["usage_usec"]
			data, _ := strconv.ParseUint(rawdata, 10, 64)
			if ok && data > limit {
				select {
				case ch <- public.TimeSign:
				default:
				}
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Millisecond):
			}
		}
	})
}
