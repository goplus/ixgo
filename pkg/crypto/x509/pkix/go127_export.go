// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package pkix

import (
	q "crypto/x509/pkix"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/x509/pkix", func() *reg.Package {
		return &reg.Package{
			Name: "pkix",
			Path: "crypto/x509/pkix",
			Deps: map[string]string{
				"encoding/asn1": "asn1",
				"encoding/hex":  "hex",
				"fmt":           "fmt",
				"math/big":      "big",
				"strings":       "strings",
				"time":          "time",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"AlgorithmIdentifier":          reflect.TypeOf((*q.AlgorithmIdentifier)(nil)).Elem(),
				"AttributeTypeAndValue":        reflect.TypeOf((*q.AttributeTypeAndValue)(nil)).Elem(),
				"AttributeTypeAndValueSET":     reflect.TypeOf((*q.AttributeTypeAndValueSET)(nil)).Elem(),
				"CertificateList":              reflect.TypeOf((*q.CertificateList)(nil)).Elem(),
				"Extension":                    reflect.TypeOf((*q.Extension)(nil)).Elem(),
				"Name":                         reflect.TypeOf((*q.Name)(nil)).Elem(),
				"RDNSequence":                  reflect.TypeOf((*q.RDNSequence)(nil)).Elem(),
				"RelativeDistinguishedNameSET": reflect.TypeOf((*q.RelativeDistinguishedNameSET)(nil)).Elem(),
				"RevokedCertificate":           reflect.TypeOf((*q.RevokedCertificate)(nil)).Elem(),
				"TBSCertificateList":           reflect.TypeOf((*q.TBSCertificateList)(nil)).Elem(),
			},
			AliasTypes:    map[string]reflect.Type{},
			Vars:          map[string]reflect.Value{},
			Funcs:         map[string]reflect.Value{},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
