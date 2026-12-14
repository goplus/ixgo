package ixgo

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func (i *Interp) runProgram(ctx context.Context, input string, args []string) (int, error) {
	if ctx == nil {
		return i.runProgramMain(input, args)
	}
	return i.runProgramWithContext(ctx, input, args)
}

func (i *Interp) runProgramWithContext(ctx context.Context, input string, args []string) (int, error) {
	type result struct {
		code int
		err  error
	}
	ch := make(chan result, 1)
	state := &interpRun{panics: make(chan PanicError), done: make(chan struct{})}
	if !i.run.CompareAndSwap(nil, state) {
		return 2, fmt.Errorf("ixgo: interpreter is already running")
	}
	defer func() { close(state.done); i.run.CompareAndSwap(state, nil) }()
	go func() {
		code, err := i.runProgramMain(input, args)
		ch <- result{code, err}
	}()
	select {
	case <-ctx.Done():
		i.Abort()
		select {
		case <-time.After(time.Second):
			return 2, fmt.Errorf("interrupt timeout: all goroutines are asleep - deadlock!")
		case r := <-ch:
			return r.code, ctx.Err()
		}
	case r := <-ch:
		return r.code, r.err
	case e := <-state.panics:
		if v, ok := e.Value.(exitPanic); ok {
			return int(v), nil
		}
		i.Abort()
		return 2, e
	}
}

var (
	commandMu sync.Mutex // command args mutex
)

func (i *Interp) runProgramMain(input string, args []string) (exitCode int, err error) {
	// reset os args and flag
	commandMu.Lock()
	oldArgs := os.Args
	oldFlagCommandLine := flag.CommandLine
	os.Args = []string{input}
	if args != nil {
		os.Args = append(os.Args, args...)
	}
	if !flag.Parsed() {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	}
	commandMu.Unlock()
	defer func() {
		commandMu.Lock()
		os.Args = oldArgs
		flag.CommandLine = oldFlagCommandLine
		commandMu.Unlock()
	}()
	if err = i.RunInit(); err != nil {
		return 2, err
	}
	return i.RunMain()
}

type interpRun struct {
	panics chan PanicError
	done   chan struct{}
}

func (i *Interp) startGo(root *frame, run func()) {
	state := i.run.Load()
	atomic.AddInt32(&i.goroutines, 1)
	go i.runGo(state, root, run)
}

func (i *Interp) runGo(state *interpRun, root *frame, run func()) {
	defer atomic.AddInt32(&i.goroutines, -1)
	if state != nil {
		defer func() {
			if e := recover(); e != nil {
				select {
				case state.panics <- PanicError{stack: debugStack(root), Value: e}:
				case <-state.done:
				}
			}
		}()
	}
	run()
}
