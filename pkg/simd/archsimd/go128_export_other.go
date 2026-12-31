// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28 && !amd64 && !arm64 && !wasm && !wasm32
// +build go1.28,!amd64,!arm64,!wasm,!wasm32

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
			"internal/cpu": "cpu",
			"unsafe":       "unsafe",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"ARM64Features": reflect.TypeOf((*q.ARM64Features)(nil)).Elem(),
			"X86Features":   reflect.TypeOf((*q.X86Features)(nil)).Elem(),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars: map[string]reflect.Value{
			"ARM64": reflect.ValueOf(&q.ARM64),
			"X86":   reflect.ValueOf(&q.X86),
		},
		Funcs:         map[string]reflect.Value{},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
