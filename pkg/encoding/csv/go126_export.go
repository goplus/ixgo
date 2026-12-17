// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package csv

import (
	q "encoding/csv"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("encoding/csv", func() *reg.Package {
		return &reg.Package{
			Name: "csv",
			Path: "encoding/csv",
			Deps: map[string]string{
				"bufio":        "bufio",
				"bytes":        "bytes",
				"errors":       "errors",
				"fmt":          "fmt",
				"io":           "io",
				"strings":      "strings",
				"unicode":      "unicode",
				"unicode/utf8": "utf8",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"ParseError": reflect.TypeOf((*q.ParseError)(nil)).Elem(),
				"Reader":     reflect.TypeOf((*q.Reader)(nil)).Elem(),
				"Writer":     reflect.TypeOf((*q.Writer)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars: map[string]reflect.Value{
				"ErrBareQuote":     reflect.ValueOf(&q.ErrBareQuote),
				"ErrFieldCount":    reflect.ValueOf(&q.ErrFieldCount),
				"ErrQuote":         reflect.ValueOf(&q.ErrQuote),
				"ErrTrailingComma": reflect.ValueOf(&q.ErrTrailingComma),
			},
			Funcs: map[string]reflect.Value{
				"NewReader": reflect.ValueOf(q.NewReader),
				"NewWriter": reflect.ValueOf(q.NewWriter),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
