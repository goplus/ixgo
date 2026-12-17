// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package hash

import (
	q "hash"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("hash", func() *reg.Package {
		return &reg.Package{
			Name: "hash",
			Path: "hash",
			Deps: map[string]string{
				"io": "io",
			},
			Interfaces: map[string]reflect.Type{
				"Hash":   reflect.TypeOf((*q.Hash)(nil)).Elem(),
				"Hash32": reflect.TypeOf((*q.Hash32)(nil)).Elem(),
				"Hash64": reflect.TypeOf((*q.Hash64)(nil)).Elem(),
			},
			NamedTypes:    map[string]reflect.Type{},
			AliasTypes:    map[string]reflect.Type{},
			Vars:          map[string]reflect.Value{},
			Funcs:         map[string]reflect.Value{},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
