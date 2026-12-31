// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package adler32

import (
	q "hash/adler32"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("hash/adler32", func() *reg.Package {
		return &reg.Package{
			Name: "adler32",
			Path: "hash/adler32",
			Deps: map[string]string{
				"errors":             "errors",
				"hash":               "hash",
				"internal/byteorder": "byteorder",
				"simd/archsimd":      "archsimd",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Checksum": reflect.ValueOf(q.Checksum),
				"New":      reflect.ValueOf(q.New),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"Size": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Size))},
			},
		}
	})
}
