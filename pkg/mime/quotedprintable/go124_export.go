// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package quotedprintable

import (
	q "mime/quotedprintable"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("mime/quotedprintable", func() *reg.Package {
		return &reg.Package{
			Name: "quotedprintable",
			Path: "mime/quotedprintable",
			Deps: map[string]string{
				"bufio": "bufio",
				"bytes": "bytes",
				"fmt":   "fmt",
				"io":    "io",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Reader": reflect.TypeOf((*q.Reader)(nil)).Elem(),
				"Writer": reflect.TypeOf((*q.Writer)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"NewReader": reflect.ValueOf(q.NewReader),
				"NewWriter": reflect.ValueOf(q.NewWriter),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
