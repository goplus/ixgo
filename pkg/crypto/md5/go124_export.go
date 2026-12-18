// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package md5

import (
	q "crypto/md5"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/md5", func() *reg.Package {
		return &reg.Package{
			Name: "md5",
			Path: "crypto/md5",
			Deps: map[string]string{
				"crypto":                      "crypto",
				"crypto/internal/fips140only": "fips140only",
				"errors":                      "errors",
				"hash":                        "hash",
				"internal/byteorder":          "byteorder",
				"math/bits":                   "bits",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"New": reflect.ValueOf(q.New),
				"Sum": reflect.ValueOf(q.Sum),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"BlockSize": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.BlockSize))},
				"Size":      {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Size))},
			},
		}
	})
}
