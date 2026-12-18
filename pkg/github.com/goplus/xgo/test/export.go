// export by github.com/goplus/ixgo/cmd/qexp

package test

import (
	q "github.com/goplus/xgo/test"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/test", func() *reg.Package {
		return &reg.Package{
			Name: "test",
			Path: "github.com/goplus/xgo/test",
			Deps: map[string]string{
				"os":      "os",
				"testing": "testing",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"App":  reflect.TypeOf((*q.App)(nil)).Elem(),
				"Case": reflect.TypeOf((*q.Case)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Gopt_App_TestMain":  reflect.ValueOf(q.Gopt_App_TestMain),
				"Gopt_Case_TestMain": reflect.ValueOf(q.Gopt_Case_TestMain),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"GopPackage": {Typ: "untyped bool", Value: constant.MakeBool(bool(q.GopPackage))},
			},
		}
	})
}
