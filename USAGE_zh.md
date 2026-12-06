# mygobox 使用说明

**[English](USAGE.md) | [简体中文](USAGE_zh.md)**

本文说明如何在 Go 程序里使用 `mygobox`。项目总览和核心性能数据见 [README_zh.md](README_zh.md)。

## 1. 环境要求

- Linux，建议 5.7+（使用 `clone3` / `CLONE_INTO_CGROUP` 和 user namespace）。
- 已挂载 cgroup v2；父 cgroup 需要启用 `cpu`、`memory`、`pids` 控制器。
- Go 1.27+ 构建。
- root 或特权容器，因为需要创建 cgroup、进入 mount/PID/network namespace。
- **静态链接**的 workload 二进制；沙盒 rootfs 中没有 libc 或动态链接器。
- 建议宿主程序也静态链接：默认情况下 engine 会 re-exec 自身作为 pre-exec launcher。如果宿主程序是动态链接的，请改用外部静态 `SeccompLauncher`。

## 2. 引入模块

当前从源码使用。在你的 `go.mod` 中：

```go
module example

go 1.27

require github.com/OUENWEI/mygobox v0.0.0

replace github.com/OUENWEI/mygobox => /path/to/mygobox
```

然后：

```bash
go mod tidy
```

以后如果核心库发布到远程模块路径，把本地 `replace` 换成带版本的 require 即可。

## 3. 最小示例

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
		CPUQuota:      100000, // cgroup cpu.max 每 100 ms 的 quota；100000 = 1 CPU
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

构建静态 workload 和宿主程序：

```bash
# workload
cat >/tmp/hello.go <<'EOF'
package main
import "fmt"
func main() { fmt.Println("hello from mygobox") }
EOF
CGO_ENABLED=0 go build -o /tmp/hello /tmp/hello.go

# 宿主程序：把上面的 Go 示例保存为 main.go
CGO_ENABLED=0 go build -o /tmp/runner .

sudo /tmp/runner
```

workload 在沙盒内以 `/app` 执行，不会收到额外参数。

## 4. 配置字段

| 字段 | 类型 | 含义 |
|---|---|---|
| `Name` | `string` | 唯一沙盒名。不要包含 `/`、`\`、`..`。并发运行必须用不同名字。 |
| `TimeLimitMs` | `int64` | 墙钟超时；超时后杀进程组。 |
| `MemoryLimitMB` | `int64` | cgroup 内存限制，单位 MiB。OOM 返回 `memory oom killed`。 |
| `CPUQuota` | `int64` | cgroup `cpu.max` 每 100 ms 的 quota；`100000` = 1 CPU。 |
| `OutputLimitKB` | `int64` | stdout/stderr 总上限；超出返回 `Output Limit Exceeded`。 |
| `PidLimit` | `uint64` | cgroup `pids.max`。要给 Go runtime 的线程留足数量。 |
| `CodePath` | `string` | 可选宿主文件，只读 bind mount 为 `/code.txt`。 |
| `Stdin` | `io.Reader` | 可选 stdin。 |
| `EnableNetwork` | `bool` | 默认 false，使用无外网路由的新 network namespace。 |
| `EnableCoreDump` | `bool` | 是否允许 core dump。 |
| `CoreFileLimit` | `int64` | core 文件大小限制。 |
| `DisableSeccomp` | `bool` | **不安全的兼容性 opt-out**；默认开启 seccomp。 |
| `DisableUserNS` | `bool` | **不安全的兼容性 opt-out**；默认开启 user namespace。 |
| `SeccompLauncher` | `string` | 可选外部静态 pre-exec helper；为空则 re-exec 当前二进制。 |
| `EnableSeccomp` | `bool` | 已弃用的兼容字段；优先用 `DisableSeccomp`。seccomp 默认开启。 |

`Name` 还会出现在 cgroup 路径和 `/tmp/mygobox_<Name>` workspace 中。不要给两个并发调用复用同一个名字。

## 5. 返回结果

`RunSandbox` 返回 `public.Result`，不返回 Go `error`。初始化失败会体现为 `System Error`，详情在 `Stderr`。

| 字段 | 含义 |
|---|---|
| `Verdict` | `Success`、`Time Limit Exceeded`、`Runtime Error`、`Output Limit Exceeded`、`memory oom killed`、`IO stopped` 或 `System Error` |
| `Stdout` / `Stderr` | 捕获的输出，受 `OutputLimitKB` 限制 |
| `TimeUsed` | `rusage` 的 CPU 时间 |
| `MemoryUsed` | cgroup `memory.peak`，单位 KiB |
| `MaxRSSKB` | `rusage` 峰值 RSS，单位 KiB |

常见初始化错误：

- `invalid sandbox name` — 名字包含 `/`、`\` 或 `..`。
- `binary not found` — workload 路径不存在。
- `failed to create cgroup` — 不是 root、没有 cgroup v2，或父 cgroup 没启用对应控制器。
- `failed to start process` — user namespace/chroot/clone3 失败；检查权限和内核版本。
- `failed to locate launcher` — `os.Executable()` 失败；显式设置 `SeccompLauncher`。

## 6. 输入与输出

### 只读文件

```go
cfg.CodePath = "/path/to/input.txt"
```

在 workload 内表现为 `/code.txt`，是只读 bind mount，不是复制。运行期间源文件必须存在。

### Stdin

```go
cfg.Stdin = strings.NewReader("1 2 3\n")
```

### 输出

stdout 和 stderr 都会被捕获。对不可信输出请把 `OutputLimitKB` 设小；超出会截断并返回 OLE。

## 7. 运行限制

- **rootfs 只读**：workload 不能在 `/` 下创建文件。目前没有可写 workdir 字段，不要设计需要写沙盒内文件的 workload。
- **没有 `/proc`、`/sys`**：依赖 `/proc` 的 Go 程序会失败。
- **没有动态链接器**：workload 必须静态链接，`CGO_ENABLED=0` 是最简单的方式。
- **没有参数**：workload 以 `/app` 执行，不附加 argv。
- **默认关闭网络**：`EnableNetwork: false` 会创建新的隔离 network namespace；设为 `true` 则不再创建新 netns，workload 会看到调用方的网络。只有确实需要宿主/容器网络时才这样做。
- **需要 root**：cgroup/mount/chroot 操作需要权限。
- **默认 launcher 是宿主二进制自身**：请静态链接，或把 `SeccompLauncher` 指向一个静态 helper。

## 8. 测试与数据

benchmark、原始数据和安全测试证据在 [`mygobox-testkit`](mygobox-testkit/README_zh.md)。核心 API 的最小检查：

```bash
CGO_ENABLED=0 go build ./...
go test ./...
```

复现六项对比请按 [mygobox-testkit/README_zh.md](mygobox-testkit/README_zh.md) 操作。

## 9. 适用范围

默认沙盒面向**半可信代码**：seccomp、user namespace、capability drop、只读 rootfs、隐藏宿主文件系统、默认无外网。它不是 VM，不能替代 gVisor/Firecracker 用于敌对多租户环境。

## 10. License

MIT，见 [LICENSE](LICENSE)。
