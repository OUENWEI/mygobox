package cpu

import (
	"fmt"
	"github.com/OUENWEI/mygobox/sandbox/cg"
	"strconv"
)

func SetupCgroup(path string, quota int) error {
	cpuMax := fmt.Sprintf("%d 100000", quota)
	err := cg.WriteFile(path, "cpu.max", cpuMax)
	if err != nil {
		return fmt.Errorf("failed to configure cpu quota: %w", err)
	}
	return nil
}

func AddPidToCgroup(cgroupPath string, pid int) error {
	err := cg.WriteFile(cgroupPath, "cgroup.procs", strconv.Itoa(pid))
	if err != nil {
		return fmt.Errorf("failed to add pid %d to cgroup: %w", pid, err)
	}
	return nil
}
