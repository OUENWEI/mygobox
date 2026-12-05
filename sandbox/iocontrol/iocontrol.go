package iocontrol

import (
	"fmt"
	"io"
	"mygobox/sandbox/cg"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

type Result struct {
	Stdout []byte
	Stderr []byte
}
type Errs struct {
	OutErr error
	ErrErr error
}

func IORead(limit uint64, cmd *exec.Cmd, wg *sync.WaitGroup, errs *Errs) (*Result, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("could not get stdout pipe: %v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("could not get stderr pipe: %v", err)
	}
	var result Result
	wg.Add(2)
	go func() {
		defer wg.Done()
		result.Stdout, errs.OutErr = io.ReadAll(stdout)
	}()
	go func() {
		defer wg.Done()
		result.Stderr, errs.ErrErr = io.ReadAll(stderr)
	}()
	return &result, nil
}

func IOWrite(limit uint64, result *Result) error {
	lenOut := uint64(len(result.Stdout))
	lenErr := uint64(len(result.Stderr))
	if limit < lenOut {
		lenOut = limit
	}
	if limit < lenErr {
		lenErr = limit
	}
	out := result.Stdout[:lenOut]
	errOutput := result.Stderr[:lenErr]
	info, err := cg.DirExists("./bridge")
	if err != nil || !info {
		err = os.Mkdir("./bridge", 0700)
		if err != nil {
			return fmt.Errorf("could not create ./bridge: %w", err)
		}
	}
	timeNow := strconv.FormatInt(time.Now().UnixMilli(), 10)
	err = cg.WriteFile("./bridge", fmt.Sprintf("out%v.txt", timeNow), string(out))
	if err != nil {
		return fmt.Errorf("could not write outputfile: %w", err)
	}
	err = cg.WriteFile("./bridge", fmt.Sprintf("err%v.txt", timeNow), string(errOutput))
	if err != nil {
		return fmt.Errorf("could not write err file: %w", err)
	}
	return nil
}
