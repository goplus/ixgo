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
