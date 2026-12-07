package engine

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/OUENWEI/mygobox/sandbox/cg"
	"github.com/OUENWEI/mygobox/sandbox/cpu"
	"github.com/OUENWEI/mygobox/sandbox/file"
	"github.com/OUENWEI/mygobox/sandbox/iocontrol"
	_ "github.com/OUENWEI/mygobox/sandbox/launcher"
	"github.com/OUENWEI/mygobox/sandbox/ns"
	"github.com/OUENWEI/mygobox/sandbox/pids"
	"github.com/OUENWEI/mygobox/sandbox/public"
	"github.com/OUENWEI/mygobox/sandbox/ram"

	"golang.org/x/sys/unix"
)

func RunSandbox(cfg public.SandboxConfig, binPath string) public.Result {
	return RunSandboxContext(context.Background(), cfg, binPath)
}

func RunSandboxContext(ctx context.Context, cfg public.SandboxConfig, binPath string) public.Result {
	if err := ctx.Err(); err != nil {
		return public.Result{Verdict: string(public.CanceledSign)}
	}
	if cfg.Name == "" || cfg.Name == "." || strings.ContainsAny(cfg.Name, "/\\") || strings.Contains(cfg.Name, "..") {
		return public.Result{Verdict: "System Error", Stderr: []byte("invalid sandbox name")}
	}
	if _, err := os.Stat(binPath); err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("binary not found")}
	}

	workspaceDir := filepath.Join("/tmp", "mygobox_"+cfg.Name)
	_ = os.RemoveAll(workspaceDir)
	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to create workspace")}
	}
	defer os.RemoveAll(workspaceDir)

	seccompOn := !cfg.DisableSeccomp
	userNSOn := !cfg.DisableUserNS

	workDir := ""
	if cfg.WorkDir || len(cfg.WorkDirFiles) > 0 {
		workDir = filepath.Join(workspaceDir, "work")
		if err := os.MkdirAll(workDir, 0700); err != nil {
			return public.Result{Verdict: "System Error", Stderr: []byte("failed to create workdir")}
		}
		hostUID, hostGID := 0, 0
		if userNSOn {
			hostUID, hostGID = 100000, 100000
		}
		if err := os.Chown(workDir, hostUID, hostGID); err != nil {
			return public.Result{Verdict: "System Error", Stderr: []byte("failed to own workdir")}
		}
		limitKB := cfg.WorkDirLimitKB
		if limitKB <= 0 {
			limitKB = 1024
		}
		if err := writeWorkFiles(workDir, cfg.WorkDirFiles, limitKB*1024, hostUID, hostGID); err != nil {
			return public.Result{Verdict: "System Error", Stderr: []byte(err.Error())}
		}
	}
	var appMount, codeMount, launcherMount string
	defer func() {
		if launcherMount != "" {
			_ = unix.Unmount(launcherMount, unix.MNT_DETACH)
		}
		if codeMount != "" {
			_ = unix.Unmount(codeMount, unix.MNT_DETACH)
		}
		if appMount != "" {
			_ = unix.Unmount(appMount, unix.MNT_DETACH)
		}
	}()

	targetBin := filepath.Join(workspaceDir, "app")

	if err := bindFileRO(binPath, targetBin); err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to bind binary")}
	}
	appMount = targetBin

	if cfg.CodePath != "" {
		codeTarget := filepath.Join(workspaceDir, "code.txt")
		if err := bindFileRO(cfg.CodePath, codeTarget); err != nil {
			return public.Result{Verdict: "System Error", Stderr: []byte("failed to bind code")}
		}
		codeMount = codeTarget
	}

	// Always run through a pre-exec helper: it sets no_new_privs, drops all
	// capabilities, optionally installs seccomp, then execs the workload.
	// If no external helper is configured, re-exec this binary and let the
	// launcher package's init take over.
	launcherSource := cfg.SeccompLauncher
	launcherName := "seccomp-exec"
	if launcherSource == "" {
		exe, err := os.Executable()
		if err != nil {
			return public.Result{Verdict: "System Error", Stderr: []byte("failed to locate launcher")}
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		launcherSource = exe
		launcherName = "sandbox-init"
	}
	launcherTarget := filepath.Join(workspaceDir, launcherName)
	if err := bindFileRO(launcherSource, launcherTarget); err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to bind launcher")}
	}
	launcherMount = launcherTarget

	cgroupPath, err := cg.CreatPath(cfg.Name)
	if err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to create cgroup")}
	}
	defer cg.CleanCgroup(cgroupPath)

	_ = cpu.SetupCgroup(cgroupPath, int(cfg.CPUQuota))
	memKB := uint64(cfg.MemoryLimitMB) * 1024
	_ = ram.MemoryLimit(cgroupPath, memKB, memKB*2, 0)
	_ = pids.PIDLimit(cgroupPath, uint(cfg.PidLimit))
	cgroupDir, err := os.Open(cgroupPath)
	if err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to open cgroup")}
	}
	defer cgroupDir.Close()

	var cmd *exec.Cmd
	launchArgs := append([]string{"/app"}, cfg.Args...)
	cmd = exec.Command("/"+launcherName, launchArgs...)
	cmd.Dir = "/"
	// Do not inherit launcher-control variables from the caller: otherwise a
	// caller-controlled environment could disable the default seccomp filter.
	env := make([]string, 0, len(os.Environ())+2)
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "MYGOBOX_LAUNCHER=") || strings.HasPrefix(e, "MYGOBOX_NO_SECCOMP=") {
			continue
		}
		env = append(env, e)
	}
	env = append(env, "MYGOBOX_LAUNCHER=1")
	if !seccompOn {
		env = append(env, "MYGOBOX_NO_SECCOMP=1")
	}
	cmd.Env = env

	attr := &syscall.SysProcAttr{Setpgid: true}
	ns.Mandatory(attr, workspaceDir)
	ns.ApplyNetworkPolicy(attr, cfg.EnableNetwork)
	if userNSOn {
		attr.Cloneflags |= syscall.CLONE_NEWUSER
		attr.UidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: 100000, Size: 1}}
		attr.GidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: 100000, Size: 1}}
		attr.GidMappingsEnableSetgroups = false
		// The child is cloned from host root; setuid(0) inside the new user
		// namespace maps it to the chosen host UID instead of leaving it as
		// an unmapped overflow UID.
		attr.Credential = &syscall.Credential{Uid: 0, Gid: 0}
	}
	attr.UseCgroupFD = true
	attr.CgroupFD = int(cgroupDir.Fd())
	cmd.SysProcAttr = attr

	if cfg.Stdin != nil {
		cmd.Stdin = cfg.Stdin
	} else {
		cmd.Stdin = strings.NewReader("")
	}

	fatalChan := make(chan public.Sign, 1)
	ioDoneChan := make(chan struct{})
	errs := &iocontrol.Errs{}
	ioResult, ioErr := iocontrol.IORead(uint64(cfg.OutputLimitKB*1024), cmd, fatalChan, ioDoneChan, errs)
	if ioErr != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to create io pipes")}
	}

	if err := cmd.Start(); err != nil {
		return public.Result{Verdict: "System Error", Stderr: []byte("failed to start process")}
	}
	pid := cmd.Process.Pid

	_ = cpu.SetCPULimit(pid, uint64(cfg.TimeLimitMs/1000)+1)

	outLimitBytes := uint64(cfg.OutputLimitKB * 1024)
	_ = file.SandboxFileLimit(pid, 64, 64, outLimitBytes, outLimitBytes)

	if cfg.EnableCoreDump {
		_ = file.SetCoreLimit(pid, uint64(cfg.CoreFileLimit)*1024, uint64(cfg.CoreFileLimit)*1024)
	}

	timeoutTimer := time.NewTimer(time.Duration(cfg.TimeLimitMs) * time.Millisecond)
	defer timeoutTimer.Stop()

	status := "Success"
	ioFinished := false

	select {
	case <-timeoutTimer.C:
		status = string(public.TimeSign)
		cg.KillProcess(pid)
		ioFinished = waitIO(ioDoneChan, 3*time.Second)
	case <-ctx.Done():
		status = string(public.CanceledSign)
		cg.KillProcess(pid)
		ioFinished = waitIO(ioDoneChan, 3*time.Second)
	case <-ioDoneChan:
		ioFinished = true
	}

	_ = cmd.Wait()

	oomKilled := false
	if values, err := cg.ReadCgroupValues(filepath.Join(cgroupPath, "memory.events")); err == nil {
		if v, ok := values["oom_kill"]; ok && v != "0" {
			oomKilled = true
		}
	}

	var stdout, stderr []byte
	if ioFinished {
		stdout, stderr = ioResult.Stdout, ioResult.Stderr
		if status == "Success" {
			if ioResult.OLE {
				status = "Output Limit Exceeded"
			} else if oomKilled {
				status = string(public.RawSign)
			} else if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 0 {
				status = "Runtime Error"
			}
		}
	} else if status == "Success" {
		status = "Runtime Error"
	}

	usedTime, _ := cpu.GetCPUTime(cmd)
	usedMem, _ := ram.MemorySummary(cgroupPath)
	var maxRSSKB int64
	if cmd.ProcessState != nil {
		if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
			maxRSSKB = ru.Maxrss
		}
	}

	var outputFiles map[string][]byte
	if workDir != "" {
		limitKB := cfg.WorkDirLimitKB
		if limitKB <= 0 {
			limitKB = 1024
		}
		outputFiles, _ = collectWorkDir(workDir, limitKB*1024)
	}

	return public.Result{
		Verdict:      status,
		Stdout:       stdout,
		Stderr:       stderr,
		TimeUsed:     usedTime,
		MemoryUsed:   usedMem,
		MaxRSSKB:     maxRSSKB,
		WorkDirFiles: outputFiles,
	}
}

func safeWorkPath(root, name string) (string, error) {
	name = filepath.Clean(name)
	if name == "." || filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid workdir file %q", name)
	}
	path := filepath.Join(root, name)
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid workdir file %q", name)
	}
	return path, nil
}

func writeWorkFiles(root string, files map[string][]byte, limit int64, uid, gid int) error {
	var total int64
	for name, data := range files {
		path, err := safeWorkPath(root, name)
		if err != nil {
			return err
		}
		total += int64(len(data))
		if total > limit {
			return fmt.Errorf("workdir input exceeds %d bytes", limit)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return fmt.Errorf("create workdir parent: %w", err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			return fmt.Errorf("write workdir file: %w", err)
		}
		if err := os.Chown(path, uid, gid); err != nil {
			return fmt.Errorf("own workdir file: %w", err)
		}
	}
	return nil
}

func collectWorkDir(root string, limit int64) (map[string][]byte, error) {
	files := make(map[string][]byte)
	var total int64
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		total += int64(len(data))
		if total > limit {
			return fmt.Errorf("workdir output exceeds %d bytes", limit)
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}

func waitIO(ch <-chan struct{}, d time.Duration) bool {
	select {
	case <-ch:
		return true
	case <-time.After(d):
		return false
	}
}
func bindFileRO(src, dst string) error {
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	st, err := os.Stat(src)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return fmt.Errorf("code path is a directory")
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY, 0444)
	if err != nil {
		return err
	}
	_ = f.Close()
	if err := unix.Mount(src, dst, "", unix.MS_BIND, ""); err != nil {
		_ = os.Remove(dst)
		return err
	}
	if err := unix.Mount("", dst, "", unix.MS_BIND|unix.MS_REMOUNT|unix.MS_RDONLY, ""); err != nil {
		_ = unix.Unmount(dst, unix.MNT_DETACH)
		return err
	}
	return nil
}
