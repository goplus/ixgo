// export by github.com/goplus/ixgo/cmd/qexp

package pkg

import (
	q "github.com/goplus/ixgo/testdata/direct_call/pkg"

	"github.com/goplus/ixgo/reg"
	"go/constant"
	"reflect"
)

func init() {
	reg.RegisterPackageLazy("github.com/goplus/ixgo/testdata/direct_call/pkg", func() *reg.Package {
		return &reg.Package{
			Name: "pkg",
			Path: "github.com/goplus/ixgo/testdata/direct_call/pkg",
			Deps: map[string]string{
				"go/constant": "constant",
				"reflect":     "reflect",
			},
			Interfaces: map[string]reflect.Type{},
			NamedTypes: map[string]reflect.Type{
				"Number": reflect.TypeOf((*q.Number)(nil)).Elem(),
			},
			AliasTypes: map[string]reflect.Type{},
			Vars:       map[string]reflect.Value{},
			Funcs: map[string]reflect.Value{
				"Add":     reflect.ValueOf(q.Add),
				"Inspect": reflect.ValueOf(q.Inspect),
			},
			TypedConsts: map[string]reg.TypedConst{},
			UntypedConsts: map[string]reg.UntypedConst{
				"Marker": {Typ: "untyped int", Value: constant.MakeInt64(int64(q.Marker))},
			},
		}
	})
	reg.RegisterDirectCalls("github.com/goplus/ixgo/testdata/direct_call/pkg", map[string]reg.DirectCallAdapter{
		"(*Number).Value": method_ptr_Number_Value,
		"(Number).Value":  method_Number_Value,
		"Add":             func_Add,
		"Inspect":         func_Inspect,
	})
}

func func_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Add(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_Inspect(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Inspect(reg.DirectCallArg[reflect.Type](ctx, 0), reg.DirectCallArg[constant.Value](ctx, 1)))
}

func method_Number_Value(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Number.Value(reg.DirectCallArg[q.Number](ctx, 0)))
}

func method_ptr_Number_Value(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Number).Value(reg.DirectCallArg[*q.Number](ctx, 0)))
}
