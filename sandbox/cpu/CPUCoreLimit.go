package cpu

import (
	"fmt"
	"mygobox/sandbox/cg"
	"strconv"
)

func SetupCgroup(groupName string, quota int) (string, error) {
	cgroupPath, err := cg.CreatPath(groupName)
	if err != nil {
		return "", fmt.Errorf("failed to setup cpu cgroup: %w", err)
	}
	cpuMax := fmt.Sprintf("%d 100000", quota)
	err = cg.WriteFile(cgroupPath, "cpu.max", cpuMax)
	if err != nil {
		return "", fmt.Errorf("failed to configure cpu quota: %w", err)
	}
	return cgroupPath, nil
}

func AddPidToCgroup(cgroupPath string, pid int) error {
	err := cg.WriteFile(cgroupPath, "cgroup.procs", strconv.Itoa(pid))
	if err != nil {
		return fmt.Errorf("failed to add pid %d to cgroup: %w", pid, err)
	}
	return nil
}
