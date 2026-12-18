// export by github.com/goplus/ixgo/cmd/qexp

package reflects

import (
	q "github.com/goplus/xgo/dql/reflects"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/xgo/dql/reflects", func() *reg.Package {
		return &reg.Package{
			Name: "reflects",
			Path: "github.com/goplus/xgo/dql/reflects",
			Deps: map[string]string{
				"github.com/goplus/xgo/dql": "dql",
				"iter":                      "iter",
				"reflect":                   "reflect",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Node":    reflect.TypeOf((*q.Node)(nil)).Elem(),
				"NodeSet": reflect.TypeOf((*q.NodeSet)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"New":          reflect.ValueOf(q.New),
				"NodeSet_Cast": reflect.ValueOf(q.NodeSet_Cast),
				"Nodes":        reflect.ValueOf(q.Nodes),
				"Root":         reflect.ValueOf(q.Root),
				"Source":       reflect.ValueOf(q.Source),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"XGoPackage": {Typ: "untyped bool", Value: constant.MakeBool(bool(q.XGoPackage))},
			},
		}
	})
}
