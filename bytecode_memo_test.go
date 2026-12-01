//go:build instruction

package ixgo

import (
	"bytes"
	"encoding/gob"
	"go/token"
	"reflect"
	"testing"
)

func TestBytecodeMemoGobAndBinding(t *testing.T) {
	for _, kind := range []uint8{interpreterMemoScalar, interpreterMemoAccumulator, interpreterMemoReceiver} {
		t.Run(string(rune('0'+kind)), func(t *testing.T) {
			p := &function{functionExecution: functionExecution{
				Instrs: []func(*frame){func(fr *frame) { fr.stack[0] = 42; fr.ipc = -1 }},
				Code:   []typedInstruction{{Op: opReturn}}, stack: make([]value, 3), narg: 1, nres: 1,
			}}
			d := &memoDescription{Kind: kind, Returns: []int{0}}
			if kind == interpreterMemoAccumulator {
				p.nres = 0
			}
			if kind == interpreterMemoReceiver {
				d.Receiver = &memoReceiverPlan{Receiver: &MemoReceiverState{}, Functions: map[*function]bool{p: true}}
			}
			p.memoDescription = d
			wire, err := describeBytecodeMemo(p, map[*function]uint32{p: 0})
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := gob.NewEncoder(&buf).Encode(wire); err != nil {
				t.Fatal(err)
			}
			var decoded bytecodeMemoDescription
			if err := gob.NewDecoder(&buf).Decode(&decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(wire, &decoded) {
				t.Fatalf("round trip differs: %#v / %#v", wire, decoded)
			}
			p.memoDescription = nil
			p.functionCompilation = functionCompilation{}
			if err := bindBytecodeMemo(p, &decoded, map[uint32]*function{0: p}); err != nil {
				t.Fatal(err)
			}
			if p.memoFlags != kind {
				t.Fatalf("memo flags %d, want %d", p.memoFlags, kind)
			}
			if err := bindBytecodeMemo(p, &decoded, map[uint32]*function{0: p}); err == nil {
				t.Fatal("duplicate binding accepted")
			}
		})
	}
}

func TestBytecodeMemoScalarWithoutSSA(t *testing.T) {
	calls := 0
	p := &function{functionExecution: functionExecution{
		Instrs: []func(*frame){func(fr *frame) { calls++; fr.stack[0] = fr.stack[1].(int) * 2; fr.ipc = -1 }},
		Code:   []typedInstruction{{Op: opReturn}}, stack: make([]value, 2), nres: 1, narg: 1,
	}}
	if err := bindBytecodeMemo(p, &bytecodeMemoDescription{Kind: interpreterMemoScalar, Returns: []int{0}}, nil); err != nil {
		t.Fatal(err)
	}
	parent := &frame{pfn: p, stack: []value{nil, 7}}
	p.Instrs[0](parent)
	// Keep an active invocation's cache to simulate a sibling recursive lookup.
	parent.extension.memo = &interpreterMemo{values: map[uint64][]value{7: {14}}}
	child := &frame{pfn: p, caller: parent, stack: []value{nil, 7}}
	p.Instrs[0](child)
	if calls != 1 || child.stack[0] != 14 || child.ipc != -1 {
		t.Fatalf("cache replay: calls=%d frame=%+v", calls, child)
	}
}

func TestBytecodeMemoInvalidPlan(t *testing.T) {
	for _, d := range []*bytecodeMemoDescription{
		{Kind: 255, Returns: []int{0}},
		{Kind: interpreterMemoScalar, Returns: []int{1}},
		{Kind: interpreterMemoScalar, Returns: []int{0, 0}},
		{Kind: interpreterMemoAccumulator, Returns: []int{0}, Output: 2},
		{Kind: interpreterMemoReceiver, Returns: []int{0}, Receiver: &bytecodeMemoReceiver{Functions: []uint32{99}}},
		{Kind: interpreterMemoReceiver, Returns: []int{0}, Receiver: &bytecodeMemoReceiver{Functions: []uint32{0}, Fields: [][]int{{0}}, Affine: []bool{true}, Additive: []bool{false}, Bitwise: []bool{false}}, Updates: []bytecodeMemoReceiverUpdate{{PC: 0, Field: 0, Op: token.QUO}}},
	} {
		p := &function{functionExecution: functionExecution{Instrs: []func(*frame){func(*frame) {}}, Code: []typedInstruction{{Op: opReturn}}, nres: 1, narg: 1, stack: make([]value, 2)}}
		if err := bindBytecodeMemo(p, d, map[uint32]*function{0: p}); err == nil {
			t.Fatalf("accepted invalid plan %+v", d)
		}
		if p.memoFlags != 0 || p.memoDescription != nil {
			t.Fatal("failed binding changed function")
		}
	}
}

func TestBytecodeMemoRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		kind         uint8
	}{
		{"scalar", `package main
func f(n int) int {if n<2{return n};return f(n-1)+f(n-2)}
func Run(n int) int {return f(n)}`, interpreterMemoScalar},
		{"accumulator", `package main
func f(n int,p *int) {if n<2{*p+=n;return};f(n-1,p);f(n-2,p)}
func Run(n int) int {p:=3;f(n,&p);return p}`, interpreterMemoAccumulator},
		{"state", `package main
func f(n int,p *float64) {if n<2{*p+=float64(n);return};f(n-1,p);f(n-2,p)}
func Run(n int) float64 {p:=3.0;f(n,&p);return p}`, interpreterMemoAccumulator},
		{"receiver-additive", `package main
type S struct {x int}
func(p *S) f(n int) {if n<2{p.x+=n;return};p.g(n-1);p.g(n-2)}
func(p *S) g(n int) {if n<2{p.x+=n;return};p.f(n-1);p.f(n-2)}
func Run(n int) int {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
		{"receiver-state", `package main
type S struct {x float64}
func(p *S) f(n int) {if n<2{p.x+=float64(n);return};p.f(n-1);p.f(n-2)}
func Run(n int) float64 {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
		{"receiver-affine", `package main
type S struct {x int}
func(p *S) f(n int) {if n<2{p.x*=3;p.x+=n;return};p.f(n-1);p.f(n-2)}
func Run(n int) int {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
		{"receiver-bitwise", `package main
type S struct {x uint64}
func(p *S) f(n int) {if n<2{p.x^=uint64(n);return};p.x&^=2;p.f(n-1);p.f(n-2)}
func Run(n int) uint64 {p:=&S{x:7};p.f(n);return p.x}`, interpreterMemoReceiver},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, err := NewContext(EnableBytecodeDispatch).LoadInterp("memo_roundtrip.go", tc.source)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			var installed bool
			for _, p := range i.funcs {
				if p.memoFlags == tc.kind {
					installed = true
				}
			}
			if !installed {
				t.Fatal("expected memo not installed")
			}
			b, err := i.ExportBytecode()
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if _, err = b.WriteTo(&buf); err != nil {
				t.Fatal(err)
			}
			j, err := NewContext(EnableBytecodeDispatch).LoadBytecode(&buf)
			if err != nil {
				t.Fatal(err)
			}
			defer j.UnsafeRelease()
			installed = false
			for _, p := range j.funcs {
				if p.memoFlags == tc.kind {
					installed = true
				}
			}
			if !installed {
				t.Fatal("loaded memo not installed")
			}
			for n := 0; n <= 14; n++ {
				want, err := i.RunFunc("Run", n)
				if err != nil {
					t.Fatal(err)
				}
				got, err := j.RunFunc("Run", n)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("n=%d got %v want %v", n, got, want)
				}
			}
		})
	}
}
