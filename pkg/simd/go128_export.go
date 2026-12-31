// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package simd

import (
	q "simd"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "simd",
		Path: "simd",
		Deps: map[string]string{
			"internal/cpu":         "cpu",
			"internal/godebug":     "godebug",
			"simd/archsimd":        "archsimd",
			"simd/internal/bridge": "bridge",
			"strconv":              "strconv",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"Float32s": reflect.TypeOf((*q.Float32s)(nil)).Elem(),
			"Float64s": reflect.TypeOf((*q.Float64s)(nil)).Elem(),
			"Int16s":   reflect.TypeOf((*q.Int16s)(nil)).Elem(),
			"Int32s":   reflect.TypeOf((*q.Int32s)(nil)).Elem(),
			"Int64s":   reflect.TypeOf((*q.Int64s)(nil)).Elem(),
			"Int8s":    reflect.TypeOf((*q.Int8s)(nil)).Elem(),
			"Mask16s":  reflect.TypeOf((*q.Mask16s)(nil)).Elem(),
			"Mask32s":  reflect.TypeOf((*q.Mask32s)(nil)).Elem(),
			"Mask64s":  reflect.TypeOf((*q.Mask64s)(nil)).Elem(),
			"Mask8s":   reflect.TypeOf((*q.Mask8s)(nil)).Elem(),
			"Uint16s":  reflect.TypeOf((*q.Uint16s)(nil)).Elem(),
			"Uint32s":  reflect.TypeOf((*q.Uint32s)(nil)).Elem(),
			"Uint64s":  reflect.TypeOf((*q.Uint64s)(nil)).Elem(),
			"Uint8s":   reflect.TypeOf((*q.Uint8s)(nil)).Elem(),
		},
		AliasTypes: map[string]reflect.Type{
			"Float32s": reflect.TypeOf((*q.Float32s)(nil)).Elem(),
			"Float64s": reflect.TypeOf((*q.Float64s)(nil)).Elem(),
			"Int16s":   reflect.TypeOf((*q.Int16s)(nil)).Elem(),
			"Int32s":   reflect.TypeOf((*q.Int32s)(nil)).Elem(),
			"Int64s":   reflect.TypeOf((*q.Int64s)(nil)).Elem(),
			"Int8s":    reflect.TypeOf((*q.Int8s)(nil)).Elem(),
			"Mask16s":  reflect.TypeOf((*q.Mask16s)(nil)).Elem(),
			"Mask32s":  reflect.TypeOf((*q.Mask32s)(nil)).Elem(),
			"Mask64s":  reflect.TypeOf((*q.Mask64s)(nil)).Elem(),
			"Mask8s":   reflect.TypeOf((*q.Mask8s)(nil)).Elem(),
			"Uint16s":  reflect.TypeOf((*q.Uint16s)(nil)).Elem(),
			"Uint32s":  reflect.TypeOf((*q.Uint32s)(nil)).Elem(),
			"Uint64s":  reflect.TypeOf((*q.Uint64s)(nil)).Elem(),
			"Uint8s":   reflect.TypeOf((*q.Uint8s)(nil)).Elem(),
		},
		Vars: map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"BroadcastFloat32s": reflect.ValueOf(q.BroadcastFloat32s),
			"BroadcastFloat64s": reflect.ValueOf(q.BroadcastFloat64s),
			"BroadcastInt16s":   reflect.ValueOf(q.BroadcastInt16s),
			"BroadcastInt32s":   reflect.ValueOf(q.BroadcastInt32s),
			"BroadcastInt64s":   reflect.ValueOf(q.BroadcastInt64s),
			"BroadcastInt8s":    reflect.ValueOf(q.BroadcastInt8s),
			"BroadcastUint16s":  reflect.ValueOf(q.BroadcastUint16s),
			"BroadcastUint32s":  reflect.ValueOf(q.BroadcastUint32s),
			"BroadcastUint64s":  reflect.ValueOf(q.BroadcastUint64s),
			"BroadcastUint8s":   reflect.ValueOf(q.BroadcastUint8s),
			"Emulated":          reflect.ValueOf(q.Emulated),
			"LoadFloat32s":      reflect.ValueOf(q.LoadFloat32s),
			"LoadFloat32sPart":  reflect.ValueOf(q.LoadFloat32sPart),
			"LoadFloat64s":      reflect.ValueOf(q.LoadFloat64s),
			"LoadFloat64sPart":  reflect.ValueOf(q.LoadFloat64sPart),
			"LoadInt16s":        reflect.ValueOf(q.LoadInt16s),
			"LoadInt16sPart":    reflect.ValueOf(q.LoadInt16sPart),
			"LoadInt32s":        reflect.ValueOf(q.LoadInt32s),
			"LoadInt32sPart":    reflect.ValueOf(q.LoadInt32sPart),
			"LoadInt64s":        reflect.ValueOf(q.LoadInt64s),
			"LoadInt64sPart":    reflect.ValueOf(q.LoadInt64sPart),
			"LoadInt8s":         reflect.ValueOf(q.LoadInt8s),
			"LoadInt8sPart":     reflect.ValueOf(q.LoadInt8sPart),
			"LoadUint16s":       reflect.ValueOf(q.LoadUint16s),
			"LoadUint16sPart":   reflect.ValueOf(q.LoadUint16sPart),
			"LoadUint32s":       reflect.ValueOf(q.LoadUint32s),
			"LoadUint32sPart":   reflect.ValueOf(q.LoadUint32sPart),
			"LoadUint64s":       reflect.ValueOf(q.LoadUint64s),
			"LoadUint64sPart":   reflect.ValueOf(q.LoadUint64sPart),
			"LoadUint8s":        reflect.ValueOf(q.LoadUint8s),
			"LoadUint8sPart":    reflect.ValueOf(q.LoadUint8sPart),
			"VectorBits":        reflect.ValueOf(q.VectorBits),
		},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
