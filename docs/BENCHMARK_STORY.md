# A 4.2 ms pure-Go sandbox: what I measured, and what I did not

`mygobox` is a small Linux execution sandbox written in Go. It runs a static
binary inside namespaces and chroot, applies cgroup v2 and rlimit limits, and
installs a precompiled seccomp allowlist before `execve`. The project is
intentionally narrow: a library for semi-trusted code, not a VM.

This is the engineering story behind the numbers in the README.

## The problem

Running a snippet locally is easy; running it without handing over the whole
machine is not. Starting a container per snippet is heavy, and many small
services do not want a daemon in front of them.

The first version worked, but the benchmark exposed two obvious costs:

- a 1 ms OOM polling loop that kept waking up;
- a 32 MiB file copy on the I/O path.

Later work removed both, then added seccomp, a user namespace, capability
drop, and a read-only workspace.

## What the sandbox does

1. Create a workspace and cgroup.
2. Bind-mount the static workload, an optional read-only `CodePath`, and a
   pre-exec launcher.
3. `clone3(CLONE_INTO_CGROUP)` with the namespace set, chroot, and a user
   namespace.
4. In the child: `no_new_privs`, drop capabilities, install seccomp, `execve`.
5. In the parent: enforce the timeout, capture stdout/stderr, read
   `memory.events`, and clean up.

The launcher is the host binary itself by default, so the library does not need
an external helper. A standalone `seccomp-exec` can be configured instead.

## How the numbers were produced

The comparison runs on one 8 vCPU Linux host, in a privileged container with a
private cgroup namespace. All systems execute the same static Go workload.

Six tests:

| Test | Method |
|---|---|
| Startup | noop, wall time minus same-round baseline |
| Memory | 100 ms sleep, process-tree peak RSS minus baseline |
| CPU | 200 ms busy, root cgroup CPU delta |
| Throughput | 20 noop round trips per batch, 6 batches |
| I/O | read a 32 MiB file |
| Limit response | 1 s busy loop with a 1 s CPU/real limit |

The raw JSONL, charts, historical 50-round run, and security matrix are in
[`mygobox-testkit`](../mygobox-testkit/README.md).

## Snapshot

| Test | mygobox | go-sandbox | isolate | nsjail | baseline |
|---|---:|---:|---:|---:|---:|
| Startup overhead (ms) | **4.2** | 7.0 | 2.1 | 4.5 | 0 |
| Extra memory (MiB) | **4.1** | 8.8 | 2.9 | 8.3 | 0 |
| Extra CPU (ms / 200 ms) | **4.9** | 7.5 | 2.4 | 4.8 | 0 |
| Throughput (noop/s) | **130.7** | 60.1 | 217.7 | 102.7 | 694.5 |
| I/O (MB/s) | **3116** | 2449 | 3884 | 1906 | 5369 |
| Limit response (ms) | **1004.6** | 1004.9 | 1042.2* | 1009.2 | — |

\* isolate had three ~1102 ms outliers in this run; the median was about
1003 ms.

## What I learned

- **The biggest wins were removing work, not adding clever code.** Removing the
  1 ms polling loop and the 32 MiB copy moved the numbers more than any
  micro-optimization.
- **Placement matters.** `CLONE_INTO_CGROUP` removes a post-start attach step
  and makes the accounting window start earlier.
- **A static launcher is a real cost.** The first seccomp version added startup
  time; precompiling the 313-instruction filter and reusing the host binary
  brought it back down.
- **Pure Go is not a free pass.** The process model, not the language, dominates
  startup and throughput. `isolate` remains faster because it is a single C
  CLI.
- **The honest result is more useful.** The data shows where `isolate` wins.
  That makes the places where `mygobox` is competitive easier to trust.

## What this is not

This is a namespace-based sandbox for semi-trusted code and defense in depth.
It is not a hostile multi-tenant boundary and not a replacement for
gVisor/Firecracker. The benchmark is a snapshot, not a permanent ranking.

## Links

- Source: https://github.com/OUENWEI/mygobox
- Release: https://github.com/OUENWEI/mygobox/releases/tag/v0.1.0
- Data: https://github.com/OUENWEI/mygobox/tree/master/mygobox-testkit
- Usage: [USAGE.md](../USAGE.md)
