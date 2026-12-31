// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package aes

import (
	q "crypto/aes"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/aes", func() *reg.Package {
		return &reg.Package{
			Name: "aes",
			Path: "crypto/aes",
			Deps: map[string]string{
				"crypto/cipher":               "cipher",
				"crypto/internal/boring":      "boring",
				"crypto/internal/fips140/aes": "aes",
				"crypto/subtle":               "subtle",
				"internal/runtime/sys":        "sys",
				"strconv":                     "strconv",
				"unsafe":                      "unsafe",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"KeySizeError": reflect.TypeOf((*q.KeySizeError)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"NewCipher": reflect.ValueOf(q.NewCipher),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"BlockSize": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.BlockSize))},
			},
		}
	})
}
