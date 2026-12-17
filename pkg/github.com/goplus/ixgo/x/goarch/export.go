// export by github.com/goplus/ixgo/cmd/qexp

package goarch

import (
	q "github.com/goplus/ixgo/x/goarch"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name:        "goarch",
		Path:        "github.com/goplus/ixgo/x/goarch",
		Deps:        map[string]string{},
		Interfaces:  map[string]reflect.Type{},
		NamedTypes:  map[string]reflect.Type{},
		AliasTypes:  map[string]reflect.Type{},
		Vars:        map[string]reflect.Value{},
		Funcs:       map[string]reflect.Value{},
		TypedConsts: map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{
			"IsWasm":  {Typ: "untyped int", Value: constant.MakeInt64(int64(q.IsWasm))},
			"PtrSize": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.PtrSize))},
		},
	})
}
