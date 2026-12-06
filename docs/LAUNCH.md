# Launch kit

Ready-to-edit copy for the first public push. Do not post all of it at once.
Pick the channels that fit the audience, answer questions, and link to the
benchmark data rather than making unsupported claims.

## Before posting

- [ ] CI badge is green on `master`
- [ ] README has the benchmark table and article link
- [ ] `v0.1.0` release is published
- [ ] `pkg.go.dev/github.com/OUENWEI/mygobox` is indexed
- [ ] GitHub topics and description are set
- [ ] social preview is uploaded in repository settings
- [ ] article links in README work
- [ ] no uncommitted changes

## Hacker News (Show HN)

Title options:

```text
Show HN: A 4.2 ms pure-Go sandbox benchmarked against isolate and nsjail
```

```text
Show HN: mygobox – a small pure-Go Linux execution sandbox
```

Body:

```text
I built mygobox, a small execution sandbox for semi-trusted code. It runs a
static binary in namespaces/chroot with cgroup v2, rlimits, a user namespace,
capability drop, and a precompiled seccomp allowlist.

I also benchmarked it against go-sandbox, isolate, and nsjail with raw data and
historical runs. In this snapshot it starts in 4.2 ms and reads 32 MiB at about
3.1 GB/s; isolate is still faster on startup and throughput, and the article
explains where the remaining gap comes from.

The project is intentionally a library, not a VM. It is aimed at OJ-style
runners, local AI tooling, and Go services that need a small execution layer.

Source: https://github.com/OUENWEI/mygobox
Data: https://github.com/OUENWEI/mygobox/tree/master/mygobox-testkit
Article: https://github.com/OUENWEI/mygobox/blob/master/docs/BENCHMARK_STORY.md

I would appreciate feedback on the API and benchmark methodology.
```

## Reddit r/golang

Title:

```text
I built a pure-Go Linux sandbox and benchmarked it against isolate/nsjail
```

Body:

```text
I have been working on mygobox, a small execution sandbox written in Go. The
core is a library: it creates namespaces and a cgroup, runs a static workload,
and returns stdout/stderr plus usage data.

The interesting part for me was the measurement. I built a six-test harness
and compared it with go-sandbox, isolate, and nsjail. The raw JSONL and charts
are in the companion testkit. The short version is: mygobox is competitive on
startup/memory/CPU, isolate still wins on throughput, and the remaining gap is
mostly the per-run process model.

I would especially like feedback on:
- the API shape for embedding in a Go service
- whether the benchmark methodology is fair
- what would make the testkit more useful

https://github.com/OUENWEI/mygobox
```

## V2EX

标题：

```text
做了一个纯 Go 的轻量代码执行沙盒，顺手做了六项 benchmark
```

正文：

```text
最近把 mygobox 整理成了一个可用的库：namespaces、chroot、cgroup v2、rlimit、
seccomp、user namespace、capability drop 都在里面，默认只读 rootfs，启动额外
开销约 4.2 ms。

为了确认优化有没有效果，我写了六项对比测试，和 go-sandbox、isolate、nsjail
跑同一套静态 Go 负载，原始 JSONL、图表和历史数据都放在 mygobox-testkit。
isolate 在启动和吞吐上仍然更快，差距主要来自每轮进程模型，文章里写了具体
测量方法和取舍。

项目还是实验性的，主要面向半可信代码、OJ 和本地 AI 工具。想听听大家对 API
和 benchmark 方法的意见：
https://github.com/OUENWEI/mygobox
```

## 掘金 / 知乎

标题：

```text
从 24 ms 到 4.9 ms：一个纯 Go 沙盒的性能优化记录
```

开头：

```text
这篇文章记录 mygobox 的优化过程：一个纯 Go 的 Linux 执行沙盒，如何在保持
namespaces、cgroup、seccomp 这些约束的前提下，把 200 ms busy 负载下的额外
CPU 从约 24 ms 降到约 4.9 ms，并让 I/O 吞吐从 662 MB/s 提升到约 3.1 GB/s。

我也会如实写出它和 isolate、nsjail 的差距，以及为什么在“纯 Go + 不预热”
的约束下，吞吐不是靠改几行业务代码就能追上的。
```

Then link the Chinese article:

```text
https://github.com/OUENWEI/mygobox/blob/master/docs/BENCHMARK_STORY_zh.md
```

## Short post / X / Mastodon

```text
Built a small pure-Go Linux sandbox: 4.2 ms startup overhead, 4.1 MiB extra RSS,
read-only workspace, seccomp, user namespace, capability drop.

Benchmarked it against go-sandbox, isolate, and nsjail; raw data and caveats:
https://github.com/OUENWEI/mygobox/releases/tag/v0.1.0

Feedback on the API and measurement method is welcome.
```

## Outreach template

Use only when there is a real fit. Do not mass-send.

```text
Hi — I maintain mygobox, a small pure-Go execution sandbox. I saw that your
project runs semi-trusted code / needs an embeddable runner, and I was wondering
whether the API or the benchmark data would be useful to you.

It is a library rather than a service, and the raw comparison data is public:
https://github.com/OUENWEI/mygobox/tree/master/mygobox-testkit

If it is not a fit, no problem — I would still appreciate a pointer to what you
use instead.
```

## What not to do

- Do not ask for stars.
- Do not post the same text everywhere without adapting it.
- Do not claim “faster than isolate” without the metric and caveat.
- Do not post in unrelated issues.
- Do not argue with criticism; record it and improve the benchmark or API.

## Suggested order

1. Hacker News `Show HN` on a weekday morning US time.
2. Reddit `r/golang` the same day, with a more implementation-focused body.
3. V2EX / 掘金 in the evening, in Chinese.
4. Wait a few days, collect feedback, fix one or two concrete issues.
5. Then submit to Awesome Go or similar lists if the project meets their bar.
