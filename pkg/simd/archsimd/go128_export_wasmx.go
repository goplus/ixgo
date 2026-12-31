// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28 && (wasm || wasm32)
// +build go1.28
// +build wasm wasm32

package archsimd

import (
	q "simd/archsimd"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "archsimd",
		Path: "simd/archsimd",
		Deps: map[string]string{
			"internal/cpu":          "cpu",
			"math/bits":             "bits",
			"simd/internal/simdfmt": "simdfmt",
			"unsafe":                "unsafe",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"ARM64Features": reflect.TypeOf((*q.ARM64Features)(nil)).Elem(),
			"Float32x4":     reflect.TypeOf((*q.Float32x4)(nil)).Elem(),
			"Float64x2":     reflect.TypeOf((*q.Float64x2)(nil)).Elem(),
			"Int16x8":       reflect.TypeOf((*q.Int16x8)(nil)).Elem(),
			"Int32x4":       reflect.TypeOf((*q.Int32x4)(nil)).Elem(),
			"Int64x2":       reflect.TypeOf((*q.Int64x2)(nil)).Elem(),
			"Int8x16":       reflect.TypeOf((*q.Int8x16)(nil)).Elem(),
			"Mask16x8":      reflect.TypeOf((*q.Mask16x8)(nil)).Elem(),
			"Mask32x4":      reflect.TypeOf((*q.Mask32x4)(nil)).Elem(),
			"Mask64x2":      reflect.TypeOf((*q.Mask64x2)(nil)).Elem(),
			"Mask8x16":      reflect.TypeOf((*q.Mask8x16)(nil)).Elem(),
			"Uint16x8":      reflect.TypeOf((*q.Uint16x8)(nil)).Elem(),
			"Uint32x4":      reflect.TypeOf((*q.Uint32x4)(nil)).Elem(),
			"Uint64x2":      reflect.TypeOf((*q.Uint64x2)(nil)).Elem(),
			"Uint8x16":      reflect.TypeOf((*q.Uint8x16)(nil)).Elem(),
			"X86Features":   reflect.TypeOf((*q.X86Features)(nil)).Elem(),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars: map[string]reflect.Value{
			"ARM64": reflect.ValueOf(&q.ARM64),
			"X86":   reflect.ValueOf(&q.X86),
		},
		Funcs: map[string]reflect.Value{
			"BroadcastFloat32x4": reflect.ValueOf(q.BroadcastFloat32x4),
			"BroadcastFloat64x2": reflect.ValueOf(q.BroadcastFloat64x2),
			"BroadcastInt16x8":   reflect.ValueOf(q.BroadcastInt16x8),
			"BroadcastInt32x4":   reflect.ValueOf(q.BroadcastInt32x4),
			"BroadcastInt64x2":   reflect.ValueOf(q.BroadcastInt64x2),
			"BroadcastInt8x16":   reflect.ValueOf(q.BroadcastInt8x16),
			"BroadcastUint16x8":  reflect.ValueOf(q.BroadcastUint16x8),
			"BroadcastUint32x4":  reflect.ValueOf(q.BroadcastUint32x4),
			"BroadcastUint64x2":  reflect.ValueOf(q.BroadcastUint64x2),
			"BroadcastUint8x16":  reflect.ValueOf(q.BroadcastUint8x16),
			"LoadFloat32x4":      reflect.ValueOf(q.LoadFloat32x4),
			"LoadFloat32x4Array": reflect.ValueOf(q.LoadFloat32x4Array),
			"LoadFloat32x4Part":  reflect.ValueOf(q.LoadFloat32x4Part),
			"LoadFloat64x2":      reflect.ValueOf(q.LoadFloat64x2),
			"LoadFloat64x2Array": reflect.ValueOf(q.LoadFloat64x2Array),
			"LoadFloat64x2Part":  reflect.ValueOf(q.LoadFloat64x2Part),
			"LoadInt16x8":        reflect.ValueOf(q.LoadInt16x8),
			"LoadInt16x8Array":   reflect.ValueOf(q.LoadInt16x8Array),
			"LoadInt16x8Part":    reflect.ValueOf(q.LoadInt16x8Part),
			"LoadInt32x4":        reflect.ValueOf(q.LoadInt32x4),
			"LoadInt32x4Array":   reflect.ValueOf(q.LoadInt32x4Array),
			"LoadInt32x4Part":    reflect.ValueOf(q.LoadInt32x4Part),
			"LoadInt64x2":        reflect.ValueOf(q.LoadInt64x2),
			"LoadInt64x2Array":   reflect.ValueOf(q.LoadInt64x2Array),
			"LoadInt64x2Part":    reflect.ValueOf(q.LoadInt64x2Part),
			"LoadInt8x16":        reflect.ValueOf(q.LoadInt8x16),
			"LoadInt8x16Array":   reflect.ValueOf(q.LoadInt8x16Array),
			"LoadInt8x16Part":    reflect.ValueOf(q.LoadInt8x16Part),
			"LoadUint16x8":       reflect.ValueOf(q.LoadUint16x8),
			"LoadUint16x8Array":  reflect.ValueOf(q.LoadUint16x8Array),
			"LoadUint16x8Part":   reflect.ValueOf(q.LoadUint16x8Part),
			"LoadUint32x4":       reflect.ValueOf(q.LoadUint32x4),
			"LoadUint32x4Array":  reflect.ValueOf(q.LoadUint32x4Array),
			"LoadUint32x4Part":   reflect.ValueOf(q.LoadUint32x4Part),
			"LoadUint64x2":       reflect.ValueOf(q.LoadUint64x2),
			"LoadUint64x2Array":  reflect.ValueOf(q.LoadUint64x2Array),
			"LoadUint64x2Part":   reflect.ValueOf(q.LoadUint64x2Part),
			"LoadUint8x16":       reflect.ValueOf(q.LoadUint8x16),
			"LoadUint8x16Array":  reflect.ValueOf(q.LoadUint8x16Array),
			"LoadUint8x16Part":   reflect.ValueOf(q.LoadUint8x16Part),
		},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
