package ram

import (
	"github.com/OUENWEI/mygobox/sandbox/cg"
	"path/filepath"
	"strconv"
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

func MemorySummary(dataPath string) (uint64, error) {
	memoryUsage, err := cg.Summary(filepath.Join(dataPath, "memory.peak"))
	if err != nil {
		return 0, err
	}
	return memoryUsage / 1024, nil
}
