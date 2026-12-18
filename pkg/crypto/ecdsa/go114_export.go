// export by github.com/goplus/ixgo/cmd/qexp

//+build go1.14,!go1.15

package ecdsa

import (
	q "crypto/ecdsa"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name: "ecdsa",
		Path: "crypto/ecdsa",
		Deps: map[string]string{
			"crypto":                   "crypto",
			"crypto/aes":               "aes",
			"crypto/cipher":            "cipher",
			"crypto/elliptic":          "elliptic",
			"crypto/internal/randutil": "randutil",
			"crypto/sha512":            "sha512",
			"encoding/asn1":            "asn1",
			"errors":                   "errors",
			"io":                       "io",
			"math/big":                 "big",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"PrivateKey": reflect.TypeOf((*q.PrivateKey)(nil)).Elem(),
			"PublicKey":  reflect.TypeOf((*q.PublicKey)(nil)).Elem(),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"GenerateKey": reflect.ValueOf(q.GenerateKey),
			"Sign":        reflect.ValueOf(q.Sign),
			"Verify":      reflect.ValueOf(q.Verify),
		},
		TypedConsts:   map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{},
	})
}
