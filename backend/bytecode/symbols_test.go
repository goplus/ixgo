package bytecode_test

import (
	"bytes"
	"go/constant"
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/interp"
)

func TestMainSymbols(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("symbols.go", `package main
import "strconv"
const huge = 1 << 100
const integralFloat = 1.0
const fraction = -2.0/7
const complexFraction = complex(1.0/3, -2.0/7)
const text = "a\n\"b"
const truth = true
var value = 40
var untouched int
type number int
func (n number) Double() int { return int(n)*2 }
type Box[T any] struct{ X T }
type Alias = Box[int]
type plain = int
type constraint interface { ~int }
func identity[T any](x T) T { return x }
func add(x int, rest ...int) (int, string) {
	value += x
	for _, n := range rest { value += n }
	return value, strconv.Itoa(value)
}
func host(x int) int
func missingBody() int
`)
	if err != nil {
		t.Fatal(err)
	}
	newCompiler := func(ctx *ixgo.Context) *bytecode.Compiler {
		ctx.RegisterExternal("main.host", func(x int) int { return x + 1 })
		return bytecode.NewCompiler(ctx)
	}
	c := newCompiler(ctx)
	for _, tc := range []struct {
		name string
		load func() (*interp.Interp, error)
	}{
		{"source", func() (*interp.Interp, error) { return c.Compile(pkg) }},
		{"artifact", func() (*interp.Interp, error) {
			p, err := bytecode.ExportBytecode(c, pkg)
			if err != nil {
				return nil, err
			}
			data, err := bytecode.MarshalBytecode(p)
			if err != nil {
				return nil, err
			}
			return newCompiler(ixgo.NewContext(0)).Load(bytes.NewReader(data), true)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, err := tc.load()
			if err != nil {
				t.Fatal(err)
			}
			lookup := func(name string) any {
				t.Helper()
				v, ok := i.GetSymbol(name)
				if !ok {
					t.Fatalf("missing symbol %q", name)
				}
				return v
			}
			p := lookup("value").(*int)
			if *p != 0 || *lookup("untouched").(*int) != 0 {
				t.Fatal("globals were not allocated at their zero values")
			}
			if err := i.RunInit(); err != nil {
				t.Fatal(err)
			}
			if lookup("value") != p || *p != 40 {
				t.Fatalf("global after init = %v", *p)
			}
			*p = 39
			if n, s := lookup("add").(func(int, ...int) (int, string))(1, 2); n != 42 || s != "42" || *p != 42 {
				t.Fatalf("add = %v, %q; value = %v", n, s, *p)
			}
			if got := lookup("host").(func(int) int)(41); got != 42 {
				t.Fatalf("host = %v", got)
			}
			if got, err := i.RunFunc("host", 41); got != 42 || err != nil {
				t.Fatalf("RunFunc(host) = %v, %v", got, err)
			}
			for _, name := range []string{"huge", "integralFloat", "fraction", "complexFraction", "text", "truth"} {
				want := pkg.Pkg.Scope().Lookup(name).(interface{ Val() constant.Value }).Val()
				got := lookup(name).(constant.Value)
				if got.Kind() != want.Kind() || got.ExactString() != want.ExactString() {
					t.Errorf("%s = %v (%v); want %v (%v)", name, got.ExactString(), got.Kind(), want.ExactString(), want.Kind())
				}
			}
			rt := lookup("number").(reflect.Type)
			v := reflect.New(rt).Elem()
			v.SetInt(21)
			if got := v.MethodByName("Double").Call(nil)[0].Int(); got != 42 {
				t.Fatalf("number.Double = %v", got)
			}
			if got := lookup("Alias").(reflect.Type).Field(0).Type; got != reflect.TypeFor[int]() {
				t.Fatalf("Alias.X has type %v", got)
			}
			if got := lookup("plain"); got != reflect.TypeFor[int]() {
				t.Fatalf("plain = %v", got)
			}
			for _, name := range []string{"Box", "identity", "constraint", "main.value", "Itoa", "missingBody", "init$guard", "Double", "missing"} {
				if v, ok := i.GetSymbol(name); v != nil || ok {
					t.Errorf("GetSymbol(%q) = %v, %t; want missing", name, v, ok)
				}
			}
		})
	}
}

func TestIndirectMethodReachability(t *testing.T) {
	ctx := ixgo.NewContext(0)
	pkg, err := ctx.LoadFile("reach.go", `package main
import "reflect"
type N[T any] int
func (N[T]) Value() int64 {
	v := reflect.ValueOf(make([]M[T], 1)).Index(0)
	return v.Addr().MethodByName("Answer").Call(nil)[0].Int()
}
type M[T any] int
func (*M[T]) Answer() int { return 42 }
func Run() int64 {
	v := reflect.ValueOf(make([]N[string], 1)).Index(0)
	return v.MethodByName("Value").Call(nil)[0].Int()
}`)
	if err != nil {
		t.Fatal(err)
	}
	c := bytecode.NewCompiler(ctx)
	for _, path := range []string{"source", "artifact"} {
		t.Run(path, func(t *testing.T) {
			var i *interp.Interp
			if path == "source" {
				var err error
				i, err = c.Compile(pkg)
				if err != nil {
					t.Fatal(err)
				}
			} else {
				p, err := bytecode.ExportBytecode(c, pkg)
				if err != nil {
					t.Fatal(err)
				}
				data, err := bytecode.MarshalBytecode(p)
				if err != nil {
					t.Fatal(err)
				}
				i, err = bytecode.NewCompiler(ixgo.NewContext(0)).Load(bytes.NewReader(data), true)
				if err != nil {
					t.Fatal(err)
				}
			}
			defer i.UnsafeRelease()
			if err := i.RunInit(); err != nil {
				t.Fatal(err)
			}
			if got, err := i.RunFunc("Run"); err != nil || got != int64(42) {
				t.Fatalf("Run = %v, %v; want 42", got, err)
			}
		})
	}
}
