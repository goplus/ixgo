// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package hmac

import (
	q "crypto/hmac"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/hmac", func() *reg.Package {
		return &reg.Package{
			Name: "hmac",
			Path: "crypto/hmac",
			Deps: map[string]string{
				"crypto/internal/boring":        "boring",
				"crypto/internal/fips140/check": "check",
				"crypto/internal/fips140/hmac":  "hmac",
				"crypto/internal/fips140hash":   "fips140hash",
				"crypto/internal/fips140only":   "fips140only",
				"crypto/subtle":                 "subtle",
				"hash":                          "hash",
				"internal/runtime/sys":          "sys",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Equal": reflect.ValueOf(q.Equal),
				"New":   reflect.ValueOf(q.New),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
