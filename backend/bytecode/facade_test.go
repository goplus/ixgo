package bytecode_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	_ "github.com/goplus/ixgo/pkg/strings"
	"github.com/goplus/ixgo/reg"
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
