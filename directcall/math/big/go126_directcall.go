// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package big

import (
	q "math/big"

	fmt "fmt"
	"github.com/goplus/ixgo/reg"
	rand "math/rand"
)

func init() {
	reg.RegisterDirectCalls("math/big", map[string]reg.DirectCallAdapter{
		"(*Accuracy).String":      method_ptr_Accuracy_String,
		"(*ErrNaN).Error":         method_ptr_ErrNaN_Error,
		"(*Float).Abs":            method_ptr_Float_Abs,
		"(*Float).Acc":            method_ptr_Float_Acc,
		"(*Float).Add":            method_ptr_Float_Add,
		"(*Float).Append":         method_ptr_Float_Append,
		"(*Float).Cmp":            method_ptr_Float_Cmp,
		"(*Float).Copy":           method_ptr_Float_Copy,
		"(*Float).Format":         method_ptr_Float_Format,
		"(*Float).GobDecode":      method_ptr_Float_GobDecode,
		"(*Float).IsInf":          method_ptr_Float_IsInf,
		"(*Float).IsInt":          method_ptr_Float_IsInt,
		"(*Float).MantExp":        method_ptr_Float_MantExp,
		"(*Float).MinPrec":        method_ptr_Float_MinPrec,
		"(*Float).Mode":           method_ptr_Float_Mode,
		"(*Float).Mul":            method_ptr_Float_Mul,
		"(*Float).Neg":            method_ptr_Float_Neg,
		"(*Float).Prec":           method_ptr_Float_Prec,
		"(*Float).Quo":            method_ptr_Float_Quo,
		"(*Float).Scan":           method_ptr_Float_Scan,
		"(*Float).Set":            method_ptr_Float_Set,
		"(*Float).SetFloat64":     method_ptr_Float_SetFloat64,
		"(*Float).SetInf":         method_ptr_Float_SetInf,
		"(*Float).SetInt":         method_ptr_Float_SetInt,
		"(*Float).SetInt64":       method_ptr_Float_SetInt64,
		"(*Float).SetMantExp":     method_ptr_Float_SetMantExp,
		"(*Float).SetMode":        method_ptr_Float_SetMode,
		"(*Float).SetPrec":        method_ptr_Float_SetPrec,
		"(*Float).SetRat":         method_ptr_Float_SetRat,
		"(*Float).SetUint64":      method_ptr_Float_SetUint64,
		"(*Float).Sign":           method_ptr_Float_Sign,
		"(*Float).Signbit":        method_ptr_Float_Signbit,
		"(*Float).Sqrt":           method_ptr_Float_Sqrt,
		"(*Float).String":         method_ptr_Float_String,
		"(*Float).Sub":            method_ptr_Float_Sub,
		"(*Float).Text":           method_ptr_Float_Text,
		"(*Float).UnmarshalText":  method_ptr_Float_UnmarshalText,
		"(*Int).Abs":              method_ptr_Int_Abs,
		"(*Int).Add":              method_ptr_Int_Add,
		"(*Int).And":              method_ptr_Int_And,
		"(*Int).AndNot":           method_ptr_Int_AndNot,
		"(*Int).Append":           method_ptr_Int_Append,
		"(*Int).Binomial":         method_ptr_Int_Binomial,
		"(*Int).Bit":              method_ptr_Int_Bit,
		"(*Int).BitLen":           method_ptr_Int_BitLen,
		"(*Int).Bits":             method_ptr_Int_Bits,
		"(*Int).Bytes":            method_ptr_Int_Bytes,
		"(*Int).Cmp":              method_ptr_Int_Cmp,
		"(*Int).CmpAbs":           method_ptr_Int_CmpAbs,
		"(*Int).Div":              method_ptr_Int_Div,
		"(*Int).Exp":              method_ptr_Int_Exp,
		"(*Int).FillBytes":        method_ptr_Int_FillBytes,
		"(*Int).Format":           method_ptr_Int_Format,
		"(*Int).GCD":              method_ptr_Int_GCD,
		"(*Int).GobDecode":        method_ptr_Int_GobDecode,
		"(*Int).Int64":            method_ptr_Int_Int64,
		"(*Int).IsInt64":          method_ptr_Int_IsInt64,
		"(*Int).IsUint64":         method_ptr_Int_IsUint64,
		"(*Int).Lsh":              method_ptr_Int_Lsh,
		"(*Int).Mod":              method_ptr_Int_Mod,
		"(*Int).ModInverse":       method_ptr_Int_ModInverse,
		"(*Int).ModSqrt":          method_ptr_Int_ModSqrt,
		"(*Int).Mul":              method_ptr_Int_Mul,
		"(*Int).MulRange":         method_ptr_Int_MulRange,
		"(*Int).Neg":              method_ptr_Int_Neg,
		"(*Int).Not":              method_ptr_Int_Not,
		"(*Int).Or":               method_ptr_Int_Or,
		"(*Int).ProbablyPrime":    method_ptr_Int_ProbablyPrime,
		"(*Int).Quo":              method_ptr_Int_Quo,
		"(*Int).Rand":             method_ptr_Int_Rand,
		"(*Int).Rem":              method_ptr_Int_Rem,
		"(*Int).Rsh":              method_ptr_Int_Rsh,
		"(*Int).Scan":             method_ptr_Int_Scan,
		"(*Int).Set":              method_ptr_Int_Set,
		"(*Int).SetBit":           method_ptr_Int_SetBit,
		"(*Int).SetBits":          method_ptr_Int_SetBits,
		"(*Int).SetBytes":         method_ptr_Int_SetBytes,
		"(*Int).SetInt64":         method_ptr_Int_SetInt64,
		"(*Int).SetUint64":        method_ptr_Int_SetUint64,
		"(*Int).Sign":             method_ptr_Int_Sign,
		"(*Int).Sqrt":             method_ptr_Int_Sqrt,
		"(*Int).String":           method_ptr_Int_String,
		"(*Int).Sub":              method_ptr_Int_Sub,
		"(*Int).Text":             method_ptr_Int_Text,
		"(*Int).TrailingZeroBits": method_ptr_Int_TrailingZeroBits,
		"(*Int).Uint64":           method_ptr_Int_Uint64,
		"(*Int).UnmarshalJSON":    method_ptr_Int_UnmarshalJSON,
		"(*Int).UnmarshalText":    method_ptr_Int_UnmarshalText,
		"(*Int).Xor":              method_ptr_Int_Xor,
		"(*Rat).Abs":              method_ptr_Rat_Abs,
		"(*Rat).Add":              method_ptr_Rat_Add,
		"(*Rat).Cmp":              method_ptr_Rat_Cmp,
		"(*Rat).Denom":            method_ptr_Rat_Denom,
		"(*Rat).FloatString":      method_ptr_Rat_FloatString,
		"(*Rat).GobDecode":        method_ptr_Rat_GobDecode,
		"(*Rat).Inv":              method_ptr_Rat_Inv,
		"(*Rat).IsInt":            method_ptr_Rat_IsInt,
		"(*Rat).Mul":              method_ptr_Rat_Mul,
		"(*Rat).Neg":              method_ptr_Rat_Neg,
		"(*Rat).Num":              method_ptr_Rat_Num,
		"(*Rat).Quo":              method_ptr_Rat_Quo,
		"(*Rat).RatString":        method_ptr_Rat_RatString,
		"(*Rat).Scan":             method_ptr_Rat_Scan,
		"(*Rat).Set":              method_ptr_Rat_Set,
		"(*Rat).SetFloat64":       method_ptr_Rat_SetFloat64,
		"(*Rat).SetFrac":          method_ptr_Rat_SetFrac,
		"(*Rat).SetFrac64":        method_ptr_Rat_SetFrac64,
		"(*Rat).SetInt":           method_ptr_Rat_SetInt,
		"(*Rat).SetInt64":         method_ptr_Rat_SetInt64,
		"(*Rat).SetUint64":        method_ptr_Rat_SetUint64,
		"(*Rat).Sign":             method_ptr_Rat_Sign,
		"(*Rat).String":           method_ptr_Rat_String,
		"(*Rat).Sub":              method_ptr_Rat_Sub,
		"(*Rat).UnmarshalText":    method_ptr_Rat_UnmarshalText,
		"(*RoundingMode).String":  method_ptr_RoundingMode_String,
		"(Accuracy).String":       method_Accuracy_String,
		"(ErrNaN).Error":          method_ErrNaN_Error,
		"(RoundingMode).String":   method_RoundingMode_String,
		"Jacobi":                  func_Jacobi,
		"NewFloat":                func_NewFloat,
		"NewInt":                  func_NewInt,
		"NewRat":                  func_NewRat,
	})
}

func method_Accuracy_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Accuracy.String(reg.DirectCallArg[q.Accuracy](ctx, 0)))
}

func method_ptr_Accuracy_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Accuracy).String(reg.DirectCallArg[*q.Accuracy](ctx, 0)))
}

func method_ErrNaN_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ErrNaN.Error(reg.DirectCallArg[q.ErrNaN](ctx, 0)))
}

func method_ptr_ErrNaN_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ErrNaN).Error(reg.DirectCallArg[*q.ErrNaN](ctx, 0)))
}

func method_ptr_Float_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Abs(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_Acc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Acc(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Add(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1), reg.DirectCallArg[*q.Float](ctx, 2)))
}

func method_ptr_Float_Append(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Append(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[byte](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_ptr_Float_Cmp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Cmp(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Copy(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_Format(ctx reg.DirectCallContext) {
	(*q.Float).Format(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[fmt.State](ctx, 1), reg.DirectCallArg[rune](ctx, 2))
}

func method_ptr_Float_GobDecode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).GobDecode(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Float_IsInf(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).IsInf(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_IsInt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).IsInt(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_MantExp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).MantExp(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_MinPrec(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).MinPrec(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Mode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Mode(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Mul(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1), reg.DirectCallArg[*q.Float](ctx, 2)))
}

func method_ptr_Float_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Neg(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_Prec(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Prec(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Quo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Quo(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1), reg.DirectCallArg[*q.Float](ctx, 2)))
}

func method_ptr_Float_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Scan(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[fmt.ScanState](ctx, 1), reg.DirectCallArg[rune](ctx, 2)))
}

func method_ptr_Float_Set(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Set(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_SetFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetFloat64(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func method_ptr_Float_SetInf(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetInf(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[bool](ctx, 1)))
}

func method_ptr_Float_SetInt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetInt(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Float_SetInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetInt64(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Float_SetMantExp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetMantExp(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Float_SetMode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetMode(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[q.RoundingMode](ctx, 1)))
}

func method_ptr_Float_SetPrec(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetPrec(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[uint](ctx, 1)))
}

func method_ptr_Float_SetRat(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetRat(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1)))
}

func method_ptr_Float_SetUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).SetUint64(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Float_Sign(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Sign(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Signbit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Signbit(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Sqrt(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1)))
}

func method_ptr_Float_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).String(reg.DirectCallArg[*q.Float](ctx, 0)))
}

func method_ptr_Float_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Sub(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[*q.Float](ctx, 1), reg.DirectCallArg[*q.Float](ctx, 2)))
}

func method_ptr_Float_Text(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).Text(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Float_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float).UnmarshalText(reg.DirectCallArg[*q.Float](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Int_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Abs(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Add(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).And(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).AndNot(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Append(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Append(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Int_Binomial(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Binomial(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func method_ptr_Int_Bit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Bit(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Int_BitLen(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).BitLen(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Bits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Bits(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Bytes(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Cmp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Cmp(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_CmpAbs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).CmpAbs(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Div(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Exp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Exp(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2), reg.DirectCallArg[*q.Int](ctx, 3)))
}

func method_ptr_Int_FillBytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).FillBytes(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Int_Format(ctx reg.DirectCallContext) {
	(*q.Int).Format(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[fmt.State](ctx, 1), reg.DirectCallArg[rune](ctx, 2))
}

func method_ptr_Int_GCD(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).GCD(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2), reg.DirectCallArg[*q.Int](ctx, 3), reg.DirectCallArg[*q.Int](ctx, 4)))
}

func method_ptr_Int_GobDecode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).GobDecode(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Int_Int64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Int64(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_IsInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).IsInt64(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_IsUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).IsUint64(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Lsh(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Lsh(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[uint](ctx, 2)))
}

func method_ptr_Int_Mod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Mod(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_ModInverse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).ModInverse(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_ModSqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).ModSqrt(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Mul(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_MulRange(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).MulRange(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func method_ptr_Int_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Neg(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Not(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Or(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_ProbablyPrime(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).ProbablyPrime(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Int_Quo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Quo(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Rand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Rand(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*rand.Rand](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Rem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Rem(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Rsh(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Rsh(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[uint](ctx, 2)))
}

func method_ptr_Int_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Scan(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[fmt.ScanState](ctx, 1), reg.DirectCallArg[rune](ctx, 2)))
}

func method_ptr_Int_Set(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Set(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_SetBit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).SetBit(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[uint](ctx, 3)))
}

func method_ptr_Int_SetBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).SetBits(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]q.Word](ctx, 1)))
}

func method_ptr_Int_SetBytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).SetBytes(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Int_SetInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).SetInt64(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Int_SetUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).SetUint64(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int_Sign(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Sign(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Sqrt(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Int_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).String(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Sub(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Int_Text(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Text(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Int_TrailingZeroBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).TrailingZeroBits(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_Uint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Uint64(reg.DirectCallArg[*q.Int](ctx, 0)))
}

func method_ptr_Int_UnmarshalJSON(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).UnmarshalJSON(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Int_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).UnmarshalText(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Int_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int).Xor(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func func_Jacobi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Jacobi(reg.DirectCallArg[*q.Int](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func func_NewFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFloat(reg.DirectCallArg[float64](ctx, 0)))
}

func func_NewInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewInt(reg.DirectCallArg[int64](ctx, 0)))
}

func func_NewRat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewRat(reg.DirectCallArg[int64](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Rat_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Abs(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1)))
}

func method_ptr_Rat_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Add(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1), reg.DirectCallArg[*q.Rat](ctx, 2)))
}

func method_ptr_Rat_Cmp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Cmp(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1)))
}

func method_ptr_Rat_Denom(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Denom(reg.DirectCallArg[*q.Rat](ctx, 0)))
}

func method_ptr_Rat_FloatString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).FloatString(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Rat_GobDecode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).GobDecode(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Rat_Inv(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Inv(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1)))
}

func method_ptr_Rat_IsInt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).IsInt(reg.DirectCallArg[*q.Rat](ctx, 0)))
}

func method_ptr_Rat_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Mul(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1), reg.DirectCallArg[*q.Rat](ctx, 2)))
}

func method_ptr_Rat_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Neg(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1)))
}

func method_ptr_Rat_Num(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Num(reg.DirectCallArg[*q.Rat](ctx, 0)))
}

func method_ptr_Rat_Quo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Quo(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1), reg.DirectCallArg[*q.Rat](ctx, 2)))
}

func method_ptr_Rat_RatString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).RatString(reg.DirectCallArg[*q.Rat](ctx, 0)))
}

func method_ptr_Rat_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Scan(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[fmt.ScanState](ctx, 1), reg.DirectCallArg[rune](ctx, 2)))
}

func method_ptr_Rat_Set(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Set(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1)))
}

func method_ptr_Rat_SetFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).SetFloat64(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func method_ptr_Rat_SetFrac(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).SetFrac(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1), reg.DirectCallArg[*q.Int](ctx, 2)))
}

func method_ptr_Rat_SetFrac64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).SetFrac64(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[int64](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func method_ptr_Rat_SetInt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).SetInt(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Int](ctx, 1)))
}

func method_ptr_Rat_SetInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).SetInt64(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Rat_SetUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).SetUint64(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Rat_Sign(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Sign(reg.DirectCallArg[*q.Rat](ctx, 0)))
}

func method_ptr_Rat_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).String(reg.DirectCallArg[*q.Rat](ctx, 0)))
}

func method_ptr_Rat_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).Sub(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[*q.Rat](ctx, 1), reg.DirectCallArg[*q.Rat](ctx, 2)))
}

func method_ptr_Rat_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Rat).UnmarshalText(reg.DirectCallArg[*q.Rat](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_RoundingMode_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RoundingMode.String(reg.DirectCallArg[q.RoundingMode](ctx, 0)))
}

func method_ptr_RoundingMode_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RoundingMode).String(reg.DirectCallArg[*q.RoundingMode](ctx, 0)))
}
