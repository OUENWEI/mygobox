**[English](README.md) | [简体中文](README_zh.md)**

# mygobox

> 一个轻量的纯 Go 执行沙盒，给偶尔迷路的代码一个能跑完的地方。

[![CI](https://github.com/OUENWEI/mygobox/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/OUENWEI/mygobox/actions/workflows/ci.yml)
[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8.svg)](go.mod)
[![Release](https://img.shields.io/github/v/release/OUENWEI/mygobox?display_name=tag)](https://github.com/OUENWEI/mygobox/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## 相关项目

- [`mygobox-runner`](https://github.com/OUENWEI/mygobox-runner) — 官方高层 Go API。
- [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit) — benchmark、安全测试和原始数据仓库。

`mygobox` 在独立的 namespaces 和 chroot 中运行一个静态 Linux 二进制，配合 cgroup v2、rlimit、预编译 seccomp 白名单、user namespace、capability drop 和只读 rootfs。无需守护进程，运行时不需要 Docker。

> 想用更完整的高层 API，请看单独维护的官方项目 [`mygobox-runner`](https://github.com/OUENWEI/mygobox-runner)。

- **启动快（cold、daemonless）**：实测启动额外开销 4.2 ms，额外 RSS 4.1 MiB，200 ms busy 负载下额外 CPU 4.9 ms。
- **体量小**：纯 Go 库，无 cgo，无后台服务。
- **数据**：benchmark、原始结果和图表都在 [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit)。

## 为什么是 mygobox？

在本地直接跑代码有风险，为了几行代码启动 Docker 又太重。`mygobox` 提供一个 Go 程序可以直接调用的 Linux 原生执行层，并显式暴露资源限制和边界。

适合：

- Go 服务执行半可信的用户代码片段；
- OJ / 教学平台；
- 需要本地可嵌入执行器的 AI 代码工具；
- 想学习 Go + Linux 进程隔离的开发者。

它**不是** VM，也不是用来替代 gVisor/Firecracker 的敌对多租户方案。见[适用范围](#适用范围)。

## 特性

- **纯 Go，无 cgo**：单个静态二进制，无额外运行时。
- **Linux 隔离**：PID / UTS / IPC / mount / network / user namespaces，chroot。
- **资源控制**：cgroup v2 CPU quota、内存限制、PID 限制、rlimit、输出限制。
- **生命周期控制**：超时、进程组清理、OOM 检测、输出捕获。
- **默认加固**：seccomp 白名单、`no_new_privs`、capability drop、只读 rootfs；默认不暴露宿主文件系统和外网。
- **低开销 I/O**：管道在 `exec` 前创建；输出有上限，并作为 bytes 返回。
- **无守护进程**：`RunSandbox` 就是一个普通 Go 函数。

## 快速开始

`mygobox` 提供两种调用方式：

- **A. 直接调用核心 API**：完全控制 `SandboxConfig`。
- **B. 使用官方 runner API**：推荐多数 Go 服务使用，自动处理默认值、清理和结构化结果。

官方高层 API 是单独的项目：[mygobox-runner](https://github.com/OUENWEI/mygobox-runner)。

要求：

- Linux 5.7+，cgroup v2 和 user namespace 可用；
- Go 1.27+ 构建；
- root 或特权容器，用于 namespaces/chroot/cgroup；
- **静态** workload 二进制；rootfs 中没有动态链接器。

### A. 直接调用核心 API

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
		CPUQuota:      100000, // 1 CPU：每 100 ms 周期的 quota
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

### B. 使用官方 runner API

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

两种方式的宿主程序都需要 root：

```bash
CGO_ENABLED=0 go build -o /tmp/runner .
sudo /tmp/runner
```

可直接运行的核心示例在 [`examples/basic`](examples/basic)。runner 的 argv、stdin、`/work`、输出文件和取消用法见 [mygobox-runner](https://github.com/OUENWEI/mygobox-runner)。完整核心配置见 **[USAGE_zh.md](USAGE_zh.md)**。

## 核心测试数据

下表是 **cold per-run、daemonless 子集**：同一宿主、同一静态 Go workload、同一套六项测试；不包含 warm-service 参照。完整数据、原始 JSON、图表和历史测试在 [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit)。

| 测试 | mygobox | go-sandbox | bare baseline |
|---|---:|---:|---:|
| 启动额外开销 | 4.2 ms | 7.0 ms | 0 |
| 内存额外开销 | 4.1 MiB | 8.8 MiB | 0 |
| CPU 额外开销（200 ms busy） | 4.9 ms | 7.5 ms | 0 |
| 吞吐量（noop） | 130.7/s | 60.1/s | 694.5/s |
| I/O 读吞吐（32 MiB） | 3116 MB/s | 2449 MB/s | 5369 MB/s |
| 1 s 限制响应 | 1004.6 ms | 1004.9 ms | — |

表中是同一宿主、同一负载下的描述性测量值，不构成排名。定义、原始数据和单独的 warm-service 参照见 [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit)。


## 工作方式

```text
调用方
  │
  ├─ 创建 workspace + cgroup
  ├─ 只读 bind mount workload、可选 CodePath、pre-exec launcher
  ├─ clone3(CLONE_INTO_CGROUP) + namespaces + chroot + user namespace
  ├─ launcher：no_new_privs → capability drop → seccomp → execve
  └─ wait → 捕获 stdout/stderr → 读取 cgroup 统计/memory.events → 清理
```

当 `SeccompLauncher` 为空时，pre-exec launcher 就是当前二进制自身。这样库不需要额外依赖；外部 `seccomp-exec` 仍受支持。

每次运行后都会清理 workspace 和 cgroup，不做长期驻留。

## 配置一览

| 字段 | 含义 |
|---|---|
| `Name` | 唯一沙盒名，用于 workspace 和 cgroup 路径 |
| `TimeLimitMs` | 墙钟超时；没有无限安可 |
| `MemoryLimitMB` | cgroup 内存限制 |
| `CPUQuota` | cgroup `cpu.max` 每 100 ms 的 quota（100000 = 1 CPU） |
| `OutputLimitKB` | stdout/stderr 上限 |
| `PidLimit` | cgroup PID 上限 |
| `CodePath` | 可选只读文件，暴露为 `/code.txt` |
| `Stdin` | 可选 stdin reader |
| `EnableNetwork` | 默认 `false`，使用新 network namespace |
| `DisableSeccomp` | 不安全的兼容性 opt-out；默认开启 seccomp |
| `DisableUserNS` | 不安全的兼容性 opt-out；默认开启 user namespace |

细节和默认值见 [USAGE_zh.md](USAGE_zh.md)。

## 适用范围

默认配置面向半可信代码和纵深防御：seccomp、user namespace、capability drop、只读 rootfs，宿主 `/proc` 不可见，外网不可达。但它仍是基于 namespace 的沙盒，不是 VM。敌对多租户场景请使用更强的隔离方案。

## 项目结构

- `sandbox/` — 核心库。
- `cmd/` — 辅助命令。
- [`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit) — 独立仓库，存放 benchmark、原始结果、图表和报告；不属于核心库。

## 状态

实验性项目。API 和默认值可能变化。数据来自当前 checkout，测试环境为 8 vCPU Linux 宿主。

每次运行都会结束；这正是重点。

## License

MIT，见 [LICENSE](LICENSE)。

## 致谢

`mygobox` 建立在这些开源项目的工作之上：

- [Go](https://go.dev/) — 语言、运行时和标准库（BSD-3-Clause）。
- [elastic/go-seccomp-bpf](https://github.com/elastic/go-seccomp-bpf) — seccomp policy 组装与加载（Apache-2.0）。
- [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) — Linux syscall 封装（BSD-3-Clause）。
- [golang.org/x/net](https://pkg.go.dev/golang.org/x/net) — BPF 指令组装（BSD-3-Clause）。
- [Moby/Docker default seccomp profile](https://github.com/moby/profiles) — allow-list 数据来源（Apache-2.0）。

[`mygobox-testkit`](https://github.com/OUENWEI/mygobox-testkit) 的对比测试还受益于
[go-sandbox](https://github.com/criyle/go-sandbox)、
[go-judge](https://github.com/criyle/go-judge)、
[isolate](https://github.com/ioi/isolate) 和
[nsjail](https://github.com/google/nsjail)。它们是对比对象，不是运行时依赖；
感谢这些项目的维护者让测量成为可能。

感谢所有为本项目提供依赖、工具和参考工作的维护者与贡献者。
