package ixgo_test

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg/log"
	xlog "github.com/goplus/ixgo/x/log"
	"github.com/visualfc/gid"
)

func TestGC15281(t *testing.T) {
	// $GOROOT/test/fixedbugs/issue15281.go
	src := `// run

// Copyright 2016 The Go Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import "runtime"

func main() {
	{
		x := inuse()
		c := make(chan []byte, 10)
		c <- make([]byte, 10<<20)
		close(c)
		f1(c, x)
	}
	{
		x := inuse()
		c := make(chan []byte, 10)
		c <- make([]byte, 10<<20)
		close(c)
		f2(c, x)
	}
}

func f1(c chan []byte, start int64) {
	for x := range c {
		if delta := inuse() - start; delta < 9<<20 {
			println("BUG: f1: after alloc: expected delta at least 9MB, got: ", delta)
			println(x)
		}
		x = nil
		if delta := inuse() - start; delta > 1<<20 {
			println("BUG: f1: after alloc: expected delta below 1MB, got: ", delta)
			println(x)
		}
	}
}

func f2(c chan []byte, start int64) {
	for {
		x, ok := <-c
		if !ok {
			break
		}
		if delta := inuse() - start; delta < 9<<20 {
			println("BUG: f2: after alloc: expected delta at least 9MB, got: ", delta)
			println(x)
		}
		x = nil
		if delta := inuse() - start; delta > 1<<20 {
			println("BUG: f2: after alloc: expected delta below 1MB, got: ", delta)
			println(x)
		}
	}
}

func inuse() int64 {
	runtime.GC()
	var st runtime.MemStats
	runtime.ReadMemStats(&st)
	return int64(st.Alloc)
}
`
	_, err := ixgo.RunFile("main.go", src, nil, ixgo.ExperimentalSupportGC)
	if err != nil {
		t.Fatal(err)
	}
}
func TestFuncForPC(t *testing.T) {
	src := `package main

import (
	"fmt"
	"reflect"
	"runtime"
)

func test() {
	println("hello")
}

func main() {
	pc := reflect.ValueOf(test).Pointer()
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		panic("error runtime.FuncForPC")
	}
	if fn.Name() != "main.test" {
		panic("error name: " + fn.Name())
	}
	file, line := fn.FileLine(fn.Entry())
	if file != "main.go" {
		panic("error file:" + file)
	}
	if line != 9 {
		panic(fmt.Errorf("error line: %v", line))
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCaller(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	defer func() {
		panic("error g1")
	}()
	defer func() {
		panic("error g2")
	}()
	f()
	panic("unreachable")
}

func main() {
	defer func() {
		recover()
		var list []string
		for i := 0; ; i++ {
			pc, file, line, ok := runtime.Caller(i)
			if !ok {
				break
			}
			fn := runtime.FuncForPC(pc)
			fnName := fn.Name()
			if fnName == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(fnName, "main.") {
				_, fname := filepath.Split(file)
				list = append(list, fmt.Sprintf("%v %v:%v", fnName, fname, line))
			}
			fmt.Println(pc, fnName, file, line)
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:41 runtime.gopanic main.g.func1 main.go:27 runtime.gopanic main.g.func2 main.go:30 runtime.gopanic main.f main.go:18 main.g main.go:32 main.main main.go:59]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallers1(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	// defer func() {
	// 	panic("error g1")
	// }()
	// defer func() {
	// 	panic("error g2")
	// }()
	f()
	panic("unreachable")
}

func main() {
	defer func() {
		recover()
		rpc := make([]uintptr, 64)
		runtime.Callers(0, rpc)
		fs := runtime.CallersFrames(rpc)
		var list []string
		for {
			f, more := fs.Next()
			if f.Function == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(f.Function, "main.") {
				_, fname := filepath.Split(f.File)
				list = append(list, fmt.Sprintf("%v %v:%v", f.Function, fname, f.Line))
			}
			fmt.Println(f)
			if !more {
				break
			}
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:40 runtime.gopanic main.f main.go:18 main.g main.go:32 main.main main.go:60]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallers2(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	defer func() {
		panic("error g1")
	}()
	// defer func() {
	// 	panic("error g2")
	// }()
	f()
	panic("unreachable")
}

func main() {
	defer func() {
		recover()
		rpc := make([]uintptr, 64)
		runtime.Callers(0, rpc)
		fs := runtime.CallersFrames(rpc)
		var list []string
		for {
			f, more := fs.Next()
			if f.Function == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(f.Function, "main.") {
				_, fname := filepath.Split(f.File)
				list = append(list, fmt.Sprintf("%v %v:%v", f.Function, fname, f.Line))
			}
			fmt.Println(f)
			if !more {
				break
			}
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:40 runtime.gopanic main.g.func1 main.go:27 runtime.gopanic main.f main.go:18 main.g main.go:32 main.main main.go:60]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallers3(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	defer func() {
		panic("error g1")
	}()
	defer func() {
		panic("error g2")
	}()
	f()
	panic("unreachable")
}

func main() {
	defer func() {
		recover()
		rpc := make([]uintptr, 64)
		runtime.Callers(0, rpc)
		fs := runtime.CallersFrames(rpc)
		var list []string
		for {
			f, more := fs.Next()
			if f.Function == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(f.Function, "main.") {
				_, fname := filepath.Split(f.File)
				list = append(list, fmt.Sprintf("%v %v:%v", f.Function, fname, f.Line))
			}
			fmt.Println(f)
			if !more {
				break
			}
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:40 runtime.gopanic main.g.func1 main.go:27 runtime.gopanic main.g.func2 main.go:30 runtime.gopanic main.f main.go:18 main.g main.go:32 main.main main.go:60]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallers4(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	defer func() {
		// panic("error g1")
	}()
	defer func() {
		// panic("error g2")
		f()
	}()
	// f()
}

func main() {
	defer func() {
		recover()
		rpc := make([]uintptr, 64)
		runtime.Callers(0, rpc)
		fs := runtime.CallersFrames(rpc)
		var list []string
		for {
			f, more := fs.Next()
			if f.Function == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(f.Function, "main.") {
				_, fname := filepath.Split(f.File)
				list = append(list, fmt.Sprintf("%v %v:%v", f.Function, fname, f.Line))
			}
			fmt.Println(f)
			if !more {
				break
			}
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:40 runtime.gopanic main.f main.go:18 main.g.func2 main.go:31 main.g main.go:34 main.main main.go:60]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallers5(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	defer func() {
		// panic("error g1")
	}()
	defer func() {
		// panic("error g2")
		f()
	}()
	f()
}

func main() {
	defer func() {
		recover()
		rpc := make([]uintptr, 64)
		runtime.Callers(0, rpc)
		fs := runtime.CallersFrames(rpc)
		var list []string
		for {
			f, more := fs.Next()
			if f.Function == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(f.Function, "main.") {
				_, fname := filepath.Split(f.File)
				list = append(list, fmt.Sprintf("%v %v:%v", f.Function, fname, f.Line))
			}
			fmt.Println(f)
			if !more {
				break
			}
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:40 runtime.gopanic main.f main.go:18 main.g.func2 main.go:31 runtime.gopanic main.f main.go:18 main.g main.go:33 main.main main.go:60]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallers6(t *testing.T) {
	src := `package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

var t *struct {
	c chan int
}

var c chan int

func f() {
	select {
	case <-t.c: // THIS IS LINE 18
		break
	case <-c:
		break
	}
}

func g() {
	defer func() {
		panic("error g1")
	}()
	defer func() {
		// panic("error g2")
		f()
	}()
	// f()
}

func main() {
	defer func() {
		recover()
		rpc := make([]uintptr, 64)
		runtime.Callers(0, rpc)
		fs := runtime.CallersFrames(rpc)
		var list []string
		for {
			f, more := fs.Next()
			if f.Function == "runtime.gopanic" {
				list = append(list, "runtime.gopanic")
			} else if strings.HasPrefix(f.Function, "main.") {
				_, fname := filepath.Split(f.File)
				list = append(list, fmt.Sprintf("%v %v:%v", f.Function, fname, f.Line))
			}
			fmt.Println(f)
			if !more {
				break
			}
		}
		if v := fmt.Sprint(list); v != infos {
			panic(v)
		}
	}()
	g()
}

var infos = "[main.main.func1 main.go:40 runtime.gopanic main.g.func1 main.go:27 runtime.gopanic main.f main.go:18 main.g.func2 main.go:31 main.g main.go:34 main.main main.go:60]"
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeCallerMethodWrapper(t *testing.T) {
	src := `package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

type T int

func (T) f() int { return 0 }

func (*T) g() int { return 0 }

type I interface {
	f() int
}

var (
	index int
)

func check(v interface{}, name string, autogen bool) {
	index++
	pc := reflect.ValueOf(v).Pointer()
	fn := runtime.FuncForPC(pc)
	typ := reflect.ValueOf(v).Type()
	file, line := fn.FileLine(pc)
	fmt.Println(typ, fn.Name(), file, line)
	if name != "" && name != fn.Name() {
		panic(fmt.Errorf("%v: name got %v, want %v", index, fn.Name(), name))
	}
	if autogen {
		if file != "<autogenerated>" || line != 1 {
			panic(fmt.Errorf("%v: file must autogen %v %v", index, file, line))
		}
	} else {
		if !strings.Contains(file, "main.go") {
			panic(fmt.Errorf("%v: file must main.go %v %v", index, file, line))
		}
	}
}

func main() {
	ver := runtime.Version()[:6]
	if ver < "go1.18" {
		// $thunk
		check(T.f, "main.T.f", false)
		check((*T).g, "main.(*T).g", false)
		check((struct{ T }).f, "", true)
		check((struct{ *T }).g, "", true)
		// $bound
		check(T(0).f, "main.T.f-fm", false)
		check(new(T).f, "main.T.f-fm", false)
		check(new(T).g, "main.(*T).g-fm", false)
		// wrapper
		check(I.f, "main.I.f", true)
	} else {
		// $thunk
		check(T.f, "main.T.f", false)
		check((*T).g, "main.(*T).g", false)
		check((struct{ T }).f, "", true)
		check((struct{ *T }).g, "", true)
		// $bound
		check(T(0).f, "main.T.f-fm", true)
		check(new(T).f, "main.T.f-fm", true)
		check(new(T).g, "main.(*T).g-fm", true)
		// wrapper
		check(I.f, "main.I.f", true)
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func captureLog(t *testing.T, fn func()) string {
	t.Helper()
	var output bytes.Buffer
	old := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(old)
	fn()
	return output.String()
}

func TestLogCallerDepth(t *testing.T) {
	var output bytes.Buffer
	old := log.Writer()
	log.SetOutput(&output)
	xlog.SetOutput(&output)
	defer log.SetOutput(old)
	defer xlog.SetOutput(old)
	func() {
		ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
		i, err := ctx.LoadInterp("testdata/log_caller.go", `package main
import "log"
func Run() {
	l := log.New(log.Writer(), "custom: ", log.Llongfile)
	l.Println("custom")
	log.SetFlags(log.Llongfile)
	log.Println("long")
	log.SetFlags(log.Lshortfile)
	log.Println("short")
	log.Output(1, "output")
}
`)
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		if _, err = i.RunFunc("Run"); err != nil {
			t.Fatal(err)
		}
	}()
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("log output = %q, want 4 lines", output.String())
	}
	for _, line := range lines {
		if !strings.Contains(line, "log_caller.go:") {
			t.Fatalf("log line = %q, want source file", line)
		}
	}
	if !strings.Contains(lines[0], "log_caller.go:5:") || !strings.Contains(lines[1], "log_caller.go:7:") || !strings.Contains(lines[2], "log_caller.go:9:") || !strings.Contains(lines[3], "log_caller.go:10:") {
		t.Fatalf("log output = %q, want caller lines", output.String())
	}
	if !strings.Contains(lines[1], "testdata/log_caller.go:7:") {
		t.Fatalf("long file log line = %q, want directory", lines[1])
	}
	if strings.Contains(lines[2], "/") {
		t.Fatalf("short file log line = %q, want basename", lines[2])
	}
}

func TestTracing(t *testing.T) {
	var got any
	var runErr error
	output := captureLog(t, func() {
		ctx := ixgo.NewContext(ixgo.EnableTracing | ixgo.SupportMultipleInterp)
		i, err := ctx.LoadInterp("caller_trace.go", `package main
func helper(n int) int { return n + 1 }
func run(n int) int { return helper(n) }
`)
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		got, runErr = i.RunFunc("run", 41)
	})
	if got != 42 || runErr != nil {
		t.Fatalf("run = %v, %v; want 42, nil", got, runErr)
	}
	for _, want := range []string{
		"Entering main.run",
		"Entering main.helper",
		"Leaving main.helper, resuming main.run call helper(n) at caller_trace.go:3:",
		"Leaving main.run.",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("trace lacks %q:\n%s", want, output)
		}
	}
}

func TestInterpConfigTracing(t *testing.T) {
	for _, tc := range []struct {
		name            string
		context, config ixgo.Mode
		want            bool
	}{
		{"enable", 0, ixgo.EnableTracing, true},
		{"disable", ixgo.EnableTracing, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got any
			var runErr error
			output := captureLog(t, func() {
				ctx := ixgo.NewContext(tc.context | ixgo.SupportMultipleInterp)
				pkg, err := ctx.LoadFile("config_trace.go", `package main
func helper(n int) int { return n + 1 }
func Run(n int) int { return helper(n) }
`)
				if err != nil {
					t.Fatal(err)
				}
				i, err := ixgo.NewCompiler(ctx, pkg).NewInterpWithConfig(ixgo.InterpConfig{EnableTracing: tc.config&ixgo.EnableTracing != 0})
				if err != nil {
					t.Fatal(err)
				}
				defer i.UnsafeRelease()
				got, runErr = i.RunFunc("Run", 41)
			})
			if got != 42 || runErr != nil {
				t.Fatalf("Run = %v, %v; want 42, nil", got, runErr)
			}
			if got := output; (tc.want && !strings.Contains(got, "Entering main.helper")) || (!tc.want && got != "") {
				t.Fatalf("trace (enabled: %t) = %q", tc.want, got)
			}
		})
	}
}

func TestGoroutineIDMatchesHost(t *testing.T) {
	if got, want := ixgo.GoroutineID(), gid.Get(); got != want {
		t.Fatalf("GoroutineID = %d, want %d", got, want)
	}
}
