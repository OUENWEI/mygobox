package pids

import (
	"mygobox/sandbox/cg"
	"path/filepath"
	"strconv"
)

func PIDLimit(Name string, max uint) (string, error) {
	cgroupPath, err := cg.CreatPath(Name)
	if err != nil {
		return "", err
	}
	err = cg.WriteFile(cgroupPath, "pids.max", strconv.Itoa(int(max)))
	if err != nil {
		return "", err
	}
	return cgroupPath, err
}

func PIDSummary(path string) (uint64, error) {
	summary, err := cg.Summary(filepath.Join(path, "pids.peak"))
	if err != nil {
		return 0, err
	}
	return summary, nil
}
