//go:build instruction

package ixgo

import (
	"bytes"
	"go/token"
	"testing"
)

func TestBytecodeDebugAndPositions(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	ctx := NewContext(mode)
	ctx.SetDebug(func(*DebugInfo) {})
	i, err := ctx.LoadInterp("debug_bytecode.go", `package main
func Run()int { x:=40; x+=2; return x }
`)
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
	events := 0
	ctx = NewContext(mode)
	ctx.SetDebug(func(info *DebugInfo) {
		if info.Position().Filename == "debug_bytecode.go" {
			events++
		}
	})
	j, err := ctx.LoadBytecode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	got, err := j.RunFunc("Run")
	if err != nil || got != 42 || events == 0 {
		t.Fatalf("got %v,%v events=%d", got, err, events)
	}
}

func TestBytecodeLineDirective(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("directive.go", `package main
//line original.go:100
func Run(){panic("line")}
`)
	if err != nil {
		t.Fatal(err)
	}
	var positions []token.Position
	for _, f := range i.funcs {
		for pc := range f.Code {
			positions = append(positions, f.PositionForPC(pc))
		}
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	j, err := b.Load(NewContext(mode))
	if err != nil {
		t.Fatal(err)
	}
	var got []token.Position
	for _, desc := range b.program.Functions {
		for _, f := range j.funcs {
			if f.metadata.name == desc.NameMetadata {
				for pc := range f.Code {
					got = append(got, f.PositionForPC(pc))
				}
			}
		}
	}
	valid := false
	for _, p := range got {
		if p.Filename == "original.go" && p.Line >= 100 {
			valid = true
		}
	}
	if !valid || len(positions) != len(got) {
		t.Fatalf("positions %v", got)
	}
}

func TestBytecodeRepeatedLoad(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch | SupportMultipleInterp
	i, err := NewContext(mode).LoadInterp("independent.go", `package main;var n int;func Run()int{n++;return n}`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	a, err := b.Load(NewContext(mode))
	if err != nil {
		t.Fatal(err)
	}
	defer a.UnsafeRelease()
	c, err := b.Load(NewContext(mode))
	if err != nil {
		t.Fatal(err)
	}
	defer c.UnsafeRelease()
	if err = a.RunInit(); err != nil {
		t.Fatal(err)
	}
	if err = c.RunInit(); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		i    *Interp
		want int
	}{{a, 1}, {a, 2}, {c, 1}, {a, 3}, {c, 2}} {
		got, err := x.i.RunFunc("Run")
		if err != nil || got != x.want {
			t.Fatalf("got %v,%v want %v", got, err, x.want)
		}
	}
}

func TestBytecodeGenericLocalIdentity(t *testing.T) {
	const source = `package main
 import "reflect"
 func makeValue[T any](v T)any{type local struct{V T};return local{v}}
 func Run()string{a,b:=makeValue(1),makeValue("x");return reflect.TypeOf(a).String()+"/"+reflect.TypeOf(b).String()}`
	mode := DisableMemo | EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("generic_local.go", source)
	if err != nil {
		t.Fatal(err)
	}
	want, err := i.RunFunc("Run")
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
	got, err := j.RunFunc("Run")
	if err != nil || got != want {
		t.Fatalf("got %v,%v want %v", got, err, want)
	}
}

func TestBytecodeGCMetadataIsolation(t *testing.T) {
	mode := DisableMemo | EnableBytecodeDispatch | ExperimentalSupportGC | SupportMultipleInterp
	i, err := NewContext(mode).LoadInterp("gc_metadata.go", `package main;func Run()int{p:=new(int);*p=42;return *p}`)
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
	defer j.UnsafeRelease()
	checked := false
	for _, f := range j.funcs {
		for pc := range f.gcRegs {
			for _, wire := range b.program.Functions {
				if wire.NameMetadata != f.metadata.name || pc >= len(wire.GCRegs) {
					continue
				}
				if len(f.gcRegs[pc]) > 0 && len(wire.GCRegs[pc]) > 0 {
					before := wire.GCRegs[pc][0]
					f.gcRegs[pc][0] = before + 1
					if wire.GCRegs[pc][0] != before {
						t.Fatal("shared GC registers")
					}
					f.gcRegs[pc][0] = before
					checked = true
				}
				if len(wire.GCRegs) > pc && &f.gcRegs[pc] == &wire.GCRegs[pc] {
					t.Fatal("shared GC rows")
				}
			}
		}
	}
	if !checked {
		t.Log("program has no nonempty GC register rows; outer slice isolation checked")
	}
}

func TestBytecodeConcurrentValidation(t *testing.T) {
	mode := EnableBytecodeDispatch
	i, err := NewContext(mode).LoadInterp("validation.go", `package main;func Run()int{return 42}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 32)
	for range 32 {
		go func() { results <- b.validate() }()
	}
	for range 32 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	// Compatibility is checked for every load, independently of cached structure.
	b.program.GoVersion = "incompatible"
	if _, err := b.Load(NewContext(mode)); err == nil {
		t.Fatal("cached validation bypassed compatibility")
	}
}
