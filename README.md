**[English](README.md) | [简体中文](README_zh.md)**

# mygobox

> A small, pure-Go execution sandbox for code that sometimes gets lost.

[![CI](https://github.com/OUENWEI/mygobox/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/OUENWEI/mygobox/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/OUENWEI/mygobox.svg)](https://pkg.go.dev/github.com/OUENWEI/mygobox)
[![Release](https://img.shields.io/github/v/release/OUENWEI/mygobox?display_name=tag)](https://github.com/OUENWEI/mygobox/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

![mygobox demo](docs/assets/demo.gif)

`mygobox` runs a static Linux binary inside its own namespaces and chroot, with cgroup v2, rlimits, a precompiled seccomp allowlist, a user namespace, capability drop, and a read-only rootfs. No daemon. No Docker required at runtime.

- **Fast to start**: measured 4.2 ms startup overhead, 4.1 MiB extra RSS, 4.9 ms extra CPU on a 200 ms busy workload.
- **Small surface**: pure Go library, no cgo, no background service.
- **Data included**: benchmarks and raw evidence live in [`mygobox-testkit`](mygobox-testkit/README.md).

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

Requirements:

- Linux 5.7+ with cgroup v2 and user namespaces;
- Go 1.27+ to build;
- root or a privileged container for namespaces/chroot/cgroup;
- a **static** workload binary; the rootfs contains no dynamic loader.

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

The module is currently consumed from source. In your `go.mod`:

```go
require github.com/OUENWEI/mygobox v0.0.0
replace github.com/OUENWEI/mygobox => /path/to/mygobox
```

Then build a static host program:

```bash
CGO_ENABLED=0 go build -o /tmp/runner .
sudo /tmp/runner
```

A runnable example is in [`examples/basic`](examples/basic). For the full configuration reference, file input, stdin, result codes, and troubleshooting, see **[USAGE.md](USAGE.md)**.

## Core test data

The table below is the **core subset**: same host, same static Go workload, same six tests. Full data, raw JSON, charts, and historical runs are in [`mygobox-testkit`](mygobox-testkit/README.md).

| Test | mygobox | go-sandbox | bare baseline |
|---|---:|---:|---:|
| Startup overhead | **4.2 ms** | 7.0 ms | 0 |
| Extra memory | **4.1 MiB** | 8.8 MiB | 0 |
| Extra CPU (200 ms busy) | **4.9 ms** | 7.5 ms | 0 |
| Throughput (noop) | **130.7/s** | 60.1/s | 694.5/s |
| I/O read (32 MiB) | **3116 MB/s** | 2449 MB/s | 5369 MB/s |
| 1 s limit response | 1004.6 ms | 1004.9 ms | — |

`mygobox` leads the directly comparable pure-Go implementation in five tests; limit response is effectively tied.

For reference, the C implementation `isolate` is still faster: 2.1 ms / 2.9 MiB / 2.4 ms / 217.7 noop/s / 3884 MB/s. Its limit-response mean in this run was inflated by 100 ms outliers; the median was about 1003 ms.

The engineering write-up is in [A 4.2 ms pure-Go sandbox](docs/BENCHMARK_STORY.md).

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
- `mygobox-testkit/` — companion data module: benchmarks, raw results, charts, reports. It is not a general-purpose testing framework and not a separately released product.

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

The comparison harness in [`mygobox-testkit`](mygobox-testkit/README.md) also benefits from
[go-sandbox](https://github.com/criyle/go-sandbox),
[go-judge](https://github.com/criyle/go-judge),
[isolate](https://github.com/ioi/isolate), and
[nsjail](https://github.com/google/nsjail). They are comparison targets, not
runtime dependencies; their maintainers made the measurements possible.

Thanks to all maintainers and contributors whose work this project relies on.
