// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package pbkdf2

import (
	_ "crypto/pbkdf2"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/pbkdf2", func() *reg.Package {
		return &reg.Package{
			Name: "pbkdf2",
			Path: "crypto/pbkdf2",
			Deps: map[string]string{
				"crypto/internal/fips140/pbkdf2": "pbkdf2",
				"crypto/internal/fips140hash":    "fips140hash",
				"crypto/internal/fips140only":    "fips140only",
				"crypto/subtle":                  "subtle",
				"errors":                         "errors",
				"hash":                           "hash",
			},
		}
	})
}
