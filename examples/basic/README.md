# Basic example

Build a static workload and a static host program:

```bash
CGO_ENABLED=0 go build -o /tmp/hello ./examples/basic/workload
CGO_ENABLED=0 go build -o /tmp/mygobox-basic ./examples/basic
sudo /tmp/mygobox-basic -bin /tmp/hello
```

Expected workload output:

```text
hello from mygobox
```

The program prints the verdict and resource usage to stderr. It requires root
(or a privileged container) because `RunSandbox` creates cgroups and enters
namespaces.

The full configuration reference is in [`USAGE.md`](../../USAGE.md) and
[`USAGE_zh.md`](../../USAGE_zh.md).
