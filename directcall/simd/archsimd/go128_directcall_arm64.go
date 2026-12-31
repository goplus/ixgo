// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28 && arm64
// +build go1.28,arm64

package archsimd

import (
	q "simd/archsimd"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("simd/archsimd", map[string]reg.DirectCallAdapter{
		"(*ARM64Features).PMULL":          method_ptr_ARM64Features_PMULL,
		"(*Float32x4).Abs":                method_ptr_Float32x4_Abs,
		"(*Float32x4).Add":                method_ptr_Float32x4_Add,
		"(*Float32x4).Ceil":               method_ptr_Float32x4_Ceil,
		"(*Float32x4).ConcatAddPairs":     method_ptr_Float32x4_ConcatAddPairs,
		"(*Float32x4).ConcatMaxPairs":     method_ptr_Float32x4_ConcatMaxPairs,
		"(*Float32x4).ConcatMinPairs":     method_ptr_Float32x4_ConcatMinPairs,
		"(*Float32x4).ConvertToFloat64":   method_ptr_Float32x4_ConvertToFloat64,
		"(*Float32x4).ConvertToInt32":     method_ptr_Float32x4_ConvertToInt32,
		"(*Float32x4).ConvertToUint32":    method_ptr_Float32x4_ConvertToUint32,
		"(*Float32x4).Div":                method_ptr_Float32x4_Div,
		"(*Float32x4).Elem":               method_ptr_Float32x4_Elem,
		"(*Float32x4).Equal":              method_ptr_Float32x4_Equal,
		"(*Float32x4).Floor":              method_ptr_Float32x4_Floor,
		"(*Float32x4).Greater":            method_ptr_Float32x4_Greater,
		"(*Float32x4).GreaterEqual":       method_ptr_Float32x4_GreaterEqual,
		"(*Float32x4).HiToLo":             method_ptr_Float32x4_HiToLo,
		"(*Float32x4).IfElse":             method_ptr_Float32x4_IfElse,
		"(*Float32x4).Len":                method_ptr_Float32x4_Len,
		"(*Float32x4).Less":               method_ptr_Float32x4_Less,
		"(*Float32x4).LessEqual":          method_ptr_Float32x4_LessEqual,
		"(*Float32x4).Masked":             method_ptr_Float32x4_Masked,
		"(*Float32x4).Max":                method_ptr_Float32x4_Max,
		"(*Float32x4).Min":                method_ptr_Float32x4_Min,
		"(*Float32x4).Mul":                method_ptr_Float32x4_Mul,
		"(*Float32x4).MulAdd":             method_ptr_Float32x4_MulAdd,
		"(*Float32x4).Neg":                method_ptr_Float32x4_Neg,
		"(*Float32x4).NotEqual":           method_ptr_Float32x4_NotEqual,
		"(*Float32x4).ReduceMax":          method_ptr_Float32x4_ReduceMax,
		"(*Float32x4).ReduceMin":          method_ptr_Float32x4_ReduceMin,
		"(*Float32x4).ReduceSum":          method_ptr_Float32x4_ReduceSum,
		"(*Float32x4).Round":              method_ptr_Float32x4_Round,
		"(*Float32x4).SetElem":            method_ptr_Float32x4_SetElem,
		"(*Float32x4).Sqrt":               method_ptr_Float32x4_Sqrt,
		"(*Float32x4).Store":              method_ptr_Float32x4_Store,
		"(*Float32x4).StoreArray":         method_ptr_Float32x4_StoreArray,
		"(*Float32x4).StorePart":          method_ptr_Float32x4_StorePart,
		"(*Float32x4).String":             method_ptr_Float32x4_String,
		"(*Float32x4).Sub":                method_ptr_Float32x4_Sub,
		"(*Float32x4).ToBits":             method_ptr_Float32x4_ToBits,
		"(*Float32x4).Trunc":              method_ptr_Float32x4_Trunc,
		"(*Float64x2).Abs":                method_ptr_Float64x2_Abs,
		"(*Float64x2).Add":                method_ptr_Float64x2_Add,
		"(*Float64x2).Ceil":               method_ptr_Float64x2_Ceil,
		"(*Float64x2).ConcatAddPairs":     method_ptr_Float64x2_ConcatAddPairs,
		"(*Float64x2).ConcatMaxPairs":     method_ptr_Float64x2_ConcatMaxPairs,
		"(*Float64x2).ConcatMinPairs":     method_ptr_Float64x2_ConcatMinPairs,
		"(*Float64x2).ConvertToFloat32":   method_ptr_Float64x2_ConvertToFloat32,
		"(*Float64x2).ConvertToInt32":     method_ptr_Float64x2_ConvertToInt32,
		"(*Float64x2).ConvertToInt64":     method_ptr_Float64x2_ConvertToInt64,
		"(*Float64x2).ConvertToUint64":    method_ptr_Float64x2_ConvertToUint64,
		"(*Float64x2).Div":                method_ptr_Float64x2_Div,
		"(*Float64x2).Elem":               method_ptr_Float64x2_Elem,
		"(*Float64x2).Equal":              method_ptr_Float64x2_Equal,
		"(*Float64x2).Floor":              method_ptr_Float64x2_Floor,
		"(*Float64x2).Greater":            method_ptr_Float64x2_Greater,
		"(*Float64x2).GreaterEqual":       method_ptr_Float64x2_GreaterEqual,
		"(*Float64x2).HiToLo":             method_ptr_Float64x2_HiToLo,
		"(*Float64x2).IfElse":             method_ptr_Float64x2_IfElse,
		"(*Float64x2).Len":                method_ptr_Float64x2_Len,
		"(*Float64x2).Less":               method_ptr_Float64x2_Less,
		"(*Float64x2).LessEqual":          method_ptr_Float64x2_LessEqual,
		"(*Float64x2).Masked":             method_ptr_Float64x2_Masked,
		"(*Float64x2).Max":                method_ptr_Float64x2_Max,
		"(*Float64x2).Min":                method_ptr_Float64x2_Min,
		"(*Float64x2).Mul":                method_ptr_Float64x2_Mul,
		"(*Float64x2).MulAdd":             method_ptr_Float64x2_MulAdd,
		"(*Float64x2).Neg":                method_ptr_Float64x2_Neg,
		"(*Float64x2).NotEqual":           method_ptr_Float64x2_NotEqual,
		"(*Float64x2).ReduceMax":          method_ptr_Float64x2_ReduceMax,
		"(*Float64x2).ReduceMin":          method_ptr_Float64x2_ReduceMin,
		"(*Float64x2).ReduceSum":          method_ptr_Float64x2_ReduceSum,
		"(*Float64x2).Round":              method_ptr_Float64x2_Round,
		"(*Float64x2).SetElem":            method_ptr_Float64x2_SetElem,
		"(*Float64x2).Sqrt":               method_ptr_Float64x2_Sqrt,
		"(*Float64x2).Store":              method_ptr_Float64x2_Store,
		"(*Float64x2).StoreArray":         method_ptr_Float64x2_StoreArray,
		"(*Float64x2).StorePart":          method_ptr_Float64x2_StorePart,
		"(*Float64x2).String":             method_ptr_Float64x2_String,
		"(*Float64x2).Sub":                method_ptr_Float64x2_Sub,
		"(*Float64x2).ToBits":             method_ptr_Float64x2_ToBits,
		"(*Float64x2).Trunc":              method_ptr_Float64x2_Trunc,
		"(*Int16x8).Abs":                  method_ptr_Int16x8_Abs,
		"(*Int16x8).Add":                  method_ptr_Int16x8_Add,
		"(*Int16x8).AddSaturated":         method_ptr_Int16x8_AddSaturated,
		"(*Int16x8).And":                  method_ptr_Int16x8_And,
		"(*Int16x8).AndNot":               method_ptr_Int16x8_AndNot,
		"(*Int16x8).Average":              method_ptr_Int16x8_Average,
		"(*Int16x8).ConcatAddPairs":       method_ptr_Int16x8_ConcatAddPairs,
		"(*Int16x8).ConcatEven":           method_ptr_Int16x8_ConcatEven,
		"(*Int16x8).ConcatMaxPairs":       method_ptr_Int16x8_ConcatMaxPairs,
		"(*Int16x8).ConcatMinPairs":       method_ptr_Int16x8_ConcatMinPairs,
		"(*Int16x8).ConcatOdd":            method_ptr_Int16x8_ConcatOdd,
		"(*Int16x8).ConvertToUint16":      method_ptr_Int16x8_ConvertToUint16,
		"(*Int16x8).DotProductPairs":      method_ptr_Int16x8_DotProductPairs,
		"(*Int16x8).Elem":                 method_ptr_Int16x8_Elem,
		"(*Int16x8).Equal":                method_ptr_Int16x8_Equal,
		"(*Int16x8).ExtendToInt32":        method_ptr_Int16x8_ExtendToInt32,
		"(*Int16x8).Greater":              method_ptr_Int16x8_Greater,
		"(*Int16x8).GreaterEqual":         method_ptr_Int16x8_GreaterEqual,
		"(*Int16x8).HiToLo":               method_ptr_Int16x8_HiToLo,
		"(*Int16x8).IfElse":               method_ptr_Int16x8_IfElse,
		"(*Int16x8).InterleaveEven":       method_ptr_Int16x8_InterleaveEven,
		"(*Int16x8).InterleaveHi":         method_ptr_Int16x8_InterleaveHi,
		"(*Int16x8).InterleaveLo":         method_ptr_Int16x8_InterleaveLo,
		"(*Int16x8).InterleaveOdd":        method_ptr_Int16x8_InterleaveOdd,
		"(*Int16x8).LeadingZeros":         method_ptr_Int16x8_LeadingZeros,
		"(*Int16x8).Len":                  method_ptr_Int16x8_Len,
		"(*Int16x8).Less":                 method_ptr_Int16x8_Less,
		"(*Int16x8).LessEqual":            method_ptr_Int16x8_LessEqual,
		"(*Int16x8).Masked":               method_ptr_Int16x8_Masked,
		"(*Int16x8).Max":                  method_ptr_Int16x8_Max,
		"(*Int16x8).Min":                  method_ptr_Int16x8_Min,
		"(*Int16x8).Mul":                  method_ptr_Int16x8_Mul,
		"(*Int16x8).MulAdd":               method_ptr_Int16x8_MulAdd,
		"(*Int16x8).MulWiden":             method_ptr_Int16x8_MulWiden,
		"(*Int16x8).Neg":                  method_ptr_Int16x8_Neg,
		"(*Int16x8).Not":                  method_ptr_Int16x8_Not,
		"(*Int16x8).NotEqual":             method_ptr_Int16x8_NotEqual,
		"(*Int16x8).Or":                   method_ptr_Int16x8_Or,
		"(*Int16x8).ReduceMax":            method_ptr_Int16x8_ReduceMax,
		"(*Int16x8).ReduceMin":            method_ptr_Int16x8_ReduceMin,
		"(*Int16x8).ReduceSum":            method_ptr_Int16x8_ReduceSum,
		"(*Int16x8).SaturateToInt8":       method_ptr_Int16x8_SaturateToInt8,
		"(*Int16x8).SaturateToUint8":      method_ptr_Int16x8_SaturateToUint8,
		"(*Int16x8).SetElem":              method_ptr_Int16x8_SetElem,
		"(*Int16x8).ShiftAllLeft":         method_ptr_Int16x8_ShiftAllLeft,
		"(*Int16x8).ShiftAllRight":        method_ptr_Int16x8_ShiftAllRight,
		"(*Int16x8).Store":                method_ptr_Int16x8_Store,
		"(*Int16x8).StoreArray":           method_ptr_Int16x8_StoreArray,
		"(*Int16x8).StorePart":            method_ptr_Int16x8_StorePart,
		"(*Int16x8).String":               method_ptr_Int16x8_String,
		"(*Int16x8).Sub":                  method_ptr_Int16x8_Sub,
		"(*Int16x8).SubSaturated":         method_ptr_Int16x8_SubSaturated,
		"(*Int16x8).ToBits":               method_ptr_Int16x8_ToBits,
		"(*Int16x8).ToMask":               method_ptr_Int16x8_ToMask,
		"(*Int16x8).TruncToInt8":          method_ptr_Int16x8_TruncToInt8,
		"(*Int16x8).Xor":                  method_ptr_Int16x8_Xor,
		"(*Int32x4).Abs":                  method_ptr_Int32x4_Abs,
		"(*Int32x4).Add":                  method_ptr_Int32x4_Add,
		"(*Int32x4).AddSaturated":         method_ptr_Int32x4_AddSaturated,
		"(*Int32x4).And":                  method_ptr_Int32x4_And,
		"(*Int32x4).AndNot":               method_ptr_Int32x4_AndNot,
		"(*Int32x4).Average":              method_ptr_Int32x4_Average,
		"(*Int32x4).ConcatAddPairs":       method_ptr_Int32x4_ConcatAddPairs,
		"(*Int32x4).ConcatEven":           method_ptr_Int32x4_ConcatEven,
		"(*Int32x4).ConcatMaxPairs":       method_ptr_Int32x4_ConcatMaxPairs,
		"(*Int32x4).ConcatMinPairs":       method_ptr_Int32x4_ConcatMinPairs,
		"(*Int32x4).ConcatOdd":            method_ptr_Int32x4_ConcatOdd,
		"(*Int32x4).ConvertToFloat32":     method_ptr_Int32x4_ConvertToFloat32,
		"(*Int32x4).ConvertToFloat64":     method_ptr_Int32x4_ConvertToFloat64,
		"(*Int32x4).ConvertToUint32":      method_ptr_Int32x4_ConvertToUint32,
		"(*Int32x4).Elem":                 method_ptr_Int32x4_Elem,
		"(*Int32x4).Equal":                method_ptr_Int32x4_Equal,
		"(*Int32x4).ExtendToInt64":        method_ptr_Int32x4_ExtendToInt64,
		"(*Int32x4).Greater":              method_ptr_Int32x4_Greater,
		"(*Int32x4).GreaterEqual":         method_ptr_Int32x4_GreaterEqual,
		"(*Int32x4).HiToLo":               method_ptr_Int32x4_HiToLo,
		"(*Int32x4).IfElse":               method_ptr_Int32x4_IfElse,
		"(*Int32x4).InterleaveEven":       method_ptr_Int32x4_InterleaveEven,
		"(*Int32x4).InterleaveHi":         method_ptr_Int32x4_InterleaveHi,
		"(*Int32x4).InterleaveLo":         method_ptr_Int32x4_InterleaveLo,
		"(*Int32x4).InterleaveOdd":        method_ptr_Int32x4_InterleaveOdd,
		"(*Int32x4).LeadingZeros":         method_ptr_Int32x4_LeadingZeros,
		"(*Int32x4).Len":                  method_ptr_Int32x4_Len,
		"(*Int32x4).Less":                 method_ptr_Int32x4_Less,
		"(*Int32x4).LessEqual":            method_ptr_Int32x4_LessEqual,
		"(*Int32x4).Masked":               method_ptr_Int32x4_Masked,
		"(*Int32x4).Max":                  method_ptr_Int32x4_Max,
		"(*Int32x4).Min":                  method_ptr_Int32x4_Min,
		"(*Int32x4).Mul":                  method_ptr_Int32x4_Mul,
		"(*Int32x4).MulAdd":               method_ptr_Int32x4_MulAdd,
		"(*Int32x4).MulWiden":             method_ptr_Int32x4_MulWiden,
		"(*Int32x4).Neg":                  method_ptr_Int32x4_Neg,
		"(*Int32x4).Not":                  method_ptr_Int32x4_Not,
		"(*Int32x4).NotEqual":             method_ptr_Int32x4_NotEqual,
		"(*Int32x4).Or":                   method_ptr_Int32x4_Or,
		"(*Int32x4).ReduceMax":            method_ptr_Int32x4_ReduceMax,
		"(*Int32x4).ReduceMin":            method_ptr_Int32x4_ReduceMin,
		"(*Int32x4).ReduceSum":            method_ptr_Int32x4_ReduceSum,
		"(*Int32x4).SaturateToInt16":      method_ptr_Int32x4_SaturateToInt16,
		"(*Int32x4).SaturateToUint16":     method_ptr_Int32x4_SaturateToUint16,
		"(*Int32x4).SetElem":              method_ptr_Int32x4_SetElem,
		"(*Int32x4).ShiftAllLeft":         method_ptr_Int32x4_ShiftAllLeft,
		"(*Int32x4).ShiftAllRight":        method_ptr_Int32x4_ShiftAllRight,
		"(*Int32x4).Store":                method_ptr_Int32x4_Store,
		"(*Int32x4).StoreArray":           method_ptr_Int32x4_StoreArray,
		"(*Int32x4).StorePart":            method_ptr_Int32x4_StorePart,
		"(*Int32x4).String":               method_ptr_Int32x4_String,
		"(*Int32x4).Sub":                  method_ptr_Int32x4_Sub,
		"(*Int32x4).SubSaturated":         method_ptr_Int32x4_SubSaturated,
		"(*Int32x4).ToBits":               method_ptr_Int32x4_ToBits,
		"(*Int32x4).ToMask":               method_ptr_Int32x4_ToMask,
		"(*Int32x4).TruncToInt16":         method_ptr_Int32x4_TruncToInt16,
		"(*Int32x4).Xor":                  method_ptr_Int32x4_Xor,
		"(*Int64x2).Abs":                  method_ptr_Int64x2_Abs,
		"(*Int64x2).Add":                  method_ptr_Int64x2_Add,
		"(*Int64x2).AddSaturated":         method_ptr_Int64x2_AddSaturated,
		"(*Int64x2).And":                  method_ptr_Int64x2_And,
		"(*Int64x2).AndNot":               method_ptr_Int64x2_AndNot,
		"(*Int64x2).ConcatAddPairs":       method_ptr_Int64x2_ConcatAddPairs,
		"(*Int64x2).ConcatEven":           method_ptr_Int64x2_ConcatEven,
		"(*Int64x2).ConcatOdd":            method_ptr_Int64x2_ConcatOdd,
		"(*Int64x2).ConvertToFloat64":     method_ptr_Int64x2_ConvertToFloat64,
		"(*Int64x2).ConvertToUint64":      method_ptr_Int64x2_ConvertToUint64,
		"(*Int64x2).Elem":                 method_ptr_Int64x2_Elem,
		"(*Int64x2).Equal":                method_ptr_Int64x2_Equal,
		"(*Int64x2).Greater":              method_ptr_Int64x2_Greater,
		"(*Int64x2).GreaterEqual":         method_ptr_Int64x2_GreaterEqual,
		"(*Int64x2).HiToLo":               method_ptr_Int64x2_HiToLo,
		"(*Int64x2).IfElse":               method_ptr_Int64x2_IfElse,
		"(*Int64x2).InterleaveEven":       method_ptr_Int64x2_InterleaveEven,
		"(*Int64x2).InterleaveHi":         method_ptr_Int64x2_InterleaveHi,
		"(*Int64x2).InterleaveLo":         method_ptr_Int64x2_InterleaveLo,
		"(*Int64x2).InterleaveOdd":        method_ptr_Int64x2_InterleaveOdd,
		"(*Int64x2).Len":                  method_ptr_Int64x2_Len,
		"(*Int64x2).Less":                 method_ptr_Int64x2_Less,
		"(*Int64x2).LessEqual":            method_ptr_Int64x2_LessEqual,
		"(*Int64x2).Masked":               method_ptr_Int64x2_Masked,
		"(*Int64x2).Neg":                  method_ptr_Int64x2_Neg,
		"(*Int64x2).Not":                  method_ptr_Int64x2_Not,
		"(*Int64x2).NotEqual":             method_ptr_Int64x2_NotEqual,
		"(*Int64x2).Or":                   method_ptr_Int64x2_Or,
		"(*Int64x2).ReduceMax":            method_ptr_Int64x2_ReduceMax,
		"(*Int64x2).ReduceMin":            method_ptr_Int64x2_ReduceMin,
		"(*Int64x2).ReduceSum":            method_ptr_Int64x2_ReduceSum,
		"(*Int64x2).SaturateToInt32":      method_ptr_Int64x2_SaturateToInt32,
		"(*Int64x2).SaturateToUint32":     method_ptr_Int64x2_SaturateToUint32,
		"(*Int64x2).SetElem":              method_ptr_Int64x2_SetElem,
		"(*Int64x2).ShiftAllLeft":         method_ptr_Int64x2_ShiftAllLeft,
		"(*Int64x2).ShiftAllRight":        method_ptr_Int64x2_ShiftAllRight,
		"(*Int64x2).Store":                method_ptr_Int64x2_Store,
		"(*Int64x2).StoreArray":           method_ptr_Int64x2_StoreArray,
		"(*Int64x2).StorePart":            method_ptr_Int64x2_StorePart,
		"(*Int64x2).String":               method_ptr_Int64x2_String,
		"(*Int64x2).Sub":                  method_ptr_Int64x2_Sub,
		"(*Int64x2).SubSaturated":         method_ptr_Int64x2_SubSaturated,
		"(*Int64x2).ToBits":               method_ptr_Int64x2_ToBits,
		"(*Int64x2).ToMask":               method_ptr_Int64x2_ToMask,
		"(*Int64x2).TruncToInt32":         method_ptr_Int64x2_TruncToInt32,
		"(*Int64x2).Xor":                  method_ptr_Int64x2_Xor,
		"(*Int8x16).Abs":                  method_ptr_Int8x16_Abs,
		"(*Int8x16).Add":                  method_ptr_Int8x16_Add,
		"(*Int8x16).AddSaturated":         method_ptr_Int8x16_AddSaturated,
		"(*Int8x16).And":                  method_ptr_Int8x16_And,
		"(*Int8x16).AndNot":               method_ptr_Int8x16_AndNot,
		"(*Int8x16).Average":              method_ptr_Int8x16_Average,
		"(*Int8x16).ConcatAddPairs":       method_ptr_Int8x16_ConcatAddPairs,
		"(*Int8x16).ConcatEven":           method_ptr_Int8x16_ConcatEven,
		"(*Int8x16).ConcatMaxPairs":       method_ptr_Int8x16_ConcatMaxPairs,
		"(*Int8x16).ConcatMinPairs":       method_ptr_Int8x16_ConcatMinPairs,
		"(*Int8x16).ConcatOdd":            method_ptr_Int8x16_ConcatOdd,
		"(*Int8x16).ConvertToUint8":       method_ptr_Int8x16_ConvertToUint8,
		"(*Int8x16).Elem":                 method_ptr_Int8x16_Elem,
		"(*Int8x16).Equal":                method_ptr_Int8x16_Equal,
		"(*Int8x16).ExtendToInt16":        method_ptr_Int8x16_ExtendToInt16,
		"(*Int8x16).Greater":              method_ptr_Int8x16_Greater,
		"(*Int8x16).GreaterEqual":         method_ptr_Int8x16_GreaterEqual,
		"(*Int8x16).HiToLo":               method_ptr_Int8x16_HiToLo,
		"(*Int8x16).IfElse":               method_ptr_Int8x16_IfElse,
		"(*Int8x16).InterleaveEven":       method_ptr_Int8x16_InterleaveEven,
		"(*Int8x16).InterleaveHi":         method_ptr_Int8x16_InterleaveHi,
		"(*Int8x16).InterleaveLo":         method_ptr_Int8x16_InterleaveLo,
		"(*Int8x16).InterleaveOdd":        method_ptr_Int8x16_InterleaveOdd,
		"(*Int8x16).LeadingZeros":         method_ptr_Int8x16_LeadingZeros,
		"(*Int8x16).Len":                  method_ptr_Int8x16_Len,
		"(*Int8x16).Less":                 method_ptr_Int8x16_Less,
		"(*Int8x16).LessEqual":            method_ptr_Int8x16_LessEqual,
		"(*Int8x16).LookupOrZero":         method_ptr_Int8x16_LookupOrZero,
		"(*Int8x16).Masked":               method_ptr_Int8x16_Masked,
		"(*Int8x16).Max":                  method_ptr_Int8x16_Max,
		"(*Int8x16).Min":                  method_ptr_Int8x16_Min,
		"(*Int8x16).Mul":                  method_ptr_Int8x16_Mul,
		"(*Int8x16).MulAdd":               method_ptr_Int8x16_MulAdd,
		"(*Int8x16).MulWiden":             method_ptr_Int8x16_MulWiden,
		"(*Int8x16).Neg":                  method_ptr_Int8x16_Neg,
		"(*Int8x16).Not":                  method_ptr_Int8x16_Not,
		"(*Int8x16).NotEqual":             method_ptr_Int8x16_NotEqual,
		"(*Int8x16).OnesCount":            method_ptr_Int8x16_OnesCount,
		"(*Int8x16).Or":                   method_ptr_Int8x16_Or,
		"(*Int8x16).ReduceMax":            method_ptr_Int8x16_ReduceMax,
		"(*Int8x16).ReduceMin":            method_ptr_Int8x16_ReduceMin,
		"(*Int8x16).ReduceSum":            method_ptr_Int8x16_ReduceSum,
		"(*Int8x16).SetElem":              method_ptr_Int8x16_SetElem,
		"(*Int8x16).ShiftAllLeft":         method_ptr_Int8x16_ShiftAllLeft,
		"(*Int8x16).ShiftAllRight":        method_ptr_Int8x16_ShiftAllRight,
		"(*Int8x16).Store":                method_ptr_Int8x16_Store,
		"(*Int8x16).StoreArray":           method_ptr_Int8x16_StoreArray,
		"(*Int8x16).StorePart":            method_ptr_Int8x16_StorePart,
		"(*Int8x16).String":               method_ptr_Int8x16_String,
		"(*Int8x16).Sub":                  method_ptr_Int8x16_Sub,
		"(*Int8x16).SubSaturated":         method_ptr_Int8x16_SubSaturated,
		"(*Int8x16).ToBits":               method_ptr_Int8x16_ToBits,
		"(*Int8x16).ToMask":               method_ptr_Int8x16_ToMask,
		"(*Int8x16).Xor":                  method_ptr_Int8x16_Xor,
		"(*Mask16x8).All":                 method_ptr_Mask16x8_All,
		"(*Mask16x8).And":                 method_ptr_Mask16x8_And,
		"(*Mask16x8).AndNot":              method_ptr_Mask16x8_AndNot,
		"(*Mask16x8).Any":                 method_ptr_Mask16x8_Any,
		"(*Mask16x8).None":                method_ptr_Mask16x8_None,
		"(*Mask16x8).Not":                 method_ptr_Mask16x8_Not,
		"(*Mask16x8).Or":                  method_ptr_Mask16x8_Or,
		"(*Mask16x8).String":              method_ptr_Mask16x8_String,
		"(*Mask16x8).ToInt16x8":           method_ptr_Mask16x8_ToInt16x8,
		"(*Mask16x8).TrailingZeros":       method_ptr_Mask16x8_TrailingZeros,
		"(*Mask16x8).Xor":                 method_ptr_Mask16x8_Xor,
		"(*Mask32x4).All":                 method_ptr_Mask32x4_All,
		"(*Mask32x4).And":                 method_ptr_Mask32x4_And,
		"(*Mask32x4).AndNot":              method_ptr_Mask32x4_AndNot,
		"(*Mask32x4).Any":                 method_ptr_Mask32x4_Any,
		"(*Mask32x4).None":                method_ptr_Mask32x4_None,
		"(*Mask32x4).Not":                 method_ptr_Mask32x4_Not,
		"(*Mask32x4).Or":                  method_ptr_Mask32x4_Or,
		"(*Mask32x4).String":              method_ptr_Mask32x4_String,
		"(*Mask32x4).ToInt32x4":           method_ptr_Mask32x4_ToInt32x4,
		"(*Mask32x4).TrailingZeros":       method_ptr_Mask32x4_TrailingZeros,
		"(*Mask32x4).Xor":                 method_ptr_Mask32x4_Xor,
		"(*Mask64x2).All":                 method_ptr_Mask64x2_All,
		"(*Mask64x2).And":                 method_ptr_Mask64x2_And,
		"(*Mask64x2).AndNot":              method_ptr_Mask64x2_AndNot,
		"(*Mask64x2).Any":                 method_ptr_Mask64x2_Any,
		"(*Mask64x2).None":                method_ptr_Mask64x2_None,
		"(*Mask64x2).Not":                 method_ptr_Mask64x2_Not,
		"(*Mask64x2).Or":                  method_ptr_Mask64x2_Or,
		"(*Mask64x2).String":              method_ptr_Mask64x2_String,
		"(*Mask64x2).ToInt64x2":           method_ptr_Mask64x2_ToInt64x2,
		"(*Mask64x2).TrailingZeros":       method_ptr_Mask64x2_TrailingZeros,
		"(*Mask64x2).Xor":                 method_ptr_Mask64x2_Xor,
		"(*Mask8x16).All":                 method_ptr_Mask8x16_All,
		"(*Mask8x16).And":                 method_ptr_Mask8x16_And,
		"(*Mask8x16).AndNot":              method_ptr_Mask8x16_AndNot,
		"(*Mask8x16).Any":                 method_ptr_Mask8x16_Any,
		"(*Mask8x16).None":                method_ptr_Mask8x16_None,
		"(*Mask8x16).Not":                 method_ptr_Mask8x16_Not,
		"(*Mask8x16).Or":                  method_ptr_Mask8x16_Or,
		"(*Mask8x16).String":              method_ptr_Mask8x16_String,
		"(*Mask8x16).ToInt8x16":           method_ptr_Mask8x16_ToInt8x16,
		"(*Mask8x16).TrailingZeros":       method_ptr_Mask8x16_TrailingZeros,
		"(*Mask8x16).Xor":                 method_ptr_Mask8x16_Xor,
		"(*Uint16x8).Add":                 method_ptr_Uint16x8_Add,
		"(*Uint16x8).AddSaturated":        method_ptr_Uint16x8_AddSaturated,
		"(*Uint16x8).And":                 method_ptr_Uint16x8_And,
		"(*Uint16x8).AndNot":              method_ptr_Uint16x8_AndNot,
		"(*Uint16x8).Average":             method_ptr_Uint16x8_Average,
		"(*Uint16x8).BitsToInt16":         method_ptr_Uint16x8_BitsToInt16,
		"(*Uint16x8).ConcatAddPairs":      method_ptr_Uint16x8_ConcatAddPairs,
		"(*Uint16x8).ConcatEven":          method_ptr_Uint16x8_ConcatEven,
		"(*Uint16x8).ConcatMaxPairs":      method_ptr_Uint16x8_ConcatMaxPairs,
		"(*Uint16x8).ConcatMinPairs":      method_ptr_Uint16x8_ConcatMinPairs,
		"(*Uint16x8).ConcatOdd":           method_ptr_Uint16x8_ConcatOdd,
		"(*Uint16x8).ConvertToInt16":      method_ptr_Uint16x8_ConvertToInt16,
		"(*Uint16x8).Elem":                method_ptr_Uint16x8_Elem,
		"(*Uint16x8).Equal":               method_ptr_Uint16x8_Equal,
		"(*Uint16x8).ExtendToUint32":      method_ptr_Uint16x8_ExtendToUint32,
		"(*Uint16x8).Greater":             method_ptr_Uint16x8_Greater,
		"(*Uint16x8).GreaterEqual":        method_ptr_Uint16x8_GreaterEqual,
		"(*Uint16x8).HiToLo":              method_ptr_Uint16x8_HiToLo,
		"(*Uint16x8).IfElse":              method_ptr_Uint16x8_IfElse,
		"(*Uint16x8).InterleaveEven":      method_ptr_Uint16x8_InterleaveEven,
		"(*Uint16x8).InterleaveHi":        method_ptr_Uint16x8_InterleaveHi,
		"(*Uint16x8).InterleaveLo":        method_ptr_Uint16x8_InterleaveLo,
		"(*Uint16x8).InterleaveOdd":       method_ptr_Uint16x8_InterleaveOdd,
		"(*Uint16x8).LeadingZeros":        method_ptr_Uint16x8_LeadingZeros,
		"(*Uint16x8).Len":                 method_ptr_Uint16x8_Len,
		"(*Uint16x8).Less":                method_ptr_Uint16x8_Less,
		"(*Uint16x8).LessEqual":           method_ptr_Uint16x8_LessEqual,
		"(*Uint16x8).Masked":              method_ptr_Uint16x8_Masked,
		"(*Uint16x8).Max":                 method_ptr_Uint16x8_Max,
		"(*Uint16x8).Min":                 method_ptr_Uint16x8_Min,
		"(*Uint16x8).Mul":                 method_ptr_Uint16x8_Mul,
		"(*Uint16x8).MulAdd":              method_ptr_Uint16x8_MulAdd,
		"(*Uint16x8).MulWiden":            method_ptr_Uint16x8_MulWiden,
		"(*Uint16x8).Not":                 method_ptr_Uint16x8_Not,
		"(*Uint16x8).NotEqual":            method_ptr_Uint16x8_NotEqual,
		"(*Uint16x8).Or":                  method_ptr_Uint16x8_Or,
		"(*Uint16x8).ReduceMax":           method_ptr_Uint16x8_ReduceMax,
		"(*Uint16x8).ReduceMin":           method_ptr_Uint16x8_ReduceMin,
		"(*Uint16x8).ReduceSum":           method_ptr_Uint16x8_ReduceSum,
		"(*Uint16x8).ReshapeToUint32s":    method_ptr_Uint16x8_ReshapeToUint32s,
		"(*Uint16x8).ReshapeToUint64s":    method_ptr_Uint16x8_ReshapeToUint64s,
		"(*Uint16x8).ReshapeToUint8s":     method_ptr_Uint16x8_ReshapeToUint8s,
		"(*Uint16x8).RotateAllLeft":       method_ptr_Uint16x8_RotateAllLeft,
		"(*Uint16x8).RotateAllRight":      method_ptr_Uint16x8_RotateAllRight,
		"(*Uint16x8).SaturateToUint8":     method_ptr_Uint16x8_SaturateToUint8,
		"(*Uint16x8).SetElem":             method_ptr_Uint16x8_SetElem,
		"(*Uint16x8).ShiftAllLeft":        method_ptr_Uint16x8_ShiftAllLeft,
		"(*Uint16x8).ShiftAllRight":       method_ptr_Uint16x8_ShiftAllRight,
		"(*Uint16x8).Store":               method_ptr_Uint16x8_Store,
		"(*Uint16x8).StoreArray":          method_ptr_Uint16x8_StoreArray,
		"(*Uint16x8).StorePart":           method_ptr_Uint16x8_StorePart,
		"(*Uint16x8).String":              method_ptr_Uint16x8_String,
		"(*Uint16x8).Sub":                 method_ptr_Uint16x8_Sub,
		"(*Uint16x8).SubSaturated":        method_ptr_Uint16x8_SubSaturated,
		"(*Uint16x8).TruncToUint8":        method_ptr_Uint16x8_TruncToUint8,
		"(*Uint16x8).Xor":                 method_ptr_Uint16x8_Xor,
		"(*Uint32x4).Add":                 method_ptr_Uint32x4_Add,
		"(*Uint32x4).AddSaturated":        method_ptr_Uint32x4_AddSaturated,
		"(*Uint32x4).And":                 method_ptr_Uint32x4_And,
		"(*Uint32x4).AndNot":              method_ptr_Uint32x4_AndNot,
		"(*Uint32x4).Average":             method_ptr_Uint32x4_Average,
		"(*Uint32x4).BitsToFloat32":       method_ptr_Uint32x4_BitsToFloat32,
		"(*Uint32x4).BitsToInt32":         method_ptr_Uint32x4_BitsToInt32,
		"(*Uint32x4).ConcatAddPairs":      method_ptr_Uint32x4_ConcatAddPairs,
		"(*Uint32x4).ConcatEven":          method_ptr_Uint32x4_ConcatEven,
		"(*Uint32x4).ConcatMaxPairs":      method_ptr_Uint32x4_ConcatMaxPairs,
		"(*Uint32x4).ConcatMinPairs":      method_ptr_Uint32x4_ConcatMinPairs,
		"(*Uint32x4).ConcatOdd":           method_ptr_Uint32x4_ConcatOdd,
		"(*Uint32x4).ConvertToFloat32":    method_ptr_Uint32x4_ConvertToFloat32,
		"(*Uint32x4).ConvertToInt32":      method_ptr_Uint32x4_ConvertToInt32,
		"(*Uint32x4).Elem":                method_ptr_Uint32x4_Elem,
		"(*Uint32x4).Equal":               method_ptr_Uint32x4_Equal,
		"(*Uint32x4).ExtendToUint64":      method_ptr_Uint32x4_ExtendToUint64,
		"(*Uint32x4).Greater":             method_ptr_Uint32x4_Greater,
		"(*Uint32x4).GreaterEqual":        method_ptr_Uint32x4_GreaterEqual,
		"(*Uint32x4).HiToLo":              method_ptr_Uint32x4_HiToLo,
		"(*Uint32x4).IfElse":              method_ptr_Uint32x4_IfElse,
		"(*Uint32x4).InterleaveEven":      method_ptr_Uint32x4_InterleaveEven,
		"(*Uint32x4).InterleaveHi":        method_ptr_Uint32x4_InterleaveHi,
		"(*Uint32x4).InterleaveLo":        method_ptr_Uint32x4_InterleaveLo,
		"(*Uint32x4).InterleaveOdd":       method_ptr_Uint32x4_InterleaveOdd,
		"(*Uint32x4).LeadingZeros":        method_ptr_Uint32x4_LeadingZeros,
		"(*Uint32x4).Len":                 method_ptr_Uint32x4_Len,
		"(*Uint32x4).Less":                method_ptr_Uint32x4_Less,
		"(*Uint32x4).LessEqual":           method_ptr_Uint32x4_LessEqual,
		"(*Uint32x4).Masked":              method_ptr_Uint32x4_Masked,
		"(*Uint32x4).Max":                 method_ptr_Uint32x4_Max,
		"(*Uint32x4).Min":                 method_ptr_Uint32x4_Min,
		"(*Uint32x4).Mul":                 method_ptr_Uint32x4_Mul,
		"(*Uint32x4).MulAdd":              method_ptr_Uint32x4_MulAdd,
		"(*Uint32x4).MulWiden":            method_ptr_Uint32x4_MulWiden,
		"(*Uint32x4).Not":                 method_ptr_Uint32x4_Not,
		"(*Uint32x4).NotEqual":            method_ptr_Uint32x4_NotEqual,
		"(*Uint32x4).Or":                  method_ptr_Uint32x4_Or,
		"(*Uint32x4).ReduceMax":           method_ptr_Uint32x4_ReduceMax,
		"(*Uint32x4).ReduceMin":           method_ptr_Uint32x4_ReduceMin,
		"(*Uint32x4).ReduceSum":           method_ptr_Uint32x4_ReduceSum,
		"(*Uint32x4).ReshapeToUint16s":    method_ptr_Uint32x4_ReshapeToUint16s,
		"(*Uint32x4).ReshapeToUint64s":    method_ptr_Uint32x4_ReshapeToUint64s,
		"(*Uint32x4).ReshapeToUint8s":     method_ptr_Uint32x4_ReshapeToUint8s,
		"(*Uint32x4).RotateAllLeft":       method_ptr_Uint32x4_RotateAllLeft,
		"(*Uint32x4).RotateAllRight":      method_ptr_Uint32x4_RotateAllRight,
		"(*Uint32x4).SaturateToUint16":    method_ptr_Uint32x4_SaturateToUint16,
		"(*Uint32x4).SetElem":             method_ptr_Uint32x4_SetElem,
		"(*Uint32x4).ShiftAllLeft":        method_ptr_Uint32x4_ShiftAllLeft,
		"(*Uint32x4).ShiftAllRight":       method_ptr_Uint32x4_ShiftAllRight,
		"(*Uint32x4).Store":               method_ptr_Uint32x4_Store,
		"(*Uint32x4).StoreArray":          method_ptr_Uint32x4_StoreArray,
		"(*Uint32x4).StorePart":           method_ptr_Uint32x4_StorePart,
		"(*Uint32x4).String":              method_ptr_Uint32x4_String,
		"(*Uint32x4).Sub":                 method_ptr_Uint32x4_Sub,
		"(*Uint32x4).SubSaturated":        method_ptr_Uint32x4_SubSaturated,
		"(*Uint32x4).TruncToUint16":       method_ptr_Uint32x4_TruncToUint16,
		"(*Uint32x4).Xor":                 method_ptr_Uint32x4_Xor,
		"(*Uint64x2).Add":                 method_ptr_Uint64x2_Add,
		"(*Uint64x2).AddSaturated":        method_ptr_Uint64x2_AddSaturated,
		"(*Uint64x2).And":                 method_ptr_Uint64x2_And,
		"(*Uint64x2).AndNot":              method_ptr_Uint64x2_AndNot,
		"(*Uint64x2).BitsToFloat64":       method_ptr_Uint64x2_BitsToFloat64,
		"(*Uint64x2).BitsToInt64":         method_ptr_Uint64x2_BitsToInt64,
		"(*Uint64x2).CarrylessMulEven":    method_ptr_Uint64x2_CarrylessMulEven,
		"(*Uint64x2).CarrylessMulEvenOdd": method_ptr_Uint64x2_CarrylessMulEvenOdd,
		"(*Uint64x2).CarrylessMulOdd":     method_ptr_Uint64x2_CarrylessMulOdd,
		"(*Uint64x2).CarrylessMulOddEven": method_ptr_Uint64x2_CarrylessMulOddEven,
		"(*Uint64x2).ConcatAddPairs":      method_ptr_Uint64x2_ConcatAddPairs,
		"(*Uint64x2).ConcatEven":          method_ptr_Uint64x2_ConcatEven,
		"(*Uint64x2).ConcatOdd":           method_ptr_Uint64x2_ConcatOdd,
		"(*Uint64x2).ConvertToFloat64":    method_ptr_Uint64x2_ConvertToFloat64,
		"(*Uint64x2).ConvertToInt64":      method_ptr_Uint64x2_ConvertToInt64,
		"(*Uint64x2).Elem":                method_ptr_Uint64x2_Elem,
		"(*Uint64x2).Equal":               method_ptr_Uint64x2_Equal,
		"(*Uint64x2).Greater":             method_ptr_Uint64x2_Greater,
		"(*Uint64x2).GreaterEqual":        method_ptr_Uint64x2_GreaterEqual,
		"(*Uint64x2).HiToLo":              method_ptr_Uint64x2_HiToLo,
		"(*Uint64x2).IfElse":              method_ptr_Uint64x2_IfElse,
		"(*Uint64x2).InterleaveEven":      method_ptr_Uint64x2_InterleaveEven,
		"(*Uint64x2).InterleaveHi":        method_ptr_Uint64x2_InterleaveHi,
		"(*Uint64x2).InterleaveLo":        method_ptr_Uint64x2_InterleaveLo,
		"(*Uint64x2).InterleaveOdd":       method_ptr_Uint64x2_InterleaveOdd,
		"(*Uint64x2).Len":                 method_ptr_Uint64x2_Len,
		"(*Uint64x2).Less":                method_ptr_Uint64x2_Less,
		"(*Uint64x2).LessEqual":           method_ptr_Uint64x2_LessEqual,
		"(*Uint64x2).Masked":              method_ptr_Uint64x2_Masked,
		"(*Uint64x2).Not":                 method_ptr_Uint64x2_Not,
		"(*Uint64x2).NotEqual":            method_ptr_Uint64x2_NotEqual,
		"(*Uint64x2).Or":                  method_ptr_Uint64x2_Or,
		"(*Uint64x2).ReduceMax":           method_ptr_Uint64x2_ReduceMax,
		"(*Uint64x2).ReduceMin":           method_ptr_Uint64x2_ReduceMin,
		"(*Uint64x2).ReduceSum":           method_ptr_Uint64x2_ReduceSum,
		"(*Uint64x2).ReshapeToUint16s":    method_ptr_Uint64x2_ReshapeToUint16s,
		"(*Uint64x2).ReshapeToUint32s":    method_ptr_Uint64x2_ReshapeToUint32s,
		"(*Uint64x2).ReshapeToUint8s":     method_ptr_Uint64x2_ReshapeToUint8s,
		"(*Uint64x2).RotateAllLeft":       method_ptr_Uint64x2_RotateAllLeft,
		"(*Uint64x2).RotateAllRight":      method_ptr_Uint64x2_RotateAllRight,
		"(*Uint64x2).SaturateToUint32":    method_ptr_Uint64x2_SaturateToUint32,
		"(*Uint64x2).SetElem":             method_ptr_Uint64x2_SetElem,
		"(*Uint64x2).ShiftAllLeft":        method_ptr_Uint64x2_ShiftAllLeft,
		"(*Uint64x2).ShiftAllRight":       method_ptr_Uint64x2_ShiftAllRight,
		"(*Uint64x2).Store":               method_ptr_Uint64x2_Store,
		"(*Uint64x2).StoreArray":          method_ptr_Uint64x2_StoreArray,
		"(*Uint64x2).StorePart":           method_ptr_Uint64x2_StorePart,
		"(*Uint64x2).String":              method_ptr_Uint64x2_String,
		"(*Uint64x2).Sub":                 method_ptr_Uint64x2_Sub,
		"(*Uint64x2).SubSaturated":        method_ptr_Uint64x2_SubSaturated,
		"(*Uint64x2).TruncToUint32":       method_ptr_Uint64x2_TruncToUint32,
		"(*Uint64x2).Xor":                 method_ptr_Uint64x2_Xor,
		"(*Uint8x16).Add":                 method_ptr_Uint8x16_Add,
		"(*Uint8x16).AddSaturated":        method_ptr_Uint8x16_AddSaturated,
		"(*Uint8x16).And":                 method_ptr_Uint8x16_And,
		"(*Uint8x16).AndNot":              method_ptr_Uint8x16_AndNot,
		"(*Uint8x16).Average":             method_ptr_Uint8x16_Average,
		"(*Uint8x16).BitsToInt8":          method_ptr_Uint8x16_BitsToInt8,
		"(*Uint8x16).ConcatAddPairs":      method_ptr_Uint8x16_ConcatAddPairs,
		"(*Uint8x16).ConcatEven":          method_ptr_Uint8x16_ConcatEven,
		"(*Uint8x16).ConcatMaxPairs":      method_ptr_Uint8x16_ConcatMaxPairs,
		"(*Uint8x16).ConcatMinPairs":      method_ptr_Uint8x16_ConcatMinPairs,
		"(*Uint8x16).ConcatOdd":           method_ptr_Uint8x16_ConcatOdd,
		"(*Uint8x16).ConcatWindow":        method_ptr_Uint8x16_ConcatWindow,
		"(*Uint8x16).ConvertToInt8":       method_ptr_Uint8x16_ConvertToInt8,
		"(*Uint8x16).Elem":                method_ptr_Uint8x16_Elem,
		"(*Uint8x16).Equal":               method_ptr_Uint8x16_Equal,
		"(*Uint8x16).ExtendToUint16":      method_ptr_Uint8x16_ExtendToUint16,
		"(*Uint8x16).Greater":             method_ptr_Uint8x16_Greater,
		"(*Uint8x16).GreaterEqual":        method_ptr_Uint8x16_GreaterEqual,
		"(*Uint8x16).HiToLo":              method_ptr_Uint8x16_HiToLo,
		"(*Uint8x16).IfElse":              method_ptr_Uint8x16_IfElse,
		"(*Uint8x16).InterleaveEven":      method_ptr_Uint8x16_InterleaveEven,
		"(*Uint8x16).InterleaveHi":        method_ptr_Uint8x16_InterleaveHi,
		"(*Uint8x16).InterleaveLo":        method_ptr_Uint8x16_InterleaveLo,
		"(*Uint8x16).InterleaveOdd":       method_ptr_Uint8x16_InterleaveOdd,
		"(*Uint8x16).LeadingZeros":        method_ptr_Uint8x16_LeadingZeros,
		"(*Uint8x16).Len":                 method_ptr_Uint8x16_Len,
		"(*Uint8x16).Less":                method_ptr_Uint8x16_Less,
		"(*Uint8x16).LessEqual":           method_ptr_Uint8x16_LessEqual,
		"(*Uint8x16).LookupOrZero":        method_ptr_Uint8x16_LookupOrZero,
		"(*Uint8x16).Masked":              method_ptr_Uint8x16_Masked,
		"(*Uint8x16).Max":                 method_ptr_Uint8x16_Max,
		"(*Uint8x16).Min":                 method_ptr_Uint8x16_Min,
		"(*Uint8x16).Mul":                 method_ptr_Uint8x16_Mul,
		"(*Uint8x16).MulAdd":              method_ptr_Uint8x16_MulAdd,
		"(*Uint8x16).MulWiden":            method_ptr_Uint8x16_MulWiden,
		"(*Uint8x16).Not":                 method_ptr_Uint8x16_Not,
		"(*Uint8x16).NotEqual":            method_ptr_Uint8x16_NotEqual,
		"(*Uint8x16).OnesCount":           method_ptr_Uint8x16_OnesCount,
		"(*Uint8x16).Or":                  method_ptr_Uint8x16_Or,
		"(*Uint8x16).ReduceMax":           method_ptr_Uint8x16_ReduceMax,
		"(*Uint8x16).ReduceMin":           method_ptr_Uint8x16_ReduceMin,
		"(*Uint8x16).ReduceSum":           method_ptr_Uint8x16_ReduceSum,
		"(*Uint8x16).ReshapeToUint16s":    method_ptr_Uint8x16_ReshapeToUint16s,
		"(*Uint8x16).ReshapeToUint32s":    method_ptr_Uint8x16_ReshapeToUint32s,
		"(*Uint8x16).ReshapeToUint64s":    method_ptr_Uint8x16_ReshapeToUint64s,
		"(*Uint8x16).RotateAllLeft":       method_ptr_Uint8x16_RotateAllLeft,
		"(*Uint8x16).RotateAllRight":      method_ptr_Uint8x16_RotateAllRight,
		"(*Uint8x16).SetElem":             method_ptr_Uint8x16_SetElem,
		"(*Uint8x16).ShiftAllLeft":        method_ptr_Uint8x16_ShiftAllLeft,
		"(*Uint8x16).ShiftAllRight":       method_ptr_Uint8x16_ShiftAllRight,
		"(*Uint8x16).Store":               method_ptr_Uint8x16_Store,
		"(*Uint8x16).StoreArray":          method_ptr_Uint8x16_StoreArray,
		"(*Uint8x16).StorePart":           method_ptr_Uint8x16_StorePart,
		"(*Uint8x16).String":              method_ptr_Uint8x16_String,
		"(*Uint8x16).Sub":                 method_ptr_Uint8x16_Sub,
		"(*Uint8x16).SubSaturated":        method_ptr_Uint8x16_SubSaturated,
		"(*Uint8x16).Xor":                 method_ptr_Uint8x16_Xor,
		"(*X86Features).AVX":              method_ptr_X86Features_AVX,
		"(*X86Features).AVX2":             method_ptr_X86Features_AVX2,
		"(*X86Features).AVX2CLMUL":        method_ptr_X86Features_AVX2CLMUL,
		"(*X86Features).AVX512":           method_ptr_X86Features_AVX512,
		"(*X86Features).AVX512BITALG":     method_ptr_X86Features_AVX512BITALG,
		"(*X86Features).AVX512CLMUL":      method_ptr_X86Features_AVX512CLMUL,
		"(*X86Features).AVX512VBMI":       method_ptr_X86Features_AVX512VBMI,
		"(*X86Features).AVX512VBMI2":      method_ptr_X86Features_AVX512VBMI2,
		"(*X86Features).AVX512VPOPCNTDQ":  method_ptr_X86Features_AVX512VPOPCNTDQ,
		"(*X86Features).AVXCLMUL":         method_ptr_X86Features_AVXCLMUL,
		"(*X86Features).FMA":              method_ptr_X86Features_FMA,
		"(ARM64Features).PMULL":           method_ARM64Features_PMULL,
		"(Float32x4).Abs":                 method_Float32x4_Abs,
		"(Float32x4).Add":                 method_Float32x4_Add,
		"(Float32x4).Ceil":                method_Float32x4_Ceil,
		"(Float32x4).ConcatAddPairs":      method_Float32x4_ConcatAddPairs,
		"(Float32x4).ConcatMaxPairs":      method_Float32x4_ConcatMaxPairs,
		"(Float32x4).ConcatMinPairs":      method_Float32x4_ConcatMinPairs,
		"(Float32x4).ConvertToFloat64":    method_Float32x4_ConvertToFloat64,
		"(Float32x4).ConvertToInt32":      method_Float32x4_ConvertToInt32,
		"(Float32x4).ConvertToUint32":     method_Float32x4_ConvertToUint32,
		"(Float32x4).Div":                 method_Float32x4_Div,
		"(Float32x4).Elem":                method_Float32x4_Elem,
		"(Float32x4).Equal":               method_Float32x4_Equal,
		"(Float32x4).Floor":               method_Float32x4_Floor,
		"(Float32x4).Greater":             method_Float32x4_Greater,
		"(Float32x4).GreaterEqual":        method_Float32x4_GreaterEqual,
		"(Float32x4).HiToLo":              method_Float32x4_HiToLo,
		"(Float32x4).IfElse":              method_Float32x4_IfElse,
		"(Float32x4).Len":                 method_Float32x4_Len,
		"(Float32x4).Less":                method_Float32x4_Less,
		"(Float32x4).LessEqual":           method_Float32x4_LessEqual,
		"(Float32x4).Masked":              method_Float32x4_Masked,
		"(Float32x4).Max":                 method_Float32x4_Max,
		"(Float32x4).Min":                 method_Float32x4_Min,
		"(Float32x4).Mul":                 method_Float32x4_Mul,
		"(Float32x4).MulAdd":              method_Float32x4_MulAdd,
		"(Float32x4).Neg":                 method_Float32x4_Neg,
		"(Float32x4).NotEqual":            method_Float32x4_NotEqual,
		"(Float32x4).ReduceMax":           method_Float32x4_ReduceMax,
		"(Float32x4).ReduceMin":           method_Float32x4_ReduceMin,
		"(Float32x4).ReduceSum":           method_Float32x4_ReduceSum,
		"(Float32x4).Round":               method_Float32x4_Round,
		"(Float32x4).SetElem":             method_Float32x4_SetElem,
		"(Float32x4).Sqrt":                method_Float32x4_Sqrt,
		"(Float32x4).Store":               method_Float32x4_Store,
		"(Float32x4).StoreArray":          method_Float32x4_StoreArray,
		"(Float32x4).StorePart":           method_Float32x4_StorePart,
		"(Float32x4).String":              method_Float32x4_String,
		"(Float32x4).Sub":                 method_Float32x4_Sub,
		"(Float32x4).ToBits":              method_Float32x4_ToBits,
		"(Float32x4).Trunc":               method_Float32x4_Trunc,
		"(Float64x2).Abs":                 method_Float64x2_Abs,
		"(Float64x2).Add":                 method_Float64x2_Add,
		"(Float64x2).Ceil":                method_Float64x2_Ceil,
		"(Float64x2).ConcatAddPairs":      method_Float64x2_ConcatAddPairs,
		"(Float64x2).ConcatMaxPairs":      method_Float64x2_ConcatMaxPairs,
		"(Float64x2).ConcatMinPairs":      method_Float64x2_ConcatMinPairs,
		"(Float64x2).ConvertToFloat32":    method_Float64x2_ConvertToFloat32,
		"(Float64x2).ConvertToInt32":      method_Float64x2_ConvertToInt32,
		"(Float64x2).ConvertToInt64":      method_Float64x2_ConvertToInt64,
		"(Float64x2).ConvertToUint64":     method_Float64x2_ConvertToUint64,
		"(Float64x2).Div":                 method_Float64x2_Div,
		"(Float64x2).Elem":                method_Float64x2_Elem,
		"(Float64x2).Equal":               method_Float64x2_Equal,
		"(Float64x2).Floor":               method_Float64x2_Floor,
		"(Float64x2).Greater":             method_Float64x2_Greater,
		"(Float64x2).GreaterEqual":        method_Float64x2_GreaterEqual,
		"(Float64x2).HiToLo":              method_Float64x2_HiToLo,
		"(Float64x2).IfElse":              method_Float64x2_IfElse,
		"(Float64x2).Len":                 method_Float64x2_Len,
		"(Float64x2).Less":                method_Float64x2_Less,
		"(Float64x2).LessEqual":           method_Float64x2_LessEqual,
		"(Float64x2).Masked":              method_Float64x2_Masked,
		"(Float64x2).Max":                 method_Float64x2_Max,
		"(Float64x2).Min":                 method_Float64x2_Min,
		"(Float64x2).Mul":                 method_Float64x2_Mul,
		"(Float64x2).MulAdd":              method_Float64x2_MulAdd,
		"(Float64x2).Neg":                 method_Float64x2_Neg,
		"(Float64x2).NotEqual":            method_Float64x2_NotEqual,
		"(Float64x2).ReduceMax":           method_Float64x2_ReduceMax,
		"(Float64x2).ReduceMin":           method_Float64x2_ReduceMin,
		"(Float64x2).ReduceSum":           method_Float64x2_ReduceSum,
		"(Float64x2).Round":               method_Float64x2_Round,
		"(Float64x2).SetElem":             method_Float64x2_SetElem,
		"(Float64x2).Sqrt":                method_Float64x2_Sqrt,
		"(Float64x2).Store":               method_Float64x2_Store,
		"(Float64x2).StoreArray":          method_Float64x2_StoreArray,
		"(Float64x2).StorePart":           method_Float64x2_StorePart,
		"(Float64x2).String":              method_Float64x2_String,
		"(Float64x2).Sub":                 method_Float64x2_Sub,
		"(Float64x2).ToBits":              method_Float64x2_ToBits,
		"(Float64x2).Trunc":               method_Float64x2_Trunc,
		"(Int16x8).Abs":                   method_Int16x8_Abs,
		"(Int16x8).Add":                   method_Int16x8_Add,
		"(Int16x8).AddSaturated":          method_Int16x8_AddSaturated,
		"(Int16x8).And":                   method_Int16x8_And,
		"(Int16x8).AndNot":                method_Int16x8_AndNot,
		"(Int16x8).Average":               method_Int16x8_Average,
		"(Int16x8).ConcatAddPairs":        method_Int16x8_ConcatAddPairs,
		"(Int16x8).ConcatEven":            method_Int16x8_ConcatEven,
		"(Int16x8).ConcatMaxPairs":        method_Int16x8_ConcatMaxPairs,
		"(Int16x8).ConcatMinPairs":        method_Int16x8_ConcatMinPairs,
		"(Int16x8).ConcatOdd":             method_Int16x8_ConcatOdd,
		"(Int16x8).ConvertToUint16":       method_Int16x8_ConvertToUint16,
		"(Int16x8).DotProductPairs":       method_Int16x8_DotProductPairs,
		"(Int16x8).Elem":                  method_Int16x8_Elem,
		"(Int16x8).Equal":                 method_Int16x8_Equal,
		"(Int16x8).ExtendToInt32":         method_Int16x8_ExtendToInt32,
		"(Int16x8).Greater":               method_Int16x8_Greater,
		"(Int16x8).GreaterEqual":          method_Int16x8_GreaterEqual,
		"(Int16x8).HiToLo":                method_Int16x8_HiToLo,
		"(Int16x8).IfElse":                method_Int16x8_IfElse,
		"(Int16x8).InterleaveEven":        method_Int16x8_InterleaveEven,
		"(Int16x8).InterleaveHi":          method_Int16x8_InterleaveHi,
		"(Int16x8).InterleaveLo":          method_Int16x8_InterleaveLo,
		"(Int16x8).InterleaveOdd":         method_Int16x8_InterleaveOdd,
		"(Int16x8).LeadingZeros":          method_Int16x8_LeadingZeros,
		"(Int16x8).Len":                   method_Int16x8_Len,
		"(Int16x8).Less":                  method_Int16x8_Less,
		"(Int16x8).LessEqual":             method_Int16x8_LessEqual,
		"(Int16x8).Masked":                method_Int16x8_Masked,
		"(Int16x8).Max":                   method_Int16x8_Max,
		"(Int16x8).Min":                   method_Int16x8_Min,
		"(Int16x8).Mul":                   method_Int16x8_Mul,
		"(Int16x8).MulAdd":                method_Int16x8_MulAdd,
		"(Int16x8).MulWiden":              method_Int16x8_MulWiden,
		"(Int16x8).Neg":                   method_Int16x8_Neg,
		"(Int16x8).Not":                   method_Int16x8_Not,
		"(Int16x8).NotEqual":              method_Int16x8_NotEqual,
		"(Int16x8).Or":                    method_Int16x8_Or,
		"(Int16x8).ReduceMax":             method_Int16x8_ReduceMax,
		"(Int16x8).ReduceMin":             method_Int16x8_ReduceMin,
		"(Int16x8).ReduceSum":             method_Int16x8_ReduceSum,
		"(Int16x8).SaturateToInt8":        method_Int16x8_SaturateToInt8,
		"(Int16x8).SaturateToUint8":       method_Int16x8_SaturateToUint8,
		"(Int16x8).SetElem":               method_Int16x8_SetElem,
		"(Int16x8).ShiftAllLeft":          method_Int16x8_ShiftAllLeft,
		"(Int16x8).ShiftAllRight":         method_Int16x8_ShiftAllRight,
		"(Int16x8).Store":                 method_Int16x8_Store,
		"(Int16x8).StoreArray":            method_Int16x8_StoreArray,
		"(Int16x8).StorePart":             method_Int16x8_StorePart,
		"(Int16x8).String":                method_Int16x8_String,
		"(Int16x8).Sub":                   method_Int16x8_Sub,
		"(Int16x8).SubSaturated":          method_Int16x8_SubSaturated,
		"(Int16x8).ToBits":                method_Int16x8_ToBits,
		"(Int16x8).ToMask":                method_Int16x8_ToMask,
		"(Int16x8).TruncToInt8":           method_Int16x8_TruncToInt8,
		"(Int16x8).Xor":                   method_Int16x8_Xor,
		"(Int32x4).Abs":                   method_Int32x4_Abs,
		"(Int32x4).Add":                   method_Int32x4_Add,
		"(Int32x4).AddSaturated":          method_Int32x4_AddSaturated,
		"(Int32x4).And":                   method_Int32x4_And,
		"(Int32x4).AndNot":                method_Int32x4_AndNot,
		"(Int32x4).Average":               method_Int32x4_Average,
		"(Int32x4).ConcatAddPairs":        method_Int32x4_ConcatAddPairs,
		"(Int32x4).ConcatEven":            method_Int32x4_ConcatEven,
		"(Int32x4).ConcatMaxPairs":        method_Int32x4_ConcatMaxPairs,
		"(Int32x4).ConcatMinPairs":        method_Int32x4_ConcatMinPairs,
		"(Int32x4).ConcatOdd":             method_Int32x4_ConcatOdd,
		"(Int32x4).ConvertToFloat32":      method_Int32x4_ConvertToFloat32,
		"(Int32x4).ConvertToFloat64":      method_Int32x4_ConvertToFloat64,
		"(Int32x4).ConvertToUint32":       method_Int32x4_ConvertToUint32,
		"(Int32x4).Elem":                  method_Int32x4_Elem,
		"(Int32x4).Equal":                 method_Int32x4_Equal,
		"(Int32x4).ExtendToInt64":         method_Int32x4_ExtendToInt64,
		"(Int32x4).Greater":               method_Int32x4_Greater,
		"(Int32x4).GreaterEqual":          method_Int32x4_GreaterEqual,
		"(Int32x4).HiToLo":                method_Int32x4_HiToLo,
		"(Int32x4).IfElse":                method_Int32x4_IfElse,
		"(Int32x4).InterleaveEven":        method_Int32x4_InterleaveEven,
		"(Int32x4).InterleaveHi":          method_Int32x4_InterleaveHi,
		"(Int32x4).InterleaveLo":          method_Int32x4_InterleaveLo,
		"(Int32x4).InterleaveOdd":         method_Int32x4_InterleaveOdd,
		"(Int32x4).LeadingZeros":          method_Int32x4_LeadingZeros,
		"(Int32x4).Len":                   method_Int32x4_Len,
		"(Int32x4).Less":                  method_Int32x4_Less,
		"(Int32x4).LessEqual":             method_Int32x4_LessEqual,
		"(Int32x4).Masked":                method_Int32x4_Masked,
		"(Int32x4).Max":                   method_Int32x4_Max,
		"(Int32x4).Min":                   method_Int32x4_Min,
		"(Int32x4).Mul":                   method_Int32x4_Mul,
		"(Int32x4).MulAdd":                method_Int32x4_MulAdd,
		"(Int32x4).MulWiden":              method_Int32x4_MulWiden,
		"(Int32x4).Neg":                   method_Int32x4_Neg,
		"(Int32x4).Not":                   method_Int32x4_Not,
		"(Int32x4).NotEqual":              method_Int32x4_NotEqual,
		"(Int32x4).Or":                    method_Int32x4_Or,
		"(Int32x4).ReduceMax":             method_Int32x4_ReduceMax,
		"(Int32x4).ReduceMin":             method_Int32x4_ReduceMin,
		"(Int32x4).ReduceSum":             method_Int32x4_ReduceSum,
		"(Int32x4).SaturateToInt16":       method_Int32x4_SaturateToInt16,
		"(Int32x4).SaturateToUint16":      method_Int32x4_SaturateToUint16,
		"(Int32x4).SetElem":               method_Int32x4_SetElem,
		"(Int32x4).ShiftAllLeft":          method_Int32x4_ShiftAllLeft,
		"(Int32x4).ShiftAllRight":         method_Int32x4_ShiftAllRight,
		"(Int32x4).Store":                 method_Int32x4_Store,
		"(Int32x4).StoreArray":            method_Int32x4_StoreArray,
		"(Int32x4).StorePart":             method_Int32x4_StorePart,
		"(Int32x4).String":                method_Int32x4_String,
		"(Int32x4).Sub":                   method_Int32x4_Sub,
		"(Int32x4).SubSaturated":          method_Int32x4_SubSaturated,
		"(Int32x4).ToBits":                method_Int32x4_ToBits,
		"(Int32x4).ToMask":                method_Int32x4_ToMask,
		"(Int32x4).TruncToInt16":          method_Int32x4_TruncToInt16,
		"(Int32x4).Xor":                   method_Int32x4_Xor,
		"(Int64x2).Abs":                   method_Int64x2_Abs,
		"(Int64x2).Add":                   method_Int64x2_Add,
		"(Int64x2).AddSaturated":          method_Int64x2_AddSaturated,
		"(Int64x2).And":                   method_Int64x2_And,
		"(Int64x2).AndNot":                method_Int64x2_AndNot,
		"(Int64x2).ConcatAddPairs":        method_Int64x2_ConcatAddPairs,
		"(Int64x2).ConcatEven":            method_Int64x2_ConcatEven,
		"(Int64x2).ConcatOdd":             method_Int64x2_ConcatOdd,
		"(Int64x2).ConvertToFloat64":      method_Int64x2_ConvertToFloat64,
		"(Int64x2).ConvertToUint64":       method_Int64x2_ConvertToUint64,
		"(Int64x2).Elem":                  method_Int64x2_Elem,
		"(Int64x2).Equal":                 method_Int64x2_Equal,
		"(Int64x2).Greater":               method_Int64x2_Greater,
		"(Int64x2).GreaterEqual":          method_Int64x2_GreaterEqual,
		"(Int64x2).HiToLo":                method_Int64x2_HiToLo,
		"(Int64x2).IfElse":                method_Int64x2_IfElse,
		"(Int64x2).InterleaveEven":        method_Int64x2_InterleaveEven,
		"(Int64x2).InterleaveHi":          method_Int64x2_InterleaveHi,
		"(Int64x2).InterleaveLo":          method_Int64x2_InterleaveLo,
		"(Int64x2).InterleaveOdd":         method_Int64x2_InterleaveOdd,
		"(Int64x2).Len":                   method_Int64x2_Len,
		"(Int64x2).Less":                  method_Int64x2_Less,
		"(Int64x2).LessEqual":             method_Int64x2_LessEqual,
		"(Int64x2).Masked":                method_Int64x2_Masked,
		"(Int64x2).Neg":                   method_Int64x2_Neg,
		"(Int64x2).Not":                   method_Int64x2_Not,
		"(Int64x2).NotEqual":              method_Int64x2_NotEqual,
		"(Int64x2).Or":                    method_Int64x2_Or,
		"(Int64x2).ReduceMax":             method_Int64x2_ReduceMax,
		"(Int64x2).ReduceMin":             method_Int64x2_ReduceMin,
		"(Int64x2).ReduceSum":             method_Int64x2_ReduceSum,
		"(Int64x2).SaturateToInt32":       method_Int64x2_SaturateToInt32,
		"(Int64x2).SaturateToUint32":      method_Int64x2_SaturateToUint32,
		"(Int64x2).SetElem":               method_Int64x2_SetElem,
		"(Int64x2).ShiftAllLeft":          method_Int64x2_ShiftAllLeft,
		"(Int64x2).ShiftAllRight":         method_Int64x2_ShiftAllRight,
		"(Int64x2).Store":                 method_Int64x2_Store,
		"(Int64x2).StoreArray":            method_Int64x2_StoreArray,
		"(Int64x2).StorePart":             method_Int64x2_StorePart,
		"(Int64x2).String":                method_Int64x2_String,
		"(Int64x2).Sub":                   method_Int64x2_Sub,
		"(Int64x2).SubSaturated":          method_Int64x2_SubSaturated,
		"(Int64x2).ToBits":                method_Int64x2_ToBits,
		"(Int64x2).ToMask":                method_Int64x2_ToMask,
		"(Int64x2).TruncToInt32":          method_Int64x2_TruncToInt32,
		"(Int64x2).Xor":                   method_Int64x2_Xor,
		"(Int8x16).Abs":                   method_Int8x16_Abs,
		"(Int8x16).Add":                   method_Int8x16_Add,
		"(Int8x16).AddSaturated":          method_Int8x16_AddSaturated,
		"(Int8x16).And":                   method_Int8x16_And,
		"(Int8x16).AndNot":                method_Int8x16_AndNot,
		"(Int8x16).Average":               method_Int8x16_Average,
		"(Int8x16).ConcatAddPairs":        method_Int8x16_ConcatAddPairs,
		"(Int8x16).ConcatEven":            method_Int8x16_ConcatEven,
		"(Int8x16).ConcatMaxPairs":        method_Int8x16_ConcatMaxPairs,
		"(Int8x16).ConcatMinPairs":        method_Int8x16_ConcatMinPairs,
		"(Int8x16).ConcatOdd":             method_Int8x16_ConcatOdd,
		"(Int8x16).ConvertToUint8":        method_Int8x16_ConvertToUint8,
		"(Int8x16).Elem":                  method_Int8x16_Elem,
		"(Int8x16).Equal":                 method_Int8x16_Equal,
		"(Int8x16).ExtendToInt16":         method_Int8x16_ExtendToInt16,
		"(Int8x16).Greater":               method_Int8x16_Greater,
		"(Int8x16).GreaterEqual":          method_Int8x16_GreaterEqual,
		"(Int8x16).HiToLo":                method_Int8x16_HiToLo,
		"(Int8x16).IfElse":                method_Int8x16_IfElse,
		"(Int8x16).InterleaveEven":        method_Int8x16_InterleaveEven,
		"(Int8x16).InterleaveHi":          method_Int8x16_InterleaveHi,
		"(Int8x16).InterleaveLo":          method_Int8x16_InterleaveLo,
		"(Int8x16).InterleaveOdd":         method_Int8x16_InterleaveOdd,
		"(Int8x16).LeadingZeros":          method_Int8x16_LeadingZeros,
		"(Int8x16).Len":                   method_Int8x16_Len,
		"(Int8x16).Less":                  method_Int8x16_Less,
		"(Int8x16).LessEqual":             method_Int8x16_LessEqual,
		"(Int8x16).LookupOrZero":          method_Int8x16_LookupOrZero,
		"(Int8x16).Masked":                method_Int8x16_Masked,
		"(Int8x16).Max":                   method_Int8x16_Max,
		"(Int8x16).Min":                   method_Int8x16_Min,
		"(Int8x16).Mul":                   method_Int8x16_Mul,
		"(Int8x16).MulAdd":                method_Int8x16_MulAdd,
		"(Int8x16).MulWiden":              method_Int8x16_MulWiden,
		"(Int8x16).Neg":                   method_Int8x16_Neg,
		"(Int8x16).Not":                   method_Int8x16_Not,
		"(Int8x16).NotEqual":              method_Int8x16_NotEqual,
		"(Int8x16).OnesCount":             method_Int8x16_OnesCount,
		"(Int8x16).Or":                    method_Int8x16_Or,
		"(Int8x16).ReduceMax":             method_Int8x16_ReduceMax,
		"(Int8x16).ReduceMin":             method_Int8x16_ReduceMin,
		"(Int8x16).ReduceSum":             method_Int8x16_ReduceSum,
		"(Int8x16).SetElem":               method_Int8x16_SetElem,
		"(Int8x16).ShiftAllLeft":          method_Int8x16_ShiftAllLeft,
		"(Int8x16).ShiftAllRight":         method_Int8x16_ShiftAllRight,
		"(Int8x16).Store":                 method_Int8x16_Store,
		"(Int8x16).StoreArray":            method_Int8x16_StoreArray,
		"(Int8x16).StorePart":             method_Int8x16_StorePart,
		"(Int8x16).String":                method_Int8x16_String,
		"(Int8x16).Sub":                   method_Int8x16_Sub,
		"(Int8x16).SubSaturated":          method_Int8x16_SubSaturated,
		"(Int8x16).ToBits":                method_Int8x16_ToBits,
		"(Int8x16).ToMask":                method_Int8x16_ToMask,
		"(Int8x16).Xor":                   method_Int8x16_Xor,
		"(Mask16x8).All":                  method_Mask16x8_All,
		"(Mask16x8).And":                  method_Mask16x8_And,
		"(Mask16x8).AndNot":               method_Mask16x8_AndNot,
		"(Mask16x8).Any":                  method_Mask16x8_Any,
		"(Mask16x8).None":                 method_Mask16x8_None,
		"(Mask16x8).Not":                  method_Mask16x8_Not,
		"(Mask16x8).Or":                   method_Mask16x8_Or,
		"(Mask16x8).String":               method_Mask16x8_String,
		"(Mask16x8).ToInt16x8":            method_Mask16x8_ToInt16x8,
		"(Mask16x8).TrailingZeros":        method_Mask16x8_TrailingZeros,
		"(Mask16x8).Xor":                  method_Mask16x8_Xor,
		"(Mask32x4).All":                  method_Mask32x4_All,
		"(Mask32x4).And":                  method_Mask32x4_And,
		"(Mask32x4).AndNot":               method_Mask32x4_AndNot,
		"(Mask32x4).Any":                  method_Mask32x4_Any,
		"(Mask32x4).None":                 method_Mask32x4_None,
		"(Mask32x4).Not":                  method_Mask32x4_Not,
		"(Mask32x4).Or":                   method_Mask32x4_Or,
		"(Mask32x4).String":               method_Mask32x4_String,
		"(Mask32x4).ToInt32x4":            method_Mask32x4_ToInt32x4,
		"(Mask32x4).TrailingZeros":        method_Mask32x4_TrailingZeros,
		"(Mask32x4).Xor":                  method_Mask32x4_Xor,
		"(Mask64x2).All":                  method_Mask64x2_All,
		"(Mask64x2).And":                  method_Mask64x2_And,
		"(Mask64x2).AndNot":               method_Mask64x2_AndNot,
		"(Mask64x2).Any":                  method_Mask64x2_Any,
		"(Mask64x2).None":                 method_Mask64x2_None,
		"(Mask64x2).Not":                  method_Mask64x2_Not,
		"(Mask64x2).Or":                   method_Mask64x2_Or,
		"(Mask64x2).String":               method_Mask64x2_String,
		"(Mask64x2).ToInt64x2":            method_Mask64x2_ToInt64x2,
		"(Mask64x2).TrailingZeros":        method_Mask64x2_TrailingZeros,
		"(Mask64x2).Xor":                  method_Mask64x2_Xor,
		"(Mask8x16).All":                  method_Mask8x16_All,
		"(Mask8x16).And":                  method_Mask8x16_And,
		"(Mask8x16).AndNot":               method_Mask8x16_AndNot,
		"(Mask8x16).Any":                  method_Mask8x16_Any,
		"(Mask8x16).None":                 method_Mask8x16_None,
		"(Mask8x16).Not":                  method_Mask8x16_Not,
		"(Mask8x16).Or":                   method_Mask8x16_Or,
		"(Mask8x16).String":               method_Mask8x16_String,
		"(Mask8x16).ToInt8x16":            method_Mask8x16_ToInt8x16,
		"(Mask8x16).TrailingZeros":        method_Mask8x16_TrailingZeros,
		"(Mask8x16).Xor":                  method_Mask8x16_Xor,
		"(Uint16x8).Add":                  method_Uint16x8_Add,
		"(Uint16x8).AddSaturated":         method_Uint16x8_AddSaturated,
		"(Uint16x8).And":                  method_Uint16x8_And,
		"(Uint16x8).AndNot":               method_Uint16x8_AndNot,
		"(Uint16x8).Average":              method_Uint16x8_Average,
		"(Uint16x8).BitsToInt16":          method_Uint16x8_BitsToInt16,
		"(Uint16x8).ConcatAddPairs":       method_Uint16x8_ConcatAddPairs,
		"(Uint16x8).ConcatEven":           method_Uint16x8_ConcatEven,
		"(Uint16x8).ConcatMaxPairs":       method_Uint16x8_ConcatMaxPairs,
		"(Uint16x8).ConcatMinPairs":       method_Uint16x8_ConcatMinPairs,
		"(Uint16x8).ConcatOdd":            method_Uint16x8_ConcatOdd,
		"(Uint16x8).ConvertToInt16":       method_Uint16x8_ConvertToInt16,
		"(Uint16x8).Elem":                 method_Uint16x8_Elem,
		"(Uint16x8).Equal":                method_Uint16x8_Equal,
		"(Uint16x8).ExtendToUint32":       method_Uint16x8_ExtendToUint32,
		"(Uint16x8).Greater":              method_Uint16x8_Greater,
		"(Uint16x8).GreaterEqual":         method_Uint16x8_GreaterEqual,
		"(Uint16x8).HiToLo":               method_Uint16x8_HiToLo,
		"(Uint16x8).IfElse":               method_Uint16x8_IfElse,
		"(Uint16x8).InterleaveEven":       method_Uint16x8_InterleaveEven,
		"(Uint16x8).InterleaveHi":         method_Uint16x8_InterleaveHi,
		"(Uint16x8).InterleaveLo":         method_Uint16x8_InterleaveLo,
		"(Uint16x8).InterleaveOdd":        method_Uint16x8_InterleaveOdd,
		"(Uint16x8).LeadingZeros":         method_Uint16x8_LeadingZeros,
		"(Uint16x8).Len":                  method_Uint16x8_Len,
		"(Uint16x8).Less":                 method_Uint16x8_Less,
		"(Uint16x8).LessEqual":            method_Uint16x8_LessEqual,
		"(Uint16x8).Masked":               method_Uint16x8_Masked,
		"(Uint16x8).Max":                  method_Uint16x8_Max,
		"(Uint16x8).Min":                  method_Uint16x8_Min,
		"(Uint16x8).Mul":                  method_Uint16x8_Mul,
		"(Uint16x8).MulAdd":               method_Uint16x8_MulAdd,
		"(Uint16x8).MulWiden":             method_Uint16x8_MulWiden,
		"(Uint16x8).Not":                  method_Uint16x8_Not,
		"(Uint16x8).NotEqual":             method_Uint16x8_NotEqual,
		"(Uint16x8).Or":                   method_Uint16x8_Or,
		"(Uint16x8).ReduceMax":            method_Uint16x8_ReduceMax,
		"(Uint16x8).ReduceMin":            method_Uint16x8_ReduceMin,
		"(Uint16x8).ReduceSum":            method_Uint16x8_ReduceSum,
		"(Uint16x8).ReshapeToUint32s":     method_Uint16x8_ReshapeToUint32s,
		"(Uint16x8).ReshapeToUint64s":     method_Uint16x8_ReshapeToUint64s,
		"(Uint16x8).ReshapeToUint8s":      method_Uint16x8_ReshapeToUint8s,
		"(Uint16x8).RotateAllLeft":        method_Uint16x8_RotateAllLeft,
		"(Uint16x8).RotateAllRight":       method_Uint16x8_RotateAllRight,
		"(Uint16x8).SaturateToUint8":      method_Uint16x8_SaturateToUint8,
		"(Uint16x8).SetElem":              method_Uint16x8_SetElem,
		"(Uint16x8).ShiftAllLeft":         method_Uint16x8_ShiftAllLeft,
		"(Uint16x8).ShiftAllRight":        method_Uint16x8_ShiftAllRight,
		"(Uint16x8).Store":                method_Uint16x8_Store,
		"(Uint16x8).StoreArray":           method_Uint16x8_StoreArray,
		"(Uint16x8).StorePart":            method_Uint16x8_StorePart,
		"(Uint16x8).String":               method_Uint16x8_String,
		"(Uint16x8).Sub":                  method_Uint16x8_Sub,
		"(Uint16x8).SubSaturated":         method_Uint16x8_SubSaturated,
		"(Uint16x8).TruncToUint8":         method_Uint16x8_TruncToUint8,
		"(Uint16x8).Xor":                  method_Uint16x8_Xor,
		"(Uint32x4).Add":                  method_Uint32x4_Add,
		"(Uint32x4).AddSaturated":         method_Uint32x4_AddSaturated,
		"(Uint32x4).And":                  method_Uint32x4_And,
		"(Uint32x4).AndNot":               method_Uint32x4_AndNot,
		"(Uint32x4).Average":              method_Uint32x4_Average,
		"(Uint32x4).BitsToFloat32":        method_Uint32x4_BitsToFloat32,
		"(Uint32x4).BitsToInt32":          method_Uint32x4_BitsToInt32,
		"(Uint32x4).ConcatAddPairs":       method_Uint32x4_ConcatAddPairs,
		"(Uint32x4).ConcatEven":           method_Uint32x4_ConcatEven,
		"(Uint32x4).ConcatMaxPairs":       method_Uint32x4_ConcatMaxPairs,
		"(Uint32x4).ConcatMinPairs":       method_Uint32x4_ConcatMinPairs,
		"(Uint32x4).ConcatOdd":            method_Uint32x4_ConcatOdd,
		"(Uint32x4).ConvertToFloat32":     method_Uint32x4_ConvertToFloat32,
		"(Uint32x4).ConvertToInt32":       method_Uint32x4_ConvertToInt32,
		"(Uint32x4).Elem":                 method_Uint32x4_Elem,
		"(Uint32x4).Equal":                method_Uint32x4_Equal,
		"(Uint32x4).ExtendToUint64":       method_Uint32x4_ExtendToUint64,
		"(Uint32x4).Greater":              method_Uint32x4_Greater,
		"(Uint32x4).GreaterEqual":         method_Uint32x4_GreaterEqual,
		"(Uint32x4).HiToLo":               method_Uint32x4_HiToLo,
		"(Uint32x4).IfElse":               method_Uint32x4_IfElse,
		"(Uint32x4).InterleaveEven":       method_Uint32x4_InterleaveEven,
		"(Uint32x4).InterleaveHi":         method_Uint32x4_InterleaveHi,
		"(Uint32x4).InterleaveLo":         method_Uint32x4_InterleaveLo,
		"(Uint32x4).InterleaveOdd":        method_Uint32x4_InterleaveOdd,
		"(Uint32x4).LeadingZeros":         method_Uint32x4_LeadingZeros,
		"(Uint32x4).Len":                  method_Uint32x4_Len,
		"(Uint32x4).Less":                 method_Uint32x4_Less,
		"(Uint32x4).LessEqual":            method_Uint32x4_LessEqual,
		"(Uint32x4).Masked":               method_Uint32x4_Masked,
		"(Uint32x4).Max":                  method_Uint32x4_Max,
		"(Uint32x4).Min":                  method_Uint32x4_Min,
		"(Uint32x4).Mul":                  method_Uint32x4_Mul,
		"(Uint32x4).MulAdd":               method_Uint32x4_MulAdd,
		"(Uint32x4).MulWiden":             method_Uint32x4_MulWiden,
		"(Uint32x4).Not":                  method_Uint32x4_Not,
		"(Uint32x4).NotEqual":             method_Uint32x4_NotEqual,
		"(Uint32x4).Or":                   method_Uint32x4_Or,
		"(Uint32x4).ReduceMax":            method_Uint32x4_ReduceMax,
		"(Uint32x4).ReduceMin":            method_Uint32x4_ReduceMin,
		"(Uint32x4).ReduceSum":            method_Uint32x4_ReduceSum,
		"(Uint32x4).ReshapeToUint16s":     method_Uint32x4_ReshapeToUint16s,
		"(Uint32x4).ReshapeToUint64s":     method_Uint32x4_ReshapeToUint64s,
		"(Uint32x4).ReshapeToUint8s":      method_Uint32x4_ReshapeToUint8s,
		"(Uint32x4).RotateAllLeft":        method_Uint32x4_RotateAllLeft,
		"(Uint32x4).RotateAllRight":       method_Uint32x4_RotateAllRight,
		"(Uint32x4).SaturateToUint16":     method_Uint32x4_SaturateToUint16,
		"(Uint32x4).SetElem":              method_Uint32x4_SetElem,
		"(Uint32x4).ShiftAllLeft":         method_Uint32x4_ShiftAllLeft,
		"(Uint32x4).ShiftAllRight":        method_Uint32x4_ShiftAllRight,
		"(Uint32x4).Store":                method_Uint32x4_Store,
		"(Uint32x4).StoreArray":           method_Uint32x4_StoreArray,
		"(Uint32x4).StorePart":            method_Uint32x4_StorePart,
		"(Uint32x4).String":               method_Uint32x4_String,
		"(Uint32x4).Sub":                  method_Uint32x4_Sub,
		"(Uint32x4).SubSaturated":         method_Uint32x4_SubSaturated,
		"(Uint32x4).TruncToUint16":        method_Uint32x4_TruncToUint16,
		"(Uint32x4).Xor":                  method_Uint32x4_Xor,
		"(Uint64x2).Add":                  method_Uint64x2_Add,
		"(Uint64x2).AddSaturated":         method_Uint64x2_AddSaturated,
		"(Uint64x2).And":                  method_Uint64x2_And,
		"(Uint64x2).AndNot":               method_Uint64x2_AndNot,
		"(Uint64x2).BitsToFloat64":        method_Uint64x2_BitsToFloat64,
		"(Uint64x2).BitsToInt64":          method_Uint64x2_BitsToInt64,
		"(Uint64x2).CarrylessMulEven":     method_Uint64x2_CarrylessMulEven,
		"(Uint64x2).CarrylessMulEvenOdd":  method_Uint64x2_CarrylessMulEvenOdd,
		"(Uint64x2).CarrylessMulOdd":      method_Uint64x2_CarrylessMulOdd,
		"(Uint64x2).CarrylessMulOddEven":  method_Uint64x2_CarrylessMulOddEven,
		"(Uint64x2).ConcatAddPairs":       method_Uint64x2_ConcatAddPairs,
		"(Uint64x2).ConcatEven":           method_Uint64x2_ConcatEven,
		"(Uint64x2).ConcatOdd":            method_Uint64x2_ConcatOdd,
		"(Uint64x2).ConvertToFloat64":     method_Uint64x2_ConvertToFloat64,
		"(Uint64x2).ConvertToInt64":       method_Uint64x2_ConvertToInt64,
		"(Uint64x2).Elem":                 method_Uint64x2_Elem,
		"(Uint64x2).Equal":                method_Uint64x2_Equal,
		"(Uint64x2).Greater":              method_Uint64x2_Greater,
		"(Uint64x2).GreaterEqual":         method_Uint64x2_GreaterEqual,
		"(Uint64x2).HiToLo":               method_Uint64x2_HiToLo,
		"(Uint64x2).IfElse":               method_Uint64x2_IfElse,
		"(Uint64x2).InterleaveEven":       method_Uint64x2_InterleaveEven,
		"(Uint64x2).InterleaveHi":         method_Uint64x2_InterleaveHi,
		"(Uint64x2).InterleaveLo":         method_Uint64x2_InterleaveLo,
		"(Uint64x2).InterleaveOdd":        method_Uint64x2_InterleaveOdd,
		"(Uint64x2).Len":                  method_Uint64x2_Len,
		"(Uint64x2).Less":                 method_Uint64x2_Less,
		"(Uint64x2).LessEqual":            method_Uint64x2_LessEqual,
		"(Uint64x2).Masked":               method_Uint64x2_Masked,
		"(Uint64x2).Not":                  method_Uint64x2_Not,
		"(Uint64x2).NotEqual":             method_Uint64x2_NotEqual,
		"(Uint64x2).Or":                   method_Uint64x2_Or,
		"(Uint64x2).ReduceMax":            method_Uint64x2_ReduceMax,
		"(Uint64x2).ReduceMin":            method_Uint64x2_ReduceMin,
		"(Uint64x2).ReduceSum":            method_Uint64x2_ReduceSum,
		"(Uint64x2).ReshapeToUint16s":     method_Uint64x2_ReshapeToUint16s,
		"(Uint64x2).ReshapeToUint32s":     method_Uint64x2_ReshapeToUint32s,
		"(Uint64x2).ReshapeToUint8s":      method_Uint64x2_ReshapeToUint8s,
		"(Uint64x2).RotateAllLeft":        method_Uint64x2_RotateAllLeft,
		"(Uint64x2).RotateAllRight":       method_Uint64x2_RotateAllRight,
		"(Uint64x2).SaturateToUint32":     method_Uint64x2_SaturateToUint32,
		"(Uint64x2).SetElem":              method_Uint64x2_SetElem,
		"(Uint64x2).ShiftAllLeft":         method_Uint64x2_ShiftAllLeft,
		"(Uint64x2).ShiftAllRight":        method_Uint64x2_ShiftAllRight,
		"(Uint64x2).Store":                method_Uint64x2_Store,
		"(Uint64x2).StoreArray":           method_Uint64x2_StoreArray,
		"(Uint64x2).StorePart":            method_Uint64x2_StorePart,
		"(Uint64x2).String":               method_Uint64x2_String,
		"(Uint64x2).Sub":                  method_Uint64x2_Sub,
		"(Uint64x2).SubSaturated":         method_Uint64x2_SubSaturated,
		"(Uint64x2).TruncToUint32":        method_Uint64x2_TruncToUint32,
		"(Uint64x2).Xor":                  method_Uint64x2_Xor,
		"(Uint8x16).Add":                  method_Uint8x16_Add,
		"(Uint8x16).AddSaturated":         method_Uint8x16_AddSaturated,
		"(Uint8x16).And":                  method_Uint8x16_And,
		"(Uint8x16).AndNot":               method_Uint8x16_AndNot,
		"(Uint8x16).Average":              method_Uint8x16_Average,
		"(Uint8x16).BitsToInt8":           method_Uint8x16_BitsToInt8,
		"(Uint8x16).ConcatAddPairs":       method_Uint8x16_ConcatAddPairs,
		"(Uint8x16).ConcatEven":           method_Uint8x16_ConcatEven,
		"(Uint8x16).ConcatMaxPairs":       method_Uint8x16_ConcatMaxPairs,
		"(Uint8x16).ConcatMinPairs":       method_Uint8x16_ConcatMinPairs,
		"(Uint8x16).ConcatOdd":            method_Uint8x16_ConcatOdd,
		"(Uint8x16).ConcatWindow":         method_Uint8x16_ConcatWindow,
		"(Uint8x16).ConvertToInt8":        method_Uint8x16_ConvertToInt8,
		"(Uint8x16).Elem":                 method_Uint8x16_Elem,
		"(Uint8x16).Equal":                method_Uint8x16_Equal,
		"(Uint8x16).ExtendToUint16":       method_Uint8x16_ExtendToUint16,
		"(Uint8x16).Greater":              method_Uint8x16_Greater,
		"(Uint8x16).GreaterEqual":         method_Uint8x16_GreaterEqual,
		"(Uint8x16).HiToLo":               method_Uint8x16_HiToLo,
		"(Uint8x16).IfElse":               method_Uint8x16_IfElse,
		"(Uint8x16).InterleaveEven":       method_Uint8x16_InterleaveEven,
		"(Uint8x16).InterleaveHi":         method_Uint8x16_InterleaveHi,
		"(Uint8x16).InterleaveLo":         method_Uint8x16_InterleaveLo,
		"(Uint8x16).InterleaveOdd":        method_Uint8x16_InterleaveOdd,
		"(Uint8x16).LeadingZeros":         method_Uint8x16_LeadingZeros,
		"(Uint8x16).Len":                  method_Uint8x16_Len,
		"(Uint8x16).Less":                 method_Uint8x16_Less,
		"(Uint8x16).LessEqual":            method_Uint8x16_LessEqual,
		"(Uint8x16).LookupOrZero":         method_Uint8x16_LookupOrZero,
		"(Uint8x16).Masked":               method_Uint8x16_Masked,
		"(Uint8x16).Max":                  method_Uint8x16_Max,
		"(Uint8x16).Min":                  method_Uint8x16_Min,
		"(Uint8x16).Mul":                  method_Uint8x16_Mul,
		"(Uint8x16).MulAdd":               method_Uint8x16_MulAdd,
		"(Uint8x16).MulWiden":             method_Uint8x16_MulWiden,
		"(Uint8x16).Not":                  method_Uint8x16_Not,
		"(Uint8x16).NotEqual":             method_Uint8x16_NotEqual,
		"(Uint8x16).OnesCount":            method_Uint8x16_OnesCount,
		"(Uint8x16).Or":                   method_Uint8x16_Or,
		"(Uint8x16).ReduceMax":            method_Uint8x16_ReduceMax,
		"(Uint8x16).ReduceMin":            method_Uint8x16_ReduceMin,
		"(Uint8x16).ReduceSum":            method_Uint8x16_ReduceSum,
		"(Uint8x16).ReshapeToUint16s":     method_Uint8x16_ReshapeToUint16s,
		"(Uint8x16).ReshapeToUint32s":     method_Uint8x16_ReshapeToUint32s,
		"(Uint8x16).ReshapeToUint64s":     method_Uint8x16_ReshapeToUint64s,
		"(Uint8x16).RotateAllLeft":        method_Uint8x16_RotateAllLeft,
		"(Uint8x16).RotateAllRight":       method_Uint8x16_RotateAllRight,
		"(Uint8x16).SetElem":              method_Uint8x16_SetElem,
		"(Uint8x16).ShiftAllLeft":         method_Uint8x16_ShiftAllLeft,
		"(Uint8x16).ShiftAllRight":        method_Uint8x16_ShiftAllRight,
		"(Uint8x16).Store":                method_Uint8x16_Store,
		"(Uint8x16).StoreArray":           method_Uint8x16_StoreArray,
		"(Uint8x16).StorePart":            method_Uint8x16_StorePart,
		"(Uint8x16).String":               method_Uint8x16_String,
		"(Uint8x16).Sub":                  method_Uint8x16_Sub,
		"(Uint8x16).SubSaturated":         method_Uint8x16_SubSaturated,
		"(Uint8x16).Xor":                  method_Uint8x16_Xor,
		"(X86Features).AVX":               method_X86Features_AVX,
		"(X86Features).AVX2":              method_X86Features_AVX2,
		"(X86Features).AVX2CLMUL":         method_X86Features_AVX2CLMUL,
		"(X86Features).AVX512":            method_X86Features_AVX512,
		"(X86Features).AVX512BITALG":      method_X86Features_AVX512BITALG,
		"(X86Features).AVX512CLMUL":       method_X86Features_AVX512CLMUL,
		"(X86Features).AVX512VBMI":        method_X86Features_AVX512VBMI,
		"(X86Features).AVX512VBMI2":       method_X86Features_AVX512VBMI2,
		"(X86Features).AVX512VPOPCNTDQ":   method_X86Features_AVX512VPOPCNTDQ,
		"(X86Features).AVXCLMUL":          method_X86Features_AVXCLMUL,
		"(X86Features).FMA":               method_X86Features_FMA,
		"BroadcastFloat32x4":              func_BroadcastFloat32x4,
		"BroadcastFloat64x2":              func_BroadcastFloat64x2,
		"BroadcastInt16x8":                func_BroadcastInt16x8,
		"BroadcastInt32x4":                func_BroadcastInt32x4,
		"BroadcastInt64x2":                func_BroadcastInt64x2,
		"BroadcastInt8x16":                func_BroadcastInt8x16,
		"BroadcastUint16x8":               func_BroadcastUint16x8,
		"BroadcastUint32x4":               func_BroadcastUint32x4,
		"BroadcastUint64x2":               func_BroadcastUint64x2,
		"BroadcastUint8x16":               func_BroadcastUint8x16,
		"LoadFloat32x4":                   func_LoadFloat32x4,
		"LoadFloat32x4Array":              func_LoadFloat32x4Array,
		"LoadFloat64x2":                   func_LoadFloat64x2,
		"LoadFloat64x2Array":              func_LoadFloat64x2Array,
		"LoadInt16x8":                     func_LoadInt16x8,
		"LoadInt16x8Array":                func_LoadInt16x8Array,
		"LoadInt32x4":                     func_LoadInt32x4,
		"LoadInt32x4Array":                func_LoadInt32x4Array,
		"LoadInt64x2":                     func_LoadInt64x2,
		"LoadInt64x2Array":                func_LoadInt64x2Array,
		"LoadInt8x16":                     func_LoadInt8x16,
		"LoadInt8x16Array":                func_LoadInt8x16Array,
		"LoadUint16x8":                    func_LoadUint16x8,
		"LoadUint16x8Array":               func_LoadUint16x8Array,
		"LoadUint32x4":                    func_LoadUint32x4,
		"LoadUint32x4Array":               func_LoadUint32x4Array,
		"LoadUint64x2":                    func_LoadUint64x2,
		"LoadUint64x2Array":               func_LoadUint64x2Array,
		"LoadUint8x16":                    func_LoadUint8x16,
		"LoadUint8x16Array":               func_LoadUint8x16Array,
	})
}

func method_ARM64Features_PMULL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ARM64Features.PMULL(reg.DirectCallArg[q.ARM64Features](ctx, 0)))
}

func method_ptr_ARM64Features_PMULL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ARM64Features).PMULL(reg.DirectCallArg[*q.ARM64Features](ctx, 0)))
}

func func_BroadcastFloat32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat32x4(reg.DirectCallArg[float32](ctx, 0)))
}

func func_BroadcastFloat64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat64x2(reg.DirectCallArg[float64](ctx, 0)))
}

func func_BroadcastInt16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt16x8(reg.DirectCallArg[int16](ctx, 0)))
}

func func_BroadcastInt32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt32x4(reg.DirectCallArg[int32](ctx, 0)))
}

func func_BroadcastInt64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt64x2(reg.DirectCallArg[int64](ctx, 0)))
}

func func_BroadcastInt8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt8x16(reg.DirectCallArg[int8](ctx, 0)))
}

func func_BroadcastUint16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint16x8(reg.DirectCallArg[uint16](ctx, 0)))
}

func func_BroadcastUint32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint32x4(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_BroadcastUint64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint64x2(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_BroadcastUint8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint8x16(reg.DirectCallArg[uint8](ctx, 0)))
}

func method_Float32x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Abs(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Abs(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Add(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Add(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Ceil(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Ceil(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatAddPairs(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatAddPairs(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatMaxPairs(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatMaxPairs(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatMinPairs(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatMinPairs(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConvertToFloat64(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConvertToFloat64(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConvertToInt32(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConvertToInt32(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConvertToUint32(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConvertToUint32(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Div(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Div(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Elem(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Float32x4_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Elem(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Float32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Equal(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Equal(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Floor(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Floor(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Greater(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Greater(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.GreaterEqual(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).GreaterEqual(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.HiToLo(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).HiToLo(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.IfElse(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1), reg.DirectCallArg[q.Float32x4](ctx, 2)))
}

func method_ptr_Float32x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).IfElse(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1), reg.DirectCallArg[q.Float32x4](ctx, 2)))
}

func method_Float32x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Len(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Len(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Less(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Less(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.LessEqual(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).LessEqual(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Masked(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Float32x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Masked(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Float32x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Max(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Max(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Min(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Min(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Mul(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Mul(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.MulAdd(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1), reg.DirectCallArg[q.Float32x4](ctx, 2)))
}

func method_ptr_Float32x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).MulAdd(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1), reg.DirectCallArg[q.Float32x4](ctx, 2)))
}

func method_Float32x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Neg(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Neg(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.NotEqual(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).NotEqual(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ReduceMax(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ReduceMax(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ReduceMin(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ReduceMin(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ReduceSum(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ReduceSum(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Round(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Round(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.SetElem(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[float32](ctx, 2)))
}

func method_ptr_Float32x4_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).SetElem(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[float32](ctx, 2)))
}

func method_Float32x4_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Sqrt(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Sqrt(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Store(ctx reg.DirectCallContext) {
	q.Float32x4.Store(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_ptr_Float32x4_Store(ctx reg.DirectCallContext) {
	(*q.Float32x4).Store(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_Float32x4_StoreArray(ctx reg.DirectCallContext) {
	q.Float32x4.StoreArray(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[*[4]float32](ctx, 1))
}

func method_ptr_Float32x4_StoreArray(ctx reg.DirectCallContext) {
	(*q.Float32x4).StoreArray(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[*[4]float32](ctx, 1))
}

func method_Float32x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.StorePart(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_ptr_Float32x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).StorePart(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_Float32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.String(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).String(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Sub(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Sub(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ToBits(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ToBits(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Trunc(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Trunc(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float64x2_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Abs(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Abs(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Add(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Add(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Ceil(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Ceil(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatAddPairs(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatAddPairs(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatMaxPairs(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatMaxPairs(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatMinPairs(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatMinPairs(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConvertToFloat32(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConvertToFloat32(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConvertToInt32(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConvertToInt32(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConvertToInt64(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConvertToInt64(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConvertToUint64(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConvertToUint64(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Div(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Div(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Elem(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Float64x2_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Elem(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Float64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Equal(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Equal(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Floor(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Floor(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Greater(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Greater(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.GreaterEqual(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).GreaterEqual(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.HiToLo(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).HiToLo(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.IfElse(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1), reg.DirectCallArg[q.Float64x2](ctx, 2)))
}

func method_ptr_Float64x2_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).IfElse(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1), reg.DirectCallArg[q.Float64x2](ctx, 2)))
}

func method_Float64x2_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Len(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Len(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Less(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Less(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.LessEqual(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).LessEqual(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Masked(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Float64x2_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Masked(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Float64x2_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Max(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Max(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Min(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Min(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Mul(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Mul(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.MulAdd(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1), reg.DirectCallArg[q.Float64x2](ctx, 2)))
}

func method_ptr_Float64x2_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).MulAdd(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1), reg.DirectCallArg[q.Float64x2](ctx, 2)))
}

func method_Float64x2_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Neg(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Neg(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.NotEqual(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).NotEqual(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ReduceMax(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ReduceMax(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ReduceMin(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ReduceMin(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ReduceSum(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ReduceSum(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Round(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Round(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.SetElem(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[float64](ctx, 2)))
}

func method_ptr_Float64x2_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).SetElem(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[float64](ctx, 2)))
}

func method_Float64x2_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Sqrt(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Sqrt(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Store(ctx reg.DirectCallContext) {
	q.Float64x2.Store(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_ptr_Float64x2_Store(ctx reg.DirectCallContext) {
	(*q.Float64x2).Store(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_Float64x2_StoreArray(ctx reg.DirectCallContext) {
	q.Float64x2.StoreArray(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[*[2]float64](ctx, 1))
}

func method_ptr_Float64x2_StoreArray(ctx reg.DirectCallContext) {
	(*q.Float64x2).StoreArray(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[*[2]float64](ctx, 1))
}

func method_Float64x2_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.StorePart(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_ptr_Float64x2_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).StorePart(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_Float64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.String(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).String(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Sub(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Sub(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ToBits(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ToBits(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Trunc(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Trunc(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Int16x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Abs(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Abs(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Add(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Add(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.AddSaturated(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).AddSaturated(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.And(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).And(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.AndNot(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).AndNot(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Average(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Average(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatAddPairs(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatAddPairs(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatEven(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatEven(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatMaxPairs(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatMaxPairs(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatMinPairs(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatMinPairs(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatOdd(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatOdd(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConvertToUint16(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConvertToUint16(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.DotProductPairs(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).DotProductPairs(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Elem(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Int16x8_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Elem(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Int16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Equal(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Equal(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ExtendToInt32(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ExtendToInt32(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Greater(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Greater(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.GreaterEqual(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).GreaterEqual(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.HiToLo(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).HiToLo(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.IfElse(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1), reg.DirectCallArg[q.Int16x8](ctx, 2)))
}

func method_ptr_Int16x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).IfElse(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1), reg.DirectCallArg[q.Int16x8](ctx, 2)))
}

func method_Int16x8_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.InterleaveEven(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).InterleaveEven(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.InterleaveHi(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).InterleaveHi(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.InterleaveLo(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).InterleaveLo(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.InterleaveOdd(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).InterleaveOdd(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.LeadingZeros(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).LeadingZeros(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Len(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Len(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Less(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Less(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.LessEqual(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).LessEqual(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Masked(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Int16x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Masked(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Int16x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Max(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Max(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Min(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Min(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Mul(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Mul(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.MulAdd(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1), reg.DirectCallArg[q.Int16x8](ctx, 2)))
}

func method_ptr_Int16x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).MulAdd(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1), reg.DirectCallArg[q.Int16x8](ctx, 2)))
}

func method_Int16x8_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.MulWiden(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).MulWiden(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Neg(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Neg(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Not(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Not(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.NotEqual(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).NotEqual(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Or(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Or(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ReduceMax(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ReduceMax(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ReduceMin(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ReduceMin(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ReduceSum(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ReduceSum(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.SaturateToInt8(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).SaturateToInt8(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.SaturateToUint8(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).SaturateToUint8(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.SetElem(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int16](ctx, 2)))
}

func method_ptr_Int16x8_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).SetElem(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int16](ctx, 2)))
}

func method_Int16x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ShiftAllLeft(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ShiftAllLeft(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ShiftAllRight(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ShiftAllRight(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16x8_Store(ctx reg.DirectCallContext) {
	q.Int16x8.Store(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_ptr_Int16x8_Store(ctx reg.DirectCallContext) {
	(*q.Int16x8).Store(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_Int16x8_StoreArray(ctx reg.DirectCallContext) {
	q.Int16x8.StoreArray(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[*[8]int16](ctx, 1))
}

func method_ptr_Int16x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int16x8).StoreArray(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[*[8]int16](ctx, 1))
}

func method_Int16x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.StorePart(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_ptr_Int16x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).StorePart(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_Int16x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.String(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).String(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Sub(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Sub(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.SubSaturated(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).SubSaturated(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ToBits(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ToBits(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ToMask(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ToMask(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.TruncToInt8(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).TruncToInt8(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Xor(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Xor(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int32x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Abs(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Abs(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Add(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Add(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.AddSaturated(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).AddSaturated(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.And(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).And(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.AndNot(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).AndNot(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Average(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Average(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatAddPairs(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatAddPairs(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatEven(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatEven(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatMaxPairs(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatMaxPairs(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatMinPairs(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatMinPairs(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatOdd(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatOdd(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConvertToFloat32(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConvertToFloat32(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConvertToFloat64(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConvertToFloat64(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConvertToUint32(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConvertToUint32(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Elem(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Int32x4_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Elem(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Int32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Equal(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Equal(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ExtendToInt64(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ExtendToInt64(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Greater(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Greater(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.GreaterEqual(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).GreaterEqual(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.HiToLo(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).HiToLo(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.IfElse(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1), reg.DirectCallArg[q.Int32x4](ctx, 2)))
}

func method_ptr_Int32x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).IfElse(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1), reg.DirectCallArg[q.Int32x4](ctx, 2)))
}

func method_Int32x4_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.InterleaveEven(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).InterleaveEven(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.InterleaveHi(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).InterleaveHi(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.InterleaveLo(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).InterleaveLo(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.InterleaveOdd(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).InterleaveOdd(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.LeadingZeros(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).LeadingZeros(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Len(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Len(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Less(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Less(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.LessEqual(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).LessEqual(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Masked(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Int32x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Masked(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Int32x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Max(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Max(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Min(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Min(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Mul(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Mul(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.MulAdd(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1), reg.DirectCallArg[q.Int32x4](ctx, 2)))
}

func method_ptr_Int32x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).MulAdd(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1), reg.DirectCallArg[q.Int32x4](ctx, 2)))
}

func method_Int32x4_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.MulWiden(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).MulWiden(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Neg(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Neg(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Not(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Not(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.NotEqual(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).NotEqual(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Or(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Or(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ReduceMax(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ReduceMax(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ReduceMin(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ReduceMin(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ReduceSum(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ReduceSum(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SaturateToInt16(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SaturateToInt16(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SaturateToUint16(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SaturateToUint16(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SetElem(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int32](ctx, 2)))
}

func method_ptr_Int32x4_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SetElem(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int32](ctx, 2)))
}

func method_Int32x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ShiftAllLeft(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ShiftAllLeft(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ShiftAllRight(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ShiftAllRight(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32x4_Store(ctx reg.DirectCallContext) {
	q.Int32x4.Store(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_ptr_Int32x4_Store(ctx reg.DirectCallContext) {
	(*q.Int32x4).Store(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_Int32x4_StoreArray(ctx reg.DirectCallContext) {
	q.Int32x4.StoreArray(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[*[4]int32](ctx, 1))
}

func method_ptr_Int32x4_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int32x4).StoreArray(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[*[4]int32](ctx, 1))
}

func method_Int32x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.StorePart(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_ptr_Int32x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).StorePart(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_Int32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.String(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).String(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Sub(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Sub(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SubSaturated(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SubSaturated(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ToBits(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ToBits(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ToMask(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ToMask(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.TruncToInt16(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).TruncToInt16(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Xor(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Xor(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int64x2_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Abs(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Abs(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Add(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Add(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.AddSaturated(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).AddSaturated(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.And(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).And(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.AndNot(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).AndNot(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConcatAddPairs(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConcatAddPairs(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConcatEven(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConcatEven(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConcatOdd(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConcatOdd(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConvertToFloat64(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConvertToFloat64(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConvertToUint64(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConvertToUint64(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Elem(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Int64x2_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Elem(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Int64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Equal(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Equal(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Greater(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Greater(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.GreaterEqual(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).GreaterEqual(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.HiToLo(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).HiToLo(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.IfElse(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1), reg.DirectCallArg[q.Int64x2](ctx, 2)))
}

func method_ptr_Int64x2_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).IfElse(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1), reg.DirectCallArg[q.Int64x2](ctx, 2)))
}

func method_Int64x2_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.InterleaveEven(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).InterleaveEven(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.InterleaveHi(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).InterleaveHi(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.InterleaveLo(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).InterleaveLo(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.InterleaveOdd(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).InterleaveOdd(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Len(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Len(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Less(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Less(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.LessEqual(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).LessEqual(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Masked(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Int64x2_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Masked(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Int64x2_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Neg(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Neg(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Not(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Not(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.NotEqual(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).NotEqual(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Or(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Or(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ReduceMax(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ReduceMax(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ReduceMin(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ReduceMin(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ReduceSum(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ReduceSum(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToInt32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToInt32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToUint32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToUint32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SetElem(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func method_ptr_Int64x2_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SetElem(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int64](ctx, 2)))
}

func method_Int64x2_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ShiftAllLeft(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64x2_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ShiftAllLeft(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64x2_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ShiftAllRight(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64x2_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ShiftAllRight(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64x2_Store(ctx reg.DirectCallContext) {
	q.Int64x2.Store(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_ptr_Int64x2_Store(ctx reg.DirectCallContext) {
	(*q.Int64x2).Store(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_Int64x2_StoreArray(ctx reg.DirectCallContext) {
	q.Int64x2.StoreArray(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[*[2]int64](ctx, 1))
}

func method_ptr_Int64x2_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int64x2).StoreArray(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[*[2]int64](ctx, 1))
}

func method_Int64x2_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.StorePart(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_ptr_Int64x2_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).StorePart(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_Int64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.String(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).String(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Sub(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Sub(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SubSaturated(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SubSaturated(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ToBits(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ToBits(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ToMask(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ToMask(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.TruncToInt32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).TruncToInt32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Xor(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Xor(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int8x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Abs(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Abs(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Add(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Add(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.AddSaturated(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).AddSaturated(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.And(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).And(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.AndNot(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).AndNot(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Average(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Average(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatAddPairs(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatAddPairs(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatEven(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatEven(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatMaxPairs(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatMaxPairs(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatMinPairs(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatMinPairs(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatOdd(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatOdd(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConvertToUint8(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConvertToUint8(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Elem(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Int8x16_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Elem(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Int8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Equal(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Equal(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ExtendToInt16(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ExtendToInt16(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Greater(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Greater(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.GreaterEqual(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).GreaterEqual(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.HiToLo(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).HiToLo(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.IfElse(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1), reg.DirectCallArg[q.Int8x16](ctx, 2)))
}

func method_ptr_Int8x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).IfElse(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1), reg.DirectCallArg[q.Int8x16](ctx, 2)))
}

func method_Int8x16_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.InterleaveEven(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).InterleaveEven(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.InterleaveHi(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).InterleaveHi(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.InterleaveLo(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).InterleaveLo(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.InterleaveOdd(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).InterleaveOdd(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.LeadingZeros(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).LeadingZeros(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Len(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Len(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Less(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Less(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.LessEqual(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).LessEqual(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.LookupOrZero(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Int8x16_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).LookupOrZero(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Int8x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Masked(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Int8x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Masked(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Int8x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Max(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Max(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Min(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Min(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Mul(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Mul(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.MulAdd(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1), reg.DirectCallArg[q.Int8x16](ctx, 2)))
}

func method_ptr_Int8x16_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).MulAdd(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1), reg.DirectCallArg[q.Int8x16](ctx, 2)))
}

func method_Int8x16_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.MulWiden(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).MulWiden(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Neg(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Neg(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Not(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Not(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.NotEqual(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).NotEqual(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.OnesCount(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).OnesCount(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Or(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Or(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ReduceMax(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ReduceMax(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ReduceMin(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ReduceMin(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ReduceSum(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ReduceSum(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.SetElem(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int8](ctx, 2)))
}

func method_ptr_Int8x16_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).SetElem(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[int8](ctx, 2)))
}

func method_Int8x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ShiftAllLeft(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int8x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ShiftAllLeft(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int8x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ShiftAllRight(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int8x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ShiftAllRight(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int8x16_Store(ctx reg.DirectCallContext) {
	q.Int8x16.Store(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_ptr_Int8x16_Store(ctx reg.DirectCallContext) {
	(*q.Int8x16).Store(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_Int8x16_StoreArray(ctx reg.DirectCallContext) {
	q.Int8x16.StoreArray(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[*[16]int8](ctx, 1))
}

func method_ptr_Int8x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int8x16).StoreArray(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[*[16]int8](ctx, 1))
}

func method_Int8x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.StorePart(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_ptr_Int8x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).StorePart(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_Int8x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.String(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).String(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Sub(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Sub(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.SubSaturated(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).SubSaturated(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ToBits(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ToBits(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ToMask(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ToMask(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Xor(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Xor(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func func_LoadFloat32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x4(reg.DirectCallArg[[]float32](ctx, 0)))
}

func func_LoadFloat32x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x4Array(reg.DirectCallArg[*[4]float32](ctx, 0)))
}

func func_LoadFloat64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x2(reg.DirectCallArg[[]float64](ctx, 0)))
}

func func_LoadFloat64x2Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x2Array(reg.DirectCallArg[*[2]float64](ctx, 0)))
}

func func_LoadInt16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x8(reg.DirectCallArg[[]int16](ctx, 0)))
}

func func_LoadInt16x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x8Array(reg.DirectCallArg[*[8]int16](ctx, 0)))
}

func func_LoadInt32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x4(reg.DirectCallArg[[]int32](ctx, 0)))
}

func func_LoadInt32x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x4Array(reg.DirectCallArg[*[4]int32](ctx, 0)))
}

func func_LoadInt64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x2(reg.DirectCallArg[[]int64](ctx, 0)))
}

func func_LoadInt64x2Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x2Array(reg.DirectCallArg[*[2]int64](ctx, 0)))
}

func func_LoadInt8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x16(reg.DirectCallArg[[]int8](ctx, 0)))
}

func func_LoadInt8x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x16Array(reg.DirectCallArg[*[16]int8](ctx, 0)))
}

func func_LoadUint16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x8(reg.DirectCallArg[[]uint16](ctx, 0)))
}

func func_LoadUint16x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x8Array(reg.DirectCallArg[*[8]uint16](ctx, 0)))
}

func func_LoadUint32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x4(reg.DirectCallArg[[]uint32](ctx, 0)))
}

func func_LoadUint32x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x4Array(reg.DirectCallArg[*[4]uint32](ctx, 0)))
}

func func_LoadUint64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x2(reg.DirectCallArg[[]uint64](ctx, 0)))
}

func func_LoadUint64x2Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x2Array(reg.DirectCallArg[*[2]uint64](ctx, 0)))
}

func func_LoadUint8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x16(reg.DirectCallArg[[]uint8](ctx, 0)))
}

func func_LoadUint8x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x16Array(reg.DirectCallArg[*[16]uint8](ctx, 0)))
}

func method_Mask16x8_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.All(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).All(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.And(reg.DirectCallArg[q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Mask16x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).And(reg.DirectCallArg[*q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Mask16x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.AndNot(reg.DirectCallArg[q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Mask16x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).AndNot(reg.DirectCallArg[*q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Mask16x8_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.Any(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).Any(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.None(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).None(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.Not(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).Not(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.Or(reg.DirectCallArg[q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Mask16x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).Or(reg.DirectCallArg[*q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Mask16x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.String(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).String(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_ToInt16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.ToInt16x8(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_ToInt16x8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).ToInt16x8(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.TrailingZeros(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).TrailingZeros(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
}

func method_Mask16x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.Xor(reg.DirectCallArg[q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Mask16x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).Xor(reg.DirectCallArg[*q.Mask16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Mask32x4_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.All(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).All(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.And(reg.DirectCallArg[q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Mask32x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).And(reg.DirectCallArg[*q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Mask32x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.AndNot(reg.DirectCallArg[q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Mask32x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).AndNot(reg.DirectCallArg[*q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Mask32x4_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.Any(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).Any(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.None(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).None(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.Not(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).Not(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.Or(reg.DirectCallArg[q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Mask32x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).Or(reg.DirectCallArg[*q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Mask32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.String(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).String(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_ToInt32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.ToInt32x4(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_ToInt32x4(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).ToInt32x4(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.TrailingZeros(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).TrailingZeros(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
}

func method_Mask32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.Xor(reg.DirectCallArg[q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Mask32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).Xor(reg.DirectCallArg[*q.Mask32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Mask64x2_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.All(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).All(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.And(reg.DirectCallArg[q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Mask64x2_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).And(reg.DirectCallArg[*q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Mask64x2_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.AndNot(reg.DirectCallArg[q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Mask64x2_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).AndNot(reg.DirectCallArg[*q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Mask64x2_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.Any(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).Any(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.None(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).None(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.Not(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).Not(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.Or(reg.DirectCallArg[q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Mask64x2_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).Or(reg.DirectCallArg[*q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Mask64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.String(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).String(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_ToInt64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.ToInt64x2(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_ToInt64x2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).ToInt64x2(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.TrailingZeros(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).TrailingZeros(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
}

func method_Mask64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.Xor(reg.DirectCallArg[q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Mask64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).Xor(reg.DirectCallArg[*q.Mask64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Mask8x16_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.All(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).All(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.And(reg.DirectCallArg[q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Mask8x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).And(reg.DirectCallArg[*q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Mask8x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.AndNot(reg.DirectCallArg[q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Mask8x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).AndNot(reg.DirectCallArg[*q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Mask8x16_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.Any(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).Any(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.None(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).None(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.Not(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).Not(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.Or(reg.DirectCallArg[q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Mask8x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).Or(reg.DirectCallArg[*q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Mask8x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.String(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).String(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_ToInt8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.ToInt8x16(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_ToInt8x16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).ToInt8x16(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.TrailingZeros(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).TrailingZeros(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
}

func method_Mask8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.Xor(reg.DirectCallArg[q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Mask8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).Xor(reg.DirectCallArg[*q.Mask8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Uint16x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Add(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Add(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.AddSaturated(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).AddSaturated(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.And(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).And(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.AndNot(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).AndNot(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Average(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Average(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.BitsToInt16(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).BitsToInt16(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatAddPairs(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatAddPairs(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatEven(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatEven(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatMaxPairs(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatMaxPairs(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatMinPairs(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatMinPairs(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatOdd(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatOdd(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConvertToInt16(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConvertToInt16(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Elem(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Uint16x8_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Elem(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Uint16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Equal(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Equal(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ExtendToUint32(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ExtendToUint32(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Greater(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Greater(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.GreaterEqual(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).GreaterEqual(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.HiToLo(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).HiToLo(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.IfElse(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_ptr_Uint16x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).IfElse(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_Uint16x8_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.InterleaveEven(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).InterleaveEven(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.InterleaveHi(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).InterleaveHi(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.InterleaveLo(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).InterleaveLo(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.InterleaveOdd(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).InterleaveOdd(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.LeadingZeros(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).LeadingZeros(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Len(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Len(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Less(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Less(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.LessEqual(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).LessEqual(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Masked(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Masked(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Uint16x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Max(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Max(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Min(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Min(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Mul(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Mul(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.MulAdd(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_ptr_Uint16x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).MulAdd(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_Uint16x8_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.MulWiden(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).MulWiden(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Not(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Not(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.NotEqual(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).NotEqual(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Or(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Or(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ReduceMax(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ReduceMax(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ReduceMin(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ReduceMin(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ReduceSum(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ReduceSum(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ReshapeToUint32s(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ReshapeToUint32s(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ReshapeToUint64s(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ReshapeToUint64s(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ReshapeToUint8s(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ReshapeToUint8s(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.RotateAllLeft(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x8_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).RotateAllLeft(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x8_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.RotateAllRight(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x8_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).RotateAllRight(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.SaturateToUint8(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).SaturateToUint8(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.SetElem(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint16](ctx, 2)))
}

func method_ptr_Uint16x8_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).SetElem(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint16](ctx, 2)))
}

func method_Uint16x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ShiftAllLeft(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ShiftAllLeft(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ShiftAllRight(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ShiftAllRight(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x8_Store(ctx reg.DirectCallContext) {
	q.Uint16x8.Store(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_ptr_Uint16x8_Store(ctx reg.DirectCallContext) {
	(*q.Uint16x8).Store(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_Uint16x8_StoreArray(ctx reg.DirectCallContext) {
	q.Uint16x8.StoreArray(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[*[8]uint16](ctx, 1))
}

func method_ptr_Uint16x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint16x8).StoreArray(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[*[8]uint16](ctx, 1))
}

func method_Uint16x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.StorePart(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_ptr_Uint16x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).StorePart(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_Uint16x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.String(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).String(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Sub(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Sub(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.SubSaturated(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).SubSaturated(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.TruncToUint8(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).TruncToUint8(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Xor(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Xor(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Add(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Add(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.AddSaturated(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).AddSaturated(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.And(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).And(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.AndNot(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).AndNot(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Average(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Average(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.BitsToFloat32(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).BitsToFloat32(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.BitsToInt32(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).BitsToInt32(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatAddPairs(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatAddPairs(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatEven(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatEven(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatMaxPairs(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatMaxPairs(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatMinPairs(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatMinPairs(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatOdd(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatOdd(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConvertToFloat32(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConvertToFloat32(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConvertToInt32(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConvertToInt32(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Elem(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Uint32x4_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Elem(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Uint32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Equal(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Equal(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ExtendToUint64(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ExtendToUint64(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Greater(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Greater(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.GreaterEqual(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).GreaterEqual(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.HiToLo(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).HiToLo(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.IfElse(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_ptr_Uint32x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).IfElse(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_Uint32x4_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.InterleaveEven(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).InterleaveEven(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.InterleaveHi(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).InterleaveHi(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.InterleaveLo(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).InterleaveLo(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.InterleaveOdd(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).InterleaveOdd(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.LeadingZeros(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).LeadingZeros(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Len(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Len(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Less(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Less(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.LessEqual(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).LessEqual(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Masked(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Masked(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Uint32x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Max(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Max(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Min(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Min(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Mul(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Mul(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.MulAdd(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_ptr_Uint32x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).MulAdd(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_Uint32x4_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.MulWiden(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).MulWiden(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Not(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Not(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.NotEqual(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).NotEqual(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Or(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Or(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ReduceMax(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ReduceMax(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ReduceMin(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ReduceMin(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ReduceSum(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ReduceSum(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ReshapeToUint16s(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ReshapeToUint16s(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ReshapeToUint64s(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ReshapeToUint64s(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ReshapeToUint8s(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ReshapeToUint8s(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.RotateAllLeft(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x4_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).RotateAllLeft(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x4_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.RotateAllRight(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x4_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).RotateAllRight(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.SaturateToUint16(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).SaturateToUint16(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.SetElem(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint32](ctx, 2)))
}

func method_ptr_Uint32x4_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).SetElem(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint32](ctx, 2)))
}

func method_Uint32x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ShiftAllLeft(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ShiftAllLeft(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ShiftAllRight(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ShiftAllRight(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x4_Store(ctx reg.DirectCallContext) {
	q.Uint32x4.Store(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_ptr_Uint32x4_Store(ctx reg.DirectCallContext) {
	(*q.Uint32x4).Store(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_Uint32x4_StoreArray(ctx reg.DirectCallContext) {
	q.Uint32x4.StoreArray(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[*[4]uint32](ctx, 1))
}

func method_ptr_Uint32x4_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint32x4).StoreArray(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[*[4]uint32](ctx, 1))
}

func method_Uint32x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.StorePart(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_ptr_Uint32x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).StorePart(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_Uint32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.String(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).String(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Sub(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Sub(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.SubSaturated(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).SubSaturated(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.TruncToUint16(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).TruncToUint16(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Xor(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Xor(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Add(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Add(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.AddSaturated(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).AddSaturated(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.And(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).And(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.AndNot(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).AndNot(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.BitsToFloat64(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).BitsToFloat64(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.BitsToInt64(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).BitsToInt64(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.CarrylessMulEven(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).CarrylessMulEven(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.CarrylessMulEvenOdd(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).CarrylessMulEvenOdd(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.CarrylessMulOdd(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).CarrylessMulOdd(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.CarrylessMulOddEven(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).CarrylessMulOddEven(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConcatAddPairs(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConcatAddPairs(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConcatEven(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConcatEven(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConcatOdd(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConcatOdd(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConvertToFloat64(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConvertToFloat64(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConvertToInt64(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConvertToInt64(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Elem(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Uint64x2_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Elem(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Uint64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Equal(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Equal(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Greater(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Greater(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.GreaterEqual(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).GreaterEqual(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.HiToLo(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).HiToLo(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.IfElse(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_ptr_Uint64x2_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).IfElse(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_Uint64x2_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.InterleaveEven(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).InterleaveEven(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.InterleaveHi(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).InterleaveHi(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.InterleaveLo(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).InterleaveLo(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.InterleaveOdd(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).InterleaveOdd(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Len(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Len(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Less(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Less(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.LessEqual(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).LessEqual(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Masked(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Masked(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Uint64x2_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Not(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Not(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.NotEqual(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).NotEqual(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Or(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Or(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ReduceMax(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ReduceMax(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ReduceMin(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ReduceMin(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ReduceSum(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ReduceSum(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ReshapeToUint16s(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ReshapeToUint16s(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ReshapeToUint32s(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ReshapeToUint32s(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ReshapeToUint8s(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ReshapeToUint8s(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.RotateAllLeft(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x2_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).RotateAllLeft(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x2_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.RotateAllRight(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x2_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).RotateAllRight(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.SaturateToUint32(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).SaturateToUint32(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.SetElem(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint64](ctx, 2)))
}

func method_ptr_Uint64x2_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).SetElem(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint64](ctx, 2)))
}

func method_Uint64x2_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ShiftAllLeft(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x2_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ShiftAllLeft(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x2_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ShiftAllRight(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x2_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ShiftAllRight(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x2_Store(ctx reg.DirectCallContext) {
	q.Uint64x2.Store(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_ptr_Uint64x2_Store(ctx reg.DirectCallContext) {
	(*q.Uint64x2).Store(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_Uint64x2_StoreArray(ctx reg.DirectCallContext) {
	q.Uint64x2.StoreArray(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[*[2]uint64](ctx, 1))
}

func method_ptr_Uint64x2_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint64x2).StoreArray(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[*[2]uint64](ctx, 1))
}

func method_Uint64x2_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.StorePart(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_ptr_Uint64x2_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).StorePart(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_Uint64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.String(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).String(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Sub(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Sub(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.SubSaturated(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).SubSaturated(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.TruncToUint32(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).TruncToUint32(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Xor(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Xor(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint8x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Add(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Add(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.AddSaturated(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).AddSaturated(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.And(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).And(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.AndNot(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).AndNot(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Average(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Average(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.BitsToInt8(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).BitsToInt8(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatAddPairs(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatAddPairs(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatEven(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatEven(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatMaxPairs(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_ConcatMaxPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatMaxPairs(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatMinPairs(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_ConcatMinPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatMinPairs(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatOdd(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatOdd(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ConcatWindow(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatWindow(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_ptr_Uint8x16_ConcatWindow(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatWindow(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_Uint8x16_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConvertToInt8(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConvertToInt8(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Elem(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Uint8x16_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Elem(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Uint8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Equal(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Equal(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ExtendToUint16(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ExtendToUint16(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Greater(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Greater(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.GreaterEqual(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).GreaterEqual(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.HiToLo(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).HiToLo(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.IfElse(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
}

func method_ptr_Uint8x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).IfElse(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
}

func method_Uint8x16_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.InterleaveEven(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_InterleaveEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).InterleaveEven(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.InterleaveHi(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).InterleaveHi(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.InterleaveLo(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).InterleaveLo(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.InterleaveOdd(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_InterleaveOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).InterleaveOdd(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.LeadingZeros(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).LeadingZeros(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Len(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Len(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Less(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Less(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.LessEqual(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).LessEqual(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.LookupOrZero(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).LookupOrZero(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Masked(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Masked(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Uint8x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Max(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Max(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Min(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Min(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Mul(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Mul(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.MulAdd(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
}

func method_ptr_Uint8x16_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).MulAdd(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
}

func method_Uint8x16_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.MulWiden(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_MulWiden(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).MulWiden(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Not(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Not(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.NotEqual(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).NotEqual(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.OnesCount(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).OnesCount(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Or(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Or(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ReduceMax(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ReduceMax(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ReduceMin(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ReduceMin(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ReduceSum(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ReduceSum(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ReshapeToUint16s(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ReshapeToUint16s(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ReshapeToUint32s(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ReshapeToUint32s(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ReshapeToUint64s(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ReshapeToUint64s(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.RotateAllLeft(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint8x16_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).RotateAllLeft(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint8x16_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.RotateAllRight(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint8x16_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).RotateAllRight(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint8x16_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.SetElem(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_ptr_Uint8x16_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).SetElem(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_Uint8x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ShiftAllLeft(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint8x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ShiftAllLeft(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint8x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ShiftAllRight(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint8x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ShiftAllRight(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint8x16_Store(ctx reg.DirectCallContext) {
	q.Uint8x16.Store(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_ptr_Uint8x16_Store(ctx reg.DirectCallContext) {
	(*q.Uint8x16).Store(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_Uint8x16_StoreArray(ctx reg.DirectCallContext) {
	q.Uint8x16.StoreArray(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[*[16]uint8](ctx, 1))
}

func method_ptr_Uint8x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint8x16).StoreArray(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[*[16]uint8](ctx, 1))
}

func method_Uint8x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.StorePart(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_ptr_Uint8x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).StorePart(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_Uint8x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.String(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).String(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Sub(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Sub(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.SubSaturated(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).SubSaturated(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Xor(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Xor(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_X86Features_AVX(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX2(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX2(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX2CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX2CLMUL(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX2CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX2CLMUL(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512BITALG(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512BITALG(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512BITALG(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512BITALG(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512CLMUL(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512CLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512CLMUL(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512VBMI(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512VBMI(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512VBMI(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512VBMI(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512VBMI2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512VBMI2(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512VBMI2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512VBMI2(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVX512VPOPCNTDQ(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVX512VPOPCNTDQ(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVX512VPOPCNTDQ(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVX512VPOPCNTDQ(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_AVXCLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.AVXCLMUL(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_AVXCLMUL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).AVXCLMUL(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}

func method_X86Features_FMA(ctx reg.DirectCallContext) {
	ctx.SetResult(q.X86Features.FMA(reg.DirectCallArg[q.X86Features](ctx, 0)))
}

func method_ptr_X86Features_FMA(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.X86Features).FMA(reg.DirectCallArg[*q.X86Features](ctx, 0)))
}
