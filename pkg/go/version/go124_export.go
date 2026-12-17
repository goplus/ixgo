// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.24 && !go1.25
// +build go1.24,!go1.25

package version

import (
	q "go/version"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("go/version", func() *reg.Package {
		return &reg.Package{
			Name: "version",
			Path: "go/version",
			Deps: map[string]string{
				"internal/gover": "gover",
				"strings":        "strings",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Compare": reflect.ValueOf(q.Compare),
				"IsValid": reflect.ValueOf(q.IsValid),
				"Lang":    reflect.ValueOf(q.Lang),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
