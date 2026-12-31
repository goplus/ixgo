// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package cipher

import (
	q "crypto/cipher"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/cipher", func() *reg.Package {
		return &reg.Package{
			Name: "cipher",
			Path: "crypto/cipher",
			Deps: map[string]string{
				"bytes":                           "bytes",
				"crypto/internal/fips140/aes":     "aes",
				"crypto/internal/fips140/aes/gcm": "gcm",
				"crypto/internal/fips140/alias":   "alias",
				"crypto/internal/fips140only":     "fips140only",
				"crypto/subtle":                   "subtle",
				"errors":                          "errors",
				"internal/byteorder":              "byteorder",
				"internal/runtime/sys":            "sys",
				"io":                              "io",
				"unsafe":                          "unsafe",
			},
			Interfaces: map[string]reflect.Type{
				"AEAD":      reflect.TypeOf((*q.AEAD)(nil)).Elem(),
				"Block":     reflect.TypeOf((*q.Block)(nil)).Elem(),
				"BlockMode": reflect.TypeOf((*q.BlockMode)(nil)).Elem(),
				"Stream":    reflect.TypeOf((*q.Stream)(nil)).Elem(),
			},
			NamedTypes: map[string]reflect.Type{
				"StreamReader": reflect.TypeOf((*q.StreamReader)(nil)).Elem(),
				"StreamWriter": reflect.TypeOf((*q.StreamWriter)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"NewCBCDecrypter":       reflect.ValueOf(q.NewCBCDecrypter),
				"NewCBCEncrypter":       reflect.ValueOf(q.NewCBCEncrypter),
				"NewCFBDecrypter":       reflect.ValueOf(q.NewCFBDecrypter),
				"NewCFBEncrypter":       reflect.ValueOf(q.NewCFBEncrypter),
				"NewCTR":                reflect.ValueOf(q.NewCTR),
				"NewGCM":                reflect.ValueOf(q.NewGCM),
				"NewGCMWithNonceSize":   reflect.ValueOf(q.NewGCMWithNonceSize),
				"NewGCMWithRandomNonce": reflect.ValueOf(q.NewGCMWithRandomNonce),
				"NewGCMWithTagSize":     reflect.ValueOf(q.NewGCMWithTagSize),
				"NewOFB":                reflect.ValueOf(q.NewOFB),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
