package bytecodeexec

import (
	"bytes"
	"reflect"
	"unsafe"
)

// Comparer reports equality of two values addressed by p and q.
type Comparer func(p, q unsafe.Pointer) bool

type cmpKind uint8

const (
	cmpBytes cmpKind = iota
	cmpFloat32
	cmpFloat64
	cmpComplex64
	cmpComplex128
	cmpString
)

type cmpRun struct {
	off  uintptr
	n    int
	size uintptr
	kind cmpKind
}

func addCompareRun(runs *[]cmpRun, kind cmpKind, off, size uintptr, n int) {
	if n == 0 || size == 0 {
		return
	}
	if len(*runs) != 0 {
		last := &(*runs)[len(*runs)-1]
		if last.kind == kind && last.off+uintptr(last.n)*last.size == off {
			last.n += n
			return
		}
	}
	*runs = append(*runs, cmpRun{off: off, n: n, size: size, kind: kind})
}

func collectCompareRuns(t reflect.Type, base uintptr, runs *[]cmpRun) bool {
	switch t.Kind() {
	case reflect.Array:
		elem := t.Elem()
		size := elem.Size()
		n := t.Len()
		for i := 0; i < n; i++ {
			if !collectCompareRuns(elem, base+uintptr(i)*size, runs) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Name == "_" {
				continue
			}
			if !collectCompareRuns(f.Type, base+f.Offset, runs) {
				return false
			}
		}
		return true
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		addCompareRun(runs, cmpBytes, base, 1, int(t.Size()))
		return true
	case reflect.Float32:
		addCompareRun(runs, cmpFloat32, base, 4, 1)
		return true
	case reflect.Float64:
		addCompareRun(runs, cmpFloat64, base, 8, 1)
		return true
	case reflect.Complex64:
		addCompareRun(runs, cmpComplex64, base, 8, 1)
		return true
	case reflect.Complex128:
		addCompareRun(runs, cmpComplex128, base, 16, 1)
		return true
	case reflect.String:
		addCompareRun(runs, cmpString, base, t.Size(), 1)
		return true
	}
	return false
}

// IsDirectIface reports whether a value of t is stored directly in an
// interface data word. Struct and array types that reduce to a single
// pointer-like element are direct; xtype.Pointer returns that element instead
// of the address of the value for such interfaces, so they cannot be compared
// or converted through an unsafe pointer.
func IsDirectIface(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Pointer, reflect.Chan, reflect.Map, reflect.Func, reflect.UnsafePointer:
		return true
	case reflect.Array:
		return t.Len() == 1 && IsDirectIface(t.Elem())
	case reflect.Struct:
		return t.NumField() == 1 && IsDirectIface(t.Field(0).Type)
	}
	return false
}

// BindComparer builds a direct comparator for concrete comparable struct and
// array types, avoiding the generic equality routines of runtime-created
// types. It returns nil for types that need the generic reflect path.
func BindComparer(t reflect.Type) Comparer {
	if t == nil || !t.Comparable() {
		return nil
	}
	switch t.Kind() {
	case reflect.Struct, reflect.Array:
	default:
		return nil
	}
	if IsDirectIface(t) {
		return nil
	}
	var runs []cmpRun
	if !collectCompareRuns(t, 0, &runs) {
		return nil
	}
	if len(runs) == 0 {
		return func(p, q unsafe.Pointer) bool { return true }
	}
	return func(p, q unsafe.Pointer) bool {
		for i := range runs {
			r := &runs[i]
			a := unsafe.Add(p, r.off)
			b := unsafe.Add(q, r.off)
			switch r.kind {
			case cmpBytes:
				if !bytes.Equal(unsafe.Slice((*byte)(a), r.n), unsafe.Slice((*byte)(b), r.n)) {
					return false
				}
			case cmpFloat32:
				xs := unsafe.Slice((*float32)(a), r.n)
				ys := unsafe.Slice((*float32)(b), r.n)
				for j := range xs {
					if xs[j] != ys[j] {
						return false
					}
				}
			case cmpFloat64:
				xs := unsafe.Slice((*float64)(a), r.n)
				ys := unsafe.Slice((*float64)(b), r.n)
				for j := range xs {
					if xs[j] != ys[j] {
						return false
					}
				}
			case cmpComplex64:
				xs := unsafe.Slice((*complex64)(a), r.n)
				ys := unsafe.Slice((*complex64)(b), r.n)
				for j := range xs {
					if xs[j] != ys[j] {
						return false
					}
				}
			case cmpComplex128:
				xs := unsafe.Slice((*complex128)(a), r.n)
				ys := unsafe.Slice((*complex128)(b), r.n)
				for j := range xs {
					if xs[j] != ys[j] {
						return false
					}
				}
			case cmpString:
				xs := unsafe.Slice((*string)(a), r.n)
				ys := unsafe.Slice((*string)(b), r.n)
				for j := range xs {
					if xs[j] != ys[j] {
						return false
					}
				}
			}
		}
		return true
	}
}
