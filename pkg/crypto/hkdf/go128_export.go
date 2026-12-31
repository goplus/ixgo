// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package hkdf

import (
	_ "crypto/hkdf"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/hkdf", func() *reg.Package {
		return &reg.Package{
			Name: "hkdf",
			Path: "crypto/hkdf",
			Deps: map[string]string{
				"crypto/internal/fips140/hkdf": "hkdf",
				"crypto/internal/fips140hash":  "fips140hash",
				"crypto/internal/fips140only":  "fips140only",
				"crypto/subtle":                "subtle",
				"errors":                       "errors",
				"hash":                         "hash",
			},
		}
	})
}
