# go-judge fallback benchmark

## Why this is not a stock go-judge run

Stock `criyle/go-judge:v1.14.2` starts on this host but every container exec
fails before the workload starts:

```text
execve: start: /bin/echo: clone: resource temporarily unavailable
```

The clone3/`CLONE_INTO_CGROUP` probe is the failing path. To get a comparable
run, the local build disables that probe and uses the stock fallback path:

```text
env/env_linux.go: tryClone3(...) { return nil; ... }
```

Patch: [`patches/go-judge-no-clone3.patch`](../benchmark/compare/patches/go-judge-no-clone3.patch)

This is **go-judge v1.14.2 fallback mode**, not the binary published in the
image. The fallback is what go-judge itself uses when clone3 is unavailable;
it is a valid lower-bound/configuration comparison, not a stock measurement.

## Configuration

- go-judge v1.14.2, patched as above;
- `-pre-fork 1 -parallelism 1`;
- cgroup v2, privileged nested container;
- static workload:
  `/w/bench/workload`, built from `benchmark/compare/cmd/workload`;
- 32 MiB read file bind-mounted at `/w/bench/io.bin`;
- `procLimit: 64`, `GOMAXPROCS=1`;
- API wall time includes HTTP request, server queueing, container creation and
  workload execution.

## Results

| Test | go-judge fallback | Notes |
|---|---:|---|
| startup API wall | 18.969 ms | baseline 1.232 ms; overhead 17.737 ms |
| memory | 1.201 MiB | go-judge API-reported peak; not process-tree overhead |
| CPU run time | 202.022 ms | 200 ms busy workload |
| CPU minus baseline | -0.319 ms | different accounting; do not rank directly |
| throughput | 57.037 noop/s | 6 batches × 20 noop requests |
| I/O | 1187.966 MB/s | 32 MiB read via bind mount |
| limit response | 1019.178 ms | 1 s CPU/clock limit |

## Comparison with the existing snapshot

| Test | mygobox | go-sandbox | go-judge fallback |
|---|---:|---:|---:|
| startup overhead (ms) | **4.217** | 6.955 | 17.737 |
| memory (MiB) | 4.145 | 8.831 | 1.201* |
| CPU overhead (ms) | 4.911 | 7.476 | -0.319* |
| throughput (/s) | **130.711** | 60.096 | 57.037 |
| I/O (MB/s) | **3116.196** | 2449.094 | 1187.966 |
| limit response (ms) | **1004.632** | 1004.886 | 1019.178 |

\* Memory is API-reported container peak, not mygobox's process-tree-minus-baseline
definition. CPU uses go-judge's response `time` and a different baseline pairing.
These two rows are shown for completeness, not used to declare a CPU/memory
ranking.

## What this supports

In the measured Go-native implementations:

- mygobox is first on startup, throughput and I/O;
- go-sandbox is second on those three;
- fallback go-judge is third on those three;
- limit response is close, with go-judge about 15 ms slower;
- CPU and memory cannot be ranked apples-to-apples with this harness.

It does **not** prove that stock go-judge is slower on a host where clone3
works, and it does not establish a universal Go-native ranking.

## Reproduction

```bash
# build the patched server (from go-judge v1.14.2 source)
patch -p1 < mygobox-testkit/benchmark/compare/patches/go-judge-no-clone3.patch
go build -o /tmp/go-judge-patched ./cmd/go-judge

# run it with the benchmark mount config and /bench bind
# then:
python3 mygobox-testkit/benchmark/compare/go_judge_bench.py
```

Raw data: [`results/go-judge-results.json`](../benchmark/compare/results/go-judge-results.json)
