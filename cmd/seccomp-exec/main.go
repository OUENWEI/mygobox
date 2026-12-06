// Command seccomp-exec is an optional external pre-exec helper. By default the
// engine re-execs itself; this binary remains for explicit SeccompLauncher use.
package main

import (
	"fmt"
	"os"

	"github.com/OUENWEI/mygobox/sandbox/launcher"
)

func main() {
	if err := launcher.Exec(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "seccomp-exec:", err)
		os.Exit(126)
	}
}
