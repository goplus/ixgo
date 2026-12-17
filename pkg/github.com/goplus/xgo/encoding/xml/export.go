// export by github.com/goplus/ixgo/cmd/qexp

package xml

import (
	q "github.com/goplus/xgo/encoding/xml"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/encoding/xml", func() *reg.Package {
		return &reg.Package{
			Name: "xml",
			Path: "github.com/goplus/xgo/encoding/xml",
			Deps: map[string]string{
				"github.com/goplus/xgo/dql/xml": "xml",
				"strings":                       "strings",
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
