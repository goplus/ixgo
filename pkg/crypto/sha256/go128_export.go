// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package sha256

import (
	q "crypto/sha256"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/sha256", func() *reg.Package {
		return &reg.Package{
			Name: "sha256",
			Path: "crypto/sha256",
			Deps: map[string]string{
				"crypto":                         "crypto",
				"crypto/internal/boring":         "boring",
				"crypto/internal/fips140/check":  "check",
				"crypto/internal/fips140/sha256": "sha256",
				"crypto/subtle":                  "subtle",
				"hash":                           "hash",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"New":    reflect.ValueOf(q.New),
				"New224": reflect.ValueOf(q.New224),
				"Sum224": reflect.ValueOf(q.Sum224),
				"Sum256": reflect.ValueOf(q.Sum256),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"BlockSize": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.BlockSize))},
				"Size":      {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Size))},
				"Size224":   {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Size224))},
			},
		}
	})
}
