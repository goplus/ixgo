// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package bzip2

import (
	q "compress/bzip2"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("compress/bzip2", func() *reg.Package {
		return &reg.Package{
			Name: "bzip2",
			Path: "compress/bzip2",
			Deps: map[string]string{
				"bufio":  "bufio",
				"cmp":    "cmp",
				"io":     "io",
				"slices": "slices",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"StructuralError": reflect.TypeOf((*q.StructuralError)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"NewReader": reflect.ValueOf(q.NewReader),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
