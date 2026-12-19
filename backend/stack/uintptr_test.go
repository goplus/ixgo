//go:build !ixgo_legacy_stack

package stack_test

import (
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/stack"
	_ "github.com/goplus/ixgo/pkg/runtime"
)

func TestStackUintptrCallRoots(t *testing.T) {
	const src = `package main
import (
	"runtime"
	"unsafe"
)

func pointer() unsafe.Pointer {
	p := new([64]byte)
	p[0] = 42
	runtime.SetFinalizer(p, func(p *[64]byte) { p[0] = 0 })
	return unsafe.Pointer(p)
}

func collect() uintptr {
	runtime.GC()
	runtime.GC()
	return 0
}

//go:uintptrescapes
func check(done chan bool, p uintptr, _ uintptr, rest ...uintptr) {
	collect()
	if (*[64]byte)(unsafe.Pointer(p))[0] != 42 { panic("fixed argument reclaimed") }
	if (*[64]byte)(unsafe.Pointer(rest[0]))[0] != 42 { panic("variadic argument reclaimed") }
	done <- true
}

func deferred(done chan bool) {
	defer check(done, uintptr(pointer()), collect(), uintptr(pointer()))
	collect()
}

func worker(done chan bool) {
	go check(done, uintptr(pointer()), collect(), uintptr(pointer()))
}

func run() {
	done := make(chan bool, 1)
	check(done, uintptr(pointer()), collect(), uintptr(pointer()))
	<-done
	deferred(done)
	<-done
	worker(done)
	<-done
}
`
	ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
	pkg, err := ctx.LoadFile("uintptr.go", src)
	if err != nil {
		t.Fatal(err)
	}
	i, err := stack.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.UnsafeRelease)
	if _, err := i.RunFunc("run"); err != nil {
		t.Fatal(err)
	}
}
