package ixgo

import (
	"context"
	"errors"
	"flag"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunInterpRestoresHostArguments(t *testing.T) {
	oldArgs, oldFlags := slices.Clone(os.Args), flag.CommandLine
	ctx := NewContext(0)
	var seen []string
	var flagName string
	ctx.RegisterExternal("main.observe", func() {
		seen, flagName = slices.Clone(os.Args), flag.CommandLine.Name()
	})
	const source = `package main
func observe()
func init() { observe(); panic("init failure") }
func main() {}
`
	for _, runCtx := range []context.Context{nil, context.Background()} {
		i, err := ctx.LoadInterp("main.go", source)
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		ctx.RunContext = runCtx
		if code, err := ctx.RunInterp(i, "program", []string{"arg"}); code != 2 || err == nil || !strings.Contains(err.Error(), "init failure") {
			t.Fatalf("RunInterp = %d, %v; want init failure", code, err)
		}
		if !slices.Equal(seen, []string{"program", "arg"}) || (!oldFlags.Parsed() && flagName != "program") {
			t.Fatalf("init observed args %q and flag set %q", seen, flagName)
		}
		if !slices.Equal(os.Args, oldArgs) || flag.CommandLine != oldFlags || i.run.Load() != nil {
			t.Fatal("RunInterp left host or session state installed")
		}
	}
}

func TestRunInterpCancellationReleasesSession(t *testing.T) {
	ctx := NewContext(0)
	runCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx.RunContext = runCtx
	entered, resume := make(chan struct{}), make(chan struct{})
	var first atomic.Bool
	ctx.RegisterExternal("main.wait", func() {
		if first.CompareAndSwap(false, true) {
			close(entered)
			<-resume
		}
	})
	i, err := ctx.LoadInterp("main.go", `package main
func wait()
func main() { wait() }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	done := make(chan error, 1)
	go func() {
		_, err := ctx.RunInterp(i, "program", nil)
		done <- err
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		close(resume)
		t.Fatal("main did not start")
	}
	code, concurrentErr := ctx.RunInterp(i, "other", nil)
	cancel()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for atomic.LoadInt32(&i.exited) == 0 {
		select {
		case <-ticker.C:
		case <-deadline.C:
			close(resume)
			<-done
			t.Fatal("cancellation did not abort main")
		}
	}
	close(resume)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("RunInterp error = %v; want context.Canceled", err)
	}
	if code != 2 || concurrentErr == nil || !strings.Contains(concurrentErr.Error(), "already running") {
		t.Fatalf("concurrent RunInterp = %d, %v", code, concurrentErr)
	}
	if i.run.Load() != nil {
		t.Fatal("canceled run left its session installed")
	}
	ctx.RunContext = context.Background()
	if code, err := ctx.RunInterp(i, "again", nil); code != 0 || err != nil {
		t.Fatalf("RunInterp after cancellation = %d, %v", code, err)
	}
}

func TestRunInterpForwardsBackgroundPanic(t *testing.T) {
	i := &Interp{}
	state := &interpRun{panics: make(chan PanicError), done: make(chan struct{})}
	i.run.Store(state)
	defer close(state.done)
	root := &frame{pfn: &function{Interp: i}, block: -1}
	i.startGo(root, func() { panic("background failure") })
	select {
	case err := <-state.panics:
		if err.Value != "background failure" {
			t.Fatalf("forwarded panic = %v", err.Value)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("background panic was not forwarded")
	}
}

func TestTestPkgCommandState(t *testing.T) {
	oldArgs, oldFlags, oldTestInit := os.Args, flag.CommandLine, testInit
	defer func() { os.Args, flag.CommandLine, testInit = oldArgs, oldFlags, oldTestInit }()
	testInit = false
	for _, tc := range []struct {
		name string
		want []string
	}{
		{"first", []string{"first", "-test.v"}},
		{"second", []string{"second"}},
	} {
		ctx := NewContext(0)
		var args []string
		flags := flag.NewFlagSet("host", flag.ContinueOnError)
		flag.CommandLine = flags
		var flagName string
		ctx.RegisterExternal("main.observe", func() {
			args, flagName = slices.Clone(os.Args), flag.CommandLine.Name()
		})
		pkg, err := ctx.LoadFile("main.go", `package main
func observe()
func main() { observe() }
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := ctx.TestPkg(pkg, tc.name, []string{"-test.v"}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(args, tc.want) || flagName != tc.name {
			t.Fatalf("%s package observed args %q, flag set %q; want %q, %q", tc.name, args, flagName, tc.want, tc.name)
		}
		if !slices.Equal(os.Args, oldArgs) || flag.CommandLine != flags {
			t.Fatal("TestPkg left host state installed")
		}
	}
}
