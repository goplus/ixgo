// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package base64

import (
	q "encoding/base64"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("encoding/base64", func() *reg.Package {
		return &reg.Package{
			Name: "base64",
			Path: "encoding/base64",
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
				"RawStdEncoding": reflect.ValueOf(&q.RawStdEncoding),
				"RawURLEncoding": reflect.ValueOf(&q.RawURLEncoding),
				"StdEncoding":    reflect.ValueOf(&q.StdEncoding),
				"URLEncoding":    reflect.ValueOf(&q.URLEncoding),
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
