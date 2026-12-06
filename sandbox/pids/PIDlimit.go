package pids

import (
	"github.com/OUENWEI/mygobox/sandbox/cg"
	"path/filepath"
	"strconv"
)

func PIDLimit(path string, max uint) error {
	err := cg.WriteFile(path, "pids.max", strconv.Itoa(int(max)))
	if err != nil {
		return err
	}
	return err
}

func PIDSummary(path string) (uint64, error) {
	summary, err := cg.Summary(filepath.Join(path, "pids.peak"))
	if err != nil {
		return 0, err
	}
	return summary, nil
}
