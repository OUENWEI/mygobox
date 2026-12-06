package ram

import (
	"context"
	"mygobox/sandbox/cg"
	"mygobox/sandbox/public"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// Incoming unit：KB

func MemoryLimit(path string, max uint64, high uint64, swap uint64) error {
	err := cg.WriteFile(path, "memory.max", strconv.FormatUint(max*1024, 10))
	if err != nil {
		return err
	}
	err = cg.WriteFile(path, "memory.high", strconv.FormatUint(high*1024, 10))
	if err != nil {
		return err
	}
	err = cg.WriteFile(path, "memory.swap.max", strconv.FormatUint(swap*1024, 10))
	if err != nil {
		return err
	}
	return nil
}

func MemoryOOM(path string, wg *sync.WaitGroup, ctx context.Context, ch chan<- public.Sign) {
	values := make(map[string]string)
	var err error
	var data string
	ok := false
	wg.Go(func() {
		for {
			values, err = cg.ReadCgroupValues(path)
			if err != nil {
				return
			}
			data, ok = values["oom_kill"]
			if ok && data != "0" {
				select {
				case ch <- public.RawSign:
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

func MemorySummary(dataPath string) (uint64, error) {
	memoryUsage, err := cg.Summary(filepath.Join(dataPath, "memory.peak"))
	if err != nil {
		return 0, err
	}
	return memoryUsage / 1024, nil
}
