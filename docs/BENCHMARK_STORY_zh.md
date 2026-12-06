# 一个 4.2 ms 的纯 Go 沙盒：我测了什么，没测什么

`mygobox` 是一个用 Go 写的小型 Linux 执行沙盒。它在 namespaces 和 chroot
中运行静态二进制，施加 cgroup v2 与 rlimit 限制，并在 `execve` 前安装预编译
seccomp 白名单。项目范围很窄：面向半可信代码的库，不是 VM。

这篇文章讲 README 里那些数字背后的工程过程。

## 问题

本地跑一段代码很容易；不让它接管整台机器就很难。每段代码起一个容器太重，
很多小服务也不想在前面加一个守护进程。

第一版能跑，但 benchmark 暴露了两个明显成本：

- 每 1 ms 醒一次的 OOM 轮询；
- I/O 路径上 32 MiB 的文件复制。

后续工作先去掉了这两项，再加入 seccomp、user namespace、capability drop
和只读 workspace。

## 沙盒做了什么

1. 创建 workspace 和 cgroup。
2. 只读 bind mount 静态 workload、可选 `CodePath` 和 pre-exec launcher。
3. 用 `clone3(CLONE_INTO_CGROUP)` 带上 namespaces、chroot 和 user namespace。
4. 子进程：`no_new_privs` → capability drop → seccomp → `execve`。
5. 父进程：超时控制、捕获 stdout/stderr、读取 `memory.events`、清理。

默认 launcher 就是宿主二进制自身，因此库不需要外部 helper。也可以配置独立
的 `seccomp-exec`。

## 数字怎么来的

对比在 8 vCPU Linux 宿主上完成，特权容器、私有 cgroup namespace。所有系统
执行同一个静态 Go workload。

六项测试：

| 测试 | 方法 |
|---|---|
| 启动 | noop，墙钟减去同轮 baseline |
| 内存 | 100 ms sleep，进程树峰值 RSS 减去 baseline |
| CPU | 200 ms busy，根 cgroup CPU 差值 |
| 吞吐 | 每批 20 个 noop 往返，共 6 批 |
| I/O | 读取 32 MiB 文件 |
| 限制响应 | 1 s busy loop + 1 s CPU/真实时间限制 |

原始 JSONL、图表、历史 50 轮和安全矩阵都在
[`mygobox-testkit`](../mygobox-testkit/README_zh.md)。

## 快照

| 测试 | mygobox | go-sandbox | isolate | nsjail | baseline |
|---|---:|---:|---:|---:|---:|
| 启动额外开销 (ms) | **4.2** | 7.0 | 2.1 | 4.5 | 0 |
| 内存额外开销 (MiB) | **4.1** | 8.8 | 2.9 | 8.3 | 0 |
| CPU 额外开销 (ms / 200 ms) | **4.9** | 7.5 | 2.4 | 4.8 | 0 |
| 吞吐量 (noop/s) | **130.7** | 60.1 | 217.7 | 102.7 | 694.5 |
| I/O (MB/s) | **3116** | 2449 | 3884 | 1906 | 5369 |
| 限制响应 (ms) | **1004.6** | 1004.9 | 1042.2* | 1009.2 | — |

\* isolate 本轮有 3 次约 1102 ms 的离群值，中位数约 1003 ms。

## 学到了什么

- **最大的收益来自删工作，而不是加聪明代码。** 去掉 1 ms 轮询和 32 MiB
  复制，比任何微优化都有效。
- **放置时机很重要。** `CLONE_INTO_CGROUP` 去掉了启动后的 attach，也让记账
  窗口更早开始。
- **静态 launcher 有真实成本。** 最早加入 seccomp 时启动变慢；预编译 313 条
  指令并复用宿主二进制后，成本降了回来。
- **纯 Go 不是免费通行证。** 启动和吞吐由进程模型决定，不是语言决定。
  `isolate` 仍然更快，因为它是单个 C CLI。
- **诚实的结果更有用。** 数据列出了 `isolate` 赢的地方，也让 `mygobox`
  有竞争力的地方更可信。

## 它不是

这是一个基于 namespace 的沙盒，面向半可信代码和纵深防御。它不是敌对多租户
边界，也不是 gVisor/Firecracker 的替代品。benchmark 是一次快照，不是永久排名。

## 链接

- 源码：https://github.com/OUENWEI/mygobox
- Release：https://github.com/OUENWEI/mygobox/releases/tag/v0.1.0
- 数据：https://github.com/OUENWEI/mygobox/tree/master/mygobox-testkit
- 使用说明：[USAGE_zh.md](../USAGE_zh.md)
