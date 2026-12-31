// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package base32

import (
	q "encoding/base32"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("encoding/base32", func() *reg.Package {
		return &reg.Package{
			Name: "base32",
			Path: "encoding/base32",
			Deps: map[string]string{
				"internal/byteorder": "byteorder",
				"io":                 "io",
				"math":               "math",
				"slices":             "slices",
				"strconv":            "strconv",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"CorruptInputError": reflect.TypeOf((*q.CorruptInputError)(nil)).Elem(),
				"Encoding":          reflect.TypeOf((*q.Encoding)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars: map[string]reflect.Value{
				"HexEncoding": reflect.ValueOf(&q.HexEncoding),
				"StdEncoding": reflect.ValueOf(&q.StdEncoding),
			},
			Funcs: map[string]reflect.Value{
				"NewDecoder":  reflect.ValueOf(q.NewDecoder),
				"NewEncoder":  reflect.ValueOf(q.NewEncoder),
				"NewEncoding": reflect.ValueOf(q.NewEncoding),
			},
			TypedConsts: map[string]reg.TypedConst{
				"NoPadding":  {Typ: reflect.TypeOf(q.NoPadding), Value: constant.MakeInt64(int64(q.NoPadding))},
				"StdPadding": {Typ: reflect.TypeOf(q.StdPadding), Value: constant.MakeInt64(int64(q.StdPadding))},
			},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
