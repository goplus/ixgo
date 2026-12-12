/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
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

package session_test

import (
	"fmt"
	"go/constant"
	"go/token"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/runtime"
	"github.com/goplus/ixgo/repl/session"
)

func TestReplExpr(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`a := 1`,
		`b := 2`,
		`a+b`,
	}
	result := []string{
		`[]`,
		`[]`,
		`[3 int]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplCompilerSymbol(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	if r.Compiler() != nil {
		t.Fatal("unexpected compiler before first evaluation")
	}
	for _, expr := range []string{"var N = 2", "N += 3"} {
		if _, _, err := r.Eval(expr); err != nil {
			t.Fatal(err)
		}
	}
	m, v, ok := r.InspectSymbol("N")
	if !ok || m != r.Compiler().MainPkg().Members["N"] || *v.(*int) != 5 {
		t.Fatalf("InspectSymbol(N) = %v, %v, %v", m, v, ok)
	}
}

func TestReplInspectLocalAndImportedSymbols(t *testing.T) {
	ctx := ixgo.NewContext(0)
	const path = "example.com/inspect"
	if err := ctx.AddImportFile(path, "inspect.go", `package inspect
const Answer = 42
var Counter = 7
type Number int
func Double(n int) int { return 2 * n }
func Host(n int) int
`); err != nil {
		t.Fatal(err)
	}
	ctx.RegisterExternal(path+".Host", func(n int) int { return n + 1 })
	r := session.New(ctx)
	assertMissing := func(key string) {
		t.Helper()
		if m, v, ok := r.InspectSymbol(key); m != nil || v != nil || ok {
			t.Fatalf("InspectSymbol(%q) = %v, %v, %t; want missing", key, m, v, ok)
		}
	}
	assertMissing("Local")
	for _, src := range []string{`import "example.com/inspect"`, `const Local = 42`, `type Number = int`, `func Double(n int) int { return 2*n }`, `func Identity[T any](x T) T { return x }`} {
		if _, _, err := r.Eval(src); err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
	}
	assertMissing("inspect.Missing")
	for _, tc := range []struct {
		key  string
		want any
	}{
		{"Local", int64(42)}, {path + ".Answer", int64(42)},
		{"Number", "int"}, {"inspect.Number", "inspect.Number"},
		{"Double", 42}, {"inspect.Double", 42}, {"inspect.Host", 22},
		{"inspect.Counter", 7},
	} {
		m, v, ok := r.InspectSymbol(tc.key)
		if !ok || m == nil {
			t.Errorf("InspectSymbol(%q) = %v, %v, %t", tc.key, m, v, ok)
			continue
		}
		switch x := v.(type) {
		case constant.Value:
			v = constant.Val(x)
		case reflect.Type:
			v = x.String()
		case func(int) int:
			v = x(21)
		case *int:
			v = *x
		}
		if !reflect.DeepEqual(v, tc.want) {
			t.Errorf("InspectSymbol(%q) value = %v; want %v", tc.key, v, tc.want)
		}
	}
	// Host remains a source declaration after its external binding is removed.
	ctx.RegisterExternal(path+".Host", nil)
	for _, key := range []string{"Identity", "inspect.Host"} {
		if m, v, ok := r.InspectSymbol(key); m == nil || v != nil || ok {
			t.Errorf("InspectSymbol(%q) = %v, %v, %t; want source only", key, m, v, ok)
		}
	}
}

func TestReplRuntimeVersionThenLogPrintln(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	for _, expr := range []string{
		`a := 100`,
		`import "runtime"`,
		`import ("fmt";"runtime")`,
		`fmt.Println(runtime.Version())`,
		`import "log"`,
		`log.Println("hello")`,
		`import stdlog "log"`,
		`stdlog.Println("world")`,
	} {
		if _, _, err := r.Eval(expr); err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
	}
}

func TestReplImportPreservesMainGlobals(t *testing.T) {
	repl := session.New(ixgo.NewContext(0))
	list := []string{
		`var a = 1`,
		`import "runtime"`,
		`var b = 2`,
		`import "log"`,
		`var c = 3`,
		`a`,
		`b`,
		`c`,
	}
	result := []string{
		`[]`,
		`[]`,
		`[]`,
		`[]`,
		`[]`,
		`[1 int]`,
		`[2 int]`,
		`[3 int]`,
	}
	for i, expr := range list {
		_, got, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(got) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, got, repl.Source())
		}
	}
}

func TestReplImports(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`a := 1`,
		`b := 2`,
		`import ("fmt"; "runtime")`,
		`c := fmt.Sprintf("%v-%v",a,b)`,
		`c`,
	}
	result := []string{
		`[]`,
		`[]`,
		`[]`,
		`[]`,
		`[1-2 string]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplBlankImportThenNamedImport(t *testing.T) {
	repl := session.New(ixgo.NewContext(0))
	list := []string{
		`import _ "fmt"`,
		`import fmt "fmt"`,
		`fmt.Sprintf("%v", 100)`,
	}
	result := []string{
		`[]`,
		`[]`,
		`[100 string]`,
	}
	for i, expr := range list {
		_, got, err := repl.Eval(expr)
		if err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
		if fmt.Sprint(got) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, got, repl.Source())
		}
	}
}

func TestReplImportRunsPackageInit(t *testing.T) {
	ixgo.RegisterPackage(&ixgo.Package{
		Name:   "replinit",
		Path:   "test/replinit",
		Source: "package replinit\nconst C = 7\ntype T int\nfunc Add(n int) int { return Value+n }\nvar Value = 0\nfunc init() { Value = 42 }\n",
	})
	repl := session.New(ixgo.NewContext(0))
	for _, expr := range []string{
		`import "test/replinit"`,
		`replinit.Value`,
	} {
		_, got, err := repl.Eval(expr)
		if err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
		if expr != `replinit.Value` && fmt.Sprint(got) != `[]` {
			t.Fatalf("expr:%v dump:%v", expr, got)
		}
		if expr == `replinit.Value` && fmt.Sprint(got) != `[42 int]` {
			t.Fatalf("expr:%v dump:%v", expr, got)
		}
	}
	for _, key := range []string{"replinit.Value", "test/replinit.Value"} {
		_, addr, ok := repl.InspectSymbol(key)
		if !ok || *addr.(*int) != 42 {
			t.Fatalf("InspectSymbol(%q) = %v, %v", key, addr, ok)
		}
	}
	if _, v, ok := repl.InspectSymbol("replinit.Add"); !ok || v.(func(int) int)(1) != 43 {
		t.Fatalf("InspectSymbol(replinit.Add) = %v, %v", v, ok)
	}
	if _, v, ok := repl.InspectSymbol("replinit.C"); !ok || constant.Val(v.(constant.Value)) != int64(7) {
		t.Fatalf("InspectSymbol(replinit.C) = %v, %v", v, ok)
	}
	if _, v, ok := repl.InspectSymbol("replinit.T"); !ok || v.(reflect.Type).Kind() != reflect.Int {
		t.Fatalf("InspectSymbol(replinit.T) = %v, %v", v, ok)
	}
}

func TestReplInvalidImportDoesNotPoisonState(t *testing.T) {
	repl := session.New(ixgo.NewContext(0))
	if _, _, err := repl.Eval(`import "test/repl-import-does-not-exist"`); err == nil {
		t.Fatal("expected invalid import to fail")
	}
	if _, _, err := repl.Eval(`value := 42`); err != nil {
		t.Fatalf("Eval after invalid import: %v", err)
	}
	_, got, err := repl.Eval(`value`)
	if err != nil {
		t.Fatalf("Eval value after invalid import: %v", err)
	}
	if fmt.Sprint(got) != `[42 int]` {
		t.Fatalf("value after invalid import: got %v", got)
	}
}

func TestReplClosure(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`a := 1`,
		`b := 2`,
		`fn := func() int { return a }`,
		`d := fn()+b`,
		`d`,
	}
	result := []string{
		`[]`,
		`[]`,
		`[]`,
		`[]`,
		`[3 int]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if result[i] == "-" {
			continue
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplVar(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`a := 1`,
		`b := 2`,
		`var c = 100`,
		`fn := func() int { return a+c }`,
		`d := fn()+b`,
		`d`,
		`c`,
	}
	result := []string{
		`[]`,
		`[]`,
		`[]`,
		`[]`,
		`[]`,
		`[103 int]`,
		`[100 int]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if result[i] == "-" {
			continue
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplType(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`type T struct {
	X int
	Y int
}`,
		`v1 := &T{10,20}`,
		`import "fmt"`,
		`v1`,
		`func (t *T) String() string {
	return fmt.Sprintf("%v-%v",t.X,t.Y)
}`,
		`v2 := &T{10,20}`,
		`v2`,
	}
	result := []string{
		`-`,
		`-`,
		`-`,
		`[&{10 20} *main.T]`,
		`-`,
		`-`,
		`[10-20 *main.T]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if result[i] == "-" {
			continue
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplFunc(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`a := "hello"`,
		`import "fmt"`,
		`a`,
		`fmt.Println(a)`,
		`s := fmt.Sprint(a)`,
		`s`,
		`fmt.Println(s)`,
	}
	result := []string{
		`[]`,
		`-`,
		`[hello string]`,
		`[6 int <nil> error]`,
		`-`,
		`[hello string]`,
		`[6 int <nil> error]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if result[i] == "-" {
			continue
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplTok(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`a := "hello"`,
		`import "fmt"`,
		`var c int`,
		`const d = 100`,
		`func test(v int) {}`,
		`fmt.Println(a)`,
		`type T int`,
	}
	toks := []token.Token{
		token.IDENT,
		token.IMPORT,
		token.VAR,
		token.CONST,
		token.FUNC,
		token.IDENT,
		token.TYPE,
	}
	for i, expr := range list {
		tok, _, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if tok != toks[i] {
			t.Fatalf("expr:%v token:%v", expr, tok)
		}
	}
}

func TestReplInit(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`var i int = 10`,
		`var j int = 20`,
		`func init() { i++ }`,
		`func init() { j++ }`,
		`var c int`,
		`i`,
		`j`,
	}
	result := []string{
		`-`,
		`-`,
		`-`,
		`-`,
		`-`,
		`[11 int]`,
		`[21 int]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if result[i] == "-" {
			continue
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplFunLit(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`var a int`,
		`func(x int){ a = x }(100)`,
		`a`,
	}
	result := []string{
		`-`,
		`-`,
		`[100 int]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if result[i] == "-" {
			continue
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplFor(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`import "fmt"`,
		`for i := 0; i < 3; i++ { fmt.Println(i) }`,
		`fmt.Println(100)`,
	}
	for _, expr := range list {
		_, _, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestReplIf(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`import "fmt"`,
		`a := 2`,
		`if a == 1 { fmt.Println(1) } else { fmt.Println(a) }`,
		`fmt.Println(100)`,
	}
	for _, expr := range list {
		_, _, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestReplSwitch(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`import "fmt"`,
		`a := 2`,
		`switch a {
		case 1: 
			if a == 1 { fmt.Println(1) }
		default: 
			fmt.Println(a)
		}`,
		`fmt.Println(100)`,
	}
	for _, expr := range list {
		_, _, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestReplSelect(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`import "fmt"`,
		`a := 1`,
		`ch := make(chan int)`,
		`select {
		case ch <- 1:
			if a == 1 { fmt.Println(1) }
			fmt.Println(1)
		default:
			fmt.Println(ch)
		}`,
		`fmt.Println(100)`,
	}
	for _, expr := range list {
		_, _, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestReplLiteral(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := session.New(ctx)
	list := []string{
		`100`,
		`100.0*200`,
		`(100*200)`,
		`map[int]string{1:"100"}`,
		`1e100<<2`,
		`+100*2`,
		`-100/2`,
		`^100`,
		`"hello"+"world"`,
	}
	result := []string{
		`[100 int]`,
		`[20000 float64]`,
		`[20000 int]`,
		`[map[1:100] map[int]string]`,
		`[40000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000 untyped int]`,
		`[200 int]`,
		`[-50 int]`,
		`[-101 int]`,
		`[helloworld string]`,
	}
	for i, expr := range list {
		_, v, err := repl.Eval(expr)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(v) != result[i] {
			t.Fatalf("expr:%v dump:%v src:%v", expr, v, repl.Source())
		}
	}
}

func TestReplInspectGenericType(t *testing.T) {
	ctx := ixgo.NewContext(0)
	if err := ctx.AddImportFile("example.com/boxes", "boxes.go", `package boxes; type Box[T any] struct{ Value T }`); err != nil {
		t.Fatal(err)
	}
	r := session.New(ctx)
	for _, src := range []string{`import "example.com/boxes"`, `type Box[T any] struct{ Value T }`, `type Alias[T any] = Box[T]`, `type IntBox = Box[int]`} {
		if _, _, err := r.Eval(src); err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
	}
	for _, key := range []string{"Box", "Alias", "boxes.Box"} {
		if m, v, ok := r.InspectSymbol(key); m == nil || v != nil || ok {
			t.Fatalf("InspectSymbol(%q) = %v, %v, %t", key, m, v, ok)
		}
	}
	if typ, ok := r.Interp().GetSymbol("Box"); typ != nil || ok {
		t.Fatalf("GetSymbol(Box) = %v, %t", typ, ok)
	}
	if _, v, ok := r.InspectSymbol("IntBox"); !ok || v.(reflect.Type).Field(0).Type.Kind() != reflect.Int {
		t.Fatalf("InspectSymbol(IntBox) = %v, %t", v, ok)
	}
	if _, _, err := r.Eval(`var n = IntBox{Value: 42}.Value`); err != nil {
		t.Fatal(err)
	}
}

func TestReplAPI(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	r.SetFileName("repl.go")
	if _, _, err := r.Eval("1+2"); err != nil {
		t.Fatal(err)
	}
	if r.Interp() == nil {
		t.Fatal("Interp")
	}
	if r.Source() == "" {
		t.Fatal("Source")
	}
	_ = (&session.Eval{Value: constant.MakeFloat64(1.5), Type: reflect.TypeOf(float64(0))}).String()
	_ = (&session.Eval{Value: constant.MakeInt64(1), Type: reflect.TypeOf(0)}).String()
}

func TestReplKeepsImportedFunctionBindings(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.SupportMultipleInterp)
	if err := ctx.AddImportFile("example.com/repllib", "lib.go", `package repllib
var n = 40
func Add(x int) int { return n+x }
`); err != nil {
		t.Fatal(err)
	}
	r := session.New(ctx)
	for _, expr := range []string{`import "example.com/repllib"`, `var result = repllib.Add(2)`} {
		if _, _, err := r.Eval(expr); err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
		m, v, ok := r.InspectSymbol("repllib.Add")
		fn, isFunc := v.(func(int) int)
		if !ok || !isFunc || fn(2) != 42 {
			t.Fatalf("InspectSymbol after %q = %v, %T, %t", expr, m, v, ok)
		}
	}
}

// The tracker can deliver callbacks from different goroutines. Keep the latest
// sequence per goroutine, including clears, when checking visible positions.
type replExecutionRecorder struct {
	mu     sync.Mutex
	events []ixgo.ExecutionPosition
	active map[uint64]token.Position
	last   map[uint64]uint64
	errors []string
}

func (r *replExecutionRecorder) record(e ixgo.ExecutionPosition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e.Sequence <= r.last[e.GoroutineID] {
		return
	}
	r.last[e.GoroutineID] = e.Sequence
	if e.GoroutineID == 0 {
		r.errors = append(r.errors, "event has no goroutine ID")
	}
	if e.Clear {
		delete(r.active, e.GoroutineID)
	} else {
		if !e.Position.IsValid() {
			r.errors = append(r.errors, "position event is invalid")
		}
		if prev, ok := r.active[e.GoroutineID]; ok && prev.Filename == e.Position.Filename && prev.Line == e.Position.Line {
			r.errors = append(r.errors, "consecutive notifications for the same source line")
		}
		r.active[e.GoroutineID] = e.Position
	}
	r.events = append(r.events, e)
}

func (r *replExecutionRecorder) snapshot() []ixgo.ExecutionPosition {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events)
}

func (r *replExecutionRecorder) check(t *testing.T) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, err := range r.errors {
		t.Error(err)
	}
	r.errors = nil
	if len(r.active) != 0 {
		t.Errorf("positions remain after evaluation: %v", r.active)
	}
}

func TestExecutionTrackerReplPreservesValues(t *testing.T) {
	for _, mode := range []ixgo.Mode{0, ixgo.EnableCachedReg} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			ctx := ixgo.NewContext(mode)
			recorder := &replExecutionRecorder{active: make(map[uint64]token.Position), last: make(map[uint64]uint64)}
			tracker := ixgo.NewExecutionTracker(recorder.record)
			t.Cleanup(tracker.Close)
			repl := session.New(ctx)
			repl.SetFileName("execution_repl.go")
			for _, step := range []struct {
				source       string
				want         string
				wantPosition bool
				disabled     bool
			}{
				{`a := 1`, `[]`, true, false},
				{`b := 2`, `[]`, true, false},
				{`a+b`, `[3 int]`, true, false},
				{`func add(n int) int { return n + 10 }`, `[]`, false, false},
				{`add(a+b)`, `[13 int]`, true, false},
				{`a += 4`, `[]`, true, false},
				{`add(a+b)`, `[17 int]`, true, false},
				{`a += 1`, `[]`, false, true},
				{`add(a+b)`, `[18 int]`, false, true},
				{`b += 1`, `[]`, true, false},
				{`add(a+b)`, `[19 int]`, true, false},
			} {
				// Eval recompiles; the tracker keeps one sequence across interpreters.
				if step.disabled {
					ctx.SetExecutionTracker(nil)
				} else {
					ctx.SetExecutionTracker(tracker)
				}
				before := len(recorder.snapshot())
				_, values, err := repl.Eval(step.source)
				if err != nil {
					t.Fatalf("Eval(%q): %v", step.source, err)
				}
				if got := fmt.Sprint(values); got != step.want {
					t.Fatalf("Eval(%q) = %s, want %s", step.source, got, step.want)
				}
				events := recorder.snapshot()[before:]
				if step.disabled && len(events) != 0 {
					t.Errorf("Eval(%q) emitted events while tracking was disabled: %v", step.source, events)
				}
				if step.wantPosition && len(events) < 2 {
					t.Errorf("Eval(%q) emitted no position/clear pair: %v", step.source, events)
				}
				if len(events) > 0 && !events[len(events)-1].Clear {
					t.Errorf("Eval(%q) left its final position visible: %v", step.source, events)
				}
				recorder.check(t)
			}
		})
	}
}

func TestReplSessionsKeepSeparateResults(t *testing.T) {
	first := session.New(ixgo.NewContext(ixgo.SupportMultipleInterp))
	second := session.New(ixgo.NewContext(ixgo.SupportMultipleInterp))
	for _, step := range []struct {
		r            *session.Repl
		source, want string
	}{
		{first, `n := 40`, `[]`},
		{second, `n := 10`, `[]`},
		{first, `n + 2`, `[42 int]`},
		{second, `n + 3`, `[13 int]`},
		{first, `func pair() (int, string) { return 42, "ok" }`, `[]`},
		{first, `pair()`, `[42 int ok string]`},
		{first, `a, b := pair()`, `[]`},
		{first, `a`, `[42 int]`},
		{first, `b`, `[ok string]`},
	} {
		_, got, err := step.r.Eval(step.source)
		if err != nil || fmt.Sprint(got) != step.want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", step.source, got, err, step.want)
		}
	}
}

func TestReplPreservesGlobalStorage(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	for _, expr := range []string{`var N = 1`, `p := &N`, `read := func() int { return *p }`} {
		if _, _, err := r.Eval(expr); err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
	}
	addr, ok := r.Interp().GetSymbol("N")
	if !ok {
		t.Fatal("missing global N")
	}
	*addr.(*int) = 42
	for _, expr := range []string{`read()`, `N`} {
		if _, got, err := r.Eval(expr); err != nil || fmt.Sprint(got) != "[42 int]" {
			t.Fatalf("Eval(%q) = %v, %v; want [42 int]", expr, got, err)
		}
	}
	if current, _ := r.Interp().GetSymbol("N"); current != addr {
		t.Fatal("evaluation replaced the global storage address")
	}
}

func TestReplInitFailureKeepsSessionUsable(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	for _, src := range []string{
		`var bad = func() int { panic("initializer failed") }()`,
		`func init() { panic("initializer failed") }`,
	} {
		if _, _, err := r.Eval(src); err == nil || !strings.Contains(err.Error(), "initializer failed") {
			t.Fatalf("Eval(%q): got %v, want initializer error", src, err)
		}
		if r.Interp() != nil {
			t.Fatal("failed evaluation installed a new interpreter")
		}
	}
	for _, src := range []string{`var count = 2`, `func init() { count += 40 }`} {
		if _, _, err := r.Eval(src); err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
	}
	previous := r.Interp()
	for _, src := range []string{
		`var next = func() int { panic("initializer failed") }()`,
		`func init() { count++; panic("initializer failed") }`,
	} {
		if _, _, err := r.Eval(src); err == nil || !strings.Contains(err.Error(), "initializer failed") {
			t.Fatalf("Eval(%q): got %v, want initializer error", src, err)
		}
		if r.Interp() != previous {
			t.Fatal("failed evaluation replaced the previous interpreter")
		}
	}
	if _, _, err := r.Eval(`var next = count`); err != nil {
		t.Fatal(err)
	}
	if _, got, err := r.Eval(`next`); err != nil || fmt.Sprint(got) != "[43 int]" {
		t.Fatalf("Eval(next) = %v, %v; want [43 int]", got, err)
	}
	if _, _, err := r.Eval(`func init() { count++ }`); err != nil {
		t.Fatal(err)
	}
	if _, got, err := r.Eval(`count`); err != nil || fmt.Sprint(got) != "[44 int]" {
		t.Fatalf("Eval(count) = %v, %v; want [44 int]", got, err)
	}
}

func TestReplInitAfterDeclaration(t *testing.T) {
	checkReplInitAfterDeclaration(t, 0)
}

func checkReplInitAfterDeclaration(t *testing.T, mode ixgo.Mode) {
	t.Helper()
	r := session.New(ixgo.NewContext(mode))
	for _, tc := range []struct{ source, want string }{
		{`var calls int`, `[]`},
		{`func next() int { calls++; return 40 + calls }`, `[]`},
		{`var first = next()`, `[]`},
		{`var initCalls int`, `[]`},
		{`func init() { initCalls++ }`, `[]`},
		{`var a = 1`, `[]`},
		{`var b = next()`, `[]`},
		{`var c = (a == 1 && b == 42) || false`, `[]`},
		{`first`, `[41 int]`},
		{`a`, `[1 int]`},
		{`b`, `[42 int]`},
		{`c`, `[true bool]`},
		{`calls`, `[2 int]`},
		{`initCalls`, `[1 int]`},
	} {
		if _, got, err := r.Eval(tc.source); err != nil || fmt.Sprint(got) != tc.want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", tc.source, got, err, tc.want)
		}
	}
}

func TestReplBackgroundResults(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	for _, src := range []string{
		`func result() int { return 99 }`,
		`func workers() int {
			start := make(chan struct{})
			done := make(chan struct{}, 2)
			for i := 0; i < 2; i++ {
				go func() {
					<-start
					for j := 0; j < 100; j++ { result(); __ixgo_repl_eval__(99) }
					done <- struct{}{}
				}()
			}
			close(start)
			<-done
			<-done
			return 42
		}`,
	} {
		if _, _, err := r.Eval(src); err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
	}
	// A consumed return value produces no foreground result. Background
	// results must not appear in its place.
	if _, got, err := r.Eval(`n := workers()`); err != nil || len(got) != 0 {
		t.Fatalf("Eval(n := workers()) = %v, %v; want no results", got, err)
	}
	if _, got, err := r.Eval(`n`); err != nil || fmt.Sprint(got) != "[42 int]" {
		t.Fatalf("Eval(n) = %v, %v; want [42 int]", got, err)
	}
}

func TestReplReservedInitBoundary(t *testing.T) {
	r := session.New(ixgo.NewContext(0))
	for _, src := range []string{
		`func __ixgo_repl_init_boundary__() int { return 1 }`,
		`var _ = __ixgo_repl_init_boundary__()`,
	} {
		if _, _, err := r.Eval(src); err == nil || !strings.Contains(err.Error(), "reserved by the REPL") {
			t.Fatalf("Eval(%q) = %v; want reserved identifier error", src, err)
		}
	}
	if _, got, err := r.Eval(`"__ixgo_repl_init_boundary__"`); err != nil || len(got) != 1 {
		t.Fatalf("evaluating a string containing the reserved identifier: %v, %v", got, err)
	}
}
