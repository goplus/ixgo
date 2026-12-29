package bytecode_test

import (
	"reflect"
	"testing"

	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/backend/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func TestIntMapLookup(t *testing.T) {
	ctx := ixgo.NewContext(ixgo.DisableMemo)
	ctx.Backend = "bytecode"
	pkg, err := ctx.LoadFile("lookup.go", `package main
 type M map[int]int
 func Single(m map[int]int, k int) int { return m[k] }
 func Pair(m map[int]int, k int) (int, bool) { v, ok := m[k]; return v, ok }
 func Named(m M, k int) (int, bool) { v, ok := m[k]; return v, ok }
 `)
	if err != nil {
		t.Fatal(err)
	}
	i, err := bytecode.NewCompiler(ctx).Compile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer i.UnsafeRelease()
	if err := i.RunInit(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Single", "Pair", "Named"} {
		sym, ok := i.GetSymbol(name)
		if !ok {
			t.Fatalf("missing symbol %s", name)
		}
		fn, _, ok := i.LookupFunctionValue(sym)
		if !ok {
			t.Fatalf("missing function %s", name)
		}
		code, ok := fn.Dispatch.(bytecodeexec.Code)
		if !ok {
			t.Fatalf("%s dispatch = %T, want Code", name, fn.Dispatch)
		}
		lookups := 0
		for _, d := range code {
			if d.Op == obj.OpLookup {
				lookups++
				if got, want := d.Flags&bytecodeexec.CollectionFusedLookup != 0, name != "Single"; got != want {
					t.Fatalf("%s fused lookup = %v, want %v", name, got, want)
				}
				if got, want := d.Flags&bytecodeexec.CollectionIntMapLookup != 0, name != "Named"; got != want {
					t.Fatalf("%s native lookup = %v, want %v", name, got, want)
				}
			}
		}
		if lookups != 1 {
			t.Fatalf("%s has %d lookups, want 1", name, lookups)
		}
		for _, tc := range []struct {
			m        map[int]int
			k, value int
			found    bool
		}{
			{map[int]int{1: 900}, 1, 900, true},
			{map[int]int{1: 0}, 1, 0, true},
			{map[int]int{1: 900}, 2, 0, false},
			{nil, 1, 0, false},
		} {
			var want any = tc.value
			if name != "Single" {
				want = interp.Tuple{tc.value, tc.found}
			}
			if got, err := i.RunFunc(name, tc.m, tc.k); err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s(%v, %d) = %v, %v; want %v", name, tc.m, tc.k, got, err, want)
			}
		}
	}
}

func TestSharedCollectionExtracts(t *testing.T) {
	for _, tc := range []struct {
		name         string
		mode         ixgo.Mode
		next, lookup bool
	}{
		{"normal", 0, true, true},
		{"gc", ixgo.ExperimentalSupportGC, true, false},
		{"tracing", ixgo.EnableTracing, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := ixgo.NewContext(tc.mode | ixgo.DisableMemo)
			ctx.Backend = "bytecode"
			pkg, err := ctx.LoadFile("lookup.go", `package main
func Run(m map[int]int, key int) int {
	s := 0
	for k, v := range m { s += k+v }
	if v, ok := m[key]; ok { return s+2*v+1 }
	return s-1
}`)
			if err != nil {
				t.Fatal(err)
			}
			c := bytecode.NewCompiler(ctx)
			p, err := bytecode.ExportBytecode(c, pkg)
			if err != nil {
				t.Fatal(err)
			}
			i, err := c.Link(p)
			if err != nil {
				t.Fatal(err)
			}
			defer i.UnsafeRelease()
			if err := i.RunInit(); err != nil {
				t.Fatal(err)
			}
			sym, ok := i.GetSymbol("Run")
			if !ok {
				t.Fatal("missing Run")
			}
			fn, _, ok := i.LookupFunctionValue(sym)
			if !ok {
				t.Fatal("missing function Run")
			}
			code, ok := fn.Dispatch.(bytecodeexec.Code)
			if !ok {
				t.Fatalf("Run dispatch = %T, want Code", fn.Dispatch)
			}
			var next, lookup bool
			for _, d := range code {
				next = next || d.Next != nil
				lookup = lookup || d.Op == obj.OpLookup && d.Flags&bytecodeexec.CollectionFusedLookup != 0
			}
			if next != tc.next || lookup != tc.lookup {
				t.Fatalf("fused Next=%v Lookup=%v, want %v %v", next, lookup, tc.next, tc.lookup)
			}
			m := map[int]int{1: 0, 2: 5}
			for _, a := range []struct {
				m         map[int]int
				key, want int
			}{{m, 1, 9}, {m, 2, 19}, {m, 8, 7}, {nil, 1, -1}} {
				if got, err := i.RunFunc("Run", a.m, a.key); err != nil || got != a.want {
					t.Fatalf("Run(%v, %d) = %v, %v; want %d", a.m, a.key, got, err, a.want)
				}
			}
		})
	}
}
