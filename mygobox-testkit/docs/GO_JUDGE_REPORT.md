# go-judge consistent-environment benchmark

## Why this is not a stock go-judge run

Stock `criyle/go-judge:v1.14.2` starts but every container exec fails on this
host:

```text
execve: start: /bin/echo: clone: resource temporarily unavailable
```

The clone3/`CLONE_INTO_CGROUP` probe is the failing path. The local build
disables that probe and lets go-judge use its built-in fallback:

```text
env/env_linux.go: tryClone3(...) { return nil; ... }
```

Patch: [`patches/go-judge-no-clone3.patch`](../benchmark/compare/patches/go-judge-no-clone3.patch)

This is **go-judge v1.14.2 fallback mode**, not the image's stock binary.

## Consistent environment

The go-judge server runs inside `sandbox-compare:go-judge`, an extension of the
same `sandbox-compare:local` image used by the other systems:

- same static workload: `/usr/local/bin/workload`;
- same 32 MiB file: `/usr/share/io.bin`;
- same `--privileged` container and `setup_cgroup.sh`;
- same cgroup v2 setup;
- go-judge `-pre-fork 1 -parallelism 1`;
- `procLimit=64`, `GOMAXPROCS=1`;
- serial requests, no concurrency.

See [`ENVIRONMENT.md`](../benchmark/compare/ENVIRONMENT.md).

This environment change matters. Earlier go-judge attempts ran the server
outside the prepared cgroup setup and with a custom mount; they measured about
19 ms startup and 57 noop/s. In the consistent image, prefork is effective:
startup drops to about 2.8 ms and throughput rises to about 339/s.

## Results

Run 1 and run 2 use the same image and test script.

| Test | Run 1 | Run 2 | Notes |
|---|---:|---:|---|
| startup API wall | 2.778 ms | 2.846 ms | baseline 1.232 ms; overhead 1.546 ms |
| memory | 1.247 MiB | 1.277 MiB | API-reported peak, not process-tree overhead |
| CPU run time | 202.066 ms | 202.080 ms | 200 ms busy |
| CPU minus baseline | -0.275 ms | -0.261 ms | different accounting; do not rank directly |
| throughput | 338.551 /s | 338.630 /s | 6 batches × 20 noop |
| I/O | 2925.268 MB/s | 4059.48 MB/s | 32 MiB read; high run-to-run variance |
| limit response | 1010.471 ms | 1007.950 ms | 1 s CPU/clock limit |

## Comparison with the existing snapshot

| Test | mygobox | go-sandbox | go-judge fallback |
|---|---:|---:|---:|
| startup overhead (ms) | 4.217 | 6.955 | **1.546** |
| memory (MiB) | 4.145 | 8.831 | 1.247* |
| CPU overhead (ms) | 4.911 | 7.476 | -0.275* |
| throughput (/s) | 130.711 | 60.096 | **338.551** |
| I/O (MB/s) | 3116.196 | 2449.094 | 2925.268† |
| limit response (ms) | **1004.632** | 1004.886 | 1010.471 |

\* go-judge memory is API-reported; CPU uses response `time` with a different
baseline pairing. These two rows are not used to declare a CPU/memory ranking.

† go-judge I/O was 4059 MB/s in run 2, so the mygobox/go-judge I/O ordering is
not stable. go-sandbox is consistently lower in these runs.

## What this supports

Among the measured Go-native implementations:

- **startup:** go-judge fallback first, mygobox second, go-sandbox third;
- **throughput:** go-judge fallback first, mygobox second, go-sandbox third;
- **I/O:** mygobox and go-judge overlap; go-sandbox lower;
- **limit response:** mygobox slightly first, go-sandbox close, go-judge ~6 ms slower;
- **CPU/memory:** not comparable with this harness;
- **stock go-judge:** still not measured.

Therefore mygobox is **top-two among the measured Go-native implementations**,
not the absolute first. The earlier "mygobox first" conclusion was an artifact
of an environment where go-judge prefork was not effective; this consistent
environment corrects that.

## Reproduction

```bash
cd mygobox-testkit/benchmark/compare

# build the patched server first (see the patch above), put it at
# bin/go-judge-patched, then:
docker build -f Dockerfile.go-judge -t sandbox-compare:go-judge .

mkdir -p /tmp/gj-out
docker run --rm --privileged \
  -v /tmp/gj-out:/out \
  --entrypoint /bin/bash sandbox-compare:go-judge \
  -c '/harness/setup_cgroup.sh && /harness/run_go_judge.sh'
```

Raw data:

- [`results/go-judge-results.json`](../benchmark/compare/results/go-judge-results.json)
- [`results/go-judge-results-run2.json`](../benchmark/compare/results/go-judge-results-run2.json)
