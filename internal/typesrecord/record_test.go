/*
 * Copyright (c) 2022 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package typesrecord

import (
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"testing"

	"github.com/goplus/reflectx"
)

func TestMethodPathPrefixes(t *testing.T) {
	type leaf struct{ N int }
	type middle struct {
		Pad [3]int
		P   *leaf
		V   leaf
	}
	type outer struct {
		Pad byte
		M   middle
		P   *middle
	}
	for _, typ := range []reflect.Type{reflect.TypeOf(outer{}), reflect.TypeOf(&outer{})} {
		cache := methodPathPrefixes{typ: typ}
		for repeat := 0; repeat < 2; repeat++ {
			for _, fields := range [][]int{{1}, {2}, {1, 1}, {1, 2}, {2, 1}, {2, 2}} {
				for _, method := range []int{0, 1, 99, 100, 513} {
					index := append(append([]int(nil), fields...), method)
					want := indexsToString(typ, index)
					if got := cache.encode(index); got != want {
						t.Fatalf("%v %v: got %q, want %q", typ, index, got, want)
					}
					// Selections may share index storage; the cache must own its copy.
					index[0] = 0
				}
			}
		}
		if len(cache.entries) != 6 {
			t.Fatalf("got %d prefixes, want 6", len(cache.entries))
		}
	}
	fields := make([]reflect.StructField, maxMethodPathPrefixes+2)
	for i := range fields {
		fields[i] = reflect.StructField{Name: fmt.Sprintf("F%d", i), Type: reflect.TypeOf(leaf{})}
	}
	typ := reflect.StructOf(fields)
	cache := methodPathPrefixes{typ: typ}
	for repeat := 0; repeat < 2; repeat++ {
		for i := range fields {
			index := []int{i, repeat}
			if got, want := cache.encode(index), indexsToString(typ, index); got != want {
				t.Fatalf("wide path %v: got %q, want %q", index, got, want)
			}
		}
	}
	if len(cache.entries) != maxMethodPathPrefixes {
		t.Fatalf("cache size = %d, want %d", len(cache.entries), maxMethodPathPrefixes)
	}
}

func TestMethodPathPrefixesReceiverTypes(t *testing.T) {
	type leaf struct{ N int }
	type small struct {
		Pad   byte
		Value leaf
	}
	type large struct {
		Pad   [128]byte
		Value leaf
	}
	smallType, largeType := reflect.TypeOf(small{}), reflect.TypeOf(large{})
	caches := []methodPathPrefixes{{typ: smallType}, {typ: largeType}}
	if smallType.Field(1).Offset == largeType.Field(1).Offset {
		t.Fatal("test requires different field offsets")
	}
	for repeat := 0; repeat < 2; repeat++ {
		for i := range caches {
			index := []int{1, repeat}
			cache := &caches[i]
			if got, want := cache.encode(index), indexsToString(cache.typ, index); got != want {
				t.Fatalf("%v: got %q, want %q", cache.typ, got, want)
			}
		}
	}
}

func BenchmarkMethodPathPrefixes(b *testing.B) {
	type leaf struct{ N int }
	type outer struct {
		Pad      byte
		Embedded leaf
	}
	typ := reflect.TypeOf(outer{})
	for _, reuse := range []bool{false, true} {
		b.Run(fmt.Sprintf("reuse_%v", reuse), func(b *testing.B) {
			b.ReportAllocs()
			for n := 0; n < b.N; n++ {
				cache := methodPathPrefixes{typ: typ}
				for method := 0; method < 500; method++ {
					index := []int{1, method}
					var encoded string
					if reuse {
						encoded = cache.encode(index)
					} else {
						encoded = indexsToString(typ, index)
					}
					if len(encoded) == 0 {
						b.Fatal("empty encoding")
					}
				}
			}
		})
	}
}

func TestEmptyType(t *testing.T) {
	for _, kind := range []reflect.Kind{
		reflect.Array, reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Ptr, reflect.Slice, reflect.Struct, reflect.String,
	} {
		if emptyType(kind) == nil {
			t.Fatalf("emptyType %v", kind)
		}
	}
	_ = emptyType(reflect.Int)

}

// lookupOnlyLoader deliberately implements only the two type queries.
type lookupOnlyLoader struct {
	goType      types.Type
	runtimeType reflect.Type
}

func (l *lookupOnlyLoader) LookupReflect(t types.Type) (reflect.Type, bool) {
	if t == l.goType {
		return l.runtimeType, true
	}
	return nil, false
}

func (l *lookupOnlyLoader) LookupTypes(t reflect.Type) (types.Type, bool) {
	if t == l.runtimeType {
		return l.goType, true
	}
	return nil, false
}

func TestRecordUsesOriginalLoader(t *testing.T) {
	pkg := types.NewPackage("test/host", "host")
	native := types.NewNamed(types.NewTypeName(0, pkg, "Native", nil), types.Typ[types.Int], nil)
	type Native int
	loader := &lookupOnlyLoader{native, reflect.TypeFor[Native]()}
	r := New(reflectx.NewContext(), nil, loader, nil, nil, false)
	if r.Lookup != loader {
		t.Fatal("loader identity changed")
	}
	if got, _ := r.ToType(native); got != loader.runtimeType {
		t.Fatalf("ToType = %v", got)
	}
	if got, ok := r.LookupTypes(loader.runtimeType); !ok || got != native {
		t.Fatalf("LookupTypes = %v, %t", got, ok)
	}
}

func TestIsXGoOverloadFunc(t *testing.T) {
	pkg := types.NewPackage("p", "p")
	recv := types.NewVar(token.NoPos, pkg, "r", types.Typ[types.Int])
	methSig := types.NewSignatureType(recv, nil, nil, nil, nil, false)
	meth := types.NewFunc(token.NoPos, pkg, "M", methSig)
	iface := types.NewInterfaceType([]*types.Func{meth}, nil)
	iface.Complete()
	param := types.NewVar(token.NoPos, pkg, overloadArgs, iface)
	sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(param), nil, false)
	if !IsXGoOverloadFunc(sig) {
		t.Fatal("IsXGoOverloadFunc")
	}
	if IsXGoOverloadFunc(types.NewSignatureType(nil, nil, nil, nil, nil, false)) {
		t.Fatal("empty signature")
	}
}

func TestRecordUsesSuppliedContext(t *testing.T) {
	rctx := reflectx.NewContext()
	first := New(rctx, nil, nil, nil, nil, false)
	first.BindType(types.Typ[types.Int], reflect.TypeFor[int]())
	second := New(rctx, nil, nil, nil, nil, false)
	if first.Context != rctx || second.Context != rctx {
		t.Fatal("constructor changed the supplied context")
	}
	if _, ok := second.LookupLocalTypes(reflect.TypeFor[int]()); ok {
		t.Fatal("records sharing a context also shared a type binding")
	}
}

func TestNestedIndexWithoutMetadata(t *testing.T) {
	pkg := types.NewPackage("test/local", "local")
	named := types.NewNamed(types.NewTypeName(1, pkg, "T", nil), types.Typ[types.Int], nil)
	r := New(reflectx.NewContext(), nil, nil, nil, nil, false)
	if got := r.nestedIndex(named); got != 0 {
		t.Fatalf("nestedIndex without metadata = %d; want 0", got)
	}
}

type releaseMethodFinder struct{}

func (releaseMethodFinder) FindMethod(reflect.Type, *types.Func) func([]reflect.Value) []reflect.Value {
	return nil
}

func TestRecordRelease(t *testing.T) {
	r := New(reflectx.NewContext(), nil, &lookupOnlyLoader{}, releaseMethodFinder{}, nil, false)
	goType, runtimeType := types.Typ[types.Int], reflect.TypeFor[int]()
	r.BindType(goType, runtimeType)
	if got, ok := r.LookupLocalTypes(runtimeType); !ok || got != goType {
		t.Fatalf("type binding before Release = %v, %t", got, ok)
	}
	r.Release()
	if r.Lookup != nil || r.Finder != nil {
		t.Fatal("Release retained the host lookup or method finder")
	}
	if got, ok := r.LookupLocalTypes(runtimeType); ok {
		t.Fatalf("Release retained type binding %v", got)
	}
}

func TestLeaveInstanceWithoutEnter(t *testing.T) {
	r := New(reflectx.NewContext(), nil, nil, nil, nil, false)
	r.EnterInstance(nil, nil)
	r.LeaveInstance()
	defer func() {
		if got := recover(); got != "typesrecord: LeaveInstance without EnterInstance" {
			t.Errorf("LeaveInstance panic = %v; want an unmatched call diagnostic", got)
		}
		if r.ninst != 0 || len(r.nstack.targs) != 0 || len(r.nstack.cache) != 0 {
			t.Error("unmatched LeaveInstance changed the instance stack")
		}
	}()
	r.LeaveInstance()
}
