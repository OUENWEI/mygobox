// Command basic is a minimal mygobox host program.
package main

import (
	"flag"
	"fmt"
	"os"

	engine "github.com/OUENWEI/mygobox/sandbox"
	"github.com/OUENWEI/mygobox/sandbox/public"
)

func main() {
	bin := flag.String("bin", "/tmp/hello", "path to a statically linked workload")
	flag.Parse()

	res := engine.RunSandbox(public.SandboxConfig{
		Name:          fmt.Sprintf("basic-%d", os.Getpid()),
		TimeLimitMs:   2000,
		MemoryLimitMB: 128,
		CPUQuota:      100000,
		OutputLimitKB: 64,
		PidLimit:      16,
		EnableNetwork: false,
	}, *bin)

	fmt.Fprintf(os.Stderr, "verdict=%s cpu=%s memory=%dKB maxrss=%dKB\n",
		res.Verdict, res.TimeUsed, res.MemoryUsed, res.MaxRSSKB)
	_, _ = os.Stdout.Write(res.Stdout)
	_, _ = os.Stderr.Write(res.Stderr)
}
