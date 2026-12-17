// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package rc4

import (
	q "crypto/rc4"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/rc4", func() *reg.Package {
		return &reg.Package{
			Name: "rc4",
			Path: "crypto/rc4",
			Deps: map[string]string{
				"crypto/internal/fips140/alias": "alias",
				"crypto/internal/fips140only":   "fips140only",
				"errors":                        "errors",
				"strconv":                       "strconv",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Cipher":       reflect.TypeOf((*q.Cipher)(nil)).Elem(),
				"KeySizeError": reflect.TypeOf((*q.KeySizeError)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"NewCipher": reflect.ValueOf(q.NewCipher),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
