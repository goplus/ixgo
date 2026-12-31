// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package mlkem

import (
	q "crypto/mlkem"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("crypto/mlkem", func() *reg.Package {
		return &reg.Package{
			Name: "mlkem",
			Path: "crypto/mlkem",
			Deps: map[string]string{
				"crypto":                        "crypto",
				"crypto/internal/fips140/mlkem": "mlkem",
				"crypto/subtle":                 "subtle",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"DecapsulationKey1024": reflect.TypeOf((*q.DecapsulationKey1024)(nil)).Elem(),
				"DecapsulationKey768":  reflect.TypeOf((*q.DecapsulationKey768)(nil)).Elem(),
				"EncapsulationKey1024": reflect.TypeOf((*q.EncapsulationKey1024)(nil)).Elem(),
				"EncapsulationKey768":  reflect.TypeOf((*q.EncapsulationKey768)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"GenerateKey1024":         reflect.ValueOf(q.GenerateKey1024),
				"GenerateKey768":          reflect.ValueOf(q.GenerateKey768),
				"NewDecapsulationKey1024": reflect.ValueOf(q.NewDecapsulationKey1024),
				"NewDecapsulationKey768":  reflect.ValueOf(q.NewDecapsulationKey768),
				"NewEncapsulationKey1024": reflect.ValueOf(q.NewEncapsulationKey1024),
				"NewEncapsulationKey768":  reflect.ValueOf(q.NewEncapsulationKey768),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"CiphertextSize1024":       {Typ: "untyped int", Value: constant.MakeInt64(int64(q.CiphertextSize1024))},
				"CiphertextSize768":        {Typ: "untyped int", Value: constant.MakeInt64(int64(q.CiphertextSize768))},
				"EncapsulationKeySize1024": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.EncapsulationKeySize1024))},
				"EncapsulationKeySize768":  {Typ: "untyped int", Value: constant.MakeInt64(int64(q.EncapsulationKeySize768))},
				"SeedSize":                 {Typ: "untyped int", Value: constant.MakeInt64(int64(q.SeedSize))},
				"SharedKeySize":            {Typ: "untyped int", Value: constant.MakeInt64(int64(q.SharedKeySize))},
			},
		}
	})
}
