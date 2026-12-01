//go:build instruction

package ixgo

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestBytecodeInvalidProgram(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("invalid.go", `package main; func Run() int { return 42 }`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.program.Functions) == 0 {
		t.Fatal("export has no functions")
	}
	bad := b.program
	bad.Functions = append([]bytecodeFunction(nil), b.program.Functions...)
	bad.Functions[0].Code = append([]bytecodeInstruction(nil), b.program.Functions[0].Code...)
	bad.Functions[0].Code[0].Result = register(len(bad.Functions[0].Stack) + 1)
	if err := validateBytecodeProgram(&bad); err == nil {
		t.Fatal("invalid register accepted")
	}

	data, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func([]byte){
		func(x []byte) { x[0] ^= 1 },
		func(x []byte) { x[12] ^= 1 },
	} {
		x := append([]byte(nil), data...)
		mutate(x)
		if _, err := ReadBytecode(bytes.NewReader(x)); err == nil {
			t.Fatal("corrupt bytecode accepted")
		}
	}
	if _, err := ReadBytecode(bytes.NewReader(data[:len(data)-1])); err == nil {
		t.Fatal("truncated bytecode accepted")
	}
	oversize := append([]byte(nil), data[:44]...)
	binary.LittleEndian.PutUint32(oversize[8:], maxBytecodeSize+1)
	if _, err := ReadBytecode(bytes.NewReader(oversize)); err == nil {
		t.Fatal("oversize bytecode accepted")
	}
}

func TestBytecodeInvalidRuntimeNames(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("names.go", `package main; type Value struct{N int};func Run()any{return Value{42}}`)
	if err != nil {
		t.Fatal(err)
	}
	b, err := i.ExportBytecode()
	if err != nil {
		t.Fatal(err)
	}
	var id bytecodeTypeID
	for n, x := range b.program.Types.Types {
		if x.Kind == "named" && x.Name == "Value" {
			id = bytecodeTypeID(n + 1)
		}
	}
	if id == 0 {
		t.Fatal("missing named type")
	}
	for _, names := range [][]bytecodeRuntimeName{
		{{Type: 0, Name: "Value", Package: "main"}},
		{{Type: id, Name: "Value", Package: "other"}},
		{{Type: id, Name: "Other", Package: "main"}},
		{{Type: id, Name: "Value", Package: "main"}, {Type: id, Name: "Value", Package: "main"}},
	} {
		p := b.program
		p.RuntimeTypeNames = names
		if err := validateBytecodeProgram(&p); err == nil {
			t.Fatalf("accepted invalid names: %v", names)
		}
	}
}
