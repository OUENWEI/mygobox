package cg

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func CreatPath(name string) (string, error) {
	cgroupPath := filepath.Join("/sys/fs/cgroup", name)
	err := os.MkdirAll(cgroupPath, 0755)
	if err != nil {
		return "", err
	}
	return cgroupPath, nil
}

func WriteFile(path string, name string, content string) error {
	err := os.WriteFile(filepath.Join(path, name), []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("Error writing %v file %w ", name, err)
	}
	return nil
}

func CleanCgroup(cgroupPath string) {
	// cgroupfs rejects unlink() of its virtual files, so os.RemoveAll often
	// leaves the directory behind. rmdir is the operation that removes an
	// empty cgroup.
	_ = os.RemoveAll(cgroupPath)
	_ = syscall.Rmdir(cgroupPath)
}

func Summary(path string) (uint64, error) {
	rawData, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("%v path not found %w", path, err)
	}
	data, err := strconv.ParseUint(strings.TrimSpace(string(rawData)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bad data extract %w", err)
	}
	return data, nil
}

func ReadCgroupValues(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read cgroup file: %w", err)
	}
	values := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		values[fields[0]] = fields[1]
	}
	return values, nil
}

func KillProcess(pid int) {
	_ = unix.Kill(-pid, unix.SIGKILL)
}

func DirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
