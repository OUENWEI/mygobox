package public

import (
	"io"
	"time"
)

type Sign string

const (
	RawSign      Sign = "memory oom killed"
	TimeSign     Sign = "Time Limit Exceeded"
	CanceledSign Sign = "Canceled"
	IOStop       Sign = "IO stopped"
)

type SandboxConfig struct {
	Name             string
	CodePath         string
	Args             []string
	Stdin            io.Reader
	TimeLimitMs      int64
	MemoryLimitMB    int64
	CPUQuota         int64
	OutputLimitKB    int64
	CoreFileLimit    int64
	PidLimit         uint64
	WorkDir          bool
	WorkDirFiles     map[string][]byte
	WorkDirLimitKB   int64
	EnableSafeCenter bool
	EnableNetwork    bool
	EnableCoreDump   bool
	EnableSeccomp    bool
	DisableSeccomp   bool
	DisableUserNS    bool
	SeccompLauncher  string
}
type Result struct {
	Verdict  string
	Stdout   []byte
	Stderr   []byte
	TimeUsed time.Duration

	MemoryUsed uint64

	MaxRSSKB int64

	WorkDirFiles map[string][]byte
}
