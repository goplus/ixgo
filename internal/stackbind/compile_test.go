/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package stackbind_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/stackbind"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

func buildSSA(t *testing.T, src string) *ssa.Package {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "stackbind.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, _, err := ssautil.BuildPackage(new(types.Config), fset, types.NewPackage("p", "p"), []*ast.File{file}, ssa.InstantiateGenerics|ssa.SanityCheckFunctions)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

type count int

func resolveType(t types.Type) reflect.Type {
	t = types.Unalias(t)
	switch t := t.(type) {
	case *types.Slice:
		return reflect.SliceOf(resolveType(t.Elem()))
	case *types.Array:
		return reflect.ArrayOf(int(t.Len()), resolveType(t.Elem()))
	case *types.Map:
		return reflect.MapOf(resolveType(t.Key()), resolveType(t.Elem()))
	case *types.Chan:
		dir := reflect.BothDir
		if t.Dir() == types.SendOnly {
			dir = reflect.SendDir
		} else if t.Dir() == types.RecvOnly {
			dir = reflect.RecvDir
		}
		return reflect.ChanOf(dir, resolveType(t.Elem()))
	case *types.Pointer:
		return reflect.PointerTo(resolveType(t.Elem()))
	case *types.Signature:
		var in, out []reflect.Type
		for v := range t.Params().Variables() {
			in = append(in, resolveType(v.Type()))
		}
		for v := range t.Results().Variables() {
			out = append(out, resolveType(v.Type()))
		}
		return reflect.FuncOf(in, out, t.Variadic())
	case *types.Interface:
		return reflect.TypeFor[any]()
	case *types.Named:
		switch t.Obj().Name() {
		case "deferStack":
			return reflect.TypeFor[unsafe.Pointer]()
		case "record":
			return reflect.TypeFor[record]()
		case "method":
			return reflect.TypeFor[interface{ Value(int) int }]()
		}
		if t.Obj().Name() == "count" {
			return reflect.TypeFor[count]()
		}
	case *types.Basic:
		switch t.Kind() {
		case types.Int:
			return reflect.TypeFor[int]()
		case types.Int32:
			return reflect.TypeFor[int32]()
		case types.Uint8:
			return reflect.TypeFor[uint8]()
		case types.UnsafePointer:
			return reflect.TypeFor[unsafe.Pointer]()
		case types.Uint:
			return reflect.TypeFor[uint]()
		case types.Bool:
			return reflect.TypeFor[bool]()
		case types.String, types.UntypedString:
			return reflect.TypeFor[string]()
		}
	}
	panic("missing test type: " + t.String())
}

func TestCompileBodyControlFlow(t *testing.T) {
	pkg := buildSSA(t, `package p

type count int

func Compute(n int, a, b count) (count, int, int) {
	p := new(int)
	*p = 17
	for n > 0 {
		a, b = b, a
		n--
	}
	if a > b {
		*p += 4
	}
	return a, int(b) << uint(1), *p
}
`)
	i := interp.New(interp.Config{CallForPool: 1})
	fn := i.ReserveFunction(3, 3, 0, 0)
	if err := stackbind.CompileBody(fn, pkg.Func("Compute"), stackbind.Options{Type: resolveType}); err != nil {
		t.Fatal(err)
	}
	i.BindEntry("compute", fn)
	for n := 0; n < 6; n++ {
		got, err := i.RunFunc("compute", n, count(2), count(5))
		want := interp.Tuple{count(2), 10, 17}
		if n%2 != 0 {
			want = interp.Tuple{count(5), 4, 21}
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("compute(%d) = %v, %v; want %v", n, got, err, want)
		}
	}
	if len(fn.Metadata.SourcePositions) != len(fn.Instructions) {
		t.Fatal("source locations do not match emitted instructions")
	}
}

func TestCompileBodyCallsAndRecover(t *testing.T) {
	pkg := buildSSA(t, `package p

func host(int) int
func sum(n int) int {
	if n == 0 {
		return 0
	}
	return n + sum(n-1)
}
func Run(cb func(int) int) (r int) {
	defer func() {
		if recover() != nil {
			r += 7
		}
	}()
	r = cb(host(sum(3)))
	panic("expected")
}
`)
	i := interp.New(interp.Config{})
	targets := map[*ssa.Function]*interp.Function{}
	run := pkg.Func("Run")
	for _, src := range []*ssa.Function{run, pkg.Func("sum"), run.AnonFuncs[0]} {
		targets[src] = i.ReserveFunction(src.Signature.Results().Len(), len(src.Params), len(src.FreeVars), 0)
	}
	opts := stackbind.Options{Type: resolveType, Resolve: func(src *ssa.Function) (any, bool) {
		if src.Name() == "host" {
			return reflect.ValueOf(func(n int) int { return n * 2 }), true
		}
		target, ok := targets[src]
		return target, ok
	}}
	for src, fn := range targets {
		if err := stackbind.CompileBody(fn, src, opts); err != nil {
			t.Fatal(err)
		}
	}
	i.BindEntry("run", targets[run])
	if got, err := i.RunFunc("run", func(n int) int { return n + 1 }); got != 20 || err != nil {
		t.Fatalf("run = %v, %v; want 20", got, err)
	}
}

func TestCompileBodyUnresolvedKeepsTarget(t *testing.T) {
	pkg := buildSSA(t, `package p

func Run() { go func() {}() }
`)
	i := interp.New(interp.Config{})
	fn := i.ReserveFunction(0, 0, 0, 0)
	fn.Instructions = []interp.Instruction{interp.RunReturn0}
	i.BindEntry("run", fn)
	err := stackbind.CompileBody(fn, pkg.Func("Run"), stackbind.Options{Type: resolveType})
	if err == nil || !strings.Contains(err.Error(), "unresolved function") {
		t.Fatalf("compile = %v", err)
	}
	if _, err := i.RunFunc("run"); err != nil {
		t.Fatal(err)
	}
}

type record struct{ X int }

func (r record) Value(n int) int { return r.X + n }

// Compile all reachable source functions, including synthesized range yields.
func compileEntry(t *testing.T, pkg *ssa.Package, name string, globals func(*ssa.Global) (any, bool)) *interp.Interp {
	t.Helper()
	i := interp.New(interp.Config{})
	targets := map[*ssa.Function]*interp.Function{}
	opts := stackbind.Options{Type: resolveType, Global: globals}
	opts.Resolve = func(fn *ssa.Function) (any, bool) {
		if target := targets[fn]; target != nil {
			return target, true
		}
		if fn.Blocks == nil {
			return nil, false
		}
		target := i.ReserveFunction(fn.Signature.Results().Len(), len(fn.Params), len(fn.FreeVars), 0)
		targets[fn] = target
		if err := stackbind.CompileBody(target, fn, opts); err != nil {
			t.Fatal(err)
		}
		return target, true
	}
	target, _ := opts.Resolve(pkg.Func(name))
	i.BindEntry(name, target.(*interp.Function))
	return i
}

func TestCompileBodyAggregates(t *testing.T) {
	pkg := buildSSA(t, `package p

type record struct{ X int }
type method interface{ Value(int) int }

var total int

func Run(n int, r record, m method, a any) (int, bool, bool) {
	s := make([]int, n, n+1)
	r.X++
	s[0] = r.X
	p := (*[1]int)(s[:1])
	x := *p
	d := make(map[any]any, n)
	d[nil] = nil
	d[n] = x[0]
	_, present := d[nil]
	_, ok := a.(int)
	for k, v := range d {
		if k != nil {
			total += v.(int)
		}
	}
	for j, ch := range "aé" {
		total += j + int(ch)
	}
	return m.Value(total), present, ok
}
`)
	total := 0
	i := compileEntry(t, pkg, "Run", func(g *ssa.Global) (any, bool) { return &total, g.Name() == "total" })
	got, err := i.RunFunc("Run", 3, record{X: 2}, record{X: 7}, "not int")
	if want := (interp.Tuple{341, true, false}); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Run = %v, %v; want %v", got, err, want)
	}
}

func TestCompileBodyChannels(t *testing.T) {
	pkg := buildSSA(t, `package p

func Run(n int, done chan int) (int, bool, int) {
	ch := make(chan int, 1)
	select {
	case <-ch:
		return -1, false, 0
	default:
	}
	go func(c chan int, v int) { c <- v; close(c); done <- v }(ch, n)
	var first int
	select {
	case first = <-ch:
	}
	zero, ok := <-ch
	return first, ok, zero
}
`)
	i := compileEntry(t, pkg, "Run", nil)
	done := make(chan int, 1)
	got, err := i.RunFunc("Run", 17, done)
	if want := (interp.Tuple{17, false, 0}); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Run = %v, %v; want %v", got, err, want)
	}
	select {
	case n := <-done:
		if n != 17 {
			t.Fatalf("captured %d", n)
		}
	case <-time.After(time.Second):
		t.Fatal("goroutine did not finish")
	}
}

func TestCompileBodyRangeDefers(t *testing.T) {
	pkg := buildSSA(t, `package p

func seq(yield func(int) bool) {
	for i := 1; i <= 3; i++ {
		if !yield(i) {
			break
		}
	}
}
func Run(fail bool) (result int) {
	for x := range seq {
		defer func(n int) {
			recover()
			result = result*10 + n
		}(x)
	}
	if fail {
		panic("recover me")
	}
	return 1
}
`)
	i := compileEntry(t, pkg, "Run", nil)
	for _, tc := range []struct {
		fail bool
		want int
	}{{false, 1321}, {true, 321}} {
		if got, err := i.RunFunc("Run", tc.fail); got != tc.want || err != nil {
			t.Fatalf("Run(%v) = %v, %v; want %d", tc.fail, got, err, tc.want)
		}
	}
}

func TestCompileBodyAggregateFaults(t *testing.T) {
	pkg := buildSSA(t, `package p

type record struct{ X int }

func Run(op int, n uint, s []int, text string, r *record, x any) {
	switch op {
	case 0:
		_ = text[n]
	case 1:
		_ = s[:n]
	case 2:
		_ = (*[1]int)(s)
	case 3:
		_ = r.X
	case 4:
		_ = x.(int)
	}
}
`)
	i := compileEntry(t, pkg, "Run", nil)
	for op, want := range []string{"index out of range", "slice bounds out of range", "cannot convert slice", "nil pointer dereference", "interface conversion"} {
		_, err := i.RunFunc("Run", op, ^uint(0), []int(nil), "a", (*record)(nil), "bad")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("op %d: error = %v; want %q", op, err, want)
		}
	}
}

func TestCompileBodyShortLeafAndCleanup(t *testing.T) {
	pkg := buildSSA(t, `package p
func Add(n int) int { return n + 1 }
func Pointer(p *int) *int { return p }
func Deferred(n int) int { defer func() {}(); return n }
func Loop(n int) int { for n > 0 { n-- }; return n }
`)
	i := interp.New(interp.Config{})
	for _, tc := range []struct {
		name  string
		leaf  bool
		clean bool
	}{
		{"Add", true, true},
		{"Pointer", true, false},
		{"Deferred", false, true},
		{"Loop", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn := i.ReserveFunction(1, 1, 0, 0)
			if err := stackbind.CompileBody(fn, pkg.Func(tc.name), stackbind.Options{
				Type:    resolveType,
				Resolve: func(*ssa.Function) (any, bool) { return reflect.ValueOf(func() {}), true },
			}); err != nil {
				t.Fatal(err)
			}
			if fn.ShortLeaf != tc.leaf || fn.FrameCacheSafe != tc.clean {
				t.Fatalf("ShortLeaf = %v, FrameCacheSafe = %v", fn.ShortLeaf, fn.FrameCacheSafe)
			}
			if tc.name == "Pointer" && (len(fn.ClearRegs) != 1 || fn.ClearRegs[0] != (interp.RegRange{Start: 0, End: 2})) {
				t.Fatalf("pointer cleanup = %v; want both argument and result cleared", fn.ClearRegs)
			}
		})
	}
}

func TestCompileBodyElidedTupleCleanup(t *testing.T) {
	pkg := buildSSA(t, `package p
func Pair(n int) (int, int) {
	if n == 0 { return 1, 2 }
	a, b := Pair(n-1)
	return b, a+b
}
func PointerPair(p *int) (*int, int) { return p, 1 }
func Pointer(p *int) *int { v, _ := PointerPair(p); return v }
`)
	i := interp.New(interp.Config{CallForPool: 0})
	funcs := make(map[*ssa.Function]*interp.Function)
	for _, name := range []string{"Pair", "PointerPair", "Pointer"} {
		ssaFn := pkg.Func(name)
		fn := i.ReserveFunction(ssaFn.Signature.Results().Len(), 1, 0, 0)
		funcs[ssaFn] = fn
		i.BindEntry(name, fn)
	}
	for _, name := range []string{"Pair", "PointerPair", "Pointer"} {
		ssaFn := pkg.Func(name)
		fn := funcs[ssaFn]
		if err := stackbind.CompileBody(fn, ssaFn, stackbind.Options{
			Type: resolveType,
			Resolve: func(target *ssa.Function) (any, bool) {
				f, ok := funcs[target]
				return f, ok
			},
		}); err != nil {
			t.Fatal(err)
		}
		if name == "Pair" {
			if !fn.FrameCacheSafe || fn.CleanupMode != interp.CleanupSkipLocals || len(fn.ClearRegs) != 0 || fn.ChildFrame < 0 {
				t.Fatalf("recursive scalar pair: mode = %v, clear = %v, spare = %d", fn.CleanupMode, fn.ClearRegs, fn.ChildFrame)
			}
		} else if fn.FrameCacheSafe || fn.CleanupMode != interp.CleanupLocals || len(fn.ClearRegs) == 0 {
			t.Fatalf("%s: mode = %v, clear = %v; want pointer cleanup", name, fn.CleanupMode, fn.ClearRegs)
		}
	}
	for range 2 {
		got, err := i.RunFunc("Pair", 3)
		if err != nil || !reflect.DeepEqual(got, interp.Tuple{5, 8}) {
			t.Fatalf("Pair(3) = %v, %v; want (5, 8)", got, err)
		}
		p := new(int)
		if got, err := i.RunFunc("Pointer", p); err != nil || got != p {
			t.Fatalf("Pointer(%p) = %v, %v", p, got, err)
		}
	}
}

func TestCompileBodyShortCallUsesFinalFrameLayout(t *testing.T) {
	pkg := buildSSA(t, `package p
func add(n int) int { return n + 1 }
func pair(n int) (int, int) { return n, n + 1 }
func inspect()
func plain(n int) int { return add(n) }
func withSpare(n int) int {
	x := add(n)
	inspect()
	a, b := pair(x)
	return a + b
}
`)
	i := interp.New(interp.Config{})
	add := i.ReserveFunction(1, 1, 0, 0)
	pair := i.ReserveFunction(2, 1, 0, 0)
	inspected := false
	opts := stackbind.Options{Type: resolveType, Resolve: func(fn *ssa.Function) (any, bool) {
		switch fn.Name() {
		case "add":
			return add, true
		case "pair":
			return pair, true
		case "inspect":
			return reflect.ValueOf(func(fr *interp.Frame) {
				inspected = true
				reg := fr.Function.ChildFrame
				if reg < 0 {
					t.Fatal("later pair call did not reserve a child register")
				}
				if child, ok := fr.Get(reg).(*interp.Frame); !ok || child.Function != add {
					t.Fatal("short call did not return its child to the reserved register")
				}
			}), true
		}
		return nil, false
	}}
	for _, tc := range []struct {
		name string
		fn   *interp.Function
		want int
	}{
		{"add", add, 0},
		{"pair", pair, 0},
		{"plain", i.ReserveFunction(1, 1, 0, 0), 42},
		{"withSpare", i.ReserveFunction(1, 1, 0, 0), 85},
	} {
		if err := stackbind.CompileBody(tc.fn, pkg.Func(tc.name), opts); err != nil {
			t.Fatal(err)
		}
		if tc.want != 0 {
			i.BindEntry(tc.name, tc.fn)
			if got, err := i.RunFunc(tc.name, 41); err != nil || got != tc.want {
				t.Fatalf("%s = %v, %v; want %d", tc.name, got, err, tc.want)
			}
		}
	}
	if !inspected {
		t.Fatal("host inspection did not run")
	}
}

func TestConcreteAssertionRequiresTypeIdentity(t *testing.T) {
	pkg := buildSSA(t, `package p
func Run(x any) bool { _, ok := x.(record); return ok }
type record struct{ X int }
`)
	i := compileEntry(t, pkg, "Run", nil)
	for _, tc := range []struct {
		arg  any
		want bool
	}{
		{record{1}, true}, {struct{ X int }{1}, false}, {nil, false},
	} {
		if got, err := i.RunFunc("Run", tc.arg); got != tc.want || err != nil {
			t.Fatalf("Run(%T) = %v, %v; want %v", tc.arg, got, err, tc.want)
		}
	}
}

func TestAccumulatorMemoAfterArgumentRelease(t *testing.T) {
	pkg := buildSSA(t, `package p; func add(out *int) { *out += 7 }`)
	i := interp.New(interp.Config{})
	fn := i.ReserveFunction(0, 1, 0, 0)
	installed := false
	if err := stackbind.CompileBody(fn, pkg.Func("add"), stackbind.Options{
		Type: resolveType, GC: true, Memo: func(m stackbind.MemoInstaller, _ *ssa.Function) { m.InstallAccumulatorMemo(0, false); installed = true },
	}); err != nil {
		t.Fatal(err)
	}
	if !installed {
		t.Fatal("missing accumulator memo")
	}
	// Release dead SSA registers immediately before executing the return wrapper.
	pc := len(fn.Instructions) - 1
	ret := fn.Instructions[pc]
	fn.Instructions[pc] = func(fr *interp.Frame) {
		fr.Release()
		if fr.Get(0) != nil {
			t.Error("output slot still live at return")
		}
		ret(fr)
	}
	i.BindEntry("add", fn)
	var out int
	if _, err := i.RunFunc("add", &out); err != nil || out != 7 {
		t.Fatalf("out=%d, err=%v", out, err)
	}
}
