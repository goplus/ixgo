// export by github.com/goplus/ixgo/cmd/qexp

package golang

import (
	q "github.com/goplus/xgo/encoding/golang"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/encoding/golang", func() *reg.Package {
		return &reg.Package{
			Name: "golang",
			Path: "github.com/goplus/xgo/encoding/golang",
			Deps: map[string]string{
				"github.com/goplus/xgo/dql/golang": "golang",
				"go/parser":                        "parser",
				"strings":                          "strings",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{},
			AliasTypes: map[string]reflect.Type{
				"Object": reflect.TypeOf((*q.Object)(nil)).Elem(),
			},
			Vars: map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"New": reflect.ValueOf(q.New),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"XGoPackage": {Typ: "untyped string", Value: constant.MakeString(string(q.XGoPackage))},
			},
		}
	})
}
