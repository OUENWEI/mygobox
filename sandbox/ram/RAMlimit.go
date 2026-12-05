package ram

import (
	"mygobox/sandbox/cg"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// Incoming unit：KB

func MemoryLimit(groupName string, max uint64, high uint64, swap uint64) (string, error) {
	cgroupPath, err := cg.CreatPath(groupName)
	if err != nil {
		return "", err
	}
	err = cg.WriteFile(cgroupPath, "memory.max", strconv.FormatUint(max*1024, 10))
	if err != nil {
		return "", err
	}
	err = cg.WriteFile(cgroupPath, "memory.high", strconv.FormatUint(high*1024, 10))
	if err != nil {
		return "", err
	}
	err = cg.WriteFile(cgroupPath, "memory.swap.max", strconv.FormatUint(swap*1024, 10))
	if err != nil {
		return "", err
	}
	return cgroupPath, nil
}

func MemoryOOM(path string, wg *sync.WaitGroup, ch chan string) {
	values := make(map[string]string)
	var err error
	var data string
	ok := false
	wg.Go(func() {
		defer wg.Done()
		for {
			values, err = cg.ReadCgroupValues(path)
			if err != nil {
				return
			}
			data, ok = values["oom_kill"]
			if ok && data != "0" {
				select {
				case ch <- "memory oom killed":
				default:
				}
				return
			}
			time.Sleep(time.Millisecond)
		}
	})
}

func MemorySummary(dataPath string) (uint64, error) {
	memoryUsage, err := cg.Summary(filepath.Join(dataPath, "memory.peak"))
	if err != nil {
		return 0, err
	}
	return memoryUsage / 1024, nil
}
