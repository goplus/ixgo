// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package rand

import (
	q "math/rand/v2"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("math/rand/v2", map[string]reg.DirectCallAdapter{
		"(*ChaCha8).Seed":            method_ptr_ChaCha8_Seed,
		"(*ChaCha8).Uint64":          method_ptr_ChaCha8_Uint64,
		"(*ChaCha8).UnmarshalBinary": method_ptr_ChaCha8_UnmarshalBinary,
		"(*PCG).Seed":                method_ptr_PCG_Seed,
		"(*PCG).Uint64":              method_ptr_PCG_Uint64,
		"(*PCG).UnmarshalBinary":     method_ptr_PCG_UnmarshalBinary,
		"(*Rand).ExpFloat64":         method_ptr_Rand_ExpFloat64,
		"(*Rand).Float32":            method_ptr_Rand_Float32,
		"(*Rand).Float64":            method_ptr_Rand_Float64,
		"(*Rand).Int":                method_ptr_Rand_Int,
		"(*Rand).Int32":              method_ptr_Rand_Int32,
		"(*Rand).Int32N":             method_ptr_Rand_Int32N,
		"(*Rand).Int64":              method_ptr_Rand_Int64,
		"(*Rand).Int64N":             method_ptr_Rand_Int64N,
		"(*Rand).IntN":               method_ptr_Rand_IntN,
		"(*Rand).NormFloat64":        method_ptr_Rand_NormFloat64,
		"(*Rand).Perm":               method_ptr_Rand_Perm,
		"(*Rand).Shuffle":            method_ptr_Rand_Shuffle,
		"(*Rand).Uint":               method_ptr_Rand_Uint,
		"(*Rand).Uint32":             method_ptr_Rand_Uint32,
		"(*Rand).Uint32N":            method_ptr_Rand_Uint32N,
		"(*Rand).Uint64":             method_ptr_Rand_Uint64,
		"(*Rand).Uint64N":            method_ptr_Rand_Uint64N,
		"(*Rand).UintN":              method_ptr_Rand_UintN,
		"(*Zipf).Uint64":             method_ptr_Zipf_Uint64,
		"ExpFloat64":                 func_ExpFloat64,
		"Float32":                    func_Float32,
		"Float64":                    func_Float64,
		"Int":                        func_Int,
		"Int32":                      func_Int32,
		"Int32N":                     func_Int32N,
		"Int64":                      func_Int64,
		"Int64N":                     func_Int64N,
		"IntN":                       func_IntN,
		"New":                        func_New,
		"NewChaCha8":                 func_NewChaCha8,
		"NewPCG":                     func_NewPCG,
		"NewZipf":                    func_NewZipf,
		"NormFloat64":                func_NormFloat64,
		"Perm":                       func_Perm,
		"Shuffle":                    func_Shuffle,
		"Uint":                       func_Uint,
		"Uint32":                     func_Uint32,
		"Uint32N":                    func_Uint32N,
		"Uint64":                     func_Uint64,
		"Uint64N":                    func_Uint64N,
		"UintN":                      func_UintN,
	})
}

func method_ptr_ChaCha8_Seed(ctx reg.DirectCallContext) {
	(*q.ChaCha8).Seed(reg.DirectCallArg[*q.ChaCha8](ctx, 0), reg.DirectCallArg[[32]byte](ctx, 1))
}

func method_ptr_ChaCha8_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChaCha8).Uint64(reg.DirectCallArg[*q.ChaCha8](ctx, 0)))
}

func method_ptr_ChaCha8_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChaCha8).UnmarshalBinary(reg.DirectCallArg[*q.ChaCha8](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_ExpFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExpFloat64())
}

func func_Float32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32())
}

func func_Float64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64())
}

func func_Int(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int())
}

func func_Int32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32())
}

func func_Int32N(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32N(reg.DirectCallArg[int32](ctx, 0)))
}

func func_Int64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64())
}

func func_Int64N(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64N(reg.DirectCallArg[int64](ctx, 0)))
}

func func_IntN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IntN(reg.DirectCallArg[int](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[q.Source](ctx, 0)))
}

func func_NewChaCha8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewChaCha8(reg.DirectCallArg[[32]byte](ctx, 0)))
}

func func_NewPCG(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewPCG(reg.DirectCallArg[uint64](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func func_NewZipf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewZipf(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[float64](ctx, 1), reg.DirectCallArg[float64](ctx, 2), reg.DirectCallArg[uint64](ctx, 3)))
}

func func_NormFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NormFloat64())
}

func method_ptr_PCG_Seed(ctx reg.DirectCallContext) {
	(*q.PCG).Seed(reg.DirectCallArg[*q.PCG](ctx, 0), reg.DirectCallArg[uint64](ctx, 1), reg.DirectCallArg[uint64](ctx, 2))
}

func method_ptr_PCG_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PCG).Uint64(reg.DirectCallArg[*q.PCG](ctx, 0)))
}

func method_ptr_PCG_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PCG).UnmarshalBinary(reg.DirectCallArg[*q.PCG](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Perm(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Perm(reg.DirectCallArg[int](ctx, 0)))
}

func method_ptr_Rand_ExpFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).ExpFloat64(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Float32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Float32(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Float64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Float64(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Int(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Int(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Int32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Int32(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Int32N(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Int32N(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[int32](ctx, 1)))
}

func method_ptr_Rand_Int64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Int64(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Int64N(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Int64N(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Rand_IntN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).IntN(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Rand_NormFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).NormFloat64(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Perm(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Perm(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Rand_Shuffle(ctx reg.DirectCallContext) {
	(*q.Rand).Shuffle(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[func(i int, j int)](ctx, 2))
}

func method_ptr_Rand_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Uint(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Uint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Uint32(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Uint32N(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Uint32N(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[uint32](ctx, 1)))
}

func method_ptr_Rand_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Uint64(reg.DirectCallArg[*q.Rand](ctx, 0)))
}

func method_ptr_Rand_Uint64N(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).Uint64N(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Rand_UintN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rand).UintN(reg.DirectCallArg[*q.Rand](ctx, 0), reg.DirectCallArg[uint](ctx, 1)))
}

func func_Shuffle(ctx reg.DirectCallContext) {
	q.Shuffle(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[func(i int, j int)](ctx, 1))
}

func func_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint())
}

func func_Uint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32())
}

func func_Uint32N(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32N(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64())
}

func func_Uint64N(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64N(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_UintN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UintN(reg.DirectCallArg[uint](ctx, 0)))
}

func method_ptr_Zipf_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Zipf).Uint64(reg.DirectCallArg[*q.Zipf](ctx, 0)))
}
