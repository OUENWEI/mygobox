# Changelog

All notable changes to `mygobox` are documented here. This project is
pre-1.0; APIs and defaults may change.

## [0.3.0] - 2026-12-08

### Repository split

- Moved the benchmark/security data appendix to the separate
  `github.com/OUENWEI/mygobox-testkit` repository.
- Core source archive no longer contains Dockerfiles, Python harnesses,
  benchmark binaries, or large raw-data fixtures.
- Core CI and packaging now operate on the core module only.
- The public core API is unchanged from v0.2.0.

## [0.2.0] - 2026-12-07

### Runner-facing primitives

- `SandboxConfig.Args` passes argv to the workload.
- `SandboxConfig.WorkDir` creates a writable `/work` directory.
- `SandboxConfig.WorkDirFiles` seeds `/work` from relative-path byte maps.
- `SandboxConfig.WorkDirLimitKB` bounds input/output collection.
- `Result.WorkDirFiles` returns regular files left under `/work`.
- `RunSandboxContext` cancels a running sandbox via cgroup kill.
- `Canceled` verdict for context cancellation.

The existing `RunSandbox` API is unchanged and uses a background context.

## [0.1.0] - 2026-12-06

Initial source release of the pure-Go execution sandbox.

### Runtime

- Linux namespaces (PID, UTS, IPC, mount, network, user), chroot.
- cgroup v2 CPU quota, memory limit, and PID limit.
- rlimits for CPU time, open files, file size, and core dumps.
- Precompiled seccomp-BPF allowlist (313 instructions) derived from the
  Moby/Docker default profile, with a small hard-deny set.
- Default `no_new_privs`, capability drop, user namespace mapping, and
  read-only workspace.
- `clone3(CLONE_INTO_CGROUP)` placement before `exec`.
- Post-exec OOM detection via `memory.events`.
- Async stdout/stderr capture with output limits.
- Bind-mounted workload, `CodePath`, and pre-exec launcher; no large file copies.
- Self-reexec launcher by default; optional external `seccomp-exec`.

### Packaging

- Public module path: `github.com/OUENWEI/mygobox`.
- Companion data module: `github.com/OUENWEI/mygobox-testkit`.
- MIT license; third-party notices included.
- Reproducible packaging script and SHA-256 checksums.

### Data

- Six-test comparison against go-sandbox, isolate, and nsjail, with raw JSONL,
  charts, summaries, and historical 50-round/OJ-probe data in
  `mygobox-testkit`.

### Known limitations

- Linux-only; requires root or a privileged environment for cgroup/namespace
  setup.
- Workloads and the default host launcher should be statically linked.
- The sandbox rootfs is read-only; there is no writable-workdir API yet.
- No dynamic loader, `/proc`, or `/sys` inside the sandbox.
- Experimental; no API stability guarantee.
