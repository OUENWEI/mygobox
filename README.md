**[English](README.md) | [简体中文](README_zh.md)**

# mygobox

> A small, pure-Go execution sandbox for code that sometimes gets lost.

[![CI](https://github.com/OUENWEI/mygobox/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/OUENWEI/mygobox/actions/workflows/ci.yml)
[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8.svg)](go.mod)
[![Release](https://img.shields.io/github/v/release/OUENWEI/mygobox?display_name=tag)](https://github.com/OUENWEI/mygobox/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Related projects

- [`mygobox-runner`](https://github.com/OUENWEI/mygobox-runner) — official high-level Go API.
- [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit) — benchmark, security, and raw data repository.

`mygobox` runs a static Linux binary inside its own namespaces and chroot, with cgroup v2, rlimits, a precompiled seccomp allowlist, a user namespace, capability drop, and a read-only rootfs. No daemon. No Docker required at runtime.

> Need a higher-level, batteries-included API? See the separate official project [`mygobox-runner`](https://github.com/OUENWEI/mygobox-runner).

- **Fast to start (cold, daemonless)**: measured 4.2 ms startup overhead, 4.1 MiB extra RSS, 4.9 ms extra CPU on a 200 ms busy workload.
- **Small surface**: pure Go library, no cgo, no background service.
- **Data**: benchmarks and raw evidence live in [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit).

## Why mygobox?

Running a snippet locally is risky; starting Docker just to test a few lines is heavy. `mygobox` provides a small Linux-native execution layer that a Go program can call directly, with explicit resource limits and a documented boundary.

It is designed for:

- Go services that execute semi-trusted user snippets;
- OJ and teaching platforms;
- AI code-execution tools that need a local, embeddable runner;
- developers learning Go and Linux process isolation.

It is **not** a VM, and it is not intended to replace gVisor/Firecracker for hostile multi-tenant workloads. See [Scope](#scope).

## Features

- **Pure Go, no cgo** — one static binary, no external runtime.
- **Linux isolation** — PID / UTS / IPC / mount / network / user namespaces, chroot.
- **Resource control** — cgroup v2 CPU quota, memory limit, PID limit, rlimits, output limit.
- **Lifecycle control** — timeout, process-group kill, OOM detection, output capture.
- **Default hardening** — seccomp allowlist, `no_new_privs`, capability drop, read-only rootfs; host filesystem and external network are not exposed by default.
- **Low-overhead I/O** — pipes are created before `exec`; output is capped and returned as bytes.
- **No daemon** — `RunSandbox` is a normal Go function.

## Quick start

Two supported ways to call `mygobox`:

- **A. Direct core API** — full control over `SandboxConfig`.
- **B. Official runner API** — recommended for most Go services; it handles defaults, cleanup and structured results.

The official higher-level API lives in a separate project: [mygobox-runner](https://github.com/OUENWEI/mygobox-runner).

Requirements:

- Linux 5.7+ with cgroup v2 and user namespaces;
- Go 1.27+ to build;
- root or a privileged container for namespaces/chroot/cgroup;
- a **static** workload binary; the rootfs contains no dynamic loader.

### A. Direct core API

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
		CPUQuota:      100000, // 1 CPU: quota per 100 ms period
		OutputLimitKB: 64,
		PidLimit:      16,
		EnableNetwork: false,
	}, "/tmp/hello")

	fmt.Fprintf(os.Stderr, "verdict=%s cpu=%s maxrss=%dKB\n",
		res.Verdict, res.TimeUsed, res.MaxRSSKB)
	_, _ = os.Stdout.Write(res.Stdout)
	_, _ = os.Stdout.Write(res.Stderr)
}
```

```bash
go get github.com/OUENWEI/mygobox@v0.3.0
```

### B. Official runner API

```go
package main

import (
	"fmt"
	"time"

	"github.com/OUENWEI/mygobox-runner"
)

func main() {
	r, err := runner.New(
		runner.WithTimeout(2*time.Second),
		runner.WithMemoryLimitMB(128),
	)
	if err != nil {
		panic(err)
	}

	res, err := r.Run(runner.Request{Binary: "/tmp/hello"})
	if err != nil {
		panic(err)
	}
	fmt.Printf("verdict=%s wall=%s\n", res.Verdict, res.WallTime)
	fmt.Print(string(res.Stdout))
}
```

```bash
go get github.com/OUENWEI/mygobox-runner@v0.1.1
```

Both host programs run as root:

```bash
CGO_ENABLED=0 go build -o /tmp/runner .
sudo /tmp/runner
```

A runnable direct example is in [`examples/basic`](examples/basic). For runner-specific argv, stdin, `/work`, output files and cancellation, see [mygobox-runner](https://github.com/OUENWEI/mygobox-runner). For the full core configuration reference, see **[USAGE.md](USAGE.md)**.

## Core test data

The table below is the **cold per-run daemonless subset**: same host, same static Go workload, same six tests. It does not include the warm-service reference. Full data, raw JSON, charts, and historical runs are in [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit).

| Test | mygobox | go-sandbox | bare baseline |
|---|---:|---:|---:|
| Startup overhead | 4.2 ms | 7.0 ms | 0 |
| Extra memory | 4.1 MiB | 8.8 MiB | 0 |
| Extra CPU (200 ms busy) | 4.9 ms | 7.5 ms | 0 |
| Throughput (noop) | 130.7/s | 60.1/s | 694.5/s |
| I/O read (32 MiB) | 3116 MB/s | 2449 MB/s | 5369 MB/s |
| 1 s limit response | 1004.6 ms | 1004.9 ms | — |

Values are descriptive measurements from the same host and workload; this table does not establish a ranking. Definitions, raw data, and the separate warm-service reference are in [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit).


## How it works

```text
caller
  │
  ├─ prepare workspace + cgroup
  ├─ bind-mount static workload, optional CodePath, pre-exec launcher
  ├─ clone3(CLONE_INTO_CGROUP) with namespaces + chroot + user namespace
  ├─ launcher: no_new_privs → capability drop → seccomp → execve
  └─ wait → capture stdout/stderr → read cgroup stats/memory.events → clean up
```

The pre-exec launcher is the current binary itself when `SeccompLauncher` is empty. This keeps the library dependency-free; an external `seccomp-exec` remains supported.

Workspace and cgroup are removed after every run; no long-lived residency.

## Configuration at a glance

| Field | Meaning |
|---|---|
| `Name` | Unique sandbox name; used for workspace and cgroup path |
| `TimeLimitMs` | Wall-clock timeout; no endless encore |
| `MemoryLimitMB` | cgroup memory limit |
| `CPUQuota` | cgroup `cpu.max` quota per 100 ms (100000 = 1 CPU) |
| `OutputLimitKB` | stdout/stderr cap |
| `PidLimit` | cgroup PID limit |
| `CodePath` | optional read-only file exposed as `/code.txt` |
| `Stdin` | optional stdin reader |
| `EnableNetwork` | default `false`; new network namespace |
| `DisableSeccomp` | unsafe compatibility opt-out; default seccomp on |
| `DisableUserNS` | unsafe compatibility opt-out; default user namespace on |

See [USAGE.md](USAGE.md) for details and defaults.

## Scope

The default configuration is designed for semi-trusted code and defense in depth: seccomp, user namespace, capability drop, read-only rootfs, no host `/proc`, and no external network. It remains a namespace-based sandbox, not a VM. For hostile multi-tenant workloads, use a stronger isolation layer.

## Project layout

- `sandbox/` — core library.
- `cmd/` — helper commands.
- [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit) — separate repository for benchmarks, raw results, charts and reports. It is not part of the core library.

## Status

Experimental. The API and defaults may change. The measured data is from the current checkout on an 8 vCPU Linux host.

Every run ends; that is the point.

## License

MIT. See [LICENSE](LICENSE).

## Acknowledgements

`mygobox` is built on the work of these open-source projects:

- [Go](https://go.dev/) — language, runtime, and standard library (BSD-3-Clause).
- [elastic/go-seccomp-bpf](https://github.com/elastic/go-seccomp-bpf) — seccomp policy assembly and loading (Apache-2.0).
- [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) — Linux syscall wrappers (BSD-3-Clause).
- [golang.org/x/net](https://pkg.go.dev/golang.org/x/net) — BPF instruction assembly (BSD-3-Clause).
- [Moby/Docker default seccomp profile](https://github.com/moby/profiles) — source of the allow-list data (Apache-2.0).

The comparison harness in [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit) also benefits from
[go-sandbox](https://github.com/criyle/go-sandbox),
[go-judge](https://github.com/criyle/go-judge),
[isolate](https://github.com/ioi/isolate), and
[nsjail](https://github.com/google/nsjail). They are comparison targets, not
runtime dependencies; their maintainers made the measurements possible.

Thanks to all maintainers and contributors whose work this project relies on.
