// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package expvar

import (
	q "expvar"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("expvar", map[string]reg.DirectCallAdapter{
		"(*Float).Add":     method_ptr_Float_Add,
		"(*Float).Set":     method_ptr_Float_Set,
		"(*Float).String":  method_ptr_Float_String,
		"(*Float).Value":   method_ptr_Float_Value,
		"(*Func).String":   method_ptr_Func_String,
		"(*Func).Value":    method_ptr_Func_Value,
		"(*Int).Add":       method_ptr_Int_Add,
		"(*Int).Set":       method_ptr_Int_Set,
		"(*Int).String":    method_ptr_Int_String,
		"(*Int).Value":     method_ptr_Int_Value,
		"(*Map).Add":       method_ptr_Map_Add,
		"(*Map).AddFloat":  method_ptr_Map_AddFloat,
		"(*Map).Delete":    method_ptr_Map_Delete,
		"(*Map).Do":        method_ptr_Map_Do,
		"(*Map).Get":       method_ptr_Map_Get,
		"(*Map).Init":      method_ptr_Map_Init,
		"(*Map).Set":       method_ptr_Map_Set,
		"(*Map).String":    method_ptr_Map_String,
		"(*String).Set":    method_ptr_String_Set,
		"(*String).String": method_ptr_String_String,
		"(*String).Value":  method_ptr_String_Value,
		"(Func).String":    method_Func_String,
		"(Func).Value":     method_Func_Value,
		"Do":               func_Do,
		"Get":              func_Get,
		"Handler":          func_Handler,
		"NewFloat":         func_NewFloat,
		"NewInt":           func_NewInt,
		"NewMap":           func_NewMap,
		"NewString":        func_NewString,
		"Publish":          func_Publish,
	})
}

func func_Do(ctx reg.DirectCallContext) {
	q.Do(reg.DirectCallArg[func(q.KeyValue)](ctx, 0))
}

func method_ptr_Float_Add(ctx reg.DirectCallContext) {
	(*q.Float).Add(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[float64](ctx, 1))
}

func method_ptr_Float_Set(ctx reg.DirectCallContext) {
	(*q.Float).Set(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[float64](ctx, 1))
}

func method_ptr_Float_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).String(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Value(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Value(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_Func_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Func.String(reg.DirectCallArg[q.Func](ctx, 0)))
}

func method_ptr_Func_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).String(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_Func_Value(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Func.Value(reg.DirectCallArg[q.Func](ctx, 0)))
}

func method_ptr_Func_Value(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Value(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func func_Get(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Get(reg.DirectCallArg[string](ctx, 0)))
}

func func_Handler(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Handler())
}

func method_ptr_Int_Add(ctx reg.DirectCallContext) {
	(*q.Int).Add(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func method_ptr_Int_Set(ctx reg.DirectCallContext) {
	(*q.Int).Set(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func method_ptr_Int_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).String(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Value(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Value(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Map_Add(ctx reg.DirectCallContext) {
	(*q.Map).Add(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int64](ctx, 2))
}

func method_ptr_Map_AddFloat(ctx reg.DirectCallContext) {
	(*q.Map).AddFloat(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[float64](ctx, 2))
}

func method_ptr_Map_Delete(ctx reg.DirectCallContext) {
	(*q.Map).Delete(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_Map_Do(ctx reg.DirectCallContext) {
	(*q.Map).Do(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[func(q.KeyValue)](ctx, 1))
}

func method_ptr_Map_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).Get(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Map_Init(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).Init(reg.DirectCallArg[*q.Map](ctx, 0)))
}

func method_ptr_Map_Set(ctx reg.DirectCallContext) {
	(*q.Map).Set(reg.DirectCallArg[*q.Map](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.Var](ctx, 2))
}

func method_ptr_Map_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).String(reg.DirectCallArg[*q.Map](ctx, 0)))
}

func func_NewFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFloat(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewInt(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewMap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewMap(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewString(reg.DirectCallArg[string](ctx, 0)))
}

func func_Publish(ctx reg.DirectCallContext) {
	q.Publish(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.Var](ctx, 1))
}

func method_ptr_String_Set(ctx reg.DirectCallContext) {
	(*q.String).Set(reg.DirectCallArg[*q.String](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_String_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.String).String(reg.DirectCallArg[*q.String](ctx, 0)))
}

func method_ptr_String_Value(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.String).Value(reg.DirectCallArg[*q.String](ctx, 0)))
}
