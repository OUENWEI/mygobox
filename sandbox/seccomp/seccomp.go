// Package seccomp installs an allow-list seccomp-BPF filter for the sandboxed
// process. The allow-list is the matured Docker/Moby default profile; see
// docker-default.json and allowlist.go for provenance.
package seccomp

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	bpf "github.com/elastic/go-seccomp-bpf"
	"github.com/elastic/go-seccomp-bpf/arch"
	netbpf "golang.org/x/net/bpf"
	"golang.org/x/sys/unix"
)

// Install loads the allow-list filter into the current thread group. It must be
// called after the sandbox has entered its namespaces/chroot and immediately
// before execve of the untrusted program.
func Install() error {
	if runtime.GOARCH == "amd64" && len(precompiledAmd64) > 0 {
		return loadRaw(precompiledAmd64)
	}

	policy, err := assemblePolicy()
	if err != nil {
		return err
	}
	filter := bpf.Filter{
		NoNewPrivs: true,
		Flag:       bpf.FilterFlagTSync,
		Policy:     policy,
	}
	if err := bpf.LoadFilter(filter); err != nil {
		return fmt.Errorf("seccomp: load allow-list: %w", err)
	}
	return nil
}

// AssembleFilter is used by the build-time generator to produce the embedded
// amd64 program. It is exported only for that generator.
func AssembleFilter() ([]syscall.SockFilter, error) {
	policy, err := assemblePolicy()
	if err != nil {
		return nil, err
	}
	insts, err := policy.Assemble()
	if err != nil {
		return nil, err
	}
	raw, err := netbpf.Assemble(insts)
	if err != nil {
		return nil, err
	}
	out := make([]syscall.SockFilter, 0, len(raw))
	for _, ins := range raw {
		out = append(out, syscall.SockFilter{
			Code: ins.Op,
			Jt:   ins.Jt,
			Jf:   ins.Jf,
			K:    ins.K,
		})
	}
	return out, nil
}

func assemblePolicy() (bpf.Policy, error) {
	var info *arch.Info
	switch runtime.GOARCH {
	case "amd64":
		info = arch.X86_64
	case "arm64":
		info = arch.AARCH64
	default:
		return bpf.Policy{}, fmt.Errorf("seccomp: unsupported architecture %s", runtime.GOARCH)
	}
	names := make([]string, 0, len(dockerDefaultAllow))
	seen := make(map[string]struct{}, len(dockerDefaultAllow))
	for _, name := range dockerDefaultAllow {
		if _, denied := extraDeny[name]; denied {
			continue
		}
		if _, ok := info.SyscallNames[name]; !ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return bpf.Policy{
		DefaultAction: bpf.ActionErrno,
		Syscalls: []bpf.SyscallGroup{
			{Action: bpf.ActionAllow, Names: names},
		},
	}, nil
}

func loadRaw(filters []syscall.SockFilter) error {
	if len(filters) == 0 {
		return fmt.Errorf("seccomp: empty filter")
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("seccomp: set no_new_privs: %w", err)
	}
	prog := &syscall.SockFprog{
		Len:    uint16(len(filters)),
		Filter: &filters[0],
	}
	_, _, errno := unix.Syscall(unix.SYS_SECCOMP,
		uintptr(unix.SECCOMP_SET_MODE_FILTER),
		uintptr(unix.SECCOMP_FILTER_FLAG_TSYNC),
		uintptr(unsafe.Pointer(prog)))
	if errno != 0 {
		return fmt.Errorf("seccomp: load precompiled filter: %w", errno)
	}
	return nil
}

// extraDeny removes a small set of high-risk syscalls that are not needed by
// the benchmark/OJ payload but are present in the Docker baseline allow-list
// for compatibility. This keeps the mature baseline while tightening the
// sandbox's attack surface.
var extraDeny = map[string]struct{}{
	"acct":              {},
	"add_key":           {},
	"bpf":               {},
	"chroot":            {},
	"delete_module":     {},
	"finit_module":      {},
	"fsconfig":          {},
	"fsmount":           {},
	"fsopen":            {},
	"fspick":            {},
	"init_module":       {},
	"kcmp":              {},
	"kexec_load":        {},
	"keyctl":            {},
	"lookup_dcookie":    {},
	"mount":             {},
	"mount_setattr":     {},
	"move_mount":        {},
	"name_to_handle_at": {},
	"open_by_handle_at": {},
	"open_tree":         {},
	"perf_event_open":   {},
	"pidfd_getfd":       {},
	"pivot_root":        {},
	"process_madvise":   {},
	"process_mrelease":  {},
	"process_vm_readv":  {},
	"process_vm_writev": {},
	"ptrace":            {},
	"quotactl":          {},
	"reboot":            {},
	"request_key":       {},
	"setdomainname":     {},
	"sethostname":       {},
	"setns":             {},
	"swapoff":           {},
	"swapon":            {},
	"syslog":            {},
	"umount2":           {},
	"unshare":           {},
	"userfaultfd":       {},
}
