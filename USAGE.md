# mygobox usage

**[English](USAGE.md) | [简体中文](USAGE_zh.md)**

This is the practical guide for embedding `mygobox` in a Go program. For the project overview and core benchmark numbers, see [README.md](README.md).

## 1. Requirements

- Linux, preferably 5.7+ (uses `clone3` / `CLONE_INTO_CGROUP` and user namespaces).
- cgroup v2 mounted; the parent cgroup must expose `cpu`, `memory`, and `pids` controllers.
- Go 1.27+ to build.
- Root, or a privileged container, because `mygobox` creates cgroups and enters mount/PID/network namespaces.
- A **statically linked** workload binary. The sandbox rootfs contains no libc or dynamic loader.
- A statically linked host binary is recommended: by default the engine re-execs its own binary as the pre-exec launcher. If the host binary is dynamically linked, configure an external static `SeccompLauncher` instead.

## 2. Add the module

`mygobox` is currently consumed from source. In your `go.mod`:

```go
module example

go 1.27

require github.com/OUENWEI/mygobox v0.0.0

replace github.com/OUENWEI/mygobox => /path/to/mygobox
```

Then:

```bash
go mod tidy
```

If you later publish the core under a remote module path, replace the local `replace` with a versioned requirement.

## 3. Minimal example

```go
package main

import (
	"fmt"
	"os"

	engine "github.com/OUENWEI/mygobox/sandbox"
	"github.com/OUENWEI/mygobox/sandbox/public"
)

func main() {
	res := engine.RunSandbox(public.SandboxConfig{
		Name:          "hello",
		TimeLimitMs:   2000,
		MemoryLimitMB: 128,
		CPUQuota:      100000, // cgroup cpu.max quota per 100 ms; 100000 = 1 CPU
		OutputLimitKB: 64,
		PidLimit:      16,
		EnableNetwork: false,
	}, "/tmp/hello")

	fmt.Fprintf(os.Stderr,
		"verdict=%s cpu=%s memory=%dKB maxrss=%dKB\n",
		res.Verdict, res.TimeUsed, res.MemoryUsed, res.MaxRSSKB)

	_, _ = os.Stdout.Write(res.Stdout)
	_, _ = os.Stderr.Write(res.Stderr)
}
```

Build a static workload and a static host program:

```bash
# workload
cat >/tmp/hello.go <<'EOF'
package main
import "fmt"
func main() { fmt.Println("hello from mygobox") }
EOF
CGO_ENABLED=0 go build -o /tmp/hello /tmp/hello.go

# host program: save the Go example as main.go
CGO_ENABLED=0 go build -o /tmp/runner .

sudo /tmp/runner
```

The workload is executed as `/app` inside the sandbox. Extra arguments are passed through `SandboxConfig.Args`.

### Direct call, context call, and higher-level API

`RunSandbox` is the blocking, background-context form:

```go
res := engine.RunSandbox(cfg, "/tmp/hello")
```

Use `RunSandboxContext` when the host needs cancellation:

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

res := engine.RunSandboxContext(ctx, cfg, "/tmp/hello")
if res.Verdict == "Canceled" {
    // ctx.Err() is context.Canceled or context.DeadlineExceeded
}
```

Both return `public.Result`; cancellation is a verdict, not a Go error. If you want
defaults, cleanup, typed results and the official higher-level API, use
[`mygobox-runner`](https://github.com/OUENWEI/mygobox-runner).

## 4. Configuration reference

| Field | Type | Meaning |
|---|---|---|
| `Name` | `string` | Unique sandbox name. Keep it simple: no `/`, `\`, or `..`. Concurrent runs need distinct names. |
| `TimeLimitMs` | `int64` | Wall-clock timeout. On expiry the process group is killed. |
| `MemoryLimitMB` | `int64` | cgroup memory limit in MiB. OOM is reported as `memory oom killed`. |
| `CPUQuota` | `int64` | cgroup `cpu.max` quota per 100 ms. `100000` = one CPU. |
| `OutputLimitKB` | `int64` | Combined stdout/stderr cap. Exceeding it yields `Output Limit Exceeded`. |
| `PidLimit` | `uint64` | cgroup pids.max. Use a value large enough for the Go runtime's threads. |
| `CodePath` | `string` | Optional host file bind-mounted read-only as `/code.txt`. |
| `Args` | `[]string` | Optional argv passed to the workload as `argv[1:]`. |
| `Stdin` | `io.Reader` | Optional stdin. |
| `WorkDir` | `bool` | If true, creates a writable `/work` directory. |
| `WorkDirFiles` | `map[string][]byte` | Optional initial regular files under `/work`; relative paths only. |
| `WorkDirLimitKB` | `int64` | Total input/output cap for `/work`; default 1024 KiB. |
| `EnableNetwork` | `bool` | If false (default), the workload gets a new network namespace with no external route. |
| `EnableCoreDump` | `bool` | Enable core dumps inside the sandbox. |
| `CoreFileLimit` | `int64` | Core file size limit used with `EnableCoreDump`. |
| `DisableSeccomp` | `bool` | **Unsafe compatibility opt-out.** Default is seccomp enabled. |
| `DisableUserNS` | `bool` | **Unsafe compatibility opt-out.** Default is user namespace enabled. |
| `SeccompLauncher` | `string` | Optional path to a static external pre-exec helper. Empty means re-exec the current binary. |
| `EnableSeccomp` | `bool` | Deprecated compatibility field. Prefer `DisableSeccomp`; seccomp is on by default. |

`Name` is also used in the cgroup path and `/tmp/mygobox_<Name>` workspace. Do not reuse a name for two concurrent calls.

## 5. Results

`RunSandbox` returns `public.Result`; it does not return a Go `error`. A setup failure is represented as a `System Error` verdict with details in `Stderr`.

| Field | Meaning |
|---|---|
| `Verdict` | `Success`, `Time Limit Exceeded`, `Canceled`, `Runtime Error`, `Output Limit Exceeded`, `memory oom killed`, `IO stopped`, or `System Error` |
| `Stdout` / `Stderr` | Captured output, capped by `OutputLimitKB` |
| `TimeUsed` | CPU time from `rusage` |
| `MemoryUsed` | cgroup `memory.peak` in KiB |
| `MaxRSSKB` | peak RSS reported by `rusage`, in KiB |
| `WorkDirFiles` | regular files left under `/work`, keyed by relative path; present only when workdir is enabled |

Common setup errors:

- `invalid sandbox name` — name contains `/`, `\`, or `..`.
- `binary not found` — workload path does not exist.
- `failed to create cgroup` — not root, cgroup v2 missing, or controllers not enabled in the parent.
- `failed to start process` — kernel/user-namespace/chroot/clone3 setup failed; check privileges and kernel version.
- `failed to locate launcher` — `os.Executable()` failed; set `SeccompLauncher` explicitly.

## 6. Input and output

### Arguments

```go
cfg.Args = []string{"--mode", "fast"}
```

The workload receives them as `argv[1:]`; no shell is involved.

### Read-only file

```go
cfg.CodePath = "/path/to/input.txt"
```

Inside the workload it appears as `/code.txt`. It is a read-only bind mount, not a copy. The source file must remain present for the duration of the run.

### Writable /work

```go
cfg.WorkDir = true
cfg.WorkDirFiles = map[string][]byte{
    "input.txt": []byte("1 2 3\n"),
}
cfg.WorkDirLimitKB = 1024
```

`/work` is the only writable directory in the rootfs. Input keys must be
relative paths; absolute paths and `..` are rejected. After the run,
`res.WorkDirFiles` contains regular files left under `/work` (relative,
slash-separated keys). The input and output total is capped by
`WorkDirLimitKB`; the default is 1024 KiB. Symlinks are not collected.

### Stdin

```go
cfg.Stdin = strings.NewReader("1 2 3\n")
```

### Output

Both stdout and stderr are captured. Keep `OutputLimitKB` small for untrusted output; the sandbox truncates and reports OLE.

## 7. Runtime constraints

- **Rootfs is read-only except `/work`.** `/work` is writable only when `WorkDir` is enabled (or `WorkDirFiles` is non-empty).
- **No `/proc` and no `/sys`.** Go programs that require `/proc` will fail.
- **No dynamic loader.** Workloads must be static (`CGO_ENABLED=0` is the easy path).
- **Arguments are supported** through `SandboxConfig.Args`; there is no shell, so pass each argument separately.
- **Default network is off.** `EnableNetwork: false` creates a new, isolated network namespace. Setting it to `true` leaves the caller's network namespace visible; use it only when the workload intentionally needs host/container networking.
- **Root is required** for cgroup/mount/chroot operations.
- **The default launcher is the host binary itself.** Build it static, or set `SeccompLauncher` to a static helper.

## 8. Testing and data

The benchmark and security evidence live in [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit). The core API test can be as small as:

```bash
CGO_ENABLED=0 go build ./...
go test ./...
```

To reproduce the six-test comparison, follow [mygobox-testkit](https://github.com/OUENWEI/mygobox-testkit).

## 9. Scope

The default sandbox is for **semi-trusted** code: seccomp, user namespace, capability drop, read-only rootfs, hidden host filesystem, and no external network. It is not a VM and is not a replacement for gVisor/Firecracker in hostile multi-tenant environments.

## 10. License

MIT. See [LICENSE](LICENSE).
