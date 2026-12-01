//go:build instruction

package ixgo

import (
	"bytes"
	"reflect"
	"testing"
)

func TestBytecodeRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, source, entry string
		want                any
	}{
		{"arithmetic", frameCallsSource, "pairLoop", 1000000},
		{"recursion", frameCallsSource, "fibish", Tuple{2584, 8362}},
		{"closure", executionDescriptionSource, "closure", 42},
		{"interface", executionDescriptionSource, "interfaceCall", 42},
		{"defer", executionDescriptionSource, "deferred", 42},
		{"recover", executionDescriptionSource, "recovered", 42},
		{"goroutine", executionDescriptionSource, "goroutine", 42},
		{"globals", `package main;var n=40;func init(){n++};func Run()int{return n+1}`, "Run", 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mode := DisableMemo | EnableBytecodeDispatch
			i, err := NewContext(mode).LoadInterp("roundtrip.go", tc.source)
			if err != nil {
				t.Fatal(err)
			}
			b, err := i.ExportBytecode()
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if _, err = b.WriteTo(&buf); err != nil {
				t.Fatal(err)
			}
			j, err := NewContext(mode).LoadBytecode(&buf)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			for _, f := range j.funcs {
				if len(f.Fn.Blocks) != 0 {
					t.Fatal("loaded function has SSA body")
				}
			}
			if err = j.RunInit(); err != nil {
				t.Fatal(err)
			}
			var args []Value
			if tc.entry == "pairLoop" {
				args = []Value{1000}
			}
			if tc.entry == "fibish" {
				args = []Value{20}
			}
			got, err := j.RunFunc(tc.entry, args...)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestBytecodePublicSymbols(t *testing.T) {
	const source = `package main
 type Item struct{N int}
 const Fraction=1.0/3
 const Complex=2+3i
 var V=41
 func Add(n int)int{return n+1}`
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("symbols.go", source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	j, err := b.Load(NewContext(DisableMemo | EnableBytecodeDispatch))
	if err != nil {
		t.Fatal(err)
	}
	if err = j.RunInit(); err != nil {
		t.Fatal(err)
	}
	if _, ok := j.GetType("Item"); !ok {
		t.Fatal("missing Item type")
	}
	if _, ok := j.GetConst("Complex"); !ok {
		t.Fatal("missing complex constant")
	}
	v, ok := j.GetVarAddr("V")
	if !ok || *v.(*int) != 41 {
		t.Fatalf("global %v,%v", v, ok)
	}
	f, ok := j.GetFunc("Add")
	if !ok || f.(func(int) int)(41) != 42 {
		t.Fatal("invalid function symbol")
	}
}

func TestBytecodeRangeFunctionDefers(t *testing.T) {
	const source = `package main
 func seq(yield func(int)bool){for i:=0;i<3;i++{if !yield(i){return}}}
 func Run()(n int){for i:=range seq{defer func(x int){n+=x}(i)};return 39}`
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("range_defer.go", source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	j, err := b.Load(NewContext(mode))
	if err != nil {
		t.Fatal(err)
	}
	if err = j.RunInit(); err != nil {
		t.Fatal(err)
	}
	got, err := j.RunFunc("Run")
	if err != nil || got != 42 {
		t.Fatalf("got %v,%v", got, err)
	}
}
