//go:build !llgo

// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ixgo_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/goplus/ixgo/memo"

	"github.com/goplus/ixgo"

	_ "github.com/goplus/ixgo/pkg/bytes"
	_ "github.com/goplus/ixgo/pkg/errors"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/go/constant"
	_ "github.com/goplus/ixgo/pkg/io"
	_ "github.com/goplus/ixgo/pkg/iter"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/os"
	_ "github.com/goplus/ixgo/pkg/path/filepath"
	_ "github.com/goplus/ixgo/pkg/reflect"
	_ "github.com/goplus/ixgo/pkg/runtime"
	_ "github.com/goplus/ixgo/pkg/strings"
	_ "github.com/goplus/ixgo/pkg/sync"
	_ "github.com/goplus/ixgo/pkg/time"
	_ "github.com/goplus/ixgo/testdata/alias/github.com/goplus/ixgo/testdata/alias/msg"
	_ "github.com/goplus/ixgo/testdata/alias/github.com/goplus/ixgo/testdata/alias/pkg"
	_ "github.com/goplus/ixgo/testdata/direct_call/github.com/goplus/ixgo/testdata/direct_call/pkg"
)

func TestUntypedNil(t *testing.T) {
	src := `package main

type T func()

func main() {
	if T(nil) != nil {
		panic("error")
	}
	if !(T(nil) == nil) {
		panic("error")
	}
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRangeOverNilArrayPointer(t *testing.T) {
	src := `package main

type holder struct {
	data *[3]int
}

var calls int

func nilPtrFunc() *[4]int {
	calls++
	return nil
}

var nilPtrVar *[4]int

func shouldPanic(f func()) {
	defer func() {
		if recover() == nil {
			panic("should have panicked")
		}
	}()
	f()
}

func shouldNotPanic(f func()) { f() }

func main() {
	sum := 0
	var p *[4]int
	for i := range (*p) {
		sum += i
	}
	if sum != 6 {
		panic(sum)
	}

	n := 0
	for i := range p {
		n += i
	}
	if n != 6 {
		panic(n)
	}

	shouldPanic(func() { _ = len(*nilPtrFunc()) })
	shouldNotPanic(func() { _ = len(nilPtrFunc()) })
	shouldNotPanic(func() { _ = len(*nilPtrVar) })
	shouldNotPanic(func() { _ = len(nilPtrVar) })
	shouldPanic(func() { _ = cap(*nilPtrFunc()) })
	shouldNotPanic(func() { _ = cap(*nilPtrVar) })

	calls = 0
	shouldPanic(func() {
		for range *nilPtrFunc() {
		}
	})
	if calls != 1 {
		panic(calls)
	}
	shouldNotPanic(func() {
		for range nilPtrFunc() {
		}
	})
	shouldNotPanic(func() {
		for range *nilPtrVar {
		}
	})
	shouldNotPanic(func() {
		for range nilPtrVar {
		}
	})

	calls = 0
	p = nilPtrFunc()
	sum = 0
	for i := range *p {
		sum += i
	}
	if calls != 1 || sum != 6 {
		panic(sum)
	}

	shouldPanic(func() {
		var q *[3]int
		_ = *q
	})
	shouldPanic(func() {
		f := func() [3]int {
			var q *[3]int
			return *q
		}
		_ = f()
	})
	shouldPanic(func() {
		var ip *int
		_ = *ip
	})
	shouldPanic(func() {
		var q *[3]int
		s := []int{1, 2}
		_ = *q
		for range s {
		}
	})
	shouldPanic(func() {
		var q *[3]int
		_ = *q
		for i := range *q {
			_ = i
		}
	})
	shouldPanic(func() {
		var q *[3]int
		for _, v := range *q {
			_ = v
		}
	})
	shouldPanic(func() {
		ch := make(chan *[3]int, 1)
		ch <- nil
		for range *<-ch {
		}
	})

	h := &holder{}
	n = 0
	for i := range *h.data {
		n += i
	}
	if n != 3 {
		panic(n)
	}

	shouldPanic(func() {
		next := func() holder { return holder{} }
		for range *next().data {
		}
	})
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
	ctx := ixgo.NewContext(0)
	ctx.SetDebug(func(*ixgo.DebugInfo) {})
	if _, err := ctx.RunFile("main.go", src, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPanicInfo(t *testing.T) {
	var infos []panicinfo
	if gover >= 26 {
		infos = []panicinfo{
			{`panic(100)`, `100`},
			{`panic(100.0)`, `100`},
			{`panic("hello")`, `hello`},
			{`panic((*interface{})(nil))`, `(*interface {}) 0x0`},
			{`type T int; panic(T(100))`, `main.T(100)`},
			{`type T float64; panic(T(100.0))`, `main.T(100)`},
			{`type T string; panic(T("hello"))`, `main.T("hello")`},
			{`type T struct{}; panic((*T)(nil))`, `(*main.T) 0x0`},
		}
	} else {
		infos = []panicinfo{
			{`panic(100)`, `100`},
			{`panic(100.0)`, `+1.000000e+002`},
			{`panic("hello")`, `hello`},
			{`panic((*interface{})(nil))`, `(*interface {}) 0x0`},
			{`type T int; panic(T(100))`, `main.T(100)`},
			{`type T float64; panic(T(100.0))`, `main.T(+1.000000e+002)`},
			{`type T string; panic(T("hello"))`, `main.T("hello")`},
			{`type T struct{}; panic((*T)(nil))`, `(*main.T) 0x0`},
		}
	}
	ctx := ixgo.NewContext(0)
	for _, info := range infos {
		src := fmt.Sprintf("package main;func main(){%v}", info.src)
		code, err := ctx.RunFile("main.go", src, nil)
		if code != 2 || err == nil {
			t.Fatalf("%v must panic", info.src)
		}
		if s := err.Error(); s != info.err {
			t.Fatalf("%v err is %v, want %v", info.src, s, info.err)
		}
	}
}

func TestPanicError(t *testing.T) {
	src := `package main
import "errors"

func test() {
	panic(errors.New("error info"))
}

func main() {
	test()
}
`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err == nil {
		t.Fatal("must panic")
	}
	if s := err.Error(); s != "error info" {
		t.Fatalf("error %q", s)
	}
	pe, ok := err.(ixgo.PanicError)
	if !ok {
		t.Fatal("error type must ixgo.PanicError")
	}
	ve, ok := pe.Value.(error)
	if !ok {
		t.Fatal("e.Value type must error")
	}
	if s := ve.Error(); s != "error info" {
		t.Fatalf("e.Value %q", s)
	}
	if stack := string(pe.Stack()); !strings.Contains(stack, "main.test") || !strings.Contains(stack, "main.main") {
		t.Fatalf("missing interpreted frames in panic stack: %s", stack)
	}
}

func TestUserFuncConvert(t *testing.T) {
	src := `package main

import "fmt"

type myint int
type point struct {
	x int
	y int
}

func mytest1(n myint, pt point) myint
func mytest2(n myint, pt *point) myint

func main() {
	n := mytest1(100, point{100,200})
	if n != 400 {
		panic(fmt.Errorf("error mytest1, must 400, have %v",n))
	}
	n = mytest2(100, &point{100,200})
	if n != 30000 {
		panic(fmt.Errorf("error mytest2, must 30000, have %v",n))
	}
}
`
	ctx := ixgo.NewContext(0)
	ixgo.RegisterExternal("main.mytest1", func(n int, pt struct {
		x int
		y int
	}) int {
		return n + pt.x + pt.y
	})
	ctx.RegisterExternal("main.mytest2", func(n int, pt *struct {
		x int
		y int
	}) int {
		return n * (pt.x + pt.y)
	})
	_, err := ctx.RunFile("main.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunContext(t *testing.T) {
	var src string = `
package main

import "time"

func main() {
	println("hello world")
	ch := make(chan int)
	go func() {
		for i := 0; i < 10; i++ {
			timeout := time.After(time.Second * 1)
			select {
			case <-timeout:
				println("work")
			}
		}
		ch <- 1
	}()
	<-ch
	println("exit")
}
`
	ctx := ixgo.NewContext(0)
	ctx.RunContext, _ = context.WithTimeout(context.Background(), 1e9)
	code, err := ctx.RunFile("main.go", src, nil)
	if code != 2 {
		t.Fatalf("exit code must 2")
	}
	t.Log("cancel context:", err)
}

func TestGCChannelSafepoints(t *testing.T) {
	if ixgo.IsLLGo {
		t.Skip("skip llgo: finalizer scheduling is runtime-dependent")
	}
	for _, park := range []string{
		`<-release`,
		`_, _ = <-release`,
		`release <- true`,
		`select { case <-release: }`,
	} {
		t.Run(park, func(t *testing.T) {
			source := fmt.Sprintf(`package main
import ("runtime"; "time")
type receiver struct { values chan int; padding [32]byte }
func (r *receiver) next() int { return <-r.values }
func park(release chan bool) { %s }
func main() {
	values := make(chan int)
	ready := make(chan bool)
	release := make(chan bool)
	exited := make(chan bool)
	finalized := make(chan bool)
	r := &receiver{values: values}
	runtime.SetFinalizer(r, func(*receiver) { close(finalized) })
	go func() {
		if r.next() != 42 { panic("receive") }
		close(ready)
		park(release)
		close(exited)
	}()
	values <- 42
	<-ready
	// The receiver must be dead even while its goroutine is parked.
	deadline := time.NewTimer(5*time.Second)
	defer deadline.Stop()
waitFinalizer:
	for {
		runtime.GC()
		select {
		case <-finalized: break waitFinalizer
		case <-deadline.C: panic("receiver retained by parked frame")
		default: time.Sleep(time.Millisecond)
		}
	}
	close(release)
	<-exited
}
`, park)
			// A send needs a matching receive rather than a closed channel.
			if park == `release <- true` {
				source = strings.Replace(source, "close(release)", "<-release", 1)
			}
			ctx := ixgo.NewContext(ixgo.ExperimentalSupportGC)
			if _, err := ctx.RunFile("main.go", source, nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGCLoopValueReclamation(t *testing.T) {
	if ixgo.IsLLGo {
		t.Skip("skip llgo: conservative GC may retain dead loop values")
	}
	const source = `package main
import ("runtime"; "time")
func allocate(finalized chan bool) []byte {
	p := new([10<<20]byte)
	p[0] = 42
	runtime.SetFinalizer(p, func(*[10<<20]byte) { close(finalized) })
	return p[:]
}
func collected(finalized chan bool) {
	deadline := time.NewTimer(5*time.Second)
	defer deadline.Stop()
	for {
		runtime.GC()
		select {
		case <-finalized: return
		case <-deadline.C: panic("dead loop value retained")
		default:
		}
		time.Sleep(time.Millisecond)
	}
}
func check(c chan []byte, finalized chan bool, ranged bool) {
	if ranged {
		for x := range c {
			runtime.GC()
			select {
			case <-finalized: panic("range value collected while live")
			default:
			}
			if len(x) != 10<<20 || x[0] != 42 { panic("range value") }
			x = nil
			collected(finalized)
			if x != nil { panic("nil assignment") }
		}
	} else {
		for {
			x, ok := <-c
			if !ok { break }
			runtime.GC()
			select {
			case <-finalized: panic("received value collected while live")
			default:
			}
			if len(x) != 10<<20 || x[0] != 42 { panic("received value") }
			x = nil
			collected(finalized)
			if x != nil { panic("nil assignment") }
		}
	}
}
func main() {
	for _, ranged := range []bool{true, false} {
		finalized := make(chan bool)
		c := make(chan []byte, 1)
		c <- allocate(finalized)
		close(c)
		check(c, finalized, ranged)
	}
}
`
	if _, err := ixgo.NewContext(ixgo.ExperimentalSupportGC).RunFile("main.go", source, nil); err != nil {
		t.Fatal(err)
	}
}

func TestInterpRecoverFixtures(t *testing.T) {
	for _, input := range []string{"coverage.go", "recover2.go"} {
		t.Run(input, func(t *testing.T) { runInput(t, filepath.Join("testdata", input)) })
	}
}

func TestRangeFuncYieldDefer(t *testing.T) {
	src := `package main

import (
	"iter"
	"sync"
)

func yield2(yield func(int) bool) {
	_ = yield(1) && yield(2)
}

func yield3(yield func(int) bool) {
	_ = yield(1) && yield(2) && yield(3)
}

var saved []int

func save(n int) { saved = append(saved, n) }

func f() {
	n := 0
	for _ = range yield2 {
		for _ = range yield3 {
			n++
			defer save(n)
		}
	}
}

func g() (r int) {
	for range yield2 {
		defer func() { r++ }()
	}
	return
}

func h() int {
	n := 0
	for range yield2 {
		defer func() { n++ }()
	}
	return n
}

func noDefer() {
	for range yield2 {
	}
}

func wrapped() {
	saved = nil
	for i := 0; i < 1; i++ {
		for v := range yield2 {
			defer save(v)
		}
	}
}

func nestedGoto() {
	saved = nil
	dfr := 0
	goto L0
L0:
	for i0 := range yield2 {
		dfr++
		defer save(dfr)
		for i1 := range yield2 {
			_ = i1
		}
		_ = i0
	}
}

func seq(yield func(int) bool) {
	for i := range yield2 {
		defer save(i)
		if !yield(i) {
			return
		}
	}
}

func pull() {
	saved = nil
	next, stop := iter.Pull(seq)
	defer stop()
	for {
		_, ok := next()
		if !ok {
			break
		}
	}
}

func seqGo(yield func(int) bool) {
	_ = yield(1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		yield(2)
	}()
	wg.Wait()
}

func otherGo() {
	saved = nil
	for i := range seqGo {
		defer save(i)
	}
}

func rec() {
	saved = nil
	defer func() { recover() }()
	for i := range yield2 {
		defer save(i)
		if i == 2 {
			panic("boom")
		}
	}
}

func main() {
	noDefer()
	saved = nil
	f()
	if len(saved) != 6 || saved[0] != 6 || saved[5] != 1 {
		panic(saved)
	}
	if g() != 2 {
		panic("named return")
	}
	if h() != 0 {
		panic("unnamed return")
	}
	wrapped()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	nestedGoto()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	pull()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	otherGo()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
	rec()
	if len(saved) != 2 || saved[0] != 2 || saved[1] != 1 {
		panic(saved)
	}
}
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestNestedGenericTypeString(t *testing.T) {
	src := `package main

import "reflect"

type intish interface{ ~int }

func F[A intish]() {
	type T[B intish] struct{}
	type U[_ any] int
	got := reflect.TypeOf(T[U[int]]{}).String()
	want := "main.T[int;main.U[int;int]·2]"
	if got != want {
		panic(got)
	}
}

func main() { F[int]() }
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestNestedLocalTypeString(t *testing.T) {
	src := `package main

import "reflect"

func local() {
	type U int
	type T[B any] struct{}
	got := reflect.TypeOf(T[U]{}).String()
	want := "main.T[main.U·1]"
	if got != want {
		panic(got)
	}
}

func main() { local() }
`
	if _, err := ixgo.RunFile("main.go", src, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func TestIter(t *testing.T) {
	src := `
package main

import (
	"fmt"
	"iter"
)

// Pairs returns an iterator that yields consecutive pairs from seq.
func Pairs[V any](seq iter.Seq[V]) iter.Seq2[V, V] {
	return func(yield func(V, V) bool) {
		next, stop := iter.Pull(seq)
		defer stop() // ensure stop is called to prevent goroutine leak

		for {
			v1, ok1 := next()
			if !ok1 {
				return
			}
			v2, ok2 := next()
			// if ok2 is false, v2 is the zero value; still yield the last pair
			if !yield(v1, v2) {
				return
			}
			if !ok2 {
				return
			}
		}
	}
}

// Count generates a simple sequence from 1 to n.
func Count(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	// use Pairs to convert Count(5) into paired iteration
	for a, b := range Pairs(Count(5)) {
		fmt.Printf("(%d, %d)\n", a, b)
	}
	// output:
	// (1, 2)
	// (3, 4)
	// (5, 0)  // when odd count, second value is zero value
}
	`
	_, err := ixgo.RunFile("main.go", src, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}
