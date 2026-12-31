// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package flate

import (
	q "compress/flate"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("compress/flate", func() *reg.Package {
		return &reg.Package{
			Name: "flate",
			Path: "compress/flate",
			Deps: map[string]string{
				"bufio":     "bufio",
				"errors":    "errors",
				"fmt":       "fmt",
				"io":        "io",
				"math":      "math",
				"math/bits": "bits",
				"slices":    "slices",
				"strconv":   "strconv",
				"sync":      "sync",
			},
			Interfaces: map[string]reflect.Type{
				"Reader":   reflect.TypeOf((*q.Reader)(nil)).Elem(),
				"Resetter": reflect.TypeOf((*q.Resetter)(nil)).Elem(),
			},
			NamedTypes: map[string]reflect.Type{
				"CorruptInputError": reflect.TypeOf((*q.CorruptInputError)(nil)).Elem(),
				"InternalError":     reflect.TypeOf((*q.InternalError)(nil)).Elem(),
				"ReadError":         reflect.TypeOf((*q.ReadError)(nil)).Elem(),
				"WriteError":        reflect.TypeOf((*q.WriteError)(nil)).Elem(),
				"Writer":            reflect.TypeOf((*q.Writer)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"NewReader":     reflect.ValueOf(q.NewReader),
				"NewReaderDict": reflect.ValueOf(q.NewReaderDict),
				"NewWriter":     reflect.ValueOf(q.NewWriter),
				"NewWriterDict": reflect.ValueOf(q.NewWriterDict),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"BestCompression":    {Typ: "untyped int", Value: constant.MakeInt64(int64(q.BestCompression))},
				"BestSpeed":          {Typ: "untyped int", Value: constant.MakeInt64(int64(q.BestSpeed))},
				"DefaultCompression": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.DefaultCompression))},
				"HuffmanOnly":        {Typ: "untyped int", Value: constant.MakeInt64(int64(q.HuffmanOnly))},
				"NoCompression":      {Typ: "untyped int", Value: constant.MakeInt64(int64(q.NoCompression))},
			},
		}
	})
}
