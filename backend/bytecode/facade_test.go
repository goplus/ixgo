package bytecode_test

import (
	"bytes"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/pkg/strings"
	"github.com/goplus/ixgo/reg"
	"golang.org/x/tools/go/ssa"
)

func TestBytecodeFacade(t *testing.T) {
	ctx := ixgo.NewContext(0)
	i, err := ctx.LoadInterp("main.go", `package main
func answer() int { return 42 }
func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := i.RunFunc("answer"); err != nil || v != 42 {
		t.Fatalf("answer = %v, %v", v, err)
	}
}

type overloadMetadata struct{}

func (m overloadMetadata) Underlying() types.Type { return m }
func (overloadMetadata) String() string           { return "overload metadata" }

func addOverloadMethod(recv *types.Named, name string) {
	pkg := recv.Obj().Pkg()
	// The synthetic interface method carries a non-Go type as its receiver.
	markerRecv := types.NewVar(token.NoPos, nil, "", overloadMetadata{})
	markerSig := types.NewSignatureType(markerRecv, nil, nil, nil, nil, false)
	marker := types.NewFunc(token.NoPos, nil, "_", markerSig)
	iface := types.NewInterfaceType([]*types.Func{marker}, nil)
	param := types.NewVar(token.NoPos, pkg, "__xgo_overload_args__", iface)
	methodRecv := types.NewVar(token.NoPos, pkg, "recv", recv)
	sig := types.NewSignatureType(methodRecv, nil, nil, types.NewTuple(param), nil, false)
	recv.AddMethod(types.NewFunc(token.NoPos, pkg, name, sig))
}

func TestXGoOverloadBytecode(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("game.go", `package main
 type Game struct{}
 func (Game) Move__0(n int) int { return n+1 }
 type Player struct{ Game }
 func call(m interface{ Move__0(int) int }) int { return m.Move__0(41) }
 func play() int { return call(Player{}) }
 func player() any { return Player{} }
 func Placeholder()
 func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	game := pkg.Pkg.Scope().Lookup("Game").Type().(*types.Named)
	addOverloadMethod(game, "Move")
	pkg.Func("Placeholder").Signature = types.NewSignatureType(nil, nil, nil, game.Method(1).Signature().Params(), nil, false)
	c := bytecode.NewCompiler(ctx)
	check := func(t *testing.T, i *ixgo.Interp, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		defer i.UnsafeRelease()
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		v, err := i.RunFunc("player")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := reflect.TypeOf(v).MethodByName("Move"); ok {
			t.Fatal("overload placeholder visible at runtime")
		}
		if got, err := i.RunFunc("play"); err != nil || got != 42 {
			t.Fatalf("play = %v, %v; want 42", got, err)
		}
	}
	t.Run("source", func(t *testing.T) { i, err := c.Compile(pkg); check(t, i, err) })
	t.Run("artifact", func(t *testing.T) {
		p, err := bytecode.ExportBytecode(c, pkg)
		if err != nil {
			t.Fatal(err)
		}
		data, err := bytecode.MarshalBytecode(p)
		if err != nil {
			t.Fatal(err)
		}
		i, err := bytecode.NewCompiler(ixgo.NewContext(0)).Load(bytes.NewReader(data), true)
		check(t, i, err)
	})
}

func TestXGoOverloadTypeMember(t *testing.T) {
	tp := types.NewPackage("main", "main")
	concrete := types.NewNamed(types.NewTypeName(token.NoPos, tp, "Choice__0", nil), types.Typ[types.Int], nil)
	tp.Scope().Insert(concrete.Obj())
	addOverloadMethod(concrete, "Choice")
	sig := types.NewSignatureType(nil, nil, nil, concrete.Method(0).Signature().Params(), nil, false)
	tp.Scope().Insert(types.NewTypeName(token.NoPos, tp, "Choice", sig))
	prog := ssa.NewProgram(token.NewFileSet(), 0)
	pkg := prog.CreatePackage(tp, nil, nil, false)
	artifact, err := bytecode.ExportBytecode(bytecode.NewCompiler(ixgo.NewContext(0)), pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(artifact.Members) != 1 || artifact.Members[0].Name != "Choice__0" {
		t.Fatalf("members = %v; want only Choice__0", artifact.Members)
	}
}

func TestGoInterfaceParameterIsNotXGoOverload(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
 type Value struct{}
 func (Value) M() {}
 type Caller interface { Call(__xgo_overload_args__ interface{ M() }) int }
 func (Value) Call(__xgo_overload_args__ interface{ M() }) int { return 42 }
 func F(__xgo_overload_args__ interface{ M() }) int { return 42 }
 func Run() int { var c Caller = Value{}; return c.Call(Value{}) }
 func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, name := range []string{"F", "Run"} {
		var args []any
		if name == "F" {
			args = []any{nil}
		}
		if got, err := i.RunFunc(name, args...); err != nil || got != 42 {
			t.Fatalf("%s = %v, %v; want 42", name, got, err)
		}
	}
}

func TestExternalLinkRoundTrip(t *testing.T) {
	ctx := ixgo.NewContext(0)
	if err := ctx.AddImportFile("example.org/lib", "lib.go", `package lib
var N=3
func inc(n int) int {return n+1}`); err != nil {
		t.Fatal(err)
	}
	pkg, err := ctx.LoadFile("main.go", `package main
import (_ "unsafe"; _ "example.org/lib"; _ "strings")
//go:linkname n example.org/lib.N
var n int
//go:linkname inc example.org/lib.inc
func inc(int) int
//go:linkname join strings.Join
func join([]string,string) string
var V int
func work() int {return 0}
func result() int {
	if join([]string{"a", "b"}, "-") != "a-b" { panic("join") }
	n=inc(n)
	f:=work
	V=n+f()
	return V+work()
}
func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bytecode.ExportBytecode(bytecode.NewCompiler(ctx), pkg)
	if err != nil {
		t.Fatal(err)
	}
	data, err := bytecode.MarshalBytecode(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []int{9, 20} {
		dst := ixgo.NewContext(0)
		var slot int
		dst.RegisterExternal("main.V", &slot)
		dst.RegisterExternal("main.work", func() int { return value })
		i, err := bytecode.NewCompiler(dst).Load(bytes.NewReader(data), true)
		if err != nil {
			t.Fatal(err)
		}
		if err := i.RunInit(); err != nil {
			t.Fatal(err)
		}
		if got, err := i.RunFunc("result"); err != nil || got != 4+2*value || slot != 4+value {
			t.Fatalf("result = %v, %v; slot=%d", got, err, slot)
		}
		if got, err := i.RunFunc("work"); err != nil || got != value {
			t.Fatalf("work = %v, %v", got, err)
		}
	}
}

func TestBytecodeDirectCall(t *testing.T) {
	const path = "example.org/direct"
	reg.RegisterPackage(&reg.Package{Name: "direct", Path: path, Funcs: map[string]reflect.Value{"Sum": reflect.ValueOf(func(a, b int) int { return a + b })}})
	reg.RegisterDirectCalls(path, map[string]reg.DirectCallAdapter{"Sum": func(c reg.DirectCallContext) { c.SetResult(100) }})
	reg.RegisterDirectCalls("strings", map[string]reg.DirectCallAdapter{"(*Reader).Len": func(c reg.DirectCallContext) { c.SetResult(200) }})
	t.Cleanup(func() {
		reg.RegisterDirectCalls(path, map[string]reg.DirectCallAdapter{"Sum": nil})
		reg.RegisterDirectCalls("strings", map[string]reg.DirectCallAdapter{"(*Reader).Len": nil})
	})
	ctx := ixgo.NewContext(0)
	i, err := ctx.LoadInterp("main.go", `package main
import ("strings"; "example.org/direct")
func static()int {return direct.Sum(1,2)}
func method()int {return strings.NewReader("abc").Len()}
func invoke(r interface{Len() int}) int {return r.Len()}
func iface()int {return invoke(strings.NewReader("abc"))}
func main(){}`)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, want int) {
		t.Helper()
		if got, err := i.RunFunc(name); err != nil || got != want {
			t.Fatalf("%s = %v, %v; want %d", name, got, err, want)
		}
	}
	check("static", 100)
	check("method", 200)
	check("iface", 200)
	ctx.RegisterExternal("(*strings.Reader).Len", func(*strings.Reader) int { return 300 })
	check("iface", 300)
	ctx.RegisterExternal("(*strings.Reader).Len", nil)
	check("iface", 200)
}

func TestBytecodeInvokeCacheUpdates(t *testing.T) {
	const pkg, selector, key = "strings", "(*Reader).Len", "(*strings.Reader).Len"
	t.Cleanup(func() {
		reg.RegisterExternal(key, nil)
		reg.RegisterDirectCalls(pkg, map[string]reg.DirectCallAdapter{selector: nil})
	})
	ctx := ixgo.NewContext(0)
	i, err := ctx.LoadInterp("main.go", `package main
import "strings"
type sized interface { Len() int }
type local int
func (v local) Len() int { return int(v) }
func invoke(v sized) int { return v.Len() }
func reader() int { return invoke(strings.NewReader("abc")) }
func source() int { return invoke(local(42)) }
func nilReceiver() int { return invoke(nil) }
func deferred() (out int) {
	var v sized = strings.NewReader("abc")
	defer v.Len()
	return 10
}
func main() {}`)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, want int) {
		t.Helper()
		if got, err := i.RunFunc(name); err != nil || got != want {
			t.Fatalf("%s = %v, %v; want %d", name, got, err, want)
		}
	}
	checkReader := func(want int) {
		t.Helper()
		check("reader", want)
		check("source", 42)
		check("reader", want)
	}
	setAdapter := func(value int) {
		reg.RegisterDirectCalls(pkg, map[string]reg.DirectCallAdapter{selector: func(c reg.DirectCallContext) { c.SetResult(value) }})
	}
	checkReader(3)
	setAdapter(11)
	checkReader(11)
	setAdapter(12)
	checkReader(12)
	reg.RegisterExternal(key, func(*strings.Reader) int { return 13 })
	checkReader(13)
	ctx.RegisterExternal(key, func(*strings.Reader) int { return 14 })
	checkReader(14)
	ctx.RegisterExternal(key, nil)
	checkReader(13)
	reg.RegisterExternal(key, nil)
	checkReader(12)
	reg.RegisterDirectCalls(pkg, map[string]reg.DirectCallAdapter{selector: nil})
	checkReader(3)
	if _, err := i.RunFunc("nilReceiver"); err == nil || !strings.Contains(err.Error(), "nil pointer dereference") {
		t.Fatalf("nil receiver error = %v", err)
	}
	checkReader(3)
	var deferredCalls int
	ctx.RegisterExternal(key, func(*strings.Reader) int { deferredCalls++; return 3 })
	setAdapter(15)
	check("deferred", 10)
	if deferredCalls != 1 {
		t.Fatalf("deferred external called %d times; want 1", deferredCalls)
	}
	ctx.RegisterExternal(key, nil)
	checkReader(15)
}

func TestUnnamedReceiverPromotedMethod(t *testing.T) {
	const src = `package main
type N int
func(n N) value() int { return int(n) }
type V interface { value() int }
func call(v V) int {return v.value()}
func Run() int { v:=struct{N}{21}; return call(v)+call(&v) }`
	ctx, _, data := compactProgram(t, src)
	pkg, err := ctx.LoadFile("methods.go", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"source", "compact"} {
		t.Run(format, func(t *testing.T) {
			c := bytecode.NewCompiler(ixgo.NewContext(0))
			var i *ixgo.Interp
			var err error
			if format == "source" {
				i, err = bytecode.NewCompiler(ctx).Compile(pkg)
			} else {
				i, err = c.LoadCompact(data)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if got, err := i.RunFunc("Run"); err != nil || got != 42 {
				t.Fatalf("Run = %v, %v", got, err)
			}
		})
	}
}

func TestNormalizedGenericHostNameCollision(t *testing.T) {
	type Host struct{ Hidden int }
	for _, pkg := range []*reg.Package{
		{Name: "mixed", Path: "example.org/bytecode/localgeneric",
			NamedTypes: map[string]reflect.Type{"Host": reflect.TypeOf(Host{})},
			Source: `package mixed
 type Host struct{ Hidden int }
 func Value() int {
  type Host[T any] struct{ A, B T }
  return Host[int]{1, 41}.B + 1
 }`},
		{Name: "mixed", Path: "example.org/bytecode/packagegeneric",
			Vars: map[string]reflect.Value{"Other": reflect.ValueOf(new(Host))},
			Source: `package mixed
 type Host[T any] struct{ A, B T }
 func Value() int { return Host[int]{1, 41}.B + 1 }`},
	} {
		reg.RegisterPackage(pkg)
		imp := `import mixed "` + pkg.Path + `"`
		t.Run(pkg.Path+"/source", func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			ctx.Backend = "bytecode"
			i, err := ctx.LoadInterp("main.go", "package main\n"+imp+"\nfunc Run() int { return mixed.Value() }")
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if got, err := i.RunFunc("Run"); err != nil || got != 42 {
				t.Fatalf("Run = %v, %v; want 42", got, err)
			}
		})
		t.Run(pkg.Path+"/repl", func(t *testing.T) {
			ctx := ixgo.NewContext(0)
			ctx.Backend = "bytecode"
			r := ixgo.NewRepl(ctx)
			if _, _, err := r.Eval(imp); err != nil {
				t.Fatal(err)
			}
			if _, got, err := r.Eval("mixed.Value()"); err != nil || len(got) != 1 || got[0].Value != 42 {
				t.Fatalf("Eval = %v, %v; want 42", got, err)
			}
		})
	}
}

type indirectHostReceiver int

func (r *indirectHostReceiver) Value() int { return int(*r) }

func TestXGoOverloadPreservesIndirectHostType(t *testing.T) {
	reg.RegisterPackage(&reg.Package{
		Name: "factory", Path: "example.org/bytecode/indirectfactory",
		Funcs: map[string]reflect.Value{
			"NewReceiver": reflect.ValueOf(func() *indirectHostReceiver { v := indirectHostReceiver(42); return &v }),
		},
	})
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("main.go", `package main
import "example.org/bytecode/indirectfactory"
type Game struct{}
func Run() int { return factory.NewReceiver().Value() }
`)
	if err != nil {
		t.Fatal(err)
	}
	// Filtering this placeholder forces a decoded graph during source compilation.
	addOverloadMethod(pkg.Pkg.Scope().Lookup("Game").Type().(*types.Named), "Move")
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	if got, err := i.RunFunc("Run"); err != nil || got != 42 {
		t.Fatalf("Run() = %v, %v; want 42, nil", got, err)
	}
}

func TestExternalMethodFromIndirectHostType(t *testing.T) {
	// The factory exposes a host type without importing its declaring package into SSA.
	reg.RegisterPackage(&reg.Package{
		Name: "factory",
		Path: "example.org/bytecode/factory",
		Funcs: map[string]reflect.Value{
			"NewReader": reflect.ValueOf(strings.NewReader),
		},
	})
	ctx := ixgo.NewContext(0)
	ctx.Backend = "bytecode"
	i, err := ctx.LoadInterp("main.go", `package main
import "example.org/bytecode/factory"
func Run() int { return factory.NewReader("abc").Len() }
`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if got, err := i.RunFunc("Run"); err != nil || got != 3 {
		t.Fatalf("Run() = %v, %v; want 3, nil", got, err)
	}
}
