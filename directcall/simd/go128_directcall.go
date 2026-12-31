// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package simd

import (
	q "simd"

	"github.com/goplus/ixgo/reg"
)

func init() {
	defer registerBridgeMethods()
	reg.RegisterDirectCalls("simd", map[string]reg.DirectCallAdapter{
		"(*Float32s).Abs":                method_ptr_Float32s_Abs,
		"(*Float32s).Add":                method_ptr_Float32s_Add,
		"(*Float32s).Ceil":               method_ptr_Float32s_Ceil,
		"(*Float32s).ConvertToFloat64":   method_ptr_Float32s_ConvertToFloat64,
		"(*Float32s).ConvertToInt32":     method_ptr_Float32s_ConvertToInt32,
		"(*Float32s).Div":                method_ptr_Float32s_Div,
		"(*Float32s).Equal":              method_ptr_Float32s_Equal,
		"(*Float32s).Floor":              method_ptr_Float32s_Floor,
		"(*Float32s).Greater":            method_ptr_Float32s_Greater,
		"(*Float32s).GreaterEqual":       method_ptr_Float32s_GreaterEqual,
		"(*Float32s).HiToLo":             method_ptr_Float32s_HiToLo,
		"(*Float32s).IfElse":             method_ptr_Float32s_IfElse,
		"(*Float32s).Len":                method_ptr_Float32s_Len,
		"(*Float32s).Less":               method_ptr_Float32s_Less,
		"(*Float32s).LessEqual":          method_ptr_Float32s_LessEqual,
		"(*Float32s).Masked":             method_ptr_Float32s_Masked,
		"(*Float32s).Max":                method_ptr_Float32s_Max,
		"(*Float32s).Min":                method_ptr_Float32s_Min,
		"(*Float32s).Mul":                method_ptr_Float32s_Mul,
		"(*Float32s).MulAdd":             method_ptr_Float32s_MulAdd,
		"(*Float32s).Neg":                method_ptr_Float32s_Neg,
		"(*Float32s).NotEqual":           method_ptr_Float32s_NotEqual,
		"(*Float32s).ReduceMax":          method_ptr_Float32s_ReduceMax,
		"(*Float32s).ReduceMin":          method_ptr_Float32s_ReduceMin,
		"(*Float32s).ReduceSum":          method_ptr_Float32s_ReduceSum,
		"(*Float32s).Round":              method_ptr_Float32s_Round,
		"(*Float32s).Sqrt":               method_ptr_Float32s_Sqrt,
		"(*Float32s).Store":              method_ptr_Float32s_Store,
		"(*Float32s).StorePart":          method_ptr_Float32s_StorePart,
		"(*Float32s).String":             method_ptr_Float32s_String,
		"(*Float32s).Sub":                method_ptr_Float32s_Sub,
		"(*Float32s).ToArch":             method_ptr_Float32s_ToArch,
		"(*Float32s).ToBits":             method_ptr_Float32s_ToBits,
		"(*Float32s).Trunc":              method_ptr_Float32s_Trunc,
		"(*Float64s).Abs":                method_ptr_Float64s_Abs,
		"(*Float64s).Add":                method_ptr_Float64s_Add,
		"(*Float64s).Ceil":               method_ptr_Float64s_Ceil,
		"(*Float64s).ConvertToFloat32":   method_ptr_Float64s_ConvertToFloat32,
		"(*Float64s).ConvertToInt32":     method_ptr_Float64s_ConvertToInt32,
		"(*Float64s).Div":                method_ptr_Float64s_Div,
		"(*Float64s).Equal":              method_ptr_Float64s_Equal,
		"(*Float64s).Floor":              method_ptr_Float64s_Floor,
		"(*Float64s).Greater":            method_ptr_Float64s_Greater,
		"(*Float64s).GreaterEqual":       method_ptr_Float64s_GreaterEqual,
		"(*Float64s).HiToLo":             method_ptr_Float64s_HiToLo,
		"(*Float64s).IfElse":             method_ptr_Float64s_IfElse,
		"(*Float64s).Len":                method_ptr_Float64s_Len,
		"(*Float64s).Less":               method_ptr_Float64s_Less,
		"(*Float64s).LessEqual":          method_ptr_Float64s_LessEqual,
		"(*Float64s).Masked":             method_ptr_Float64s_Masked,
		"(*Float64s).Max":                method_ptr_Float64s_Max,
		"(*Float64s).Min":                method_ptr_Float64s_Min,
		"(*Float64s).Mul":                method_ptr_Float64s_Mul,
		"(*Float64s).MulAdd":             method_ptr_Float64s_MulAdd,
		"(*Float64s).Neg":                method_ptr_Float64s_Neg,
		"(*Float64s).NotEqual":           method_ptr_Float64s_NotEqual,
		"(*Float64s).ReduceMax":          method_ptr_Float64s_ReduceMax,
		"(*Float64s).ReduceMin":          method_ptr_Float64s_ReduceMin,
		"(*Float64s).ReduceSum":          method_ptr_Float64s_ReduceSum,
		"(*Float64s).Round":              method_ptr_Float64s_Round,
		"(*Float64s).Sqrt":               method_ptr_Float64s_Sqrt,
		"(*Float64s).Store":              method_ptr_Float64s_Store,
		"(*Float64s).StorePart":          method_ptr_Float64s_StorePart,
		"(*Float64s).String":             method_ptr_Float64s_String,
		"(*Float64s).Sub":                method_ptr_Float64s_Sub,
		"(*Float64s).ToArch":             method_ptr_Float64s_ToArch,
		"(*Float64s).ToBits":             method_ptr_Float64s_ToBits,
		"(*Float64s).Trunc":              method_ptr_Float64s_Trunc,
		"(*Int16s).Abs":                  method_ptr_Int16s_Abs,
		"(*Int16s).Add":                  method_ptr_Int16s_Add,
		"(*Int16s).AddSaturated":         method_ptr_Int16s_AddSaturated,
		"(*Int16s).And":                  method_ptr_Int16s_And,
		"(*Int16s).AndNot":               method_ptr_Int16s_AndNot,
		"(*Int16s).ConcatEven":           method_ptr_Int16s_ConcatEven,
		"(*Int16s).ConcatOdd":            method_ptr_Int16s_ConcatOdd,
		"(*Int16s).ConvertToUint16":      method_ptr_Int16s_ConvertToUint16,
		"(*Int16s).DotProductPairs":      method_ptr_Int16s_DotProductPairs,
		"(*Int16s).Equal":                method_ptr_Int16s_Equal,
		"(*Int16s).ExtendToInt32":        method_ptr_Int16s_ExtendToInt32,
		"(*Int16s).Greater":              method_ptr_Int16s_Greater,
		"(*Int16s).GreaterEqual":         method_ptr_Int16s_GreaterEqual,
		"(*Int16s).HiToLo":               method_ptr_Int16s_HiToLo,
		"(*Int16s).IfElse":               method_ptr_Int16s_IfElse,
		"(*Int16s).InterleaveHi":         method_ptr_Int16s_InterleaveHi,
		"(*Int16s).InterleaveLo":         method_ptr_Int16s_InterleaveLo,
		"(*Int16s).Len":                  method_ptr_Int16s_Len,
		"(*Int16s).Less":                 method_ptr_Int16s_Less,
		"(*Int16s).LessEqual":            method_ptr_Int16s_LessEqual,
		"(*Int16s).Masked":               method_ptr_Int16s_Masked,
		"(*Int16s).Max":                  method_ptr_Int16s_Max,
		"(*Int16s).Min":                  method_ptr_Int16s_Min,
		"(*Int16s).Mul":                  method_ptr_Int16s_Mul,
		"(*Int16s).Neg":                  method_ptr_Int16s_Neg,
		"(*Int16s).Not":                  method_ptr_Int16s_Not,
		"(*Int16s).NotEqual":             method_ptr_Int16s_NotEqual,
		"(*Int16s).Or":                   method_ptr_Int16s_Or,
		"(*Int16s).ReduceMax":            method_ptr_Int16s_ReduceMax,
		"(*Int16s).ReduceMin":            method_ptr_Int16s_ReduceMin,
		"(*Int16s).ReduceSum":            method_ptr_Int16s_ReduceSum,
		"(*Int16s).SaturateToInt8":       method_ptr_Int16s_SaturateToInt8,
		"(*Int16s).SaturateToUint8":      method_ptr_Int16s_SaturateToUint8,
		"(*Int16s).ShiftAllLeft":         method_ptr_Int16s_ShiftAllLeft,
		"(*Int16s).ShiftAllRight":        method_ptr_Int16s_ShiftAllRight,
		"(*Int16s).Store":                method_ptr_Int16s_Store,
		"(*Int16s).StorePart":            method_ptr_Int16s_StorePart,
		"(*Int16s).String":               method_ptr_Int16s_String,
		"(*Int16s).Sub":                  method_ptr_Int16s_Sub,
		"(*Int16s).SubSaturated":         method_ptr_Int16s_SubSaturated,
		"(*Int16s).ToArch":               method_ptr_Int16s_ToArch,
		"(*Int16s).ToBits":               method_ptr_Int16s_ToBits,
		"(*Int16s).ToMask":               method_ptr_Int16s_ToMask,
		"(*Int16s).TruncToInt8":          method_ptr_Int16s_TruncToInt8,
		"(*Int16s).Xor":                  method_ptr_Int16s_Xor,
		"(*Int32s).Abs":                  method_ptr_Int32s_Abs,
		"(*Int32s).Add":                  method_ptr_Int32s_Add,
		"(*Int32s).And":                  method_ptr_Int32s_And,
		"(*Int32s).AndNot":               method_ptr_Int32s_AndNot,
		"(*Int32s).ConcatEven":           method_ptr_Int32s_ConcatEven,
		"(*Int32s).ConcatOdd":            method_ptr_Int32s_ConcatOdd,
		"(*Int32s).ConvertToFloat32":     method_ptr_Int32s_ConvertToFloat32,
		"(*Int32s).ConvertToFloat64":     method_ptr_Int32s_ConvertToFloat64,
		"(*Int32s).ConvertToUint32":      method_ptr_Int32s_ConvertToUint32,
		"(*Int32s).Equal":                method_ptr_Int32s_Equal,
		"(*Int32s).ExtendToInt64":        method_ptr_Int32s_ExtendToInt64,
		"(*Int32s).Greater":              method_ptr_Int32s_Greater,
		"(*Int32s).GreaterEqual":         method_ptr_Int32s_GreaterEqual,
		"(*Int32s).HiToLo":               method_ptr_Int32s_HiToLo,
		"(*Int32s).IfElse":               method_ptr_Int32s_IfElse,
		"(*Int32s).InterleaveHi":         method_ptr_Int32s_InterleaveHi,
		"(*Int32s).InterleaveLo":         method_ptr_Int32s_InterleaveLo,
		"(*Int32s).Len":                  method_ptr_Int32s_Len,
		"(*Int32s).Less":                 method_ptr_Int32s_Less,
		"(*Int32s).LessEqual":            method_ptr_Int32s_LessEqual,
		"(*Int32s).Masked":               method_ptr_Int32s_Masked,
		"(*Int32s).Max":                  method_ptr_Int32s_Max,
		"(*Int32s).Min":                  method_ptr_Int32s_Min,
		"(*Int32s).Mul":                  method_ptr_Int32s_Mul,
		"(*Int32s).Neg":                  method_ptr_Int32s_Neg,
		"(*Int32s).Not":                  method_ptr_Int32s_Not,
		"(*Int32s).NotEqual":             method_ptr_Int32s_NotEqual,
		"(*Int32s).Or":                   method_ptr_Int32s_Or,
		"(*Int32s).ReduceMax":            method_ptr_Int32s_ReduceMax,
		"(*Int32s).ReduceMin":            method_ptr_Int32s_ReduceMin,
		"(*Int32s).ReduceSum":            method_ptr_Int32s_ReduceSum,
		"(*Int32s).SaturateToInt16":      method_ptr_Int32s_SaturateToInt16,
		"(*Int32s).SaturateToUint16":     method_ptr_Int32s_SaturateToUint16,
		"(*Int32s).ShiftAllLeft":         method_ptr_Int32s_ShiftAllLeft,
		"(*Int32s).ShiftAllRight":        method_ptr_Int32s_ShiftAllRight,
		"(*Int32s).Store":                method_ptr_Int32s_Store,
		"(*Int32s).StorePart":            method_ptr_Int32s_StorePart,
		"(*Int32s).String":               method_ptr_Int32s_String,
		"(*Int32s).Sub":                  method_ptr_Int32s_Sub,
		"(*Int32s).ToArch":               method_ptr_Int32s_ToArch,
		"(*Int32s).ToBits":               method_ptr_Int32s_ToBits,
		"(*Int32s).ToMask":               method_ptr_Int32s_ToMask,
		"(*Int32s).TruncToInt16":         method_ptr_Int32s_TruncToInt16,
		"(*Int32s).Xor":                  method_ptr_Int32s_Xor,
		"(*Int64s).Abs":                  method_ptr_Int64s_Abs,
		"(*Int64s).Add":                  method_ptr_Int64s_Add,
		"(*Int64s).And":                  method_ptr_Int64s_And,
		"(*Int64s).AndNot":               method_ptr_Int64s_AndNot,
		"(*Int64s).ConcatEven":           method_ptr_Int64s_ConcatEven,
		"(*Int64s).ConcatOdd":            method_ptr_Int64s_ConcatOdd,
		"(*Int64s).ConvertToUint64":      method_ptr_Int64s_ConvertToUint64,
		"(*Int64s).Equal":                method_ptr_Int64s_Equal,
		"(*Int64s).Greater":              method_ptr_Int64s_Greater,
		"(*Int64s).GreaterEqual":         method_ptr_Int64s_GreaterEqual,
		"(*Int64s).HiToLo":               method_ptr_Int64s_HiToLo,
		"(*Int64s).IfElse":               method_ptr_Int64s_IfElse,
		"(*Int64s).InterleaveHi":         method_ptr_Int64s_InterleaveHi,
		"(*Int64s).InterleaveLo":         method_ptr_Int64s_InterleaveLo,
		"(*Int64s).Len":                  method_ptr_Int64s_Len,
		"(*Int64s).Less":                 method_ptr_Int64s_Less,
		"(*Int64s).LessEqual":            method_ptr_Int64s_LessEqual,
		"(*Int64s).Masked":               method_ptr_Int64s_Masked,
		"(*Int64s).Neg":                  method_ptr_Int64s_Neg,
		"(*Int64s).Not":                  method_ptr_Int64s_Not,
		"(*Int64s).NotEqual":             method_ptr_Int64s_NotEqual,
		"(*Int64s).Or":                   method_ptr_Int64s_Or,
		"(*Int64s).ReduceMax":            method_ptr_Int64s_ReduceMax,
		"(*Int64s).ReduceMin":            method_ptr_Int64s_ReduceMin,
		"(*Int64s).SaturateToInt32":      method_ptr_Int64s_SaturateToInt32,
		"(*Int64s).SaturateToUint32":     method_ptr_Int64s_SaturateToUint32,
		"(*Int64s).ShiftAllLeft":         method_ptr_Int64s_ShiftAllLeft,
		"(*Int64s).ShiftAllRight":        method_ptr_Int64s_ShiftAllRight,
		"(*Int64s).Store":                method_ptr_Int64s_Store,
		"(*Int64s).StorePart":            method_ptr_Int64s_StorePart,
		"(*Int64s).String":               method_ptr_Int64s_String,
		"(*Int64s).Sub":                  method_ptr_Int64s_Sub,
		"(*Int64s).ToArch":               method_ptr_Int64s_ToArch,
		"(*Int64s).ToBits":               method_ptr_Int64s_ToBits,
		"(*Int64s).ToMask":               method_ptr_Int64s_ToMask,
		"(*Int64s).TruncToInt32":         method_ptr_Int64s_TruncToInt32,
		"(*Int64s).Xor":                  method_ptr_Int64s_Xor,
		"(*Int8s).Abs":                   method_ptr_Int8s_Abs,
		"(*Int8s).Add":                   method_ptr_Int8s_Add,
		"(*Int8s).AddSaturated":          method_ptr_Int8s_AddSaturated,
		"(*Int8s).And":                   method_ptr_Int8s_And,
		"(*Int8s).AndNot":                method_ptr_Int8s_AndNot,
		"(*Int8s).ConcatEven":            method_ptr_Int8s_ConcatEven,
		"(*Int8s).ConcatOdd":             method_ptr_Int8s_ConcatOdd,
		"(*Int8s).ConvertToUint8":        method_ptr_Int8s_ConvertToUint8,
		"(*Int8s).Equal":                 method_ptr_Int8s_Equal,
		"(*Int8s).ExtendToInt16":         method_ptr_Int8s_ExtendToInt16,
		"(*Int8s).Greater":               method_ptr_Int8s_Greater,
		"(*Int8s).GreaterEqual":          method_ptr_Int8s_GreaterEqual,
		"(*Int8s).HiToLo":                method_ptr_Int8s_HiToLo,
		"(*Int8s).IfElse":                method_ptr_Int8s_IfElse,
		"(*Int8s).InterleaveHi":          method_ptr_Int8s_InterleaveHi,
		"(*Int8s).InterleaveLo":          method_ptr_Int8s_InterleaveLo,
		"(*Int8s).Len":                   method_ptr_Int8s_Len,
		"(*Int8s).Less":                  method_ptr_Int8s_Less,
		"(*Int8s).LessEqual":             method_ptr_Int8s_LessEqual,
		"(*Int8s).LookupOrZero":          method_ptr_Int8s_LookupOrZero,
		"(*Int8s).Masked":                method_ptr_Int8s_Masked,
		"(*Int8s).Max":                   method_ptr_Int8s_Max,
		"(*Int8s).Min":                   method_ptr_Int8s_Min,
		"(*Int8s).Mul":                   method_ptr_Int8s_Mul,
		"(*Int8s).Neg":                   method_ptr_Int8s_Neg,
		"(*Int8s).Not":                   method_ptr_Int8s_Not,
		"(*Int8s).NotEqual":              method_ptr_Int8s_NotEqual,
		"(*Int8s).OnesCount":             method_ptr_Int8s_OnesCount,
		"(*Int8s).Or":                    method_ptr_Int8s_Or,
		"(*Int8s).ReduceMax":             method_ptr_Int8s_ReduceMax,
		"(*Int8s).ReduceMin":             method_ptr_Int8s_ReduceMin,
		"(*Int8s).ReduceSum":             method_ptr_Int8s_ReduceSum,
		"(*Int8s).Store":                 method_ptr_Int8s_Store,
		"(*Int8s).StorePart":             method_ptr_Int8s_StorePart,
		"(*Int8s).String":                method_ptr_Int8s_String,
		"(*Int8s).Sub":                   method_ptr_Int8s_Sub,
		"(*Int8s).SubSaturated":          method_ptr_Int8s_SubSaturated,
		"(*Int8s).ToArch":                method_ptr_Int8s_ToArch,
		"(*Int8s).ToBits":                method_ptr_Int8s_ToBits,
		"(*Int8s).ToMask":                method_ptr_Int8s_ToMask,
		"(*Int8s).Xor":                   method_ptr_Int8s_Xor,
		"(*Mask16s).All":                 method_ptr_Mask16s_All,
		"(*Mask16s).And":                 method_ptr_Mask16s_And,
		"(*Mask16s).AndNot":              method_ptr_Mask16s_AndNot,
		"(*Mask16s).Any":                 method_ptr_Mask16s_Any,
		"(*Mask16s).None":                method_ptr_Mask16s_None,
		"(*Mask16s).Not":                 method_ptr_Mask16s_Not,
		"(*Mask16s).Or":                  method_ptr_Mask16s_Or,
		"(*Mask16s).String":              method_ptr_Mask16s_String,
		"(*Mask16s).ToArch":              method_ptr_Mask16s_ToArch,
		"(*Mask16s).ToInt16s":            method_ptr_Mask16s_ToInt16s,
		"(*Mask16s).TrailingZeros":       method_ptr_Mask16s_TrailingZeros,
		"(*Mask16s).Xor":                 method_ptr_Mask16s_Xor,
		"(*Mask32s).All":                 method_ptr_Mask32s_All,
		"(*Mask32s).And":                 method_ptr_Mask32s_And,
		"(*Mask32s).AndNot":              method_ptr_Mask32s_AndNot,
		"(*Mask32s).Any":                 method_ptr_Mask32s_Any,
		"(*Mask32s).None":                method_ptr_Mask32s_None,
		"(*Mask32s).Not":                 method_ptr_Mask32s_Not,
		"(*Mask32s).Or":                  method_ptr_Mask32s_Or,
		"(*Mask32s).String":              method_ptr_Mask32s_String,
		"(*Mask32s).ToArch":              method_ptr_Mask32s_ToArch,
		"(*Mask32s).ToInt32s":            method_ptr_Mask32s_ToInt32s,
		"(*Mask32s).TrailingZeros":       method_ptr_Mask32s_TrailingZeros,
		"(*Mask32s).Xor":                 method_ptr_Mask32s_Xor,
		"(*Mask64s).All":                 method_ptr_Mask64s_All,
		"(*Mask64s).And":                 method_ptr_Mask64s_And,
		"(*Mask64s).AndNot":              method_ptr_Mask64s_AndNot,
		"(*Mask64s).Any":                 method_ptr_Mask64s_Any,
		"(*Mask64s).None":                method_ptr_Mask64s_None,
		"(*Mask64s).Not":                 method_ptr_Mask64s_Not,
		"(*Mask64s).Or":                  method_ptr_Mask64s_Or,
		"(*Mask64s).String":              method_ptr_Mask64s_String,
		"(*Mask64s).ToArch":              method_ptr_Mask64s_ToArch,
		"(*Mask64s).ToInt64s":            method_ptr_Mask64s_ToInt64s,
		"(*Mask64s).TrailingZeros":       method_ptr_Mask64s_TrailingZeros,
		"(*Mask64s).Xor":                 method_ptr_Mask64s_Xor,
		"(*Mask8s).All":                  method_ptr_Mask8s_All,
		"(*Mask8s).And":                  method_ptr_Mask8s_And,
		"(*Mask8s).AndNot":               method_ptr_Mask8s_AndNot,
		"(*Mask8s).Any":                  method_ptr_Mask8s_Any,
		"(*Mask8s).None":                 method_ptr_Mask8s_None,
		"(*Mask8s).Not":                  method_ptr_Mask8s_Not,
		"(*Mask8s).Or":                   method_ptr_Mask8s_Or,
		"(*Mask8s).String":               method_ptr_Mask8s_String,
		"(*Mask8s).ToArch":               method_ptr_Mask8s_ToArch,
		"(*Mask8s).ToInt8s":              method_ptr_Mask8s_ToInt8s,
		"(*Mask8s).TrailingZeros":        method_ptr_Mask8s_TrailingZeros,
		"(*Mask8s).Xor":                  method_ptr_Mask8s_Xor,
		"(*Uint16s).Add":                 method_ptr_Uint16s_Add,
		"(*Uint16s).AddSaturated":        method_ptr_Uint16s_AddSaturated,
		"(*Uint16s).And":                 method_ptr_Uint16s_And,
		"(*Uint16s).AndNot":              method_ptr_Uint16s_AndNot,
		"(*Uint16s).Average":             method_ptr_Uint16s_Average,
		"(*Uint16s).BitsToInt16":         method_ptr_Uint16s_BitsToInt16,
		"(*Uint16s).ConcatEven":          method_ptr_Uint16s_ConcatEven,
		"(*Uint16s).ConcatOdd":           method_ptr_Uint16s_ConcatOdd,
		"(*Uint16s).ConvertToInt16":      method_ptr_Uint16s_ConvertToInt16,
		"(*Uint16s).Equal":               method_ptr_Uint16s_Equal,
		"(*Uint16s).ExtendToUint32":      method_ptr_Uint16s_ExtendToUint32,
		"(*Uint16s).Greater":             method_ptr_Uint16s_Greater,
		"(*Uint16s).GreaterEqual":        method_ptr_Uint16s_GreaterEqual,
		"(*Uint16s).HiToLo":              method_ptr_Uint16s_HiToLo,
		"(*Uint16s).IfElse":              method_ptr_Uint16s_IfElse,
		"(*Uint16s).InterleaveHi":        method_ptr_Uint16s_InterleaveHi,
		"(*Uint16s).InterleaveLo":        method_ptr_Uint16s_InterleaveLo,
		"(*Uint16s).Len":                 method_ptr_Uint16s_Len,
		"(*Uint16s).Less":                method_ptr_Uint16s_Less,
		"(*Uint16s).LessEqual":           method_ptr_Uint16s_LessEqual,
		"(*Uint16s).Masked":              method_ptr_Uint16s_Masked,
		"(*Uint16s).Max":                 method_ptr_Uint16s_Max,
		"(*Uint16s).Min":                 method_ptr_Uint16s_Min,
		"(*Uint16s).Mul":                 method_ptr_Uint16s_Mul,
		"(*Uint16s).Not":                 method_ptr_Uint16s_Not,
		"(*Uint16s).NotEqual":            method_ptr_Uint16s_NotEqual,
		"(*Uint16s).Or":                  method_ptr_Uint16s_Or,
		"(*Uint16s).ReduceMax":           method_ptr_Uint16s_ReduceMax,
		"(*Uint16s).ReduceMin":           method_ptr_Uint16s_ReduceMin,
		"(*Uint16s).ReduceSum":           method_ptr_Uint16s_ReduceSum,
		"(*Uint16s).ReshapeToUint32s":    method_ptr_Uint16s_ReshapeToUint32s,
		"(*Uint16s).ReshapeToUint64s":    method_ptr_Uint16s_ReshapeToUint64s,
		"(*Uint16s).ReshapeToUint8s":     method_ptr_Uint16s_ReshapeToUint8s,
		"(*Uint16s).RotateAllLeft":       method_ptr_Uint16s_RotateAllLeft,
		"(*Uint16s).RotateAllRight":      method_ptr_Uint16s_RotateAllRight,
		"(*Uint16s).SaturateToUint8":     method_ptr_Uint16s_SaturateToUint8,
		"(*Uint16s).ShiftAllLeft":        method_ptr_Uint16s_ShiftAllLeft,
		"(*Uint16s).ShiftAllRight":       method_ptr_Uint16s_ShiftAllRight,
		"(*Uint16s).Store":               method_ptr_Uint16s_Store,
		"(*Uint16s).StorePart":           method_ptr_Uint16s_StorePart,
		"(*Uint16s).String":              method_ptr_Uint16s_String,
		"(*Uint16s).Sub":                 method_ptr_Uint16s_Sub,
		"(*Uint16s).SubSaturated":        method_ptr_Uint16s_SubSaturated,
		"(*Uint16s).ToArch":              method_ptr_Uint16s_ToArch,
		"(*Uint16s).TruncToUint8":        method_ptr_Uint16s_TruncToUint8,
		"(*Uint16s).Xor":                 method_ptr_Uint16s_Xor,
		"(*Uint32s).Add":                 method_ptr_Uint32s_Add,
		"(*Uint32s).And":                 method_ptr_Uint32s_And,
		"(*Uint32s).AndNot":              method_ptr_Uint32s_AndNot,
		"(*Uint32s).BitsToFloat32":       method_ptr_Uint32s_BitsToFloat32,
		"(*Uint32s).BitsToInt32":         method_ptr_Uint32s_BitsToInt32,
		"(*Uint32s).ConcatEven":          method_ptr_Uint32s_ConcatEven,
		"(*Uint32s).ConcatOdd":           method_ptr_Uint32s_ConcatOdd,
		"(*Uint32s).ConvertToInt32":      method_ptr_Uint32s_ConvertToInt32,
		"(*Uint32s).Equal":               method_ptr_Uint32s_Equal,
		"(*Uint32s).ExtendToUint64":      method_ptr_Uint32s_ExtendToUint64,
		"(*Uint32s).Greater":             method_ptr_Uint32s_Greater,
		"(*Uint32s).GreaterEqual":        method_ptr_Uint32s_GreaterEqual,
		"(*Uint32s).HiToLo":              method_ptr_Uint32s_HiToLo,
		"(*Uint32s).IfElse":              method_ptr_Uint32s_IfElse,
		"(*Uint32s).InterleaveHi":        method_ptr_Uint32s_InterleaveHi,
		"(*Uint32s).InterleaveLo":        method_ptr_Uint32s_InterleaveLo,
		"(*Uint32s).Len":                 method_ptr_Uint32s_Len,
		"(*Uint32s).Less":                method_ptr_Uint32s_Less,
		"(*Uint32s).LessEqual":           method_ptr_Uint32s_LessEqual,
		"(*Uint32s).Masked":              method_ptr_Uint32s_Masked,
		"(*Uint32s).Max":                 method_ptr_Uint32s_Max,
		"(*Uint32s).Min":                 method_ptr_Uint32s_Min,
		"(*Uint32s).Mul":                 method_ptr_Uint32s_Mul,
		"(*Uint32s).Not":                 method_ptr_Uint32s_Not,
		"(*Uint32s).NotEqual":            method_ptr_Uint32s_NotEqual,
		"(*Uint32s).Or":                  method_ptr_Uint32s_Or,
		"(*Uint32s).ReduceMax":           method_ptr_Uint32s_ReduceMax,
		"(*Uint32s).ReduceMin":           method_ptr_Uint32s_ReduceMin,
		"(*Uint32s).ReduceSum":           method_ptr_Uint32s_ReduceSum,
		"(*Uint32s).ReshapeToUint16s":    method_ptr_Uint32s_ReshapeToUint16s,
		"(*Uint32s).ReshapeToUint64s":    method_ptr_Uint32s_ReshapeToUint64s,
		"(*Uint32s).ReshapeToUint8s":     method_ptr_Uint32s_ReshapeToUint8s,
		"(*Uint32s).RotateAllLeft":       method_ptr_Uint32s_RotateAllLeft,
		"(*Uint32s).RotateAllRight":      method_ptr_Uint32s_RotateAllRight,
		"(*Uint32s).SaturateToUint16":    method_ptr_Uint32s_SaturateToUint16,
		"(*Uint32s).ShiftAllLeft":        method_ptr_Uint32s_ShiftAllLeft,
		"(*Uint32s).ShiftAllRight":       method_ptr_Uint32s_ShiftAllRight,
		"(*Uint32s).Store":               method_ptr_Uint32s_Store,
		"(*Uint32s).StorePart":           method_ptr_Uint32s_StorePart,
		"(*Uint32s).String":              method_ptr_Uint32s_String,
		"(*Uint32s).Sub":                 method_ptr_Uint32s_Sub,
		"(*Uint32s).ToArch":              method_ptr_Uint32s_ToArch,
		"(*Uint32s).TruncToUint16":       method_ptr_Uint32s_TruncToUint16,
		"(*Uint32s).Xor":                 method_ptr_Uint32s_Xor,
		"(*Uint64s).Add":                 method_ptr_Uint64s_Add,
		"(*Uint64s).And":                 method_ptr_Uint64s_And,
		"(*Uint64s).AndNot":              method_ptr_Uint64s_AndNot,
		"(*Uint64s).BitsToFloat64":       method_ptr_Uint64s_BitsToFloat64,
		"(*Uint64s).BitsToInt64":         method_ptr_Uint64s_BitsToInt64,
		"(*Uint64s).CarrylessMulEven":    method_ptr_Uint64s_CarrylessMulEven,
		"(*Uint64s).CarrylessMulEvenOdd": method_ptr_Uint64s_CarrylessMulEvenOdd,
		"(*Uint64s).CarrylessMulOdd":     method_ptr_Uint64s_CarrylessMulOdd,
		"(*Uint64s).CarrylessMulOddEven": method_ptr_Uint64s_CarrylessMulOddEven,
		"(*Uint64s).ConcatEven":          method_ptr_Uint64s_ConcatEven,
		"(*Uint64s).ConcatOdd":           method_ptr_Uint64s_ConcatOdd,
		"(*Uint64s).ConvertToInt64":      method_ptr_Uint64s_ConvertToInt64,
		"(*Uint64s).Equal":               method_ptr_Uint64s_Equal,
		"(*Uint64s).Greater":             method_ptr_Uint64s_Greater,
		"(*Uint64s).GreaterEqual":        method_ptr_Uint64s_GreaterEqual,
		"(*Uint64s).HiToLo":              method_ptr_Uint64s_HiToLo,
		"(*Uint64s).IfElse":              method_ptr_Uint64s_IfElse,
		"(*Uint64s).InterleaveHi":        method_ptr_Uint64s_InterleaveHi,
		"(*Uint64s).InterleaveLo":        method_ptr_Uint64s_InterleaveLo,
		"(*Uint64s).Len":                 method_ptr_Uint64s_Len,
		"(*Uint64s).Less":                method_ptr_Uint64s_Less,
		"(*Uint64s).LessEqual":           method_ptr_Uint64s_LessEqual,
		"(*Uint64s).Masked":              method_ptr_Uint64s_Masked,
		"(*Uint64s).Not":                 method_ptr_Uint64s_Not,
		"(*Uint64s).NotEqual":            method_ptr_Uint64s_NotEqual,
		"(*Uint64s).Or":                  method_ptr_Uint64s_Or,
		"(*Uint64s).ReduceMax":           method_ptr_Uint64s_ReduceMax,
		"(*Uint64s).ReduceMin":           method_ptr_Uint64s_ReduceMin,
		"(*Uint64s).ReshapeToUint16s":    method_ptr_Uint64s_ReshapeToUint16s,
		"(*Uint64s).ReshapeToUint32s":    method_ptr_Uint64s_ReshapeToUint32s,
		"(*Uint64s).ReshapeToUint8s":     method_ptr_Uint64s_ReshapeToUint8s,
		"(*Uint64s).RotateAllLeft":       method_ptr_Uint64s_RotateAllLeft,
		"(*Uint64s).RotateAllRight":      method_ptr_Uint64s_RotateAllRight,
		"(*Uint64s).SaturateToUint32":    method_ptr_Uint64s_SaturateToUint32,
		"(*Uint64s).ShiftAllLeft":        method_ptr_Uint64s_ShiftAllLeft,
		"(*Uint64s).ShiftAllRight":       method_ptr_Uint64s_ShiftAllRight,
		"(*Uint64s).Store":               method_ptr_Uint64s_Store,
		"(*Uint64s).StorePart":           method_ptr_Uint64s_StorePart,
		"(*Uint64s).String":              method_ptr_Uint64s_String,
		"(*Uint64s).Sub":                 method_ptr_Uint64s_Sub,
		"(*Uint64s).ToArch":              method_ptr_Uint64s_ToArch,
		"(*Uint64s).TruncToUint32":       method_ptr_Uint64s_TruncToUint32,
		"(*Uint64s).Xor":                 method_ptr_Uint64s_Xor,
		"(*Uint8s).Add":                  method_ptr_Uint8s_Add,
		"(*Uint8s).AddSaturated":         method_ptr_Uint8s_AddSaturated,
		"(*Uint8s).And":                  method_ptr_Uint8s_And,
		"(*Uint8s).AndNot":               method_ptr_Uint8s_AndNot,
		"(*Uint8s).Average":              method_ptr_Uint8s_Average,
		"(*Uint8s).BitsToInt8":           method_ptr_Uint8s_BitsToInt8,
		"(*Uint8s).ConcatEven":           method_ptr_Uint8s_ConcatEven,
		"(*Uint8s).ConcatOdd":            method_ptr_Uint8s_ConcatOdd,
		"(*Uint8s).ConvertToInt8":        method_ptr_Uint8s_ConvertToInt8,
		"(*Uint8s).Equal":                method_ptr_Uint8s_Equal,
		"(*Uint8s).ExtendToUint16":       method_ptr_Uint8s_ExtendToUint16,
		"(*Uint8s).Greater":              method_ptr_Uint8s_Greater,
		"(*Uint8s).GreaterEqual":         method_ptr_Uint8s_GreaterEqual,
		"(*Uint8s).HiToLo":               method_ptr_Uint8s_HiToLo,
		"(*Uint8s).IfElse":               method_ptr_Uint8s_IfElse,
		"(*Uint8s).InterleaveHi":         method_ptr_Uint8s_InterleaveHi,
		"(*Uint8s).InterleaveLo":         method_ptr_Uint8s_InterleaveLo,
		"(*Uint8s).Len":                  method_ptr_Uint8s_Len,
		"(*Uint8s).Less":                 method_ptr_Uint8s_Less,
		"(*Uint8s).LessEqual":            method_ptr_Uint8s_LessEqual,
		"(*Uint8s).LookupOrZero":         method_ptr_Uint8s_LookupOrZero,
		"(*Uint8s).Masked":               method_ptr_Uint8s_Masked,
		"(*Uint8s).Max":                  method_ptr_Uint8s_Max,
		"(*Uint8s).Min":                  method_ptr_Uint8s_Min,
		"(*Uint8s).Mul":                  method_ptr_Uint8s_Mul,
		"(*Uint8s).Not":                  method_ptr_Uint8s_Not,
		"(*Uint8s).NotEqual":             method_ptr_Uint8s_NotEqual,
		"(*Uint8s).OnesCount":            method_ptr_Uint8s_OnesCount,
		"(*Uint8s).Or":                   method_ptr_Uint8s_Or,
		"(*Uint8s).ReduceMax":            method_ptr_Uint8s_ReduceMax,
		"(*Uint8s).ReduceMin":            method_ptr_Uint8s_ReduceMin,
		"(*Uint8s).ReduceSum":            method_ptr_Uint8s_ReduceSum,
		"(*Uint8s).ReshapeToUint16s":     method_ptr_Uint8s_ReshapeToUint16s,
		"(*Uint8s).ReshapeToUint32s":     method_ptr_Uint8s_ReshapeToUint32s,
		"(*Uint8s).ReshapeToUint64s":     method_ptr_Uint8s_ReshapeToUint64s,
		"(*Uint8s).Store":                method_ptr_Uint8s_Store,
		"(*Uint8s).StorePart":            method_ptr_Uint8s_StorePart,
		"(*Uint8s).String":               method_ptr_Uint8s_String,
		"(*Uint8s).Sub":                  method_ptr_Uint8s_Sub,
		"(*Uint8s).SubSaturated":         method_ptr_Uint8s_SubSaturated,
		"(*Uint8s).ToArch":               method_ptr_Uint8s_ToArch,
		"(*Uint8s).Xor":                  method_ptr_Uint8s_Xor,
		"(Float32s).Abs":                 method_Float32s_Abs,
		"(Float32s).Add":                 method_Float32s_Add,
		"(Float32s).Ceil":                method_Float32s_Ceil,
		"(Float32s).ConvertToFloat64":    method_Float32s_ConvertToFloat64,
		"(Float32s).ConvertToInt32":      method_Float32s_ConvertToInt32,
		"(Float32s).Div":                 method_Float32s_Div,
		"(Float32s).Equal":               method_Float32s_Equal,
		"(Float32s).Floor":               method_Float32s_Floor,
		"(Float32s).Greater":             method_Float32s_Greater,
		"(Float32s).GreaterEqual":        method_Float32s_GreaterEqual,
		"(Float32s).HiToLo":              method_Float32s_HiToLo,
		"(Float32s).IfElse":              method_Float32s_IfElse,
		"(Float32s).Len":                 method_Float32s_Len,
		"(Float32s).Less":                method_Float32s_Less,
		"(Float32s).LessEqual":           method_Float32s_LessEqual,
		"(Float32s).Masked":              method_Float32s_Masked,
		"(Float32s).Max":                 method_Float32s_Max,
		"(Float32s).Min":                 method_Float32s_Min,
		"(Float32s).Mul":                 method_Float32s_Mul,
		"(Float32s).MulAdd":              method_Float32s_MulAdd,
		"(Float32s).Neg":                 method_Float32s_Neg,
		"(Float32s).NotEqual":            method_Float32s_NotEqual,
		"(Float32s).ReduceMax":           method_Float32s_ReduceMax,
		"(Float32s).ReduceMin":           method_Float32s_ReduceMin,
		"(Float32s).ReduceSum":           method_Float32s_ReduceSum,
		"(Float32s).Round":               method_Float32s_Round,
		"(Float32s).Sqrt":                method_Float32s_Sqrt,
		"(Float32s).Store":               method_Float32s_Store,
		"(Float32s).StorePart":           method_Float32s_StorePart,
		"(Float32s).String":              method_Float32s_String,
		"(Float32s).Sub":                 method_Float32s_Sub,
		"(Float32s).ToArch":              method_Float32s_ToArch,
		"(Float32s).ToBits":              method_Float32s_ToBits,
		"(Float32s).Trunc":               method_Float32s_Trunc,
		"(Float64s).Abs":                 method_Float64s_Abs,
		"(Float64s).Add":                 method_Float64s_Add,
		"(Float64s).Ceil":                method_Float64s_Ceil,
		"(Float64s).ConvertToFloat32":    method_Float64s_ConvertToFloat32,
		"(Float64s).ConvertToInt32":      method_Float64s_ConvertToInt32,
		"(Float64s).Div":                 method_Float64s_Div,
		"(Float64s).Equal":               method_Float64s_Equal,
		"(Float64s).Floor":               method_Float64s_Floor,
		"(Float64s).Greater":             method_Float64s_Greater,
		"(Float64s).GreaterEqual":        method_Float64s_GreaterEqual,
		"(Float64s).HiToLo":              method_Float64s_HiToLo,
		"(Float64s).IfElse":              method_Float64s_IfElse,
		"(Float64s).Len":                 method_Float64s_Len,
		"(Float64s).Less":                method_Float64s_Less,
		"(Float64s).LessEqual":           method_Float64s_LessEqual,
		"(Float64s).Masked":              method_Float64s_Masked,
		"(Float64s).Max":                 method_Float64s_Max,
		"(Float64s).Min":                 method_Float64s_Min,
		"(Float64s).Mul":                 method_Float64s_Mul,
		"(Float64s).MulAdd":              method_Float64s_MulAdd,
		"(Float64s).Neg":                 method_Float64s_Neg,
		"(Float64s).NotEqual":            method_Float64s_NotEqual,
		"(Float64s).ReduceMax":           method_Float64s_ReduceMax,
		"(Float64s).ReduceMin":           method_Float64s_ReduceMin,
		"(Float64s).ReduceSum":           method_Float64s_ReduceSum,
		"(Float64s).Round":               method_Float64s_Round,
		"(Float64s).Sqrt":                method_Float64s_Sqrt,
		"(Float64s).Store":               method_Float64s_Store,
		"(Float64s).StorePart":           method_Float64s_StorePart,
		"(Float64s).String":              method_Float64s_String,
		"(Float64s).Sub":                 method_Float64s_Sub,
		"(Float64s).ToArch":              method_Float64s_ToArch,
		"(Float64s).ToBits":              method_Float64s_ToBits,
		"(Float64s).Trunc":               method_Float64s_Trunc,
		"(Int16s).Abs":                   method_Int16s_Abs,
		"(Int16s).Add":                   method_Int16s_Add,
		"(Int16s).AddSaturated":          method_Int16s_AddSaturated,
		"(Int16s).And":                   method_Int16s_And,
		"(Int16s).AndNot":                method_Int16s_AndNot,
		"(Int16s).ConcatEven":            method_Int16s_ConcatEven,
		"(Int16s).ConcatOdd":             method_Int16s_ConcatOdd,
		"(Int16s).ConvertToUint16":       method_Int16s_ConvertToUint16,
		"(Int16s).DotProductPairs":       method_Int16s_DotProductPairs,
		"(Int16s).Equal":                 method_Int16s_Equal,
		"(Int16s).ExtendToInt32":         method_Int16s_ExtendToInt32,
		"(Int16s).Greater":               method_Int16s_Greater,
		"(Int16s).GreaterEqual":          method_Int16s_GreaterEqual,
		"(Int16s).HiToLo":                method_Int16s_HiToLo,
		"(Int16s).IfElse":                method_Int16s_IfElse,
		"(Int16s).InterleaveHi":          method_Int16s_InterleaveHi,
		"(Int16s).InterleaveLo":          method_Int16s_InterleaveLo,
		"(Int16s).Len":                   method_Int16s_Len,
		"(Int16s).Less":                  method_Int16s_Less,
		"(Int16s).LessEqual":             method_Int16s_LessEqual,
		"(Int16s).Masked":                method_Int16s_Masked,
		"(Int16s).Max":                   method_Int16s_Max,
		"(Int16s).Min":                   method_Int16s_Min,
		"(Int16s).Mul":                   method_Int16s_Mul,
		"(Int16s).Neg":                   method_Int16s_Neg,
		"(Int16s).Not":                   method_Int16s_Not,
		"(Int16s).NotEqual":              method_Int16s_NotEqual,
		"(Int16s).Or":                    method_Int16s_Or,
		"(Int16s).ReduceMax":             method_Int16s_ReduceMax,
		"(Int16s).ReduceMin":             method_Int16s_ReduceMin,
		"(Int16s).ReduceSum":             method_Int16s_ReduceSum,
		"(Int16s).SaturateToInt8":        method_Int16s_SaturateToInt8,
		"(Int16s).SaturateToUint8":       method_Int16s_SaturateToUint8,
		"(Int16s).ShiftAllLeft":          method_Int16s_ShiftAllLeft,
		"(Int16s).ShiftAllRight":         method_Int16s_ShiftAllRight,
		"(Int16s).Store":                 method_Int16s_Store,
		"(Int16s).StorePart":             method_Int16s_StorePart,
		"(Int16s).String":                method_Int16s_String,
		"(Int16s).Sub":                   method_Int16s_Sub,
		"(Int16s).SubSaturated":          method_Int16s_SubSaturated,
		"(Int16s).ToArch":                method_Int16s_ToArch,
		"(Int16s).ToBits":                method_Int16s_ToBits,
		"(Int16s).ToMask":                method_Int16s_ToMask,
		"(Int16s).TruncToInt8":           method_Int16s_TruncToInt8,
		"(Int16s).Xor":                   method_Int16s_Xor,
		"(Int32s).Abs":                   method_Int32s_Abs,
		"(Int32s).Add":                   method_Int32s_Add,
		"(Int32s).And":                   method_Int32s_And,
		"(Int32s).AndNot":                method_Int32s_AndNot,
		"(Int32s).ConcatEven":            method_Int32s_ConcatEven,
		"(Int32s).ConcatOdd":             method_Int32s_ConcatOdd,
		"(Int32s).ConvertToFloat32":      method_Int32s_ConvertToFloat32,
		"(Int32s).ConvertToFloat64":      method_Int32s_ConvertToFloat64,
		"(Int32s).ConvertToUint32":       method_Int32s_ConvertToUint32,
		"(Int32s).Equal":                 method_Int32s_Equal,
		"(Int32s).ExtendToInt64":         method_Int32s_ExtendToInt64,
		"(Int32s).Greater":               method_Int32s_Greater,
		"(Int32s).GreaterEqual":          method_Int32s_GreaterEqual,
		"(Int32s).HiToLo":                method_Int32s_HiToLo,
		"(Int32s).IfElse":                method_Int32s_IfElse,
		"(Int32s).InterleaveHi":          method_Int32s_InterleaveHi,
		"(Int32s).InterleaveLo":          method_Int32s_InterleaveLo,
		"(Int32s).Len":                   method_Int32s_Len,
		"(Int32s).Less":                  method_Int32s_Less,
		"(Int32s).LessEqual":             method_Int32s_LessEqual,
		"(Int32s).Masked":                method_Int32s_Masked,
		"(Int32s).Max":                   method_Int32s_Max,
		"(Int32s).Min":                   method_Int32s_Min,
		"(Int32s).Mul":                   method_Int32s_Mul,
		"(Int32s).Neg":                   method_Int32s_Neg,
		"(Int32s).Not":                   method_Int32s_Not,
		"(Int32s).NotEqual":              method_Int32s_NotEqual,
		"(Int32s).Or":                    method_Int32s_Or,
		"(Int32s).ReduceMax":             method_Int32s_ReduceMax,
		"(Int32s).ReduceMin":             method_Int32s_ReduceMin,
		"(Int32s).ReduceSum":             method_Int32s_ReduceSum,
		"(Int32s).SaturateToInt16":       method_Int32s_SaturateToInt16,
		"(Int32s).SaturateToUint16":      method_Int32s_SaturateToUint16,
		"(Int32s).ShiftAllLeft":          method_Int32s_ShiftAllLeft,
		"(Int32s).ShiftAllRight":         method_Int32s_ShiftAllRight,
		"(Int32s).Store":                 method_Int32s_Store,
		"(Int32s).StorePart":             method_Int32s_StorePart,
		"(Int32s).String":                method_Int32s_String,
		"(Int32s).Sub":                   method_Int32s_Sub,
		"(Int32s).ToArch":                method_Int32s_ToArch,
		"(Int32s).ToBits":                method_Int32s_ToBits,
		"(Int32s).ToMask":                method_Int32s_ToMask,
		"(Int32s).TruncToInt16":          method_Int32s_TruncToInt16,
		"(Int32s).Xor":                   method_Int32s_Xor,
		"(Int64s).Abs":                   method_Int64s_Abs,
		"(Int64s).Add":                   method_Int64s_Add,
		"(Int64s).And":                   method_Int64s_And,
		"(Int64s).AndNot":                method_Int64s_AndNot,
		"(Int64s).ConcatEven":            method_Int64s_ConcatEven,
		"(Int64s).ConcatOdd":             method_Int64s_ConcatOdd,
		"(Int64s).ConvertToUint64":       method_Int64s_ConvertToUint64,
		"(Int64s).Equal":                 method_Int64s_Equal,
		"(Int64s).Greater":               method_Int64s_Greater,
		"(Int64s).GreaterEqual":          method_Int64s_GreaterEqual,
		"(Int64s).HiToLo":                method_Int64s_HiToLo,
		"(Int64s).IfElse":                method_Int64s_IfElse,
		"(Int64s).InterleaveHi":          method_Int64s_InterleaveHi,
		"(Int64s).InterleaveLo":          method_Int64s_InterleaveLo,
		"(Int64s).Len":                   method_Int64s_Len,
		"(Int64s).Less":                  method_Int64s_Less,
		"(Int64s).LessEqual":             method_Int64s_LessEqual,
		"(Int64s).Masked":                method_Int64s_Masked,
		"(Int64s).Neg":                   method_Int64s_Neg,
		"(Int64s).Not":                   method_Int64s_Not,
		"(Int64s).NotEqual":              method_Int64s_NotEqual,
		"(Int64s).Or":                    method_Int64s_Or,
		"(Int64s).ReduceMax":             method_Int64s_ReduceMax,
		"(Int64s).ReduceMin":             method_Int64s_ReduceMin,
		"(Int64s).SaturateToInt32":       method_Int64s_SaturateToInt32,
		"(Int64s).SaturateToUint32":      method_Int64s_SaturateToUint32,
		"(Int64s).ShiftAllLeft":          method_Int64s_ShiftAllLeft,
		"(Int64s).ShiftAllRight":         method_Int64s_ShiftAllRight,
		"(Int64s).Store":                 method_Int64s_Store,
		"(Int64s).StorePart":             method_Int64s_StorePart,
		"(Int64s).String":                method_Int64s_String,
		"(Int64s).Sub":                   method_Int64s_Sub,
		"(Int64s).ToArch":                method_Int64s_ToArch,
		"(Int64s).ToBits":                method_Int64s_ToBits,
		"(Int64s).ToMask":                method_Int64s_ToMask,
		"(Int64s).TruncToInt32":          method_Int64s_TruncToInt32,
		"(Int64s).Xor":                   method_Int64s_Xor,
		"(Int8s).Abs":                    method_Int8s_Abs,
		"(Int8s).Add":                    method_Int8s_Add,
		"(Int8s).AddSaturated":           method_Int8s_AddSaturated,
		"(Int8s).And":                    method_Int8s_And,
		"(Int8s).AndNot":                 method_Int8s_AndNot,
		"(Int8s).ConcatEven":             method_Int8s_ConcatEven,
		"(Int8s).ConcatOdd":              method_Int8s_ConcatOdd,
		"(Int8s).ConvertToUint8":         method_Int8s_ConvertToUint8,
		"(Int8s).Equal":                  method_Int8s_Equal,
		"(Int8s).ExtendToInt16":          method_Int8s_ExtendToInt16,
		"(Int8s).Greater":                method_Int8s_Greater,
		"(Int8s).GreaterEqual":           method_Int8s_GreaterEqual,
		"(Int8s).HiToLo":                 method_Int8s_HiToLo,
		"(Int8s).IfElse":                 method_Int8s_IfElse,
		"(Int8s).InterleaveHi":           method_Int8s_InterleaveHi,
		"(Int8s).InterleaveLo":           method_Int8s_InterleaveLo,
		"(Int8s).Len":                    method_Int8s_Len,
		"(Int8s).Less":                   method_Int8s_Less,
		"(Int8s).LessEqual":              method_Int8s_LessEqual,
		"(Int8s).LookupOrZero":           method_Int8s_LookupOrZero,
		"(Int8s).Masked":                 method_Int8s_Masked,
		"(Int8s).Max":                    method_Int8s_Max,
		"(Int8s).Min":                    method_Int8s_Min,
		"(Int8s).Mul":                    method_Int8s_Mul,
		"(Int8s).Neg":                    method_Int8s_Neg,
		"(Int8s).Not":                    method_Int8s_Not,
		"(Int8s).NotEqual":               method_Int8s_NotEqual,
		"(Int8s).OnesCount":              method_Int8s_OnesCount,
		"(Int8s).Or":                     method_Int8s_Or,
		"(Int8s).ReduceMax":              method_Int8s_ReduceMax,
		"(Int8s).ReduceMin":              method_Int8s_ReduceMin,
		"(Int8s).ReduceSum":              method_Int8s_ReduceSum,
		"(Int8s).Store":                  method_Int8s_Store,
		"(Int8s).StorePart":              method_Int8s_StorePart,
		"(Int8s).String":                 method_Int8s_String,
		"(Int8s).Sub":                    method_Int8s_Sub,
		"(Int8s).SubSaturated":           method_Int8s_SubSaturated,
		"(Int8s).ToArch":                 method_Int8s_ToArch,
		"(Int8s).ToBits":                 method_Int8s_ToBits,
		"(Int8s).ToMask":                 method_Int8s_ToMask,
		"(Int8s).Xor":                    method_Int8s_Xor,
		"(Mask16s).All":                  method_Mask16s_All,
		"(Mask16s).And":                  method_Mask16s_And,
		"(Mask16s).AndNot":               method_Mask16s_AndNot,
		"(Mask16s).Any":                  method_Mask16s_Any,
		"(Mask16s).None":                 method_Mask16s_None,
		"(Mask16s).Not":                  method_Mask16s_Not,
		"(Mask16s).Or":                   method_Mask16s_Or,
		"(Mask16s).String":               method_Mask16s_String,
		"(Mask16s).ToArch":               method_Mask16s_ToArch,
		"(Mask16s).ToInt16s":             method_Mask16s_ToInt16s,
		"(Mask16s).TrailingZeros":        method_Mask16s_TrailingZeros,
		"(Mask16s).Xor":                  method_Mask16s_Xor,
		"(Mask32s).All":                  method_Mask32s_All,
		"(Mask32s).And":                  method_Mask32s_And,
		"(Mask32s).AndNot":               method_Mask32s_AndNot,
		"(Mask32s).Any":                  method_Mask32s_Any,
		"(Mask32s).None":                 method_Mask32s_None,
		"(Mask32s).Not":                  method_Mask32s_Not,
		"(Mask32s).Or":                   method_Mask32s_Or,
		"(Mask32s).String":               method_Mask32s_String,
		"(Mask32s).ToArch":               method_Mask32s_ToArch,
		"(Mask32s).ToInt32s":             method_Mask32s_ToInt32s,
		"(Mask32s).TrailingZeros":        method_Mask32s_TrailingZeros,
		"(Mask32s).Xor":                  method_Mask32s_Xor,
		"(Mask64s).All":                  method_Mask64s_All,
		"(Mask64s).And":                  method_Mask64s_And,
		"(Mask64s).AndNot":               method_Mask64s_AndNot,
		"(Mask64s).Any":                  method_Mask64s_Any,
		"(Mask64s).None":                 method_Mask64s_None,
		"(Mask64s).Not":                  method_Mask64s_Not,
		"(Mask64s).Or":                   method_Mask64s_Or,
		"(Mask64s).String":               method_Mask64s_String,
		"(Mask64s).ToArch":               method_Mask64s_ToArch,
		"(Mask64s).ToInt64s":             method_Mask64s_ToInt64s,
		"(Mask64s).TrailingZeros":        method_Mask64s_TrailingZeros,
		"(Mask64s).Xor":                  method_Mask64s_Xor,
		"(Mask8s).All":                   method_Mask8s_All,
		"(Mask8s).And":                   method_Mask8s_And,
		"(Mask8s).AndNot":                method_Mask8s_AndNot,
		"(Mask8s).Any":                   method_Mask8s_Any,
		"(Mask8s).None":                  method_Mask8s_None,
		"(Mask8s).Not":                   method_Mask8s_Not,
		"(Mask8s).Or":                    method_Mask8s_Or,
		"(Mask8s).String":                method_Mask8s_String,
		"(Mask8s).ToArch":                method_Mask8s_ToArch,
		"(Mask8s).ToInt8s":               method_Mask8s_ToInt8s,
		"(Mask8s).TrailingZeros":         method_Mask8s_TrailingZeros,
		"(Mask8s).Xor":                   method_Mask8s_Xor,
		"(Uint16s).Add":                  method_Uint16s_Add,
		"(Uint16s).AddSaturated":         method_Uint16s_AddSaturated,
		"(Uint16s).And":                  method_Uint16s_And,
		"(Uint16s).AndNot":               method_Uint16s_AndNot,
		"(Uint16s).Average":              method_Uint16s_Average,
		"(Uint16s).BitsToInt16":          method_Uint16s_BitsToInt16,
		"(Uint16s).ConcatEven":           method_Uint16s_ConcatEven,
		"(Uint16s).ConcatOdd":            method_Uint16s_ConcatOdd,
		"(Uint16s).ConvertToInt16":       method_Uint16s_ConvertToInt16,
		"(Uint16s).Equal":                method_Uint16s_Equal,
		"(Uint16s).ExtendToUint32":       method_Uint16s_ExtendToUint32,
		"(Uint16s).Greater":              method_Uint16s_Greater,
		"(Uint16s).GreaterEqual":         method_Uint16s_GreaterEqual,
		"(Uint16s).HiToLo":               method_Uint16s_HiToLo,
		"(Uint16s).IfElse":               method_Uint16s_IfElse,
		"(Uint16s).InterleaveHi":         method_Uint16s_InterleaveHi,
		"(Uint16s).InterleaveLo":         method_Uint16s_InterleaveLo,
		"(Uint16s).Len":                  method_Uint16s_Len,
		"(Uint16s).Less":                 method_Uint16s_Less,
		"(Uint16s).LessEqual":            method_Uint16s_LessEqual,
		"(Uint16s).Masked":               method_Uint16s_Masked,
		"(Uint16s).Max":                  method_Uint16s_Max,
		"(Uint16s).Min":                  method_Uint16s_Min,
		"(Uint16s).Mul":                  method_Uint16s_Mul,
		"(Uint16s).Not":                  method_Uint16s_Not,
		"(Uint16s).NotEqual":             method_Uint16s_NotEqual,
		"(Uint16s).Or":                   method_Uint16s_Or,
		"(Uint16s).ReduceMax":            method_Uint16s_ReduceMax,
		"(Uint16s).ReduceMin":            method_Uint16s_ReduceMin,
		"(Uint16s).ReduceSum":            method_Uint16s_ReduceSum,
		"(Uint16s).ReshapeToUint32s":     method_Uint16s_ReshapeToUint32s,
		"(Uint16s).ReshapeToUint64s":     method_Uint16s_ReshapeToUint64s,
		"(Uint16s).ReshapeToUint8s":      method_Uint16s_ReshapeToUint8s,
		"(Uint16s).RotateAllLeft":        method_Uint16s_RotateAllLeft,
		"(Uint16s).RotateAllRight":       method_Uint16s_RotateAllRight,
		"(Uint16s).SaturateToUint8":      method_Uint16s_SaturateToUint8,
		"(Uint16s).ShiftAllLeft":         method_Uint16s_ShiftAllLeft,
		"(Uint16s).ShiftAllRight":        method_Uint16s_ShiftAllRight,
		"(Uint16s).Store":                method_Uint16s_Store,
		"(Uint16s).StorePart":            method_Uint16s_StorePart,
		"(Uint16s).String":               method_Uint16s_String,
		"(Uint16s).Sub":                  method_Uint16s_Sub,
		"(Uint16s).SubSaturated":         method_Uint16s_SubSaturated,
		"(Uint16s).ToArch":               method_Uint16s_ToArch,
		"(Uint16s).TruncToUint8":         method_Uint16s_TruncToUint8,
		"(Uint16s).Xor":                  method_Uint16s_Xor,
		"(Uint32s).Add":                  method_Uint32s_Add,
		"(Uint32s).And":                  method_Uint32s_And,
		"(Uint32s).AndNot":               method_Uint32s_AndNot,
		"(Uint32s).BitsToFloat32":        method_Uint32s_BitsToFloat32,
		"(Uint32s).BitsToInt32":          method_Uint32s_BitsToInt32,
		"(Uint32s).ConcatEven":           method_Uint32s_ConcatEven,
		"(Uint32s).ConcatOdd":            method_Uint32s_ConcatOdd,
		"(Uint32s).ConvertToInt32":       method_Uint32s_ConvertToInt32,
		"(Uint32s).Equal":                method_Uint32s_Equal,
		"(Uint32s).ExtendToUint64":       method_Uint32s_ExtendToUint64,
		"(Uint32s).Greater":              method_Uint32s_Greater,
		"(Uint32s).GreaterEqual":         method_Uint32s_GreaterEqual,
		"(Uint32s).HiToLo":               method_Uint32s_HiToLo,
		"(Uint32s).IfElse":               method_Uint32s_IfElse,
		"(Uint32s).InterleaveHi":         method_Uint32s_InterleaveHi,
		"(Uint32s).InterleaveLo":         method_Uint32s_InterleaveLo,
		"(Uint32s).Len":                  method_Uint32s_Len,
		"(Uint32s).Less":                 method_Uint32s_Less,
		"(Uint32s).LessEqual":            method_Uint32s_LessEqual,
		"(Uint32s).Masked":               method_Uint32s_Masked,
		"(Uint32s).Max":                  method_Uint32s_Max,
		"(Uint32s).Min":                  method_Uint32s_Min,
		"(Uint32s).Mul":                  method_Uint32s_Mul,
		"(Uint32s).Not":                  method_Uint32s_Not,
		"(Uint32s).NotEqual":             method_Uint32s_NotEqual,
		"(Uint32s).Or":                   method_Uint32s_Or,
		"(Uint32s).ReduceMax":            method_Uint32s_ReduceMax,
		"(Uint32s).ReduceMin":            method_Uint32s_ReduceMin,
		"(Uint32s).ReduceSum":            method_Uint32s_ReduceSum,
		"(Uint32s).ReshapeToUint16s":     method_Uint32s_ReshapeToUint16s,
		"(Uint32s).ReshapeToUint64s":     method_Uint32s_ReshapeToUint64s,
		"(Uint32s).ReshapeToUint8s":      method_Uint32s_ReshapeToUint8s,
		"(Uint32s).RotateAllLeft":        method_Uint32s_RotateAllLeft,
		"(Uint32s).RotateAllRight":       method_Uint32s_RotateAllRight,
		"(Uint32s).SaturateToUint16":     method_Uint32s_SaturateToUint16,
		"(Uint32s).ShiftAllLeft":         method_Uint32s_ShiftAllLeft,
		"(Uint32s).ShiftAllRight":        method_Uint32s_ShiftAllRight,
		"(Uint32s).Store":                method_Uint32s_Store,
		"(Uint32s).StorePart":            method_Uint32s_StorePart,
		"(Uint32s).String":               method_Uint32s_String,
		"(Uint32s).Sub":                  method_Uint32s_Sub,
		"(Uint32s).ToArch":               method_Uint32s_ToArch,
		"(Uint32s).TruncToUint16":        method_Uint32s_TruncToUint16,
		"(Uint32s).Xor":                  method_Uint32s_Xor,
		"(Uint64s).Add":                  method_Uint64s_Add,
		"(Uint64s).And":                  method_Uint64s_And,
		"(Uint64s).AndNot":               method_Uint64s_AndNot,
		"(Uint64s).BitsToFloat64":        method_Uint64s_BitsToFloat64,
		"(Uint64s).BitsToInt64":          method_Uint64s_BitsToInt64,
		"(Uint64s).CarrylessMulEven":     method_Uint64s_CarrylessMulEven,
		"(Uint64s).CarrylessMulEvenOdd":  method_Uint64s_CarrylessMulEvenOdd,
		"(Uint64s).CarrylessMulOdd":      method_Uint64s_CarrylessMulOdd,
		"(Uint64s).CarrylessMulOddEven":  method_Uint64s_CarrylessMulOddEven,
		"(Uint64s).ConcatEven":           method_Uint64s_ConcatEven,
		"(Uint64s).ConcatOdd":            method_Uint64s_ConcatOdd,
		"(Uint64s).ConvertToInt64":       method_Uint64s_ConvertToInt64,
		"(Uint64s).Equal":                method_Uint64s_Equal,
		"(Uint64s).Greater":              method_Uint64s_Greater,
		"(Uint64s).GreaterEqual":         method_Uint64s_GreaterEqual,
		"(Uint64s).HiToLo":               method_Uint64s_HiToLo,
		"(Uint64s).IfElse":               method_Uint64s_IfElse,
		"(Uint64s).InterleaveHi":         method_Uint64s_InterleaveHi,
		"(Uint64s).InterleaveLo":         method_Uint64s_InterleaveLo,
		"(Uint64s).Len":                  method_Uint64s_Len,
		"(Uint64s).Less":                 method_Uint64s_Less,
		"(Uint64s).LessEqual":            method_Uint64s_LessEqual,
		"(Uint64s).Masked":               method_Uint64s_Masked,
		"(Uint64s).Not":                  method_Uint64s_Not,
		"(Uint64s).NotEqual":             method_Uint64s_NotEqual,
		"(Uint64s).Or":                   method_Uint64s_Or,
		"(Uint64s).ReduceMax":            method_Uint64s_ReduceMax,
		"(Uint64s).ReduceMin":            method_Uint64s_ReduceMin,
		"(Uint64s).ReshapeToUint16s":     method_Uint64s_ReshapeToUint16s,
		"(Uint64s).ReshapeToUint32s":     method_Uint64s_ReshapeToUint32s,
		"(Uint64s).ReshapeToUint8s":      method_Uint64s_ReshapeToUint8s,
		"(Uint64s).RotateAllLeft":        method_Uint64s_RotateAllLeft,
		"(Uint64s).RotateAllRight":       method_Uint64s_RotateAllRight,
		"(Uint64s).SaturateToUint32":     method_Uint64s_SaturateToUint32,
		"(Uint64s).ShiftAllLeft":         method_Uint64s_ShiftAllLeft,
		"(Uint64s).ShiftAllRight":        method_Uint64s_ShiftAllRight,
		"(Uint64s).Store":                method_Uint64s_Store,
		"(Uint64s).StorePart":            method_Uint64s_StorePart,
		"(Uint64s).String":               method_Uint64s_String,
		"(Uint64s).Sub":                  method_Uint64s_Sub,
		"(Uint64s).ToArch":               method_Uint64s_ToArch,
		"(Uint64s).TruncToUint32":        method_Uint64s_TruncToUint32,
		"(Uint64s).Xor":                  method_Uint64s_Xor,
		"(Uint8s).Add":                   method_Uint8s_Add,
		"(Uint8s).AddSaturated":          method_Uint8s_AddSaturated,
		"(Uint8s).And":                   method_Uint8s_And,
		"(Uint8s).AndNot":                method_Uint8s_AndNot,
		"(Uint8s).Average":               method_Uint8s_Average,
		"(Uint8s).BitsToInt8":            method_Uint8s_BitsToInt8,
		"(Uint8s).ConcatEven":            method_Uint8s_ConcatEven,
		"(Uint8s).ConcatOdd":             method_Uint8s_ConcatOdd,
		"(Uint8s).ConvertToInt8":         method_Uint8s_ConvertToInt8,
		"(Uint8s).Equal":                 method_Uint8s_Equal,
		"(Uint8s).ExtendToUint16":        method_Uint8s_ExtendToUint16,
		"(Uint8s).Greater":               method_Uint8s_Greater,
		"(Uint8s).GreaterEqual":          method_Uint8s_GreaterEqual,
		"(Uint8s).HiToLo":                method_Uint8s_HiToLo,
		"(Uint8s).IfElse":                method_Uint8s_IfElse,
		"(Uint8s).InterleaveHi":          method_Uint8s_InterleaveHi,
		"(Uint8s).InterleaveLo":          method_Uint8s_InterleaveLo,
		"(Uint8s).Len":                   method_Uint8s_Len,
		"(Uint8s).Less":                  method_Uint8s_Less,
		"(Uint8s).LessEqual":             method_Uint8s_LessEqual,
		"(Uint8s).LookupOrZero":          method_Uint8s_LookupOrZero,
		"(Uint8s).Masked":                method_Uint8s_Masked,
		"(Uint8s).Max":                   method_Uint8s_Max,
		"(Uint8s).Min":                   method_Uint8s_Min,
		"(Uint8s).Mul":                   method_Uint8s_Mul,
		"(Uint8s).Not":                   method_Uint8s_Not,
		"(Uint8s).NotEqual":              method_Uint8s_NotEqual,
		"(Uint8s).OnesCount":             method_Uint8s_OnesCount,
		"(Uint8s).Or":                    method_Uint8s_Or,
		"(Uint8s).ReduceMax":             method_Uint8s_ReduceMax,
		"(Uint8s).ReduceMin":             method_Uint8s_ReduceMin,
		"(Uint8s).ReduceSum":             method_Uint8s_ReduceSum,
		"(Uint8s).ReshapeToUint16s":      method_Uint8s_ReshapeToUint16s,
		"(Uint8s).ReshapeToUint32s":      method_Uint8s_ReshapeToUint32s,
		"(Uint8s).ReshapeToUint64s":      method_Uint8s_ReshapeToUint64s,
		"(Uint8s).Store":                 method_Uint8s_Store,
		"(Uint8s).StorePart":             method_Uint8s_StorePart,
		"(Uint8s).String":                method_Uint8s_String,
		"(Uint8s).Sub":                   method_Uint8s_Sub,
		"(Uint8s).SubSaturated":          method_Uint8s_SubSaturated,
		"(Uint8s).ToArch":                method_Uint8s_ToArch,
		"(Uint8s).Xor":                   method_Uint8s_Xor,
		"BroadcastFloat32s":              func_BroadcastFloat32s,
		"BroadcastFloat64s":              func_BroadcastFloat64s,
		"BroadcastInt16s":                func_BroadcastInt16s,
		"BroadcastInt32s":                func_BroadcastInt32s,
		"BroadcastInt64s":                func_BroadcastInt64s,
		"BroadcastInt8s":                 func_BroadcastInt8s,
		"BroadcastUint16s":               func_BroadcastUint16s,
		"BroadcastUint32s":               func_BroadcastUint32s,
		"BroadcastUint64s":               func_BroadcastUint64s,
		"BroadcastUint8s":                func_BroadcastUint8s,
		"Emulated":                       func_Emulated,
		"LoadFloat32s":                   func_LoadFloat32s,
		"LoadFloat64s":                   func_LoadFloat64s,
		"LoadInt16s":                     func_LoadInt16s,
		"LoadInt32s":                     func_LoadInt32s,
		"LoadInt64s":                     func_LoadInt64s,
		"LoadInt8s":                      func_LoadInt8s,
		"LoadUint16s":                    func_LoadUint16s,
		"LoadUint32s":                    func_LoadUint32s,
		"LoadUint64s":                    func_LoadUint64s,
		"LoadUint8s":                     func_LoadUint8s,
		"VectorBits":                     func_VectorBits,
	})
}

func func_BroadcastFloat32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat32s(reg.DirectCallArg[float32](ctx, 0)))
}

func func_BroadcastFloat64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat64s(reg.DirectCallArg[float64](ctx, 0)))
}

func func_BroadcastInt16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt16s(reg.DirectCallArg[int16](ctx, 0)))
}

func func_BroadcastInt32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt32s(reg.DirectCallArg[int32](ctx, 0)))
}

func func_BroadcastInt64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt64s(reg.DirectCallArg[int64](ctx, 0)))
}

func func_BroadcastInt8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt8s(reg.DirectCallArg[int8](ctx, 0)))
}

func func_BroadcastUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint16s(reg.DirectCallArg[uint16](ctx, 0)))
}

func func_BroadcastUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint32s(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_BroadcastUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint64s(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_BroadcastUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint8s(reg.DirectCallArg[uint8](ctx, 0)))
}

func func_Emulated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Emulated())
}

func method_Float32s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Abs(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Abs(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Add(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Add(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Ceil(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Ceil(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ConvertToFloat64(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ConvertToFloat64(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ConvertToInt32(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ConvertToInt32(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Div(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Div(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Equal(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Equal(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Floor(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Floor(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Greater(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Greater(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.GreaterEqual(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).GreaterEqual(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.HiToLo(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).HiToLo(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.IfElse(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1), reg.DirectCallArg[q.Float32s](ctx, 2)))
}

func method_ptr_Float32s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).IfElse(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1), reg.DirectCallArg[q.Float32s](ctx, 2)))
}

func method_Float32s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Len(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Len(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Less(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Less(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.LessEqual(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).LessEqual(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Masked(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Float32s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Masked(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Float32s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Max(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Max(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Min(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Min(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Mul(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Mul(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.MulAdd(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1), reg.DirectCallArg[q.Float32s](ctx, 2)))
}

func method_ptr_Float32s_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).MulAdd(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1), reg.DirectCallArg[q.Float32s](ctx, 2)))
}

func method_Float32s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Neg(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Neg(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.NotEqual(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).NotEqual(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ReduceMax(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ReduceMax(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ReduceMin(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ReduceMin(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ReduceSum(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ReduceSum(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Round(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Round(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Sqrt(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Sqrt(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Store(ctx reg.DirectCallContext) {
	q.Float32s.Store(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_ptr_Float32s_Store(ctx reg.DirectCallContext) {
	(*q.Float32s).Store(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_Float32s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.StorePart(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_ptr_Float32s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).StorePart(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_Float32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.String(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).String(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Sub(reg.DirectCallArg[q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_ptr_Float32s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Sub(reg.DirectCallArg[*q.Float32s](ctx, 0), reg.DirectCallArg[q.Float32s](ctx, 1)))
}

func method_Float32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ToArch(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ToArch(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.ToBits(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).ToBits(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float32s_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32s.Trunc(reg.DirectCallArg[q.Float32s](ctx, 0)))
}

func method_ptr_Float32s_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32s).Trunc(reg.DirectCallArg[*q.Float32s](ctx, 0)))
}

func method_Float64s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Abs(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Abs(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Add(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Add(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Ceil(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Ceil(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ConvertToFloat32(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ConvertToFloat32(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ConvertToInt32(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ConvertToInt32(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Div(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Div(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Equal(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Equal(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Floor(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Floor(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Greater(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Greater(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.GreaterEqual(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).GreaterEqual(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.HiToLo(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).HiToLo(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.IfElse(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1), reg.DirectCallArg[q.Float64s](ctx, 2)))
}

func method_ptr_Float64s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).IfElse(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1), reg.DirectCallArg[q.Float64s](ctx, 2)))
}

func method_Float64s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Len(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Len(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Less(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Less(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.LessEqual(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).LessEqual(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Masked(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Float64s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Masked(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Float64s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Max(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Max(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Min(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Min(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Mul(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Mul(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.MulAdd(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1), reg.DirectCallArg[q.Float64s](ctx, 2)))
}

func method_ptr_Float64s_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).MulAdd(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1), reg.DirectCallArg[q.Float64s](ctx, 2)))
}

func method_Float64s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Neg(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Neg(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.NotEqual(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).NotEqual(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ReduceMax(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ReduceMax(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ReduceMin(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ReduceMin(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ReduceSum(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ReduceSum(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Round(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Round(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Sqrt(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Sqrt(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Store(ctx reg.DirectCallContext) {
	q.Float64s.Store(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_ptr_Float64s_Store(ctx reg.DirectCallContext) {
	(*q.Float64s).Store(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_Float64s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.StorePart(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_ptr_Float64s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).StorePart(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_Float64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.String(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).String(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Sub(reg.DirectCallArg[q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_ptr_Float64s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Sub(reg.DirectCallArg[*q.Float64s](ctx, 0), reg.DirectCallArg[q.Float64s](ctx, 1)))
}

func method_Float64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ToArch(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ToArch(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.ToBits(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).ToBits(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Float64s_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64s.Trunc(reg.DirectCallArg[q.Float64s](ctx, 0)))
}

func method_ptr_Float64s_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64s).Trunc(reg.DirectCallArg[*q.Float64s](ctx, 0)))
}

func method_Int16s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Abs(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Abs(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Add(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Add(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.AddSaturated(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).AddSaturated(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.And(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).And(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.AndNot(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).AndNot(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ConcatEven(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ConcatEven(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ConcatOdd(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ConcatOdd(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ConvertToUint16(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ConvertToUint16(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.DotProductPairs(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).DotProductPairs(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Equal(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Equal(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ExtendToInt32(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ExtendToInt32(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Greater(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Greater(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.GreaterEqual(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).GreaterEqual(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.HiToLo(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).HiToLo(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.IfElse(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1), reg.DirectCallArg[q.Int16s](ctx, 2)))
}

func method_ptr_Int16s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).IfElse(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1), reg.DirectCallArg[q.Int16s](ctx, 2)))
}

func method_Int16s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.InterleaveHi(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).InterleaveHi(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.InterleaveLo(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).InterleaveLo(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Len(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Len(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Less(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Less(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.LessEqual(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).LessEqual(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Masked(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_ptr_Int16s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Masked(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_Int16s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Max(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Max(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Min(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Min(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Mul(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Mul(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Neg(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Neg(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Not(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Not(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.NotEqual(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).NotEqual(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Or(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Or(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ReduceMax(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ReduceMax(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ReduceMin(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ReduceMin(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ReduceSum(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ReduceSum(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.SaturateToInt8(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).SaturateToInt8(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.SaturateToUint8(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).SaturateToUint8(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ShiftAllLeft(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ShiftAllLeft(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ShiftAllRight(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ShiftAllRight(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16s_Store(ctx reg.DirectCallContext) {
	q.Int16s.Store(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_ptr_Int16s_Store(ctx reg.DirectCallContext) {
	(*q.Int16s).Store(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_Int16s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.StorePart(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_ptr_Int16s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).StorePart(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_Int16s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.String(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).String(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Sub(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Sub(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.SubSaturated(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).SubSaturated(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int16s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ToArch(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ToArch(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ToBits(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ToBits(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.ToMask(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).ToMask(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.TruncToInt8(reg.DirectCallArg[q.Int16s](ctx, 0)))
}

func method_ptr_Int16s_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).TruncToInt8(reg.DirectCallArg[*q.Int16s](ctx, 0)))
}

func method_Int16s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16s.Xor(reg.DirectCallArg[q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_ptr_Int16s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16s).Xor(reg.DirectCallArg[*q.Int16s](ctx, 0), reg.DirectCallArg[q.Int16s](ctx, 1)))
}

func method_Int32s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Abs(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Abs(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Add(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Add(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.And(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).And(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.AndNot(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).AndNot(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ConcatEven(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ConcatEven(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ConcatOdd(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ConcatOdd(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ConvertToFloat32(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ConvertToFloat32(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ConvertToFloat64(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ConvertToFloat64(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ConvertToUint32(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ConvertToUint32(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Equal(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Equal(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ExtendToInt64(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ExtendToInt64(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Greater(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Greater(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.GreaterEqual(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).GreaterEqual(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.HiToLo(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).HiToLo(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.IfElse(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1), reg.DirectCallArg[q.Int32s](ctx, 2)))
}

func method_ptr_Int32s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).IfElse(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1), reg.DirectCallArg[q.Int32s](ctx, 2)))
}

func method_Int32s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.InterleaveHi(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).InterleaveHi(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.InterleaveLo(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).InterleaveLo(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Len(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Len(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Less(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Less(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.LessEqual(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).LessEqual(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Masked(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Int32s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Masked(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Int32s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Max(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Max(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Min(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Min(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Mul(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Mul(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Neg(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Neg(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Not(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Not(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.NotEqual(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).NotEqual(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Or(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Or(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ReduceMax(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ReduceMax(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ReduceMin(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ReduceMin(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ReduceSum(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ReduceSum(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.SaturateToInt16(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).SaturateToInt16(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.SaturateToUint16(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).SaturateToUint16(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ShiftAllLeft(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ShiftAllLeft(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ShiftAllRight(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ShiftAllRight(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32s_Store(ctx reg.DirectCallContext) {
	q.Int32s.Store(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_ptr_Int32s_Store(ctx reg.DirectCallContext) {
	(*q.Int32s).Store(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_Int32s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.StorePart(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_ptr_Int32s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).StorePart(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_Int32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.String(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).String(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Sub(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Sub(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ToArch(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ToArch(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ToBits(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ToBits(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.ToMask(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).ToMask(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.TruncToInt16(reg.DirectCallArg[q.Int32s](ctx, 0)))
}

func method_ptr_Int32s_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).TruncToInt16(reg.DirectCallArg[*q.Int32s](ctx, 0)))
}

func method_Int32s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32s.Xor(reg.DirectCallArg[q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_ptr_Int32s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32s).Xor(reg.DirectCallArg[*q.Int32s](ctx, 0), reg.DirectCallArg[q.Int32s](ctx, 1)))
}

func method_Int64s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Abs(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Abs(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Add(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Add(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.And(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).And(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.AndNot(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).AndNot(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ConcatEven(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ConcatEven(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ConcatOdd(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ConcatOdd(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ConvertToUint64(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ConvertToUint64(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Equal(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Equal(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Greater(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Greater(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.GreaterEqual(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).GreaterEqual(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.HiToLo(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).HiToLo(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.IfElse(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1), reg.DirectCallArg[q.Int64s](ctx, 2)))
}

func method_ptr_Int64s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).IfElse(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1), reg.DirectCallArg[q.Int64s](ctx, 2)))
}

func method_Int64s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.InterleaveHi(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).InterleaveHi(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.InterleaveLo(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).InterleaveLo(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Len(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Len(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Less(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Less(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.LessEqual(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).LessEqual(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Masked(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Int64s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Masked(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Int64s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Neg(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Neg(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Not(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Not(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.NotEqual(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).NotEqual(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Or(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Or(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ReduceMax(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ReduceMax(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ReduceMin(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ReduceMin(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.SaturateToInt32(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).SaturateToInt32(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.SaturateToUint32(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).SaturateToUint32(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ShiftAllLeft(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ShiftAllLeft(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ShiftAllRight(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ShiftAllRight(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64s_Store(ctx reg.DirectCallContext) {
	q.Int64s.Store(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_ptr_Int64s_Store(ctx reg.DirectCallContext) {
	(*q.Int64s).Store(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_Int64s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.StorePart(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_ptr_Int64s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).StorePart(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_Int64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.String(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).String(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Sub(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Sub(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ToArch(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ToArch(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ToBits(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ToBits(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.ToMask(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).ToMask(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.TruncToInt32(reg.DirectCallArg[q.Int64s](ctx, 0)))
}

func method_ptr_Int64s_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).TruncToInt32(reg.DirectCallArg[*q.Int64s](ctx, 0)))
}

func method_Int64s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64s.Xor(reg.DirectCallArg[q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_ptr_Int64s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64s).Xor(reg.DirectCallArg[*q.Int64s](ctx, 0), reg.DirectCallArg[q.Int64s](ctx, 1)))
}

func method_Int8s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Abs(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Abs(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Add(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Add(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.AddSaturated(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).AddSaturated(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.And(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).And(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.AndNot(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).AndNot(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ConcatEven(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ConcatEven(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ConcatOdd(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ConcatOdd(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ConvertToUint8(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ConvertToUint8(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Equal(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Equal(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ExtendToInt16(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ExtendToInt16(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Greater(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Greater(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.GreaterEqual(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).GreaterEqual(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.HiToLo(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).HiToLo(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.IfElse(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1), reg.DirectCallArg[q.Int8s](ctx, 2)))
}

func method_ptr_Int8s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).IfElse(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1), reg.DirectCallArg[q.Int8s](ctx, 2)))
}

func method_Int8s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.InterleaveHi(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).InterleaveHi(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.InterleaveLo(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).InterleaveLo(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Len(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Len(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Less(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Less(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.LessEqual(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).LessEqual(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.LookupOrZero(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Int8s_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).LookupOrZero(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Int8s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Masked(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_ptr_Int8s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Masked(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_Int8s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Max(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Max(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Min(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Min(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Mul(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Mul(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Neg(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Neg(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Not(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Not(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.NotEqual(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).NotEqual(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.OnesCount(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).OnesCount(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Or(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Or(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ReduceMax(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ReduceMax(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ReduceMin(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ReduceMin(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ReduceSum(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ReduceSum(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Store(ctx reg.DirectCallContext) {
	q.Int8s.Store(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_ptr_Int8s_Store(ctx reg.DirectCallContext) {
	(*q.Int8s).Store(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_Int8s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.StorePart(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_ptr_Int8s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).StorePart(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_Int8s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.String(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).String(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Sub(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Sub(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.SubSaturated(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).SubSaturated(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_Int8s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ToArch(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ToArch(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ToBits(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ToBits(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.ToMask(reg.DirectCallArg[q.Int8s](ctx, 0)))
}

func method_ptr_Int8s_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).ToMask(reg.DirectCallArg[*q.Int8s](ctx, 0)))
}

func method_Int8s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8s.Xor(reg.DirectCallArg[q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func method_ptr_Int8s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8s).Xor(reg.DirectCallArg[*q.Int8s](ctx, 0), reg.DirectCallArg[q.Int8s](ctx, 1)))
}

func func_LoadFloat32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32s(reg.DirectCallArg[[]float32](ctx, 0)))
}

func func_LoadFloat64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64s(reg.DirectCallArg[[]float64](ctx, 0)))
}

func func_LoadInt16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16s(reg.DirectCallArg[[]int16](ctx, 0)))
}

func func_LoadInt32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32s(reg.DirectCallArg[[]int32](ctx, 0)))
}

func func_LoadInt64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64s(reg.DirectCallArg[[]int64](ctx, 0)))
}

func func_LoadInt8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8s(reg.DirectCallArg[[]int8](ctx, 0)))
}

func func_LoadUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16s(reg.DirectCallArg[[]uint16](ctx, 0)))
}

func func_LoadUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32s(reg.DirectCallArg[[]uint32](ctx, 0)))
}

func func_LoadUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64s(reg.DirectCallArg[[]uint64](ctx, 0)))
}

func func_LoadUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8s(reg.DirectCallArg[[]uint8](ctx, 0)))
}

func method_Mask16s_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.All(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).All(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.And(reg.DirectCallArg[q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_ptr_Mask16s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).And(reg.DirectCallArg[*q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_Mask16s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.AndNot(reg.DirectCallArg[q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_ptr_Mask16s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).AndNot(reg.DirectCallArg[*q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_Mask16s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.Any(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).Any(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.None(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).None(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.Not(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).Not(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.Or(reg.DirectCallArg[q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_ptr_Mask16s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).Or(reg.DirectCallArg[*q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_Mask16s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.String(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).String(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.ToArch(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).ToArch(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_ToInt16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.ToInt16s(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_ToInt16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).ToInt16s(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.TrailingZeros(reg.DirectCallArg[q.Mask16s](ctx, 0)))
}

func method_ptr_Mask16s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).TrailingZeros(reg.DirectCallArg[*q.Mask16s](ctx, 0)))
}

func method_Mask16s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16s.Xor(reg.DirectCallArg[q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_ptr_Mask16s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16s).Xor(reg.DirectCallArg[*q.Mask16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_Mask32s_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.All(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).All(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.And(reg.DirectCallArg[q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Mask32s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).And(reg.DirectCallArg[*q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Mask32s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.AndNot(reg.DirectCallArg[q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Mask32s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).AndNot(reg.DirectCallArg[*q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Mask32s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.Any(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).Any(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.None(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).None(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.Not(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).Not(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.Or(reg.DirectCallArg[q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Mask32s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).Or(reg.DirectCallArg[*q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Mask32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.String(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).String(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.ToArch(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).ToArch(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_ToInt32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.ToInt32s(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_ToInt32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).ToInt32s(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.TrailingZeros(reg.DirectCallArg[q.Mask32s](ctx, 0)))
}

func method_ptr_Mask32s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).TrailingZeros(reg.DirectCallArg[*q.Mask32s](ctx, 0)))
}

func method_Mask32s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32s.Xor(reg.DirectCallArg[q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Mask32s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32s).Xor(reg.DirectCallArg[*q.Mask32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Mask64s_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.All(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).All(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.And(reg.DirectCallArg[q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Mask64s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).And(reg.DirectCallArg[*q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Mask64s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.AndNot(reg.DirectCallArg[q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Mask64s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).AndNot(reg.DirectCallArg[*q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Mask64s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.Any(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).Any(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.None(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).None(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.Not(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).Not(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.Or(reg.DirectCallArg[q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Mask64s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).Or(reg.DirectCallArg[*q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Mask64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.String(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).String(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.ToArch(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).ToArch(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_ToInt64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.ToInt64s(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_ToInt64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).ToInt64s(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.TrailingZeros(reg.DirectCallArg[q.Mask64s](ctx, 0)))
}

func method_ptr_Mask64s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).TrailingZeros(reg.DirectCallArg[*q.Mask64s](ctx, 0)))
}

func method_Mask64s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64s.Xor(reg.DirectCallArg[q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Mask64s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64s).Xor(reg.DirectCallArg[*q.Mask64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Mask8s_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.All(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).All(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.And(reg.DirectCallArg[q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_ptr_Mask8s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).And(reg.DirectCallArg[*q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_Mask8s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.AndNot(reg.DirectCallArg[q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_ptr_Mask8s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).AndNot(reg.DirectCallArg[*q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_Mask8s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.Any(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).Any(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.None(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).None(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.Not(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).Not(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.Or(reg.DirectCallArg[q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_ptr_Mask8s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).Or(reg.DirectCallArg[*q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_Mask8s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.String(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).String(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.ToArch(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).ToArch(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_ToInt8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.ToInt8s(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_ToInt8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).ToInt8s(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.TrailingZeros(reg.DirectCallArg[q.Mask8s](ctx, 0)))
}

func method_ptr_Mask8s_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).TrailingZeros(reg.DirectCallArg[*q.Mask8s](ctx, 0)))
}

func method_Mask8s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8s.Xor(reg.DirectCallArg[q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_ptr_Mask8s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8s).Xor(reg.DirectCallArg[*q.Mask8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_Uint16s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Add(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Add(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.AddSaturated(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).AddSaturated(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.And(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).And(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.AndNot(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).AndNot(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Average(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Average(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.BitsToInt16(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).BitsToInt16(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ConcatEven(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ConcatEven(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ConcatOdd(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ConcatOdd(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ConvertToInt16(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ConvertToInt16(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Equal(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Equal(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ExtendToUint32(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ExtendToUint32(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Greater(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Greater(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.GreaterEqual(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).GreaterEqual(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.HiToLo(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).HiToLo(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.IfElse(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1), reg.DirectCallArg[q.Uint16s](ctx, 2)))
}

func method_ptr_Uint16s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).IfElse(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1), reg.DirectCallArg[q.Uint16s](ctx, 2)))
}

func method_Uint16s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.InterleaveHi(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).InterleaveHi(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.InterleaveLo(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).InterleaveLo(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Len(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Len(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Less(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Less(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.LessEqual(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).LessEqual(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Masked(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_ptr_Uint16s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Masked(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Mask16s](ctx, 1)))
}

func method_Uint16s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Max(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Max(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Min(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Min(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Mul(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Mul(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Not(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Not(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.NotEqual(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).NotEqual(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Or(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Or(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ReduceMax(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ReduceMax(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ReduceMin(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ReduceMin(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ReduceSum(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ReduceSum(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ReshapeToUint32s(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ReshapeToUint32s(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ReshapeToUint64s(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ReshapeToUint64s(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ReshapeToUint8s(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ReshapeToUint8s(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.RotateAllLeft(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16s_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).RotateAllLeft(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16s_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.RotateAllRight(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16s_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).RotateAllRight(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16s_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.SaturateToUint8(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).SaturateToUint8(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ShiftAllLeft(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ShiftAllLeft(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ShiftAllRight(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ShiftAllRight(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16s_Store(ctx reg.DirectCallContext) {
	q.Uint16s.Store(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_ptr_Uint16s_Store(ctx reg.DirectCallContext) {
	(*q.Uint16s).Store(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_Uint16s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.StorePart(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_ptr_Uint16s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).StorePart(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_Uint16s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.String(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).String(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Sub(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Sub(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.SubSaturated(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).SubSaturated(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint16s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.ToArch(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).ToArch(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.TruncToUint8(reg.DirectCallArg[q.Uint16s](ctx, 0)))
}

func method_ptr_Uint16s_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).TruncToUint8(reg.DirectCallArg[*q.Uint16s](ctx, 0)))
}

func method_Uint16s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16s.Xor(reg.DirectCallArg[q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_ptr_Uint16s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16s).Xor(reg.DirectCallArg[*q.Uint16s](ctx, 0), reg.DirectCallArg[q.Uint16s](ctx, 1)))
}

func method_Uint32s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Add(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Add(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.And(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).And(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.AndNot(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).AndNot(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.BitsToFloat32(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).BitsToFloat32(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.BitsToInt32(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).BitsToInt32(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ConcatEven(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ConcatEven(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ConcatOdd(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ConcatOdd(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ConvertToInt32(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ConvertToInt32(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Equal(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Equal(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ExtendToUint64(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ExtendToUint64(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Greater(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Greater(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.GreaterEqual(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).GreaterEqual(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.HiToLo(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).HiToLo(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.IfElse(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1), reg.DirectCallArg[q.Uint32s](ctx, 2)))
}

func method_ptr_Uint32s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).IfElse(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1), reg.DirectCallArg[q.Uint32s](ctx, 2)))
}

func method_Uint32s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.InterleaveHi(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).InterleaveHi(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.InterleaveLo(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).InterleaveLo(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Len(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Len(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Less(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Less(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.LessEqual(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).LessEqual(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Masked(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_ptr_Uint32s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Masked(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Mask32s](ctx, 1)))
}

func method_Uint32s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Max(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Max(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Min(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Min(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Mul(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Mul(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Not(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Not(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.NotEqual(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).NotEqual(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Or(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Or(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ReduceMax(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ReduceMax(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ReduceMin(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ReduceMin(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ReduceSum(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ReduceSum(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ReshapeToUint16s(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ReshapeToUint16s(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ReshapeToUint64s(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ReshapeToUint64s(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ReshapeToUint8s(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ReshapeToUint8s(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.RotateAllLeft(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32s_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).RotateAllLeft(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32s_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.RotateAllRight(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32s_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).RotateAllRight(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32s_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.SaturateToUint16(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).SaturateToUint16(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ShiftAllLeft(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ShiftAllLeft(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ShiftAllRight(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ShiftAllRight(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32s_Store(ctx reg.DirectCallContext) {
	q.Uint32s.Store(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_ptr_Uint32s_Store(ctx reg.DirectCallContext) {
	(*q.Uint32s).Store(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_Uint32s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.StorePart(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_ptr_Uint32s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).StorePart(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_Uint32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.String(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).String(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Sub(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Sub(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.ToArch(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).ToArch(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.TruncToUint16(reg.DirectCallArg[q.Uint32s](ctx, 0)))
}

func method_ptr_Uint32s_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).TruncToUint16(reg.DirectCallArg[*q.Uint32s](ctx, 0)))
}

func method_Uint32s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32s.Xor(reg.DirectCallArg[q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_ptr_Uint32s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32s).Xor(reg.DirectCallArg[*q.Uint32s](ctx, 0), reg.DirectCallArg[q.Uint32s](ctx, 1)))
}

func method_Uint64s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Add(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Add(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.And(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).And(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.AndNot(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).AndNot(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.BitsToFloat64(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).BitsToFloat64(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.BitsToInt64(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).BitsToInt64(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.CarrylessMulEven(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).CarrylessMulEven(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.CarrylessMulEvenOdd(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).CarrylessMulEvenOdd(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.CarrylessMulOdd(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).CarrylessMulOdd(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.CarrylessMulOddEven(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).CarrylessMulOddEven(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ConcatEven(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ConcatEven(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ConcatOdd(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ConcatOdd(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ConvertToInt64(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ConvertToInt64(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Equal(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Equal(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Greater(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Greater(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.GreaterEqual(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).GreaterEqual(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.HiToLo(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).HiToLo(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.IfElse(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1), reg.DirectCallArg[q.Uint64s](ctx, 2)))
}

func method_ptr_Uint64s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).IfElse(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1), reg.DirectCallArg[q.Uint64s](ctx, 2)))
}

func method_Uint64s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.InterleaveHi(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).InterleaveHi(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.InterleaveLo(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).InterleaveLo(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Len(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Len(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Less(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Less(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.LessEqual(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).LessEqual(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Masked(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_ptr_Uint64s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Masked(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Mask64s](ctx, 1)))
}

func method_Uint64s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Not(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Not(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.NotEqual(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).NotEqual(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Or(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Or(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ReduceMax(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ReduceMax(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ReduceMin(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ReduceMin(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ReshapeToUint16s(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ReshapeToUint16s(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ReshapeToUint32s(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ReshapeToUint32s(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ReshapeToUint8s(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ReshapeToUint8s(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.RotateAllLeft(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64s_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).RotateAllLeft(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64s_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.RotateAllRight(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64s_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).RotateAllRight(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64s_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.SaturateToUint32(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).SaturateToUint32(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ShiftAllLeft(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64s_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ShiftAllLeft(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ShiftAllRight(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64s_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ShiftAllRight(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64s_Store(ctx reg.DirectCallContext) {
	q.Uint64s.Store(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_ptr_Uint64s_Store(ctx reg.DirectCallContext) {
	(*q.Uint64s).Store(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_Uint64s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.StorePart(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_ptr_Uint64s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).StorePart(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_Uint64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.String(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).String(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Sub(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Sub(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.ToArch(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).ToArch(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.TruncToUint32(reg.DirectCallArg[q.Uint64s](ctx, 0)))
}

func method_ptr_Uint64s_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).TruncToUint32(reg.DirectCallArg[*q.Uint64s](ctx, 0)))
}

func method_Uint64s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64s.Xor(reg.DirectCallArg[q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_ptr_Uint64s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64s).Xor(reg.DirectCallArg[*q.Uint64s](ctx, 0), reg.DirectCallArg[q.Uint64s](ctx, 1)))
}

func method_Uint8s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Add(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Add(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.AddSaturated(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).AddSaturated(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.And(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).And(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.AndNot(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).AndNot(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Average(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Average(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.BitsToInt8(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).BitsToInt8(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ConcatEven(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ConcatEven(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ConcatOdd(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ConcatOdd(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ConvertToInt8(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ConvertToInt8(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Equal(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Equal(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ExtendToUint16(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ExtendToUint16(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Greater(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Greater(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.GreaterEqual(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).GreaterEqual(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.HiToLo(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).HiToLo(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.IfElse(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1), reg.DirectCallArg[q.Uint8s](ctx, 2)))
}

func method_ptr_Uint8s_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).IfElse(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1), reg.DirectCallArg[q.Uint8s](ctx, 2)))
}

func method_Uint8s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.InterleaveHi(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).InterleaveHi(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.InterleaveLo(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).InterleaveLo(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Len(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Len(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Less(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Less(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.LessEqual(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).LessEqual(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.LookupOrZero(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).LookupOrZero(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Masked(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_ptr_Uint8s_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Masked(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Mask8s](ctx, 1)))
}

func method_Uint8s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Max(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Max(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Min(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Min(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Mul(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Mul(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Not(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Not(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.NotEqual(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).NotEqual(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.OnesCount(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).OnesCount(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Or(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Or(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ReduceMax(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ReduceMax(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ReduceMin(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ReduceMin(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ReduceSum(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ReduceSum(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ReshapeToUint16s(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ReshapeToUint16s(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ReshapeToUint32s(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ReshapeToUint32s(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ReshapeToUint64s(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ReshapeToUint64s(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Store(ctx reg.DirectCallContext) {
	q.Uint8s.Store(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_ptr_Uint8s_Store(ctx reg.DirectCallContext) {
	(*q.Uint8s).Store(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_Uint8s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.StorePart(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_ptr_Uint8s_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).StorePart(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_Uint8s_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.String(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).String(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Sub(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Sub(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.SubSaturated(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).SubSaturated(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_Uint8s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.ToArch(reg.DirectCallArg[q.Uint8s](ctx, 0)))
}

func method_ptr_Uint8s_ToArch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).ToArch(reg.DirectCallArg[*q.Uint8s](ctx, 0)))
}

func method_Uint8s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8s.Xor(reg.DirectCallArg[q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func method_ptr_Uint8s_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8s).Xor(reg.DirectCallArg[*q.Uint8s](ctx, 0), reg.DirectCallArg[q.Uint8s](ctx, 1)))
}

func func_VectorBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VectorBits())
}
