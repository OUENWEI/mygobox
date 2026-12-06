package safe

import (
	"github.com/OUENWEI/mygobox/sandbox/cpu"
	"github.com/OUENWEI/mygobox/sandbox/file"
	"github.com/OUENWEI/mygobox/sandbox/pids"
	"github.com/OUENWEI/mygobox/sandbox/public"
	"github.com/OUENWEI/mygobox/sandbox/ram"
)

func ApplyAll(cgroupPath string, pid int, cfg public.SandboxConfig) error {
	if err := cpu.SetupCgroup(cgroupPath, int(cfg.CPUQuota)); err != nil {
		return err
	}
	if err := cpu.AddPidToCgroup(cgroupPath, pid); err != nil {
		return err
	}
	memKB := uint64(cfg.MemoryLimitMB) * 1024
	if err := ram.MemoryLimit(cgroupPath, memKB, memKB*2, 0); err != nil {
		return err
	}
	if err := pids.PIDLimit(cgroupPath, uint(cfg.PidLimit)); err != nil {
		return err
	}
	if err := cpu.SetCPULimit(pid, uint64(cfg.TimeLimitMs/1000)+1); err != nil {
		return err
	}
	if err := file.SandboxFileLimit(pid, 64, 64, uint64(cfg.OutputLimitKB*1024), uint64(cfg.OutputLimitKB*1024)); err != nil {
		return err
	}
	if cfg.EnableCoreDump {
		coreBytes := uint64(cfg.CoreFileLimit) * 1024
		if err := file.SetCoreLimit(pid, coreBytes, coreBytes); err != nil {
			return err
		}
	}
	return nil
}
