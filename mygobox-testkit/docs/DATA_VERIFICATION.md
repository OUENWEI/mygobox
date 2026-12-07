# mygobox 六项数据校验文稿

> 面向希望独立检查数据的读者。本文只做统计与算术校验，不重新运行 benchmark，也不把结果外推到未测环境。

## 1. 目的与边界

目标是回答三个问题：

1. `benchmark/compare/results/results.json` 与 `summary.json` 是否一致？
2. README 中的六项均值是否可以从原始运行记录复算？
3. mygobox 与 go-sandbox 的差异，在本次快照中有多大的抽样波动？

本文不声称：

- 结果是随机抽样总体的无偏估计；
- 差异具有频率学派意义上的显著性；
- 结果可以外推到其他内核、CPU、cgroup 配置或并发负载；
- stock go-judge 有可比较数据（只有 fallback 补充数据）。

## 2. 数据源

```text
mygobox-testkit/benchmark/compare/results/
  results.json      原始运行记录（300 条）
  results.jsonl     同一批记录的逐行版本
  summary.json      汇总均值
  summary.md        人读汇总
```

当前快照的 SHA-256：

```text
results.json   e69d6ae193afd5ae0cafe218ed24324a13347ce656a1f08b4af7711ca1d765b2
summary.json   c4c75ad9ce4e307081516abb1c7c692dac000a39b11463d61897541087e487a3
results.jsonl  23c06a7fc2c24dcde906110d7daa5f8bb10be55fefe2e4f051b2b5acf56661fa
```

## 3. 记号

设：

- \(s\in\{\text{mygobox},\text{go-sandbox},\text{isolate},\text{nsjail}\}\)；
- \(t\in\{\text{startup},\text{memory},\text{cpu},\text{throughput},\text{io},\text{limit}\}\)；
- \(i=1,\ldots,n_t\) 为重复轮次；
- \(T_{s,t,i}\) 为系统 \(s\) 在测试 \(t\) 第 \(i\) 轮的原始值；
- \(B_{t,i}\) 为同一轮 baseline 的值。

对启动、内存、CPU 三项，定义配对差值：

\[
\Delta_{s,t,i}=T_{s,t,i}-B_{t,i}.
\]

对吞吐、I/O、限制响应，直接使用原始值；I/O 的换算为：

\[
R_{s,\text{io},i}=\frac{32\times1000}{W_{s,\text{io},i}}\ \text{MB/s},
\]

其中 \(W\) 是墙钟毫秒数。

## 4. 估计量

对每个 \((s,t)\)：

\[
\bar T_{s,t}=\frac{1}{n_t}\sum_{i=1}^{n_t}T_{s,t,i},
\qquad
\tilde T_{s,t}=\operatorname{median}(T_{s,t,\cdot}).
\]

配对比较的均值：

\[
\bar\Delta_{s,t}=\frac{1}{n_t}\sum_{i=1}^{n_t}\Delta_{s,t,i}.
\]

95% 区间使用 **非参数 percentile bootstrap**：

1. 有放回重采样 \(n_t\) 个观测；
2. 重复 10,000 次；
3. 取第 2.5% 与 97.5% 分位数。

随机种子固定为 `20261206`，脚本可复现。

## 5. 实验设计

- 8 vCPU，Linux 7.0.0-44-generic；
- cgroup v2，私有 cgroup namespace；
- 所有系统执行同一个静态 Go workload；
- 启动 20 轮，内存/CPU/I/O 各 10 轮，吞吐 6 批（每批 20 个 noop），限制响应 5 轮；
- 每轮先执行 baseline，再执行沙盒；
- 单请求、串行；
- 页面缓存预热，但不做 pre-fork/常驻 worker。

**关键假设**：同一轮内的 baseline 与沙盒共享大部分宿主噪声，因此配对差值比两组独立均值更稳定。这个假设不能消除顺序效应和长周期漂移。

## 6. 完整性校验

脚本：

```bash
python3 mygobox-testkit/benchmark/verify_results.py
```

检查项：

- 行数是否为 300；
- 每个 `(test, system)` 的重复数是否符合设计；
- `(test, system, rep)` 是否唯一；
- 墙钟、CPU、RSS 是否为有限非负数；
- 从原始记录重算的均值是否与 `summary.json` 在 \(10^{-6}\) 内一致；
- 输出数据文件的 SHA-256。

当前结果：

```text
rows 300 expected 300
problems 0
STATUS PASS
```

## 7. 当前均值

| 测试 | mygobox | go-sandbox | isolate | nsjail | baseline |
|---|---:|---:|---:|---:|---:|
| startup (ms) | 4.216954 | 6.955464 | 2.140333 | 4.503016 | 0 |
| memory (MiB) | 4.144531 | 8.830859 | 2.859375 | 8.288672 | 0 |
| cpu (ms) | 4.910800 | 7.475800 | 2.412200 | 4.820600 | 0 |
| throughput (/s) | 130.711302 | 60.095634 | 217.708494 | 102.654336 | 694.532513 |
| io (MB/s) | 3116.195631 | 2449.094049 | 3883.604489 | 1906.338399 | 5368.602087 |
| limit (ms) | 1004.631744 | 1004.886344 | 1042.162462 | 1009.155794 | — |

## 8. mygobox 的 bootstrap 区间

| 测试 | 均值 | 95% bootstrap CI | n |
|---|---:|---:|---:|
| startup (ms) | 4.217 | [3.950, 4.498] | 20 |
| memory (MiB) | 4.145 | [3.848, 4.452] | 10 |
| cpu (ms) | 4.911 | [4.305, 5.662] | 10 |
| io (MB/s) | 3116.196 | [2883.309, 3357.316] | 10 |
| throughput (/s) | 130.711 | [130.197, 131.150] | 6 |

这是**描述性区间**，不是对未观测总体的置信承诺。

## 9. mygobox − go-sandbox 配对差

负值表示 mygobox 更小；吞吐和 I/O 为正值表示 mygobox 更大。

| 测试 | 均值差 | 95% bootstrap CI | n |
|---|---:|---:|---:|
| startup (ms) | -2.738510 | [-3.370029, -2.120677] | 20 |
| memory (MiB) | -4.686328 | [-4.975000, -4.400781] | 10 |
| cpu (ms) | -2.565000 | [-3.157400, -1.821200] | 10 |
| throughput (/s) | +70.615668 | [64.439733, 76.718887] | 6 |
| io (MB/s) | +667.101582 | [370.950067, 955.893019] | 10 |
| limit (ms) | -0.254601 | [-2.791579, 2.293465] | 5 |

解释：

- 启动、内存、CPU、吞吐、I/O 的区间不跨 0，方向上支持 mygobox 在这批数据中占优；
- 限制响应的区间跨 0，不能区分；
- 这不等于“总体显著”，因为样本来自固定宿主、固定顺序，并非随机抽样。

## 10. 离群值与稳健性

`isolate` 的限制响应中出现了 3 次约 1102 ms 的值，导致均值 1042.162 ms 明显高于中位数 1002.977 ms。

因此：

- 表中保留均值，但正文应同时给出中位数；
- 对 `limit` 的组间比较不应只看均值；
- 任何基于单次运行的“谁更快”结论都不可靠。

## 11. 数据完整性限制

- 单机、单请求、无并发；
- cgroup 私有 namespace、特权容器；
- 结果依赖内核、CPU 频率、宿主负载和页面缓存；
- 没有做随机化顺序或盲测；
- 没有做多重比较校正；
- stock go-judge 未纳入；只有 fallback 补充数据，不能假设 stock 表现。

## 12. go-judge fallback 数据（warm service，非 cold-start）

本环境无法运行 stock `criyle/go-judge:v1.14.2`：

```text
execve: start: /bin/echo: clone: resource temporarily unavailable
```

在 `sandbox-compare:go-judge` 中，go-judge 使用关闭 clone3 probe 的本地构建和自带 fallback 路径；服务器与其它系统共享同一个 workload、I/O 文件和 cgroup 配置。详细说明见 [`GO_JUDGE_REPORT.md`](GO_JUDGE_REPORT.md)。

| 测试 | go-judge fallback | 说明 |
|---|---:|---|
| warm request latency | 2.778 ms | baseline 1.232 ms；API 额外 1.546 ms |
| memory | 1.247 MiB | API-reported；不是进程树额外开销 |
| CPU run time | 202.066 ms | 200 ms busy |
| CPU minus baseline | -0.275 ms | 计量口径不同，不直接排名 |
| throughput | 338.551 noop/s | 6 批 × 20 次 |
| I/O | 2925.268 MB/s | 第二次 4059.48；方差较大 |
| limit response | 1010.471 ms | 1 s CPU/clock limit |

这是一致环境中的 **fallback 模式**，不是 stock 二进制。关键点是：go-judge 在服务启动时 prefork 容器，表中是 **warm request latency**，不是 cold sandbox creation；mygobox/go-sandbox 是每轮新进程。因此：

- **daemonless 类别**：mygobox 第一，go-sandbox 第二；
- **warm service 类别**：go-judge 第一；
- I/O：mygobox 与 go-judge 有重叠，go-sandbox 较低；
- 限制响应：mygobox 略优；
- CPU/内存：口径不同，不能据此排名；
- stock go-judge 仍无数据；
- **不能把 go-judge 放进 cold-start 排名。**

## 13. 独立复核步骤

1. 检出对应 commit；
2. 校验上文的 SHA-256；
3. 运行 `python3 benchmark/verify_results.py`；
4. 确认 `rows=300`、`problems=0`、`STATUS PASS`；
5. 用任意统计工具复算第 7–9 节的均值与 bootstrap 区间；
6. 检查 `summary.json` 与原始 JSON 的配对关系；
7. 阅读第 10–12 节，确认没有超出数据范围的结论。

## 14. 结论

在这份快照中：

- 数据完整性检查通过；
- 均值可由原始记录复算；
- mygobox 相对 go-sandbox 的五项差异有方向一致的 bootstrap 区间；
- 限制响应无法区分；
- go-judge 只有 fallback 数据；stock go-judge 在本环境不可运行；
- go-judge 是 warm service，不能与 daemonless 冷启动合并排名；
- daemonless 类别：mygobox 第一，go-sandbox 第二；
- warm service 类别：go-judge 第一；
- I/O 在 mygobox 与 go-judge 之间有重叠，go-sandbox 较低；
- 限制响应 mygobox 略优；
- CPU 和内存的计量口径不同，不能据此宣布这两项的完整排名；
- 结果只支持“本次测试配置下的性能描述”，不支持普遍性能声明。

---

校验脚本：[`benchmark/verify_results.py`](../benchmark/verify_results.py)  
原始数据：[`benchmark/compare/results/`](../benchmark/compare/results/)
