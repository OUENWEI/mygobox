# Third-party notices

`mygobox` is distributed under the MIT license. It depends on the following
open-source projects. This file is a notice index, not a replacement for the
upstream license texts; refer to each project for the full text.

## Runtime and build dependencies

| Project | Use | License | Upstream |
|---|---|---|---|
| Go | Language, runtime, standard library | BSD-3-Clause | https://go.dev/LICENSE |
| github.com/elastic/go-seccomp-bpf | seccomp policy assembly and loading | Apache-2.0 | https://github.com/elastic/go-seccomp-bpf |
| golang.org/x/sys | Linux syscall wrappers | BSD-3-Clause | https://pkg.go.dev/golang.org/x/sys |
| golang.org/x/net | BPF instruction assembly | BSD-3-Clause | https://pkg.go.dev/golang.org/x/net |

## Data

| Source | Use | License | Upstream |
|---|---|---|---|
| Moby/Docker default seccomp profile | amd64 allow-list source data | Apache-2.0 | https://github.com/moby/profiles/blob/5ad5f40ecde90d78e4a7c861c003fe92747d5518/seccomp/default.json |

The generated `sandbox/seccomp/allowlist.go` is derived from that profile and
is covered by the same upstream license for the data.

## Test and benchmark tooling

The separate `mygobox-testkit` repository also uses or compares against:

| Project | Use | Upstream |
|---|---|---|
| Docker | privileged benchmark container | https://www.docker.com/ |
| Python | benchmark harness | https://www.python.org/ |
| matplotlib | charts | https://matplotlib.org/ |
| criyle/go-sandbox | comparison target | https://github.com/criyle/go-sandbox |
| criyle/go-judge | comparison target | https://github.com/criyle/go-judge |
| ioi/isolate | comparison target | https://github.com/ioi/isolate |
| google/nsjail | comparison target | https://github.com/google/nsjail |

Go-sandbox, go-judge, isolate, and nsjail are comparison targets, not vendored
runtime dependencies. Their source is not included in this repository or in the
release archives. Refer to each upstream project for its license.

## Thanks

See the acknowledgements section of `README.md` and the separate `mygobox-testkit` repository
for the maintainers and projects this work relies on.
