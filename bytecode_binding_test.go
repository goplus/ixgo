//go:build instruction

package ixgo

import (
	"reflect"
	"testing"
)

// Keep source compilation outside the timer so binding changes are compared on
// the same steady-state execution paths.
func BenchmarkBytecodeBindingExecution(b *testing.B) {
	for _, name := range []string{"arithmetic", "pairLoop", "pair2Loop", "fibish"} {
		b.Run(name, func(b *testing.B) {
			i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding_bench.go", frameCallsSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			n := 1000
			var want any = 499500
			switch name {
			case "pairLoop":
				want = 1000000
			case "pair2Loop":
				want = 999000
			case "fibish":
				n, want = 20, Tuple{2584, 8362}
			}
			got, err := i.RunFunc(name, n)
			if err != nil || !reflect.DeepEqual(got, want) {
				b.Fatalf("got %v, %v; want %v", got, err, want)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := i.RunFunc(name, n); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	for _, name := range []string{"phi", "closure", "interfaceCall", "deferred", "recovered", "goroutine"} {
		b.Run(name, func(b *testing.B) {
			i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding_objects_bench.go", executionDescriptionSource)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(i.UnsafeRelease)
			b.ReportAllocs()
			for b.Loop() {
				if got, err := i.RunFunc(name); err != nil || got != 42 {
					b.Fatalf("got %v, %v; want 42", got, err)
				}
			}
		})
	}
}

func TestNumericBindingWithoutCompilerState(t *testing.T) {
	const source = `package main
 type number int
 func pair(n number)(number,number){return n+1,n+2}
 func Run(n number)number {
  a,b:=number(0),number(1)
  for j:=number(0);j<n;j++ { a,b=b,a+b }
  x,y:=pair(a)
  f:=func()number{return x+y+b}
  s:=[]number{x,y,f()}
  var v any=s[2]
  return v.(number)+number(len(s))
 }
 func Recur(n int)int {if n<2{return n};return Recur(n-1)+Recur(n-2)}
 func Entry()int {return int(Run(8))+Recur(9)}
 `
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding.go", source)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	want, err := i.RunFunc("Entry")
	if err != nil || want != 116 {
		t.Fatalf("got %v, %v; want 116", want, err)
	}
	inputs := make(map[*function]numericBindingInput)
	expected := make(map[*function]*numericPlan)
	for _, p := range i.funcs {
		if p.numeric != nil {
			inputs[p] = describeNumericBinding(p)
			expected[p] = p.numeric
		}
	}
	if len(inputs) == 0 {
		t.Fatal("missing numeric inputs")
	}
	for _, p := range i.funcs {
		p.functionCompilation = functionCompilation{}
		p.numeric = nil
	}
	for _, p := range i.funcs {
		for pc, d := range p.Code {
			if bindInstruction(i, d) == nil {
				t.Fatalf("missing executor at PC %d", pc)
			}
		}
		bindDispatch(p)
	}
	for p, input := range inputs {
		bindNumericPlan(p, input)
		old := expected[p]
		if p.numeric == nil || !reflect.DeepEqual(old.offsets, p.numeric.offsets) || !reflect.DeepEqual(old.widths, p.numeric.widths) || !reflect.DeepEqual(old.initial, p.numeric.initial) || old.leaf != p.numeric.leaf {
			t.Fatal("numeric layout changed after compiler state was released")
		}
		for pc, n := range old.code {
			got := p.numeric.code[pc]
			if !reflect.DeepEqual(n.reads, got.reads) || !reflect.DeepEqual(n.writes, got.writes) {
				t.Fatalf("boundary changed at PC %d", pc)
			}
		}
	}
	for j := 0; j < 3; j++ {
		got, err := i.RunFunc("Entry")
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v; want %v", got, err, want)
		}
	}
}

func TestNumericBindingPreservesWrappedExecution(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding_wrapped.go", `package main;func Run(n int)int{return n+1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := i.funcs[i.mainpkg.Func("Run")]
	input := describeNumericBinding(p)
	if p.numeric == nil {
		t.Fatal("missing initial numeric plan")
	}
	hits := 0
	execute := p.Instrs[0]
	p.Instrs[0] = func(fr *frame) { hits++; execute(fr) }
	bindDispatch(p)
	bindNumericPlan(p, input)
	if p.numeric != nil {
		t.Fatal("wrapped function retained numeric plan")
	}
	got, err := i.RunFunc("Run", 41)
	if err != nil || got != 42 || hits != 1 {
		t.Fatalf("got %v,%v; hits=%d", got, err, hits)
	}
}

func TestNumericBindingRequiresCompleteInput(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("binding_missing.go", `package main;func Run(n int)int{return n+1}`)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	p := i.funcs[i.mainpkg.Func("Run")]
	input := describeNumericBinding(p)
	input.boundaries = nil
	bindNumericPlan(p, input)
	if p.numeric != nil {
		t.Fatal("incomplete input retained numeric plan")
	}
	got, err := i.RunFunc("Run", 41)
	if err != nil || got != 42 {
		t.Fatalf("got %v,%v; want 42", got, err)
	}
}

func TestBytecodeDispatchRebindReusesStorage(t *testing.T) {
	i, err := NewContext(DisableMemo|EnableBytecodeDispatch).LoadInterp("dispatch_reuse.go", frameCallsSource)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	for _, f := range i.funcs {
		if len(f.dispatch) == 0 {
			continue
		}
		first := &f.dispatch[0]
		bindDispatch(f)
		if first != &f.dispatch[0] {
			t.Fatal("dispatch storage was replaced")
		}
	}
	got, err := i.RunFunc("pairLoop", 1000)
	if err != nil || got != 1000000 {
		t.Fatalf("got %v,%v", got, err)
	}
}
