// export by github.com/goplus/ixgo/cmd/qexp

package math

import (
	q "github.com/goplus/xgo/tpl/variant/math"

	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/tpl/variant/math", func() *reg.Package {
		return &reg.Package{
			Name: "math",
			Path: "github.com/goplus/xgo/tpl/variant/math",
			Deps: map[string]string{
				"github.com/goplus/xgo/tpl/token":   "token",
				"github.com/goplus/xgo/tpl/variant": "variant",
				"math":                              "math",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Max": reflect.ValueOf(q.Max),
				"Min": reflect.ValueOf(q.Min),
			},
			TypedConsts:   map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{},
		}
	})
}
