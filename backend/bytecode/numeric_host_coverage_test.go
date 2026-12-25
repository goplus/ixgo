package bytecode_test

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/reg"
)

var plainHostCalls int

func phVoid0()                            { plainHostCalls++ }
func phInt0() int                         { return 7 }
func phFloat0() float64                   { return 1.5 }
func phVoid1Int(int)                      { plainHostCalls++ }
func phInt1Int(int) int                   { return 7 }
func phFloat1Int(int) float64             { return 1.5 }
func phVoid1Float(float64)                { plainHostCalls++ }
func phInt1Float(float64) int             { return 7 }
func phFloat1Float(float64) float64       { return 1.5 }
func phVoid2II(int, int)                  { plainHostCalls++ }
func phInt2II(int, int) int               { return 7 }
func phFloat2II(int, int) float64         { return 1.5 }
func phVoid2IF(int, float64)              { plainHostCalls++ }
func phInt2IF(int, float64) int           { return 7 }
func phFloat2IF(int, float64) float64     { return 1.5 }
func phVoid2FI(float64, int)              { plainHostCalls++ }
func phInt2FI(float64, int) int           { return 7 }
func phFloat2FI(float64, int) float64     { return 1.5 }
func phVoid2FF(float64, float64)          { plainHostCalls++ }
func phInt2FF(float64, float64) int       { return 7 }
func phFloat2FF(float64, float64) float64 { return 1.5 }

func phBadInt8(int8) int8                                       { return 1 }
func phBadString(string) string                                 { return "x" }
func phBadThree(int, int, int) int                              { return 1 }
func phBadNine(int, int, int, int, int, int, int, int, int) int { return 1 }

var registerPlainHostOnce sync.Once

func registerPlainHost(t *testing.T) {
	registerPlainHostOnce.Do(func() {
		reg.RegisterPackage(&reg.Package{
			Name: "plainhostcov",
			Path: "example.org/plainhostcov",
			Funcs: map[string]reflect.Value{
				"Void0":       reflect.ValueOf(phVoid0),
				"Int0":        reflect.ValueOf(phInt0),
				"Float0":      reflect.ValueOf(phFloat0),
				"Void1Int":    reflect.ValueOf(phVoid1Int),
				"Int1Int":     reflect.ValueOf(phInt1Int),
				"Float1Int":   reflect.ValueOf(phFloat1Int),
				"Void1Float":  reflect.ValueOf(phVoid1Float),
				"Int1Float":   reflect.ValueOf(phInt1Float),
				"Float1Float": reflect.ValueOf(phFloat1Float),
				"Void2II":     reflect.ValueOf(phVoid2II),
				"Int2II":      reflect.ValueOf(phInt2II),
				"Float2II":    reflect.ValueOf(phFloat2II),
				"Void2IF":     reflect.ValueOf(phVoid2IF),
				"Int2IF":      reflect.ValueOf(phInt2IF),
				"Float2IF":    reflect.ValueOf(phFloat2IF),
				"Void2FI":     reflect.ValueOf(phVoid2FI),
				"Int2FI":      reflect.ValueOf(phInt2FI),
				"Float2FI":    reflect.ValueOf(phFloat2FI),
				"Void2FF":     reflect.ValueOf(phVoid2FF),
				"Int2FF":      reflect.ValueOf(phInt2FF),
				"Float2FF":    reflect.ValueOf(phFloat2FF),
				"BadInt8":     reflect.ValueOf(phBadInt8),
				"BadString":   reflect.ValueOf(phBadString),
				"BadThree":    reflect.ValueOf(phBadThree),
				"BadNine":     reflect.ValueOf(phBadNine),
			},
		})
	})
}

func TestPlainHostFastCalls(t *testing.T) {
	registerPlainHost(t)
	type hc struct {
		name   string
		args   []string
		result string
	}
	cases := []hc{
		{"Void0", nil, "void"},
		{"Int0", nil, "int"},
		{"Float0", nil, "float64"},
		{"Void1Int", []string{"int"}, "void"},
		{"Int1Int", []string{"int"}, "int"},
		{"Float1Int", []string{"int"}, "float64"},
		{"Void1Float", []string{"float64"}, "void"},
		{"Int1Float", []string{"float64"}, "int"},
		{"Float1Float", []string{"float64"}, "float64"},
		{"Void2II", []string{"int", "int"}, "void"},
		{"Int2II", []string{"int", "int"}, "int"},
		{"Float2II", []string{"int", "int"}, "float64"},
		{"Void2IF", []string{"int", "float64"}, "void"},
		{"Int2IF", []string{"int", "float64"}, "int"},
		{"Float2IF", []string{"int", "float64"}, "float64"},
		{"Void2FI", []string{"float64", "int"}, "void"},
		{"Int2FI", []string{"float64", "int"}, "int"},
		{"Float2FI", []string{"float64", "int"}, "float64"},
		{"Void2FF", []string{"float64", "float64"}, "void"},
		{"Int2FF", []string{"float64", "float64"}, "int"},
		{"Float2FF", []string{"float64", "float64"}, "float64"},
	}
	var src strings.Builder
	src.WriteString("package main\nimport \"example.org/plainhostcov\"\n")
	for idx, c := range cases {
		useConst := len(c.args) != 0 && idx%2 == 0
		args := make([]string, len(c.args))
		for j, typ := range c.args {
			switch typ {
			case "int":
				if useConst {
					args[j] = "2"
				} else {
					args[j] = "x"
				}
			case "float64":
				if useConst {
					args[j] = "1.5"
				} else {
					args[j] = "y"
				}
			}
		}
		call := "plainhostcov." + c.name + "(" + strings.Join(args, ", ") + ")"
		switch c.result {
		case "void":
			fmt.Fprintf(&src, "func Use%s(n, x int, y float64) int { s := 0; for i := 0; i < n; i++ { %s; s++ }; return s }\n", c.name, call)
		case "int":
			fmt.Fprintf(&src, "func Use%s(n, x int, y float64) int { s := 0; for i := 0; i < n; i++ { s += %s }; return s }\n", c.name, call)
		case "float64":
			fmt.Fprintf(&src, "func Use%s(n, x int, y float64) float64 { s := 0.0; for i := 0; i < n; i++ { s += %s }; return s }\n", c.name, call)
		}
	}
	src.WriteString(`func UseBadInt8(n int, x int8) int8 { s := int8(0); for i := 0; i < n; i++ { s += plainhostcov.BadInt8(x) }; return s }
func UseBadString(n int, s string) string { for i := 0; i < n; i++ { s = plainhostcov.BadString(s) }; return s }
func UseBadThree(n int) int { s := 0; for i := 0; i < n; i++ { s += plainhostcov.BadThree(1, 2, 3) }; return s }
func UseBadNine(n int) int { s := 0; for i := 0; i < n; i++ { s += plainhostcov.BadNine(1, 2, 3, 4, 5, 6, 7, 8, 9) }; return s }
`)
	i := compileNumericObjectTest(t, src.String())
	plainHostCalls = 0
	const n = 3
	for _, c := range cases {
		sym, _ := i.GetSymbol("Use" + c.name)
		got, err := i.RunFunc("Use"+c.name, n, 2, 1.5)
		switch c.result {
		case "void":
			if err != nil || got != n {
				t.Fatalf("Use%s = %v, %v; want %d", c.name, got, err, n)
			}
		case "int":
			if err != nil || got != n*7 {
				t.Fatalf("Use%s = %v, %v; want %d", c.name, got, err, n*7)
			}
		case "float64":
			if err != nil || got != float64(n)*1.5 {
				t.Fatalf("Use%s = %v, %v; want %v", c.name, got, err, float64(n)*1.5)
			}
		}
		fn, _, _ := i.LookupFunctionValue(sym)
		plan, ok := fn.Dispatch.(*bytecodeexec.NumericCode)
		if !ok {
			t.Errorf("%s dispatch = %T, want NumericCode", c.name, fn.Dispatch)
			continue
		}
		for idx := range plan.Hosts {
			if plan.Hosts[idx].Fast == nil {
				t.Errorf("%s host %d has no fast thunk", c.name, idx)
			}
		}
	}
	if plainHostCalls != 7*n {
		t.Fatalf("plainHostCalls = %d, want %d", plainHostCalls, 7*n)
	}
	if got, err := i.RunFunc("UseBadInt8", n, int8(5)); err != nil || got != int8(n) {
		t.Fatalf("UseBadInt8 = %v, %v", got, err)
	}
	if got, err := i.RunFunc("UseBadString", n, "a"); err != nil || got != "x" {
		t.Fatalf("UseBadString = %v, %v", got, err)
	}
	if got, err := i.RunFunc("UseBadThree", n); err != nil || got != n {
		t.Fatalf("UseBadThree = %v, %v", got, err)
	}
	if got, err := i.RunFunc("UseBadNine", n); err != nil || got != n {
		t.Fatalf("UseBadNine = %v, %v", got, err)
	}
}

func dhBool() bool           { return true }
func dhInt8() int8           { return 1 }
func dhInt16() int16         { return 1 }
func dhInt32() int32         { return 1 }
func dhInt64() int64         { return 1 }
func dhInt() int             { return 1 }
func dhUint8() uint8         { return 1 }
func dhUint16() uint16       { return 1 }
func dhUint32() uint32       { return 1 }
func dhUint64() uint64       { return 1 }
func dhUint() uint           { return 1 }
func dhUintptr() uintptr     { return 1 }
func dhFloat32() float32     { return 1.5 }
func dhFloat64() float64     { return 1.5 }
func dhComplex64() complex64 { return complex64(complex(1.5, 2.5)) }
func dhVoid()                {}

func TestDirectHostResultKinds(t *testing.T) {
	const path = "example.org/directhostcov"
	funcs := map[string]reflect.Value{
		"Bool": reflect.ValueOf(dhBool), "Int8": reflect.ValueOf(dhInt8),
		"Int16": reflect.ValueOf(dhInt16), "Int32": reflect.ValueOf(dhInt32),
		"Int64": reflect.ValueOf(dhInt64), "Int": reflect.ValueOf(dhInt),
		"Uint8": reflect.ValueOf(dhUint8), "Uint16": reflect.ValueOf(dhUint16),
		"Uint32": reflect.ValueOf(dhUint32), "Uint64": reflect.ValueOf(dhUint64),
		"Uint": reflect.ValueOf(dhUint), "Uintptr": reflect.ValueOf(dhUintptr),
		"Float32": reflect.ValueOf(dhFloat32), "Float64": reflect.ValueOf(dhFloat64),
		"Complex64": reflect.ValueOf(dhComplex64), "Void": reflect.ValueOf(dhVoid),
	}
	reg.RegisterPackage(&reg.Package{Name: "directhostcov", Path: path, Funcs: funcs})
	adapters := map[string]reg.DirectCallAdapter{}
	for name, fn := range funcs {
		fn := fn
		if name == "Void" {
			adapters[name] = func(reg.DirectCallContext) { fn.Call(nil) }
			continue
		}
		adapters[name] = func(c reg.DirectCallContext) { c.SetResult(fn.Call(nil)[0].Interface()) }
	}
	reg.RegisterDirectCalls(path, adapters)
	t.Cleanup(func() {
		cleanup := map[string]reg.DirectCallAdapter{}
		for name := range funcs {
			cleanup[name] = nil
		}
		reg.RegisterDirectCalls(path, cleanup)
	})
	i := compileNumericObjectTest(t, `package main
import "example.org/directhostcov"
func Check(n int) bool {
	s := 0
	for i := 0; i < n; i++ {
		directhostcov.Void()
		if directhostcov.Bool() { s++ }
		if directhostcov.Int8() == 1 && directhostcov.Int16() == 1 && directhostcov.Int32() == 1 && directhostcov.Int64() == 1 && directhostcov.Int() == 1 { s++ }
		if directhostcov.Uint8() == 1 && directhostcov.Uint16() == 1 && directhostcov.Uint32() == 1 && directhostcov.Uint64() == 1 && directhostcov.Uint() == 1 && directhostcov.Uintptr() == 1 { s++ }
		if directhostcov.Float32() == 1.5 && directhostcov.Float64() == 1.5 { s++ }
		if directhostcov.Complex64() == complex64(complex(1.5, 2.5)) { s++ }
	}
	return s == n*5
}
`)
	got, err := i.RunFunc("Check", 2)
	if err != nil || got != true {
		t.Fatalf("Check = %v, %v", got, err)
	}
}
