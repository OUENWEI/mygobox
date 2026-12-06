package public

type Sign string

const (
	RawSign  Sign = "memory oom killed"
	TimeSign Sign = "Time Limit Exceeded"
	IOStop   Sign = "IO stopped"
)
