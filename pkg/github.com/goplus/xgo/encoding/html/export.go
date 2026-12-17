// export by github.com/goplus/ixgo/cmd/qexp

package html

import (
	q "github.com/goplus/xgo/encoding/html"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/encoding/html", func() *reg.Package {
		return &reg.Package{
			Name: "html",
			Path: "github.com/goplus/xgo/encoding/html",
			Deps: map[string]string{
				"github.com/goplus/xgo/dql/html": "html",
				"strings":                        "strings",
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
