// export by github.com/goplus/ixgo/cmd/qexp

package types

import (
	q "github.com/goplus/xgo/tpl/types"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/tpl/types", func() *reg.Package {
		return &reg.Package{
			Name: "types",
			Path: "github.com/goplus/xgo/tpl/types",
			Deps: map[string]string{
				"github.com/goplus/xgo/tpl/token": "token",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Token": reflect.TypeOf((*q.Token)(nil)).Elem(),
			},
			AliasTypes:    map[string]reflect.Type{},
			Vars:          map[string]reflect.Value{},
			Funcs:         map[string]reflect.Value{},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
