// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package gzip

import (
	q "compress/gzip"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("compress/gzip", func() *reg.Package {
		return &reg.Package{
			Name: "gzip",
			Path: "compress/gzip",
			Deps: map[string]string{
				"bufio":           "bufio",
				"compress/flate":  "flate",
				"encoding/binary": "binary",
				"errors":          "errors",
				"fmt":             "fmt",
				"hash/crc32":      "crc32",
				"io":              "io",
				"time":            "time",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Header": reflect.TypeOf((*q.Header)(nil)).Elem(),
				"Reader": reflect.TypeOf((*q.Reader)(nil)).Elem(),
				"Writer": reflect.TypeOf((*q.Writer)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars: map[string]reflect.Value{
				"ErrChecksum": reflect.ValueOf(&q.ErrChecksum),
				"ErrHeader":   reflect.ValueOf(&q.ErrHeader),
			},
			Funcs: map[string]reflect.Value{
				"NewReader":      reflect.ValueOf(q.NewReader),
				"NewWriter":      reflect.ValueOf(q.NewWriter),
				"NewWriterLevel": reflect.ValueOf(q.NewWriterLevel),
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
