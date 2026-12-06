package iocontrol

import (
	"bytes"
	"fmt"
	"io"
	"github.com/OUENWEI/mygobox/sandbox/cg"
	"github.com/OUENWEI/mygobox/sandbox/public"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

type Result struct {
	Stdout []byte
	Stderr []byte
	OLE    bool
}
type Errs struct {
	OutErr error
	ErrErr error
}

var IOwg sync.WaitGroup
var IOChan = make(chan struct{})

func IORead(limit uint64, cmd *exec.Cmd, ch chan<- public.Sign, ioDoneChan chan<- struct{}, errs *Errs) (*Result, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("could not get stdout pipe: %v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("could not get stderr pipe: %v", err)
	}
	var result Result
	result.OLE = false
	IOwg.Add(2)
	go func() {
		defer IOwg.Done()
		lr := io.LimitReader(stdout, int64(limit)+1)
		var buf bytes.Buffer
		readDone := make(chan struct{})

		go func() {
			_, _ = io.Copy(&buf, lr)
			close(readDone)
		}()
		select {
		case <-readDone:
			data := buf.Bytes()
			if uint64(len(data)) > limit {
				result.OLE = true
				data = data[:limit]
			}
			result.Stdout = data
		case <-IOChan:
			return
		}
	}()

	go func() {
		defer IOwg.Done()
		lr := io.LimitReader(stderr, int64(limit)+1)
		var buf bytes.Buffer
		readDone := make(chan struct{})

		go func() {
			_, _ = io.Copy(&buf, lr)
			close(readDone)
		}()
		select {
		case <-readDone:
			data := buf.Bytes()
			if uint64(len(data)) > limit {
				result.OLE = true
				data = data[:limit]
			}
			result.Stderr = data
		case <-IOChan:
			return
		}
	}()
	go func() {
		IOwg.Wait()
		select {
		case <-IOChan:
			var drainWg sync.WaitGroup
			drainWg.Add(2)
			go func() { defer drainWg.Done(); _, _ = io.Copy(io.Discard, stdout) }()
			go func() { defer drainWg.Done(); _, _ = io.Copy(io.Discard, stderr) }()
			drainWg.Wait()
		default:
		}

		close(ioDoneChan)
	}()

	return &result, nil
}

func IOWrite(result *Result, name string) error {
	info, err := cg.DirExists("./bridge")
	if err != nil || !info {
		err = os.Mkdir("./bridge", 0700)
		if err != nil {
			return fmt.Errorf("could not create ./bridge: %w", err)
		}
	}
	timeNow := strconv.FormatInt(time.Now().UnixMilli(), 10)
	err = cg.WriteFile("./bridge", fmt.Sprintf("%vout%v.txt", name, timeNow), string(result.Stdout))
	if err != nil {
		return fmt.Errorf("could not write outputfile: %w", err)
	}
	err = cg.WriteFile("./bridge", fmt.Sprintf("%verr%v.txt", name, timeNow), string(result.Stderr))
	if err != nil {
		return fmt.Errorf("could not write err file: %w", err)
	}
	return nil
}
