// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package flag

import (
	q "flag"

	encoding "encoding"
	"github.com/goplus/ixgo/reg"
	io "io"
	time "time"
)

func init() {
	reg.RegisterDirectCalls("flag", map[string]reg.DirectCallAdapter{
		"(*FlagSet).All":           method_ptr_FlagSet_All,
		"(*FlagSet).Arg":           method_ptr_FlagSet_Arg,
		"(*FlagSet).Args":          method_ptr_FlagSet_Args,
		"(*FlagSet).Bool":          method_ptr_FlagSet_Bool,
		"(*FlagSet).BoolFunc":      method_ptr_FlagSet_BoolFunc,
		"(*FlagSet).BoolVar":       method_ptr_FlagSet_BoolVar,
		"(*FlagSet).Duration":      method_ptr_FlagSet_Duration,
		"(*FlagSet).DurationVar":   method_ptr_FlagSet_DurationVar,
		"(*FlagSet).ErrorHandling": method_ptr_FlagSet_ErrorHandling,
		"(*FlagSet).Float64":       method_ptr_FlagSet_Float64,
		"(*FlagSet).Float64Var":    method_ptr_FlagSet_Float64Var,
		"(*FlagSet).Func":          method_ptr_FlagSet_Func,
		"(*FlagSet).Init":          method_ptr_FlagSet_Init,
		"(*FlagSet).Int":           method_ptr_FlagSet_Int,
		"(*FlagSet).Int64":         method_ptr_FlagSet_Int64,
		"(*FlagSet).Int64Var":      method_ptr_FlagSet_Int64Var,
		"(*FlagSet).IntVar":        method_ptr_FlagSet_IntVar,
		"(*FlagSet).Lookup":        method_ptr_FlagSet_Lookup,
		"(*FlagSet).NArg":          method_ptr_FlagSet_NArg,
		"(*FlagSet).NFlag":         method_ptr_FlagSet_NFlag,
		"(*FlagSet).Name":          method_ptr_FlagSet_Name,
		"(*FlagSet).Output":        method_ptr_FlagSet_Output,
		"(*FlagSet).Parse":         method_ptr_FlagSet_Parse,
		"(*FlagSet).Parsed":        method_ptr_FlagSet_Parsed,
		"(*FlagSet).PrintDefaults": method_ptr_FlagSet_PrintDefaults,
		"(*FlagSet).Set":           method_ptr_FlagSet_Set,
		"(*FlagSet).SetOutput":     method_ptr_FlagSet_SetOutput,
		"(*FlagSet).String":        method_ptr_FlagSet_String,
		"(*FlagSet).StringVar":     method_ptr_FlagSet_StringVar,
		"(*FlagSet).TextVar":       method_ptr_FlagSet_TextVar,
		"(*FlagSet).Uint":          method_ptr_FlagSet_Uint,
		"(*FlagSet).Uint64":        method_ptr_FlagSet_Uint64,
		"(*FlagSet).Uint64Var":     method_ptr_FlagSet_Uint64Var,
		"(*FlagSet).UintVar":       method_ptr_FlagSet_UintVar,
		"(*FlagSet).Var":           method_ptr_FlagSet_Var,
		"(*FlagSet).Visit":         method_ptr_FlagSet_Visit,
		"(*FlagSet).VisitAll":      method_ptr_FlagSet_VisitAll,
		"All":                      func_All,
		"Arg":                      func_Arg,
		"Args":                     func_Args,
		"Bool":                     func_Bool,
		"BoolFunc":                 func_BoolFunc,
		"BoolVar":                  func_BoolVar,
		"Duration":                 func_Duration,
		"DurationVar":              func_DurationVar,
		"Float64":                  func_Float64,
		"Float64Var":               func_Float64Var,
		"Func":                     func_Func,
		"Int":                      func_Int,
		"Int64":                    func_Int64,
		"Int64Var":                 func_Int64Var,
		"IntVar":                   func_IntVar,
		"Lookup":                   func_Lookup,
		"NArg":                     func_NArg,
		"NFlag":                    func_NFlag,
		"NewFlagSet":               func_NewFlagSet,
		"Parse":                    func_Parse,
		"Parsed":                   func_Parsed,
		"PrintDefaults":            func_PrintDefaults,
		"Set":                      func_Set,
		"String":                   func_String,
		"StringVar":                func_StringVar,
		"TextVar":                  func_TextVar,
		"Uint":                     func_Uint,
		"Uint64":                   func_Uint64,
		"Uint64Var":                func_Uint64Var,
		"UintVar":                  func_UintVar,
		"Var":                      func_Var,
		"Visit":                    func_Visit,
		"VisitAll":                 func_VisitAll,
	})
}

func func_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.All())
}

func func_Arg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Arg(reg.DirectCallArg[int](ctx, 0)))
}

func func_Args(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Args())
}

func func_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Bool(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[bool](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_BoolFunc(ctx reg.DirectCallContext) {
	q.BoolFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(string) error](ctx, 2))
}

func func_BoolVar(ctx reg.DirectCallContext) {
	q.BoolVar(reg.DirectCallArg[*bool](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[bool](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_Duration(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Duration(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[time.Duration](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_DurationVar(ctx reg.DirectCallContext) {
	q.DurationVar(reg.DirectCallArg[*time.Duration](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[time.Duration](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func method_ptr_FlagSet_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).All(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_Arg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Arg(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_FlagSet_Args(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Args(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Bool(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[bool](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_BoolFunc(ctx reg.DirectCallContext) {
	(*q.FlagSet).BoolFunc(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[func(string) error](ctx, 3))
}

func method_ptr_FlagSet_BoolVar(ctx reg.DirectCallContext) {
	(*q.FlagSet).BoolVar(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*bool](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[bool](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_Duration(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Duration(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[time.Duration](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_DurationVar(ctx reg.DirectCallContext) {
	(*q.FlagSet).DurationVar(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*time.Duration](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[time.Duration](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_ErrorHandling(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).ErrorHandling(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_Float64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Float64(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[float64](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_Float64Var(ctx reg.DirectCallContext) {
	(*q.FlagSet).Float64Var(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*float64](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[float64](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_Func(ctx reg.DirectCallContext) {
	(*q.FlagSet).Func(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[func(string) error](ctx, 3))
}

func method_ptr_FlagSet_Init(ctx reg.DirectCallContext) {
	(*q.FlagSet).Init(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[q.ErrorHandling](ctx, 2))
}

func method_ptr_FlagSet_Int(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Int(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_Int64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Int64(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int64](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_Int64Var(ctx reg.DirectCallContext) {
	(*q.FlagSet).Int64Var(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*int64](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[int64](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_IntVar(ctx reg.DirectCallContext) {
	(*q.FlagSet).IntVar(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*int](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[int](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Lookup(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_FlagSet_NArg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).NArg(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_NFlag(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).NFlag(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Name(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_Output(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Output(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_Parse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Parse(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)))
}

func method_ptr_FlagSet_Parsed(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Parsed(reg.DirectCallArg[*q.FlagSet](ctx, 0)))
}

func method_ptr_FlagSet_PrintDefaults(ctx reg.DirectCallContext) {
	(*q.FlagSet).PrintDefaults(reg.DirectCallArg[*q.FlagSet](ctx, 0))
}

func method_ptr_FlagSet_Set(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Set(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_FlagSet_SetOutput(ctx reg.DirectCallContext) {
	(*q.FlagSet).SetOutput(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1))
}

func method_ptr_FlagSet_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).String(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_StringVar(ctx reg.DirectCallContext) {
	(*q.FlagSet).StringVar(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_TextVar(ctx reg.DirectCallContext) {
	(*q.FlagSet).TextVar(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[encoding.TextUnmarshaler](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[encoding.TextMarshaler](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Uint(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[uint](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FlagSet).Uint64(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[uint64](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func method_ptr_FlagSet_Uint64Var(ctx reg.DirectCallContext) {
	(*q.FlagSet).Uint64Var(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*uint64](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[uint64](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_UintVar(ctx reg.DirectCallContext) {
	(*q.FlagSet).UintVar(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[*uint](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[uint](ctx, 3), reg.DirectCallArg[string](ctx, 4))
}

func method_ptr_FlagSet_Var(ctx reg.DirectCallContext) {
	(*q.FlagSet).Var(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func method_ptr_FlagSet_Visit(ctx reg.DirectCallContext) {
	(*q.FlagSet).Visit(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[func(*q.Flag)](ctx, 1))
}

func method_ptr_FlagSet_VisitAll(ctx reg.DirectCallContext) {
	(*q.FlagSet).VisitAll(reg.DirectCallArg[*q.FlagSet](ctx, 0), reg.DirectCallArg[func(*q.Flag)](ctx, 1))
}

func func_Float64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[float64](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_Float64Var(ctx reg.DirectCallContext) {
	q.Float64Var(reg.DirectCallArg[*float64](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[float64](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_Func(ctx reg.DirectCallContext) {
	q.Func(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(string) error](ctx, 2))
}

func func_Int(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_Int64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_Int64Var(ctx reg.DirectCallContext) {
	q.Int64Var(reg.DirectCallArg[*int64](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int64](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_IntVar(ctx reg.DirectCallContext) {
	q.IntVar(reg.DirectCallArg[*int](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lookup(reg.DirectCallArg[string](ctx, 0)))
}

func func_NArg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NArg())
}

func func_NFlag(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NFlag())
}

func func_NewFlagSet(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFlagSet(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[q.ErrorHandling](ctx, 1)))
}

func func_Parse(ctx reg.DirectCallContext) {
	q.Parse()
}

func func_Parsed(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Parsed())
}

func func_PrintDefaults(ctx reg.DirectCallContext) {
	q.PrintDefaults()
}

func func_Set(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Set(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.String(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_StringVar(ctx reg.DirectCallContext) {
	q.StringVar(reg.DirectCallArg[*string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_TextVar(ctx reg.DirectCallContext) {
	q.TextVar(reg.DirectCallArg[encoding.TextUnmarshaler](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[encoding.TextMarshaler](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[uint](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[uint64](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_Uint64Var(ctx reg.DirectCallContext) {
	q.Uint64Var(reg.DirectCallArg[*uint64](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[uint64](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_UintVar(ctx reg.DirectCallContext) {
	q.UintVar(reg.DirectCallArg[*uint](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[uint](ctx, 2), reg.DirectCallArg[string](ctx, 3))
}

func func_Var(ctx reg.DirectCallContext) {
	q.Var(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func func_Visit(ctx reg.DirectCallContext) {
	q.Visit(reg.DirectCallArg[func(*q.Flag)](ctx, 0))
}

func func_VisitAll(ctx reg.DirectCallContext) {
	q.VisitAll(reg.DirectCallArg[func(*q.Flag)](ctx, 0))
}
