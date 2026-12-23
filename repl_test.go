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

package ixgo_test

import (
	"fmt"
	"go/constant"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg/fmt"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/runtime"
)

func TestReplExpr(t *testing.T) {
	ctx := ixgo.NewContext(0)
	repl := ixgo.NewRepl(ctx)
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

func TestReplCallResults(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	for _, tc := range []struct{ input, want string }{
		{`func one() int { return 42 }`, `[]`},
		{`func pair() (int, string) { return 42, "ok" }`, `[]`},
		{`func emptyInterface() interface{} { return nil }`, `[]`},
		{`emptyInterface()`, `[<nil> interface {}]`},
		{`one()`, `[42 int]`},
		{`pair()`, `[42 int ok string]`},
		{`n, word := pair()`, `[]`},
		{`n`, `[42 int]`},
		{`word`, `[ok string]`},
	} {
		_, values, err := r.Eval(tc.input)
		if got := fmt.Sprint(values); err != nil || got != tc.want {
			t.Fatalf("Eval(%q) = %s, %v; want %s", tc.input, got, err, tc.want)
		}
	}
}

func TestReplCompilerSymbol(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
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
	r := ixgo.NewRepl(ctx)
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

func TestReplInspectImportedTypeAliases(t *testing.T) {
	ctx := ixgo.NewContext(0)
	if err := ctx.AddImportFile("example.org/repltypes", "types.go", `package repltypes
import "unsafe"
type Base int
type Named int
type Int = int
type Bool = bool
type Int8 = int8
type Int16 = int16
type Int32 = int32
type Int64 = int64
type Uint = uint
type Uint8 = uint8
type Uint16 = uint16
type Uint32 = uint32
type Uint64 = uint64
type Uintptr = uintptr
type Float32 = float32
type Float64 = float64
type Complex64 = complex64
type Complex128 = complex128
type String = string
type Slice = []Named
type Array = [2]Named
type Map = map[string]Named
type Ptr = *Named
type Chan = chan Named
type Send = chan<- Named
type Recv = <-chan Named
type Any = any
type Unsafe = unsafe.Pointer
type Box[T any] struct{ Value T }
type IntBox = Box[int]
func Generic[T any](v T) T { return v }
`); err != nil {
		t.Fatal(err)
	}
	r := ixgo.NewRepl(ctx)
	if _, _, err := r.Eval(`import "example.org/repltypes"`); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`type Main int`, `type MainOuter struct{ N Main }`} {
		if _, _, err := r.Eval(src); err != nil {
			t.Fatalf("Eval(%q): %v", src, err)
		}
	}
	for _, tc := range []struct{ key, want string }{
		{"repltypes.Base", "repltypes.Base"},
		{"repltypes.Named", "repltypes.Named"},
		{"repltypes.Int", "int"},
		{"repltypes.Bool", "bool"},
		{"repltypes.Int8", "int8"},
		{"repltypes.Int16", "int16"},
		{"repltypes.Int32", "int32"},
		{"repltypes.Int64", "int64"},
		{"repltypes.Uint", "uint"},
		{"repltypes.Uint8", "uint8"},
		{"repltypes.Uint16", "uint16"},
		{"repltypes.Uint32", "uint32"},
		{"repltypes.Uint64", "uint64"},
		{"repltypes.Uintptr", "uintptr"},
		{"repltypes.Float32", "float32"},
		{"repltypes.Float64", "float64"},
		{"repltypes.Complex64", "complex64"},
		{"repltypes.Complex128", "complex128"},
		{"repltypes.String", "string"},
		{"repltypes.Slice", "[]repltypes.Named"},
		{"repltypes.Array", "[2]repltypes.Named"},
		{"repltypes.Map", "map[string]repltypes.Named"},
		{"repltypes.Ptr", "*repltypes.Named"},
		{"repltypes.Chan", "chan repltypes.Named"},
		{"repltypes.Send", "chan<- repltypes.Named"},
		{"repltypes.Recv", "<-chan repltypes.Named"},
		{"repltypes.Any", "interface {}"},
		{"repltypes.Unsafe", "unsafe.Pointer"},
		{"repltypes.IntBox", "repltypes.Box[int]"},
	} {
		_, v, ok := r.InspectSymbol(tc.key)
		if !ok {
			t.Errorf("InspectSymbol(%q) missing", tc.key)
			continue
		}
		rt, ok := v.(reflect.Type)
		if !ok || rt.String() != tc.want {
			t.Errorf("InspectSymbol(%q) = %v, want %s", tc.key, v, tc.want)
		}
	}
	if _, v, ok := r.InspectSymbol("repltypes.Generic"); ok || v != nil {
		t.Errorf("InspectSymbol(repltypes.Generic) = %v, %t; want source only", v, ok)
	}
}

func TestReplRuntimeVersionThenLogPrintln(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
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
	repl := ixgo.NewRepl(ixgo.NewContext(0))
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ixgo.NewContext(0))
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
	repl := ixgo.NewRepl(ixgo.NewContext(0))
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
	repl := ixgo.NewRepl(ixgo.NewContext(0))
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	repl := ixgo.NewRepl(ctx)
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
	r := ixgo.NewRepl(ctx)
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

func TestReplInitAfterDeclaration(t *testing.T) {
	checkReplInitAfterDeclaration(t, 0)
}

func checkReplInitAfterDeclaration(t *testing.T, mode ixgo.Mode) {
	t.Helper()
	r := ixgo.NewRepl(ixgo.NewContext(mode))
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

func TestReplInitFailure(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	if _, _, err := r.Eval(`var count = 1`); err != nil {
		t.Fatal(err)
	}
	previous := r.Interp()
	if _, _, err := r.Eval(`func init() { count++; panic("failed init") }`); err == nil || !strings.Contains(err.Error(), "failed init") {
		t.Fatalf("Eval(init) error = %v", err)
	}
	if r.Interp() != previous {
		t.Fatal("failed init replaced the interpreter")
	}
	if _, _, err := r.Eval(`func init() { count++ }`); err != nil {
		t.Fatal(err)
	}
	if _, got, err := r.Eval(`count`); err != nil || fmt.Sprint(got) != "[3 int]" {
		t.Fatalf("Eval(count) = %v, %v; want [3 int]", got, err)
	}
}

func TestReplReservedNames(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	for _, name := range []string{"__ixgo_repl_init_boundary__", "__ixgo_repl_used__", "__ixgo_repl_eval__"} {
		if _, _, err := r.Eval("var " + name + " int"); err == nil || !strings.Contains(err.Error(), name+" is reserved by the REPL") {
			t.Fatalf("Eval(declaring %s) error = %v", name, err)
		}
		if _, got, err := r.Eval(fmt.Sprintf("%q", name)); err != nil || len(got) != 1 || got[0].Value != name {
			t.Fatalf("Eval(string containing %s) = %v, %v", name, got, err)
		}
	}
}

func TestReplEvalModeDisabled(t *testing.T) {
	ctx := ixgo.NewContext(0)
	r := ixgo.NewRepl(ctx)
	if _, _, err := r.Eval("var value = 42"); err != nil {
		t.Fatal(err)
	}
	ctx.SetEvalMode(false)
	if _, _, err := r.Eval("value"); err == nil || !strings.Contains(err.Error(), "requires eval mode") {
		t.Fatalf("Eval with mode disabled error = %v", err)
	}
	ctx.SetEvalMode(true)
	if _, got, err := r.Eval("value"); err != nil || fmt.Sprint(got) != "[42 int]" {
		t.Fatalf("Eval after enabling mode = %v, %v", got, err)
	}
}

func TestReplBackgroundResults(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	for _, src := range []string{
		`func result() int { return 99 }`,
		`func workers() int {
			start := make(chan struct{})
			done := make(chan struct{}, 2)
			for i := 0; i < 2; i++ {
				go func() {
					<-start
					for j := 0; j < 100; j++ { result() }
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

func TestReplIndependentResults(t *testing.T) {
	first := ixgo.NewRepl(ixgo.NewContext(0))
	second := ixgo.NewRepl(ixgo.NewContext(0))
	for _, tc := range []struct {
		r           *ixgo.Repl
		input, want string
	}{
		{first, `var value = 41`, `[]`},
		{second, `var value = 42`, `[]`},
		{first, `value`, `[41 int]`},
		{second, `value`, `[42 int]`},
	} {
		if _, got, err := tc.r.Eval(tc.input); err != nil || fmt.Sprint(got) != tc.want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", tc.input, got, err, tc.want)
		}
	}
}

func TestReplResumeWithTrackingChanges(t *testing.T) {
	ctx := ixgo.NewContext(0)
	r := ixgo.NewRepl(ctx)
	check := func(source, want string) {
		t.Helper()
		if _, got, err := r.Eval(source); err != nil || fmt.Sprint(got) != want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", source, got, err, want)
		}
	}
	check(`local := 40`, `[]`)
	check(`var global = 2`, `[]`)
	tracker := ixgo.NewExecutionTracker(nil)
	defer tracker.Close()
	ctx.SetExecutionTracker(tracker)
	check(`local + global`, `[42 int]`)
	check(`local++`, `[]`)
	ctx.SetExecutionTracker(nil)
	check(`local + global`, `[43 int]`)
}

func TestNewReplEvaluatesExpression(t *testing.T) {
	r := ixgo.NewRepl(ixgo.NewContext(0))
	if _, values, err := r.Eval("1 + 2"); err != nil || len(values) != 1 || values[0].Value != 3 {
		t.Fatalf("Eval = %#v, %v", values, err)
	}
}

// Each revision compiles a fresh SSA package. Previously captured pointers,
// closures and host effects still belong to the same live session.
func TestNewReplResumesOnce(t *testing.T) {
	ctx := ixgo.NewContext(0)
	calls := 0
	ctx.RegisterExternal("main.next", func() int { calls++; return calls })
	r := ixgo.NewRepl(ctx)
	for _, step := range []struct{ src, want string }{
		{"func next() int", "[]"}, {"var g = next()", "[]"}, {"a := next()", "[]"}, {"p := &a", "[]"}, {"f := func() int { *p++; return g + a }", "[]"}, {"f()", "[4 int]"}, {"a", "[3 int]"}, {"a == *p", "[true bool]"},
	} {
		_, values, err := r.Eval(step.src)
		if err != nil || fmt.Sprint(values) != step.want {
			t.Fatalf("Eval(%q) = %v, %v; want %s", step.src, values, err, step.want)
		}
	}
	if calls != 2 {
		t.Fatalf("next called %d times, want 2", calls)
	}
	last := r.Interp()
	source := r.Source()
	if _, _, err := r.Eval("bad := missing"); err == nil {
		t.Fatal("invalid declaration accepted")
	}
	if r.Interp() != last || r.Source() != source {
		t.Fatal("failed revision replaced session")
	}
}
