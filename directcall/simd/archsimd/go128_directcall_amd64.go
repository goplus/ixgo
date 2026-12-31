// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28 && amd64
// +build go1.28,amd64

package archsimd

import (
	q "simd/archsimd"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("simd/archsimd", map[string]reg.DirectCallAdapter{
		"(*ARM64Features).PMULL":                     method_ptr_ARM64Features_PMULL,
		"(*Float32x16).Abs":                          method_ptr_Float32x16_Abs,
		"(*Float32x16).Add":                          method_ptr_Float32x16_Add,
		"(*Float32x16).Ceil":                         method_ptr_Float32x16_Ceil,
		"(*Float32x16).Compress":                     method_ptr_Float32x16_Compress,
		"(*Float32x16).ConcatEven":                   method_ptr_Float32x16_ConcatEven,
		"(*Float32x16).ConcatLookupMod":              method_ptr_Float32x16_ConcatLookupMod,
		"(*Float32x16).ConcatOdd":                    method_ptr_Float32x16_ConcatOdd,
		"(*Float32x16).ConvertToFloat64":             method_ptr_Float32x16_ConvertToFloat64,
		"(*Float32x16).ConvertToInt32":               method_ptr_Float32x16_ConvertToInt32,
		"(*Float32x16).ConvertToInt64":               method_ptr_Float32x16_ConvertToInt64,
		"(*Float32x16).ConvertToUint32":              method_ptr_Float32x16_ConvertToUint32,
		"(*Float32x16).ConvertToUint64":              method_ptr_Float32x16_ConvertToUint64,
		"(*Float32x16).Div":                          method_ptr_Float32x16_Div,
		"(*Float32x16).Equal":                        method_ptr_Float32x16_Equal,
		"(*Float32x16).Expand":                       method_ptr_Float32x16_Expand,
		"(*Float32x16).Floor":                        method_ptr_Float32x16_Floor,
		"(*Float32x16).Greater":                      method_ptr_Float32x16_Greater,
		"(*Float32x16).GreaterEqual":                 method_ptr_Float32x16_GreaterEqual,
		"(*Float32x16).Hi":                           method_ptr_Float32x16_Hi,
		"(*Float32x16).HiToLo":                       method_ptr_Float32x16_HiToLo,
		"(*Float32x16).IfElse":                       method_ptr_Float32x16_IfElse,
		"(*Float32x16).InterleaveHi":                 method_ptr_Float32x16_InterleaveHi,
		"(*Float32x16).InterleaveLo":                 method_ptr_Float32x16_InterleaveLo,
		"(*Float32x16).IsNaN":                        method_ptr_Float32x16_IsNaN,
		"(*Float32x16).Len":                          method_ptr_Float32x16_Len,
		"(*Float32x16).Less":                         method_ptr_Float32x16_Less,
		"(*Float32x16).LessEqual":                    method_ptr_Float32x16_LessEqual,
		"(*Float32x16).Lo":                           method_ptr_Float32x16_Lo,
		"(*Float32x16).LookupMod":                    method_ptr_Float32x16_LookupMod,
		"(*Float32x16).Masked":                       method_ptr_Float32x16_Masked,
		"(*Float32x16).Max":                          method_ptr_Float32x16_Max,
		"(*Float32x16).Min":                          method_ptr_Float32x16_Min,
		"(*Float32x16).Mul":                          method_ptr_Float32x16_Mul,
		"(*Float32x16).MulAdd":                       method_ptr_Float32x16_MulAdd,
		"(*Float32x16).Neg":                          method_ptr_Float32x16_Neg,
		"(*Float32x16).NotEqual":                     method_ptr_Float32x16_NotEqual,
		"(*Float32x16).ReduceMax":                    method_ptr_Float32x16_ReduceMax,
		"(*Float32x16).ReduceMin":                    method_ptr_Float32x16_ReduceMin,
		"(*Float32x16).ReduceSum":                    method_ptr_Float32x16_ReduceSum,
		"(*Float32x16).Round":                        method_ptr_Float32x16_Round,
		"(*Float32x16).SetHi":                        method_ptr_Float32x16_SetHi,
		"(*Float32x16).SetLo":                        method_ptr_Float32x16_SetLo,
		"(*Float32x16).Sqrt":                         method_ptr_Float32x16_Sqrt,
		"(*Float32x16).Store":                        method_ptr_Float32x16_Store,
		"(*Float32x16).StoreArray":                   method_ptr_Float32x16_StoreArray,
		"(*Float32x16).StoreArrayMasked":             method_ptr_Float32x16_StoreArrayMasked,
		"(*Float32x16).StorePart":                    method_ptr_Float32x16_StorePart,
		"(*Float32x16).String":                       method_ptr_Float32x16_String,
		"(*Float32x16).Sub":                          method_ptr_Float32x16_Sub,
		"(*Float32x16).ToBits":                       method_ptr_Float32x16_ToBits,
		"(*Float32x16).Trunc":                        method_ptr_Float32x16_Trunc,
		"(*Float32x4).Abs":                           method_ptr_Float32x4_Abs,
		"(*Float32x4).Add":                           method_ptr_Float32x4_Add,
		"(*Float32x4).Ceil":                          method_ptr_Float32x4_Ceil,
		"(*Float32x4).Compress":                      method_ptr_Float32x4_Compress,
		"(*Float32x4).ConcatAddPairs":                method_ptr_Float32x4_ConcatAddPairs,
		"(*Float32x4).ConcatEven":                    method_ptr_Float32x4_ConcatEven,
		"(*Float32x4).ConcatLookupMod":               method_ptr_Float32x4_ConcatLookupMod,
		"(*Float32x4).ConcatOdd":                     method_ptr_Float32x4_ConcatOdd,
		"(*Float32x4).ConcatSubPairs":                method_ptr_Float32x4_ConcatSubPairs,
		"(*Float32x4).ConvertToFloat64":              method_ptr_Float32x4_ConvertToFloat64,
		"(*Float32x4).ConvertToInt32":                method_ptr_Float32x4_ConvertToInt32,
		"(*Float32x4).ConvertToInt64":                method_ptr_Float32x4_ConvertToInt64,
		"(*Float32x4).ConvertToUint32":               method_ptr_Float32x4_ConvertToUint32,
		"(*Float32x4).ConvertToUint64":               method_ptr_Float32x4_ConvertToUint64,
		"(*Float32x4).Div":                           method_ptr_Float32x4_Div,
		"(*Float32x4).Elem":                          method_ptr_Float32x4_Elem,
		"(*Float32x4).Enlarge":                       method_ptr_Float32x4_Enlarge,
		"(*Float32x4).Equal":                         method_ptr_Float32x4_Equal,
		"(*Float32x4).Expand":                        method_ptr_Float32x4_Expand,
		"(*Float32x4).Floor":                         method_ptr_Float32x4_Floor,
		"(*Float32x4).Greater":                       method_ptr_Float32x4_Greater,
		"(*Float32x4).GreaterEqual":                  method_ptr_Float32x4_GreaterEqual,
		"(*Float32x4).HiToLo":                        method_ptr_Float32x4_HiToLo,
		"(*Float32x4).IfElse":                        method_ptr_Float32x4_IfElse,
		"(*Float32x4).InterleaveHi":                  method_ptr_Float32x4_InterleaveHi,
		"(*Float32x4).InterleaveLo":                  method_ptr_Float32x4_InterleaveLo,
		"(*Float32x4).IsNaN":                         method_ptr_Float32x4_IsNaN,
		"(*Float32x4).Len":                           method_ptr_Float32x4_Len,
		"(*Float32x4).Less":                          method_ptr_Float32x4_Less,
		"(*Float32x4).LessEqual":                     method_ptr_Float32x4_LessEqual,
		"(*Float32x4).Masked":                        method_ptr_Float32x4_Masked,
		"(*Float32x4).Max":                           method_ptr_Float32x4_Max,
		"(*Float32x4).Min":                           method_ptr_Float32x4_Min,
		"(*Float32x4).Mul":                           method_ptr_Float32x4_Mul,
		"(*Float32x4).MulAdd":                        method_ptr_Float32x4_MulAdd,
		"(*Float32x4).Neg":                           method_ptr_Float32x4_Neg,
		"(*Float32x4).NotEqual":                      method_ptr_Float32x4_NotEqual,
		"(*Float32x4).ReduceMax":                     method_ptr_Float32x4_ReduceMax,
		"(*Float32x4).ReduceMin":                     method_ptr_Float32x4_ReduceMin,
		"(*Float32x4).ReduceSum":                     method_ptr_Float32x4_ReduceSum,
		"(*Float32x4).Round":                         method_ptr_Float32x4_Round,
		"(*Float32x4).SetElem":                       method_ptr_Float32x4_SetElem,
		"(*Float32x4).Sqrt":                          method_ptr_Float32x4_Sqrt,
		"(*Float32x4).Store":                         method_ptr_Float32x4_Store,
		"(*Float32x4).StoreArray":                    method_ptr_Float32x4_StoreArray,
		"(*Float32x4).StoreArrayMasked":              method_ptr_Float32x4_StoreArrayMasked,
		"(*Float32x4).StorePart":                     method_ptr_Float32x4_StorePart,
		"(*Float32x4).String":                        method_ptr_Float32x4_String,
		"(*Float32x4).Sub":                           method_ptr_Float32x4_Sub,
		"(*Float32x4).ToBits":                        method_ptr_Float32x4_ToBits,
		"(*Float32x4).Trunc":                         method_ptr_Float32x4_Trunc,
		"(*Float32x8).Abs":                           method_ptr_Float32x8_Abs,
		"(*Float32x8).Add":                           method_ptr_Float32x8_Add,
		"(*Float32x8).Ceil":                          method_ptr_Float32x8_Ceil,
		"(*Float32x8).Compress":                      method_ptr_Float32x8_Compress,
		"(*Float32x8).ConcatAddPairsGrouped":         method_ptr_Float32x8_ConcatAddPairsGrouped,
		"(*Float32x8).ConcatEven":                    method_ptr_Float32x8_ConcatEven,
		"(*Float32x8).ConcatLookupMod":               method_ptr_Float32x8_ConcatLookupMod,
		"(*Float32x8).ConcatOdd":                     method_ptr_Float32x8_ConcatOdd,
		"(*Float32x8).ConcatSubPairsGrouped":         method_ptr_Float32x8_ConcatSubPairsGrouped,
		"(*Float32x8).ConvertToFloat64":              method_ptr_Float32x8_ConvertToFloat64,
		"(*Float32x8).ConvertToInt32":                method_ptr_Float32x8_ConvertToInt32,
		"(*Float32x8).ConvertToInt64":                method_ptr_Float32x8_ConvertToInt64,
		"(*Float32x8).ConvertToUint32":               method_ptr_Float32x8_ConvertToUint32,
		"(*Float32x8).ConvertToUint64":               method_ptr_Float32x8_ConvertToUint64,
		"(*Float32x8).Div":                           method_ptr_Float32x8_Div,
		"(*Float32x8).Enlarge":                       method_ptr_Float32x8_Enlarge,
		"(*Float32x8).Equal":                         method_ptr_Float32x8_Equal,
		"(*Float32x8).Expand":                        method_ptr_Float32x8_Expand,
		"(*Float32x8).Floor":                         method_ptr_Float32x8_Floor,
		"(*Float32x8).Greater":                       method_ptr_Float32x8_Greater,
		"(*Float32x8).GreaterEqual":                  method_ptr_Float32x8_GreaterEqual,
		"(*Float32x8).Hi":                            method_ptr_Float32x8_Hi,
		"(*Float32x8).HiToLo":                        method_ptr_Float32x8_HiToLo,
		"(*Float32x8).IfElse":                        method_ptr_Float32x8_IfElse,
		"(*Float32x8).InterleaveHi":                  method_ptr_Float32x8_InterleaveHi,
		"(*Float32x8).InterleaveLo":                  method_ptr_Float32x8_InterleaveLo,
		"(*Float32x8).IsNaN":                         method_ptr_Float32x8_IsNaN,
		"(*Float32x8).Len":                           method_ptr_Float32x8_Len,
		"(*Float32x8).Less":                          method_ptr_Float32x8_Less,
		"(*Float32x8).LessEqual":                     method_ptr_Float32x8_LessEqual,
		"(*Float32x8).Lo":                            method_ptr_Float32x8_Lo,
		"(*Float32x8).LookupMod":                     method_ptr_Float32x8_LookupMod,
		"(*Float32x8).Masked":                        method_ptr_Float32x8_Masked,
		"(*Float32x8).Max":                           method_ptr_Float32x8_Max,
		"(*Float32x8).Min":                           method_ptr_Float32x8_Min,
		"(*Float32x8).Mul":                           method_ptr_Float32x8_Mul,
		"(*Float32x8).MulAdd":                        method_ptr_Float32x8_MulAdd,
		"(*Float32x8).Neg":                           method_ptr_Float32x8_Neg,
		"(*Float32x8).NotEqual":                      method_ptr_Float32x8_NotEqual,
		"(*Float32x8).ReduceMax":                     method_ptr_Float32x8_ReduceMax,
		"(*Float32x8).ReduceMin":                     method_ptr_Float32x8_ReduceMin,
		"(*Float32x8).ReduceSum":                     method_ptr_Float32x8_ReduceSum,
		"(*Float32x8).Round":                         method_ptr_Float32x8_Round,
		"(*Float32x8).SetHi":                         method_ptr_Float32x8_SetHi,
		"(*Float32x8).SetLo":                         method_ptr_Float32x8_SetLo,
		"(*Float32x8).Sqrt":                          method_ptr_Float32x8_Sqrt,
		"(*Float32x8).Store":                         method_ptr_Float32x8_Store,
		"(*Float32x8).StoreArray":                    method_ptr_Float32x8_StoreArray,
		"(*Float32x8).StoreArrayMasked":              method_ptr_Float32x8_StoreArrayMasked,
		"(*Float32x8).StorePart":                     method_ptr_Float32x8_StorePart,
		"(*Float32x8).String":                        method_ptr_Float32x8_String,
		"(*Float32x8).Sub":                           method_ptr_Float32x8_Sub,
		"(*Float32x8).ToBits":                        method_ptr_Float32x8_ToBits,
		"(*Float32x8).Trunc":                         method_ptr_Float32x8_Trunc,
		"(*Float64x2).Abs":                           method_ptr_Float64x2_Abs,
		"(*Float64x2).Add":                           method_ptr_Float64x2_Add,
		"(*Float64x2).Ceil":                          method_ptr_Float64x2_Ceil,
		"(*Float64x2).Compress":                      method_ptr_Float64x2_Compress,
		"(*Float64x2).ConcatAddPairs":                method_ptr_Float64x2_ConcatAddPairs,
		"(*Float64x2).ConcatEven":                    method_ptr_Float64x2_ConcatEven,
		"(*Float64x2).ConcatLookupMod":               method_ptr_Float64x2_ConcatLookupMod,
		"(*Float64x2).ConcatOdd":                     method_ptr_Float64x2_ConcatOdd,
		"(*Float64x2).ConcatSubPairs":                method_ptr_Float64x2_ConcatSubPairs,
		"(*Float64x2).ConvertToFloat32":              method_ptr_Float64x2_ConvertToFloat32,
		"(*Float64x2).ConvertToInt32":                method_ptr_Float64x2_ConvertToInt32,
		"(*Float64x2).ConvertToInt64":                method_ptr_Float64x2_ConvertToInt64,
		"(*Float64x2).ConvertToUint32":               method_ptr_Float64x2_ConvertToUint32,
		"(*Float64x2).ConvertToUint64":               method_ptr_Float64x2_ConvertToUint64,
		"(*Float64x2).Div":                           method_ptr_Float64x2_Div,
		"(*Float64x2).Elem":                          method_ptr_Float64x2_Elem,
		"(*Float64x2).Enlarge":                       method_ptr_Float64x2_Enlarge,
		"(*Float64x2).Equal":                         method_ptr_Float64x2_Equal,
		"(*Float64x2).Expand":                        method_ptr_Float64x2_Expand,
		"(*Float64x2).Floor":                         method_ptr_Float64x2_Floor,
		"(*Float64x2).Greater":                       method_ptr_Float64x2_Greater,
		"(*Float64x2).GreaterEqual":                  method_ptr_Float64x2_GreaterEqual,
		"(*Float64x2).HiToLo":                        method_ptr_Float64x2_HiToLo,
		"(*Float64x2).IfElse":                        method_ptr_Float64x2_IfElse,
		"(*Float64x2).InterleaveHi":                  method_ptr_Float64x2_InterleaveHi,
		"(*Float64x2).InterleaveLo":                  method_ptr_Float64x2_InterleaveLo,
		"(*Float64x2).IsNaN":                         method_ptr_Float64x2_IsNaN,
		"(*Float64x2).Len":                           method_ptr_Float64x2_Len,
		"(*Float64x2).Less":                          method_ptr_Float64x2_Less,
		"(*Float64x2).LessEqual":                     method_ptr_Float64x2_LessEqual,
		"(*Float64x2).Masked":                        method_ptr_Float64x2_Masked,
		"(*Float64x2).Max":                           method_ptr_Float64x2_Max,
		"(*Float64x2).Min":                           method_ptr_Float64x2_Min,
		"(*Float64x2).Mul":                           method_ptr_Float64x2_Mul,
		"(*Float64x2).MulAdd":                        method_ptr_Float64x2_MulAdd,
		"(*Float64x2).Neg":                           method_ptr_Float64x2_Neg,
		"(*Float64x2).NotEqual":                      method_ptr_Float64x2_NotEqual,
		"(*Float64x2).ReduceMax":                     method_ptr_Float64x2_ReduceMax,
		"(*Float64x2).ReduceMin":                     method_ptr_Float64x2_ReduceMin,
		"(*Float64x2).ReduceSum":                     method_ptr_Float64x2_ReduceSum,
		"(*Float64x2).Round":                         method_ptr_Float64x2_Round,
		"(*Float64x2).SetElem":                       method_ptr_Float64x2_SetElem,
		"(*Float64x2).Sqrt":                          method_ptr_Float64x2_Sqrt,
		"(*Float64x2).Store":                         method_ptr_Float64x2_Store,
		"(*Float64x2).StoreArray":                    method_ptr_Float64x2_StoreArray,
		"(*Float64x2).StoreArrayMasked":              method_ptr_Float64x2_StoreArrayMasked,
		"(*Float64x2).StorePart":                     method_ptr_Float64x2_StorePart,
		"(*Float64x2).String":                        method_ptr_Float64x2_String,
		"(*Float64x2).Sub":                           method_ptr_Float64x2_Sub,
		"(*Float64x2).ToBits":                        method_ptr_Float64x2_ToBits,
		"(*Float64x2).Trunc":                         method_ptr_Float64x2_Trunc,
		"(*Float64x4).Abs":                           method_ptr_Float64x4_Abs,
		"(*Float64x4).Add":                           method_ptr_Float64x4_Add,
		"(*Float64x4).Ceil":                          method_ptr_Float64x4_Ceil,
		"(*Float64x4).Compress":                      method_ptr_Float64x4_Compress,
		"(*Float64x4).ConcatAddPairsGrouped":         method_ptr_Float64x4_ConcatAddPairsGrouped,
		"(*Float64x4).ConcatEven":                    method_ptr_Float64x4_ConcatEven,
		"(*Float64x4).ConcatLookupMod":               method_ptr_Float64x4_ConcatLookupMod,
		"(*Float64x4).ConcatOdd":                     method_ptr_Float64x4_ConcatOdd,
		"(*Float64x4).ConcatSubPairsGrouped":         method_ptr_Float64x4_ConcatSubPairsGrouped,
		"(*Float64x4).ConvertToFloat32":              method_ptr_Float64x4_ConvertToFloat32,
		"(*Float64x4).ConvertToInt32":                method_ptr_Float64x4_ConvertToInt32,
		"(*Float64x4).ConvertToInt64":                method_ptr_Float64x4_ConvertToInt64,
		"(*Float64x4).ConvertToUint32":               method_ptr_Float64x4_ConvertToUint32,
		"(*Float64x4).ConvertToUint64":               method_ptr_Float64x4_ConvertToUint64,
		"(*Float64x4).Div":                           method_ptr_Float64x4_Div,
		"(*Float64x4).Enlarge":                       method_ptr_Float64x4_Enlarge,
		"(*Float64x4).Equal":                         method_ptr_Float64x4_Equal,
		"(*Float64x4).Expand":                        method_ptr_Float64x4_Expand,
		"(*Float64x4).Floor":                         method_ptr_Float64x4_Floor,
		"(*Float64x4).Greater":                       method_ptr_Float64x4_Greater,
		"(*Float64x4).GreaterEqual":                  method_ptr_Float64x4_GreaterEqual,
		"(*Float64x4).Hi":                            method_ptr_Float64x4_Hi,
		"(*Float64x4).HiToLo":                        method_ptr_Float64x4_HiToLo,
		"(*Float64x4).IfElse":                        method_ptr_Float64x4_IfElse,
		"(*Float64x4).InterleaveHi":                  method_ptr_Float64x4_InterleaveHi,
		"(*Float64x4).InterleaveLo":                  method_ptr_Float64x4_InterleaveLo,
		"(*Float64x4).IsNaN":                         method_ptr_Float64x4_IsNaN,
		"(*Float64x4).Len":                           method_ptr_Float64x4_Len,
		"(*Float64x4).Less":                          method_ptr_Float64x4_Less,
		"(*Float64x4).LessEqual":                     method_ptr_Float64x4_LessEqual,
		"(*Float64x4).Lo":                            method_ptr_Float64x4_Lo,
		"(*Float64x4).LookupMod":                     method_ptr_Float64x4_LookupMod,
		"(*Float64x4).Masked":                        method_ptr_Float64x4_Masked,
		"(*Float64x4).Max":                           method_ptr_Float64x4_Max,
		"(*Float64x4).Min":                           method_ptr_Float64x4_Min,
		"(*Float64x4).Mul":                           method_ptr_Float64x4_Mul,
		"(*Float64x4).MulAdd":                        method_ptr_Float64x4_MulAdd,
		"(*Float64x4).Neg":                           method_ptr_Float64x4_Neg,
		"(*Float64x4).NotEqual":                      method_ptr_Float64x4_NotEqual,
		"(*Float64x4).ReduceMax":                     method_ptr_Float64x4_ReduceMax,
		"(*Float64x4).ReduceMin":                     method_ptr_Float64x4_ReduceMin,
		"(*Float64x4).ReduceSum":                     method_ptr_Float64x4_ReduceSum,
		"(*Float64x4).Round":                         method_ptr_Float64x4_Round,
		"(*Float64x4).SetHi":                         method_ptr_Float64x4_SetHi,
		"(*Float64x4).SetLo":                         method_ptr_Float64x4_SetLo,
		"(*Float64x4).Sqrt":                          method_ptr_Float64x4_Sqrt,
		"(*Float64x4).Store":                         method_ptr_Float64x4_Store,
		"(*Float64x4).StoreArray":                    method_ptr_Float64x4_StoreArray,
		"(*Float64x4).StoreArrayMasked":              method_ptr_Float64x4_StoreArrayMasked,
		"(*Float64x4).StorePart":                     method_ptr_Float64x4_StorePart,
		"(*Float64x4).String":                        method_ptr_Float64x4_String,
		"(*Float64x4).Sub":                           method_ptr_Float64x4_Sub,
		"(*Float64x4).ToBits":                        method_ptr_Float64x4_ToBits,
		"(*Float64x4).Trunc":                         method_ptr_Float64x4_Trunc,
		"(*Float64x8).Abs":                           method_ptr_Float64x8_Abs,
		"(*Float64x8).Add":                           method_ptr_Float64x8_Add,
		"(*Float64x8).Ceil":                          method_ptr_Float64x8_Ceil,
		"(*Float64x8).Compress":                      method_ptr_Float64x8_Compress,
		"(*Float64x8).ConcatEven":                    method_ptr_Float64x8_ConcatEven,
		"(*Float64x8).ConcatLookupMod":               method_ptr_Float64x8_ConcatLookupMod,
		"(*Float64x8).ConcatOdd":                     method_ptr_Float64x8_ConcatOdd,
		"(*Float64x8).ConvertToFloat32":              method_ptr_Float64x8_ConvertToFloat32,
		"(*Float64x8).ConvertToInt32":                method_ptr_Float64x8_ConvertToInt32,
		"(*Float64x8).ConvertToInt64":                method_ptr_Float64x8_ConvertToInt64,
		"(*Float64x8).ConvertToUint32":               method_ptr_Float64x8_ConvertToUint32,
		"(*Float64x8).ConvertToUint64":               method_ptr_Float64x8_ConvertToUint64,
		"(*Float64x8).Div":                           method_ptr_Float64x8_Div,
		"(*Float64x8).Equal":                         method_ptr_Float64x8_Equal,
		"(*Float64x8).Expand":                        method_ptr_Float64x8_Expand,
		"(*Float64x8).Floor":                         method_ptr_Float64x8_Floor,
		"(*Float64x8).Greater":                       method_ptr_Float64x8_Greater,
		"(*Float64x8).GreaterEqual":                  method_ptr_Float64x8_GreaterEqual,
		"(*Float64x8).Hi":                            method_ptr_Float64x8_Hi,
		"(*Float64x8).HiToLo":                        method_ptr_Float64x8_HiToLo,
		"(*Float64x8).IfElse":                        method_ptr_Float64x8_IfElse,
		"(*Float64x8).InterleaveHi":                  method_ptr_Float64x8_InterleaveHi,
		"(*Float64x8).InterleaveLo":                  method_ptr_Float64x8_InterleaveLo,
		"(*Float64x8).IsNaN":                         method_ptr_Float64x8_IsNaN,
		"(*Float64x8).Len":                           method_ptr_Float64x8_Len,
		"(*Float64x8).Less":                          method_ptr_Float64x8_Less,
		"(*Float64x8).LessEqual":                     method_ptr_Float64x8_LessEqual,
		"(*Float64x8).Lo":                            method_ptr_Float64x8_Lo,
		"(*Float64x8).LookupMod":                     method_ptr_Float64x8_LookupMod,
		"(*Float64x8).Masked":                        method_ptr_Float64x8_Masked,
		"(*Float64x8).Max":                           method_ptr_Float64x8_Max,
		"(*Float64x8).Min":                           method_ptr_Float64x8_Min,
		"(*Float64x8).Mul":                           method_ptr_Float64x8_Mul,
		"(*Float64x8).MulAdd":                        method_ptr_Float64x8_MulAdd,
		"(*Float64x8).Neg":                           method_ptr_Float64x8_Neg,
		"(*Float64x8).NotEqual":                      method_ptr_Float64x8_NotEqual,
		"(*Float64x8).ReduceMax":                     method_ptr_Float64x8_ReduceMax,
		"(*Float64x8).ReduceMin":                     method_ptr_Float64x8_ReduceMin,
		"(*Float64x8).ReduceSum":                     method_ptr_Float64x8_ReduceSum,
		"(*Float64x8).Round":                         method_ptr_Float64x8_Round,
		"(*Float64x8).SetHi":                         method_ptr_Float64x8_SetHi,
		"(*Float64x8).SetLo":                         method_ptr_Float64x8_SetLo,
		"(*Float64x8).Sqrt":                          method_ptr_Float64x8_Sqrt,
		"(*Float64x8).Store":                         method_ptr_Float64x8_Store,
		"(*Float64x8).StoreArray":                    method_ptr_Float64x8_StoreArray,
		"(*Float64x8).StoreArrayMasked":              method_ptr_Float64x8_StoreArrayMasked,
		"(*Float64x8).StorePart":                     method_ptr_Float64x8_StorePart,
		"(*Float64x8).String":                        method_ptr_Float64x8_String,
		"(*Float64x8).Sub":                           method_ptr_Float64x8_Sub,
		"(*Float64x8).ToBits":                        method_ptr_Float64x8_ToBits,
		"(*Float64x8).Trunc":                         method_ptr_Float64x8_Trunc,
		"(*Int16x16).Abs":                            method_ptr_Int16x16_Abs,
		"(*Int16x16).Add":                            method_ptr_Int16x16_Add,
		"(*Int16x16).AddSaturated":                   method_ptr_Int16x16_AddSaturated,
		"(*Int16x16).And":                            method_ptr_Int16x16_And,
		"(*Int16x16).AndNot":                         method_ptr_Int16x16_AndNot,
		"(*Int16x16).Compress":                       method_ptr_Int16x16_Compress,
		"(*Int16x16).ConcatAddPairsGrouped":          method_ptr_Int16x16_ConcatAddPairsGrouped,
		"(*Int16x16).ConcatAddPairsSaturatedGrouped": method_ptr_Int16x16_ConcatAddPairsSaturatedGrouped,
		"(*Int16x16).ConcatEven":                     method_ptr_Int16x16_ConcatEven,
		"(*Int16x16).ConcatLookupMod":                method_ptr_Int16x16_ConcatLookupMod,
		"(*Int16x16).ConcatOdd":                      method_ptr_Int16x16_ConcatOdd,
		"(*Int16x16).ConcatSubPairsGrouped":          method_ptr_Int16x16_ConcatSubPairsGrouped,
		"(*Int16x16).ConcatSubPairsSaturatedGrouped": method_ptr_Int16x16_ConcatSubPairsSaturatedGrouped,
		"(*Int16x16).ConvertToUint16":                method_ptr_Int16x16_ConvertToUint16,
		"(*Int16x16).DotProductPairs":                method_ptr_Int16x16_DotProductPairs,
		"(*Int16x16).Enlarge":                        method_ptr_Int16x16_Enlarge,
		"(*Int16x16).Equal":                          method_ptr_Int16x16_Equal,
		"(*Int16x16).Expand":                         method_ptr_Int16x16_Expand,
		"(*Int16x16).ExtendToInt32":                  method_ptr_Int16x16_ExtendToInt32,
		"(*Int16x16).ExtendToInt64":                  method_ptr_Int16x16_ExtendToInt64,
		"(*Int16x16).Greater":                        method_ptr_Int16x16_Greater,
		"(*Int16x16).GreaterEqual":                   method_ptr_Int16x16_GreaterEqual,
		"(*Int16x16).Hi":                             method_ptr_Int16x16_Hi,
		"(*Int16x16).HiToLo":                         method_ptr_Int16x16_HiToLo,
		"(*Int16x16).IfElse":                         method_ptr_Int16x16_IfElse,
		"(*Int16x16).InterleaveHi":                   method_ptr_Int16x16_InterleaveHi,
		"(*Int16x16).InterleaveLo":                   method_ptr_Int16x16_InterleaveLo,
		"(*Int16x16).IsZero":                         method_ptr_Int16x16_IsZero,
		"(*Int16x16).Len":                            method_ptr_Int16x16_Len,
		"(*Int16x16).Less":                           method_ptr_Int16x16_Less,
		"(*Int16x16).LessEqual":                      method_ptr_Int16x16_LessEqual,
		"(*Int16x16).Lo":                             method_ptr_Int16x16_Lo,
		"(*Int16x16).LookupMod":                      method_ptr_Int16x16_LookupMod,
		"(*Int16x16).Masked":                         method_ptr_Int16x16_Masked,
		"(*Int16x16).Max":                            method_ptr_Int16x16_Max,
		"(*Int16x16).Min":                            method_ptr_Int16x16_Min,
		"(*Int16x16).Mul":                            method_ptr_Int16x16_Mul,
		"(*Int16x16).Neg":                            method_ptr_Int16x16_Neg,
		"(*Int16x16).Not":                            method_ptr_Int16x16_Not,
		"(*Int16x16).NotEqual":                       method_ptr_Int16x16_NotEqual,
		"(*Int16x16).OnesCount":                      method_ptr_Int16x16_OnesCount,
		"(*Int16x16).Or":                             method_ptr_Int16x16_Or,
		"(*Int16x16).ReduceMax":                      method_ptr_Int16x16_ReduceMax,
		"(*Int16x16).ReduceMin":                      method_ptr_Int16x16_ReduceMin,
		"(*Int16x16).ReduceSum":                      method_ptr_Int16x16_ReduceSum,
		"(*Int16x16).SaturateToInt8":                 method_ptr_Int16x16_SaturateToInt8,
		"(*Int16x16).SaturateToUint8":                method_ptr_Int16x16_SaturateToUint8,
		"(*Int16x16).SetHi":                          method_ptr_Int16x16_SetHi,
		"(*Int16x16).SetLo":                          method_ptr_Int16x16_SetLo,
		"(*Int16x16).ShiftAllLeft":                   method_ptr_Int16x16_ShiftAllLeft,
		"(*Int16x16).ShiftAllRight":                  method_ptr_Int16x16_ShiftAllRight,
		"(*Int16x16).ShiftLeft":                      method_ptr_Int16x16_ShiftLeft,
		"(*Int16x16).ShiftRight":                     method_ptr_Int16x16_ShiftRight,
		"(*Int16x16).Store":                          method_ptr_Int16x16_Store,
		"(*Int16x16).StoreArray":                     method_ptr_Int16x16_StoreArray,
		"(*Int16x16).StorePart":                      method_ptr_Int16x16_StorePart,
		"(*Int16x16).String":                         method_ptr_Int16x16_String,
		"(*Int16x16).Sub":                            method_ptr_Int16x16_Sub,
		"(*Int16x16).SubSaturated":                   method_ptr_Int16x16_SubSaturated,
		"(*Int16x16).ToBits":                         method_ptr_Int16x16_ToBits,
		"(*Int16x16).ToMask":                         method_ptr_Int16x16_ToMask,
		"(*Int16x16).TruncToInt8":                    method_ptr_Int16x16_TruncToInt8,
		"(*Int16x16).Xor":                            method_ptr_Int16x16_Xor,
		"(*Int16x32).Abs":                            method_ptr_Int16x32_Abs,
		"(*Int16x32).Add":                            method_ptr_Int16x32_Add,
		"(*Int16x32).AddSaturated":                   method_ptr_Int16x32_AddSaturated,
		"(*Int16x32).And":                            method_ptr_Int16x32_And,
		"(*Int16x32).AndNot":                         method_ptr_Int16x32_AndNot,
		"(*Int16x32).Compress":                       method_ptr_Int16x32_Compress,
		"(*Int16x32).ConcatEven":                     method_ptr_Int16x32_ConcatEven,
		"(*Int16x32).ConcatLookupMod":                method_ptr_Int16x32_ConcatLookupMod,
		"(*Int16x32).ConcatOdd":                      method_ptr_Int16x32_ConcatOdd,
		"(*Int16x32).ConvertToUint16":                method_ptr_Int16x32_ConvertToUint16,
		"(*Int16x32).DotProductPairs":                method_ptr_Int16x32_DotProductPairs,
		"(*Int16x32).Equal":                          method_ptr_Int16x32_Equal,
		"(*Int16x32).Expand":                         method_ptr_Int16x32_Expand,
		"(*Int16x32).ExtendToInt32":                  method_ptr_Int16x32_ExtendToInt32,
		"(*Int16x32).ExtendToInt64":                  method_ptr_Int16x32_ExtendToInt64,
		"(*Int16x32).Greater":                        method_ptr_Int16x32_Greater,
		"(*Int16x32).GreaterEqual":                   method_ptr_Int16x32_GreaterEqual,
		"(*Int16x32).Hi":                             method_ptr_Int16x32_Hi,
		"(*Int16x32).HiToLo":                         method_ptr_Int16x32_HiToLo,
		"(*Int16x32).IfElse":                         method_ptr_Int16x32_IfElse,
		"(*Int16x32).InterleaveHi":                   method_ptr_Int16x32_InterleaveHi,
		"(*Int16x32).InterleaveLo":                   method_ptr_Int16x32_InterleaveLo,
		"(*Int16x32).Len":                            method_ptr_Int16x32_Len,
		"(*Int16x32).Less":                           method_ptr_Int16x32_Less,
		"(*Int16x32).LessEqual":                      method_ptr_Int16x32_LessEqual,
		"(*Int16x32).Lo":                             method_ptr_Int16x32_Lo,
		"(*Int16x32).LookupMod":                      method_ptr_Int16x32_LookupMod,
		"(*Int16x32).Masked":                         method_ptr_Int16x32_Masked,
		"(*Int16x32).Max":                            method_ptr_Int16x32_Max,
		"(*Int16x32).Min":                            method_ptr_Int16x32_Min,
		"(*Int16x32).Mul":                            method_ptr_Int16x32_Mul,
		"(*Int16x32).Neg":                            method_ptr_Int16x32_Neg,
		"(*Int16x32).Not":                            method_ptr_Int16x32_Not,
		"(*Int16x32).NotEqual":                       method_ptr_Int16x32_NotEqual,
		"(*Int16x32).OnesCount":                      method_ptr_Int16x32_OnesCount,
		"(*Int16x32).Or":                             method_ptr_Int16x32_Or,
		"(*Int16x32).ReduceMax":                      method_ptr_Int16x32_ReduceMax,
		"(*Int16x32).ReduceMin":                      method_ptr_Int16x32_ReduceMin,
		"(*Int16x32).ReduceSum":                      method_ptr_Int16x32_ReduceSum,
		"(*Int16x32).SaturateToInt8":                 method_ptr_Int16x32_SaturateToInt8,
		"(*Int16x32).SaturateToUint8":                method_ptr_Int16x32_SaturateToUint8,
		"(*Int16x32).SetHi":                          method_ptr_Int16x32_SetHi,
		"(*Int16x32).SetLo":                          method_ptr_Int16x32_SetLo,
		"(*Int16x32).ShiftAllLeft":                   method_ptr_Int16x32_ShiftAllLeft,
		"(*Int16x32).ShiftAllRight":                  method_ptr_Int16x32_ShiftAllRight,
		"(*Int16x32).ShiftLeft":                      method_ptr_Int16x32_ShiftLeft,
		"(*Int16x32).ShiftRight":                     method_ptr_Int16x32_ShiftRight,
		"(*Int16x32).Store":                          method_ptr_Int16x32_Store,
		"(*Int16x32).StoreArray":                     method_ptr_Int16x32_StoreArray,
		"(*Int16x32).StoreArrayMasked":               method_ptr_Int16x32_StoreArrayMasked,
		"(*Int16x32).StorePart":                      method_ptr_Int16x32_StorePart,
		"(*Int16x32).String":                         method_ptr_Int16x32_String,
		"(*Int16x32).Sub":                            method_ptr_Int16x32_Sub,
		"(*Int16x32).SubSaturated":                   method_ptr_Int16x32_SubSaturated,
		"(*Int16x32).ToBits":                         method_ptr_Int16x32_ToBits,
		"(*Int16x32).ToMask":                         method_ptr_Int16x32_ToMask,
		"(*Int16x32).TruncToInt8":                    method_ptr_Int16x32_TruncToInt8,
		"(*Int16x32).Xor":                            method_ptr_Int16x32_Xor,
		"(*Int16x8).Abs":                             method_ptr_Int16x8_Abs,
		"(*Int16x8).Add":                             method_ptr_Int16x8_Add,
		"(*Int16x8).AddSaturated":                    method_ptr_Int16x8_AddSaturated,
		"(*Int16x8).And":                             method_ptr_Int16x8_And,
		"(*Int16x8).AndNot":                          method_ptr_Int16x8_AndNot,
		"(*Int16x8).Compress":                        method_ptr_Int16x8_Compress,
		"(*Int16x8).ConcatAddPairs":                  method_ptr_Int16x8_ConcatAddPairs,
		"(*Int16x8).ConcatAddPairsSaturated":         method_ptr_Int16x8_ConcatAddPairsSaturated,
		"(*Int16x8).ConcatEven":                      method_ptr_Int16x8_ConcatEven,
		"(*Int16x8).ConcatLookupMod":                 method_ptr_Int16x8_ConcatLookupMod,
		"(*Int16x8).ConcatOdd":                       method_ptr_Int16x8_ConcatOdd,
		"(*Int16x8).ConcatSubPairs":                  method_ptr_Int16x8_ConcatSubPairs,
		"(*Int16x8).ConcatSubPairsSaturated":         method_ptr_Int16x8_ConcatSubPairsSaturated,
		"(*Int16x8).ConvertToUint16":                 method_ptr_Int16x8_ConvertToUint16,
		"(*Int16x8).DotProductPairs":                 method_ptr_Int16x8_DotProductPairs,
		"(*Int16x8).Elem":                            method_ptr_Int16x8_Elem,
		"(*Int16x8).Enlarge":                         method_ptr_Int16x8_Enlarge,
		"(*Int16x8).Equal":                           method_ptr_Int16x8_Equal,
		"(*Int16x8).Expand":                          method_ptr_Int16x8_Expand,
		"(*Int16x8).ExtendToInt32":                   method_ptr_Int16x8_ExtendToInt32,
		"(*Int16x8).ExtendToInt64":                   method_ptr_Int16x8_ExtendToInt64,
		"(*Int16x8).Greater":                         method_ptr_Int16x8_Greater,
		"(*Int16x8).GreaterEqual":                    method_ptr_Int16x8_GreaterEqual,
		"(*Int16x8).HiToLo":                          method_ptr_Int16x8_HiToLo,
		"(*Int16x8).IfElse":                          method_ptr_Int16x8_IfElse,
		"(*Int16x8).InterleaveHi":                    method_ptr_Int16x8_InterleaveHi,
		"(*Int16x8).InterleaveLo":                    method_ptr_Int16x8_InterleaveLo,
		"(*Int16x8).IsZero":                          method_ptr_Int16x8_IsZero,
		"(*Int16x8).Len":                             method_ptr_Int16x8_Len,
		"(*Int16x8).Less":                            method_ptr_Int16x8_Less,
		"(*Int16x8).LessEqual":                       method_ptr_Int16x8_LessEqual,
		"(*Int16x8).LookupMod":                       method_ptr_Int16x8_LookupMod,
		"(*Int16x8).Masked":                          method_ptr_Int16x8_Masked,
		"(*Int16x8).Max":                             method_ptr_Int16x8_Max,
		"(*Int16x8).Min":                             method_ptr_Int16x8_Min,
		"(*Int16x8).Mul":                             method_ptr_Int16x8_Mul,
		"(*Int16x8).Neg":                             method_ptr_Int16x8_Neg,
		"(*Int16x8).Not":                             method_ptr_Int16x8_Not,
		"(*Int16x8).NotEqual":                        method_ptr_Int16x8_NotEqual,
		"(*Int16x8).OnesCount":                       method_ptr_Int16x8_OnesCount,
		"(*Int16x8).Or":                              method_ptr_Int16x8_Or,
		"(*Int16x8).ReduceMax":                       method_ptr_Int16x8_ReduceMax,
		"(*Int16x8).ReduceMin":                       method_ptr_Int16x8_ReduceMin,
		"(*Int16x8).ReduceSum":                       method_ptr_Int16x8_ReduceSum,
		"(*Int16x8).SaturateToInt8":                  method_ptr_Int16x8_SaturateToInt8,
		"(*Int16x8).SaturateToUint8":                 method_ptr_Int16x8_SaturateToUint8,
		"(*Int16x8).SetElem":                         method_ptr_Int16x8_SetElem,
		"(*Int16x8).ShiftAllLeft":                    method_ptr_Int16x8_ShiftAllLeft,
		"(*Int16x8).ShiftAllRight":                   method_ptr_Int16x8_ShiftAllRight,
		"(*Int16x8).ShiftLeft":                       method_ptr_Int16x8_ShiftLeft,
		"(*Int16x8).ShiftRight":                      method_ptr_Int16x8_ShiftRight,
		"(*Int16x8).Store":                           method_ptr_Int16x8_Store,
		"(*Int16x8).StoreArray":                      method_ptr_Int16x8_StoreArray,
		"(*Int16x8).StorePart":                       method_ptr_Int16x8_StorePart,
		"(*Int16x8).String":                          method_ptr_Int16x8_String,
		"(*Int16x8).Sub":                             method_ptr_Int16x8_Sub,
		"(*Int16x8).SubSaturated":                    method_ptr_Int16x8_SubSaturated,
		"(*Int16x8).ToBits":                          method_ptr_Int16x8_ToBits,
		"(*Int16x8).ToMask":                          method_ptr_Int16x8_ToMask,
		"(*Int16x8).TruncToInt8":                     method_ptr_Int16x8_TruncToInt8,
		"(*Int16x8).Xor":                             method_ptr_Int16x8_Xor,
		"(*Int32x16).Abs":                            method_ptr_Int32x16_Abs,
		"(*Int32x16).Add":                            method_ptr_Int32x16_Add,
		"(*Int32x16).And":                            method_ptr_Int32x16_And,
		"(*Int32x16).AndNot":                         method_ptr_Int32x16_AndNot,
		"(*Int32x16).Compress":                       method_ptr_Int32x16_Compress,
		"(*Int32x16).ConcatEven":                     method_ptr_Int32x16_ConcatEven,
		"(*Int32x16).ConcatLookupMod":                method_ptr_Int32x16_ConcatLookupMod,
		"(*Int32x16).ConcatOdd":                      method_ptr_Int32x16_ConcatOdd,
		"(*Int32x16).ConcatSaturateToInt16Grouped":   method_ptr_Int32x16_ConcatSaturateToInt16Grouped,
		"(*Int32x16).ConcatSaturateToUint16Grouped":  method_ptr_Int32x16_ConcatSaturateToUint16Grouped,
		"(*Int32x16).ConvertToFloat32":               method_ptr_Int32x16_ConvertToFloat32,
		"(*Int32x16).ConvertToFloat64":               method_ptr_Int32x16_ConvertToFloat64,
		"(*Int32x16).ConvertToUint32":                method_ptr_Int32x16_ConvertToUint32,
		"(*Int32x16).Equal":                          method_ptr_Int32x16_Equal,
		"(*Int32x16).Expand":                         method_ptr_Int32x16_Expand,
		"(*Int32x16).ExtendToInt64":                  method_ptr_Int32x16_ExtendToInt64,
		"(*Int32x16).Greater":                        method_ptr_Int32x16_Greater,
		"(*Int32x16).GreaterEqual":                   method_ptr_Int32x16_GreaterEqual,
		"(*Int32x16).Hi":                             method_ptr_Int32x16_Hi,
		"(*Int32x16).HiToLo":                         method_ptr_Int32x16_HiToLo,
		"(*Int32x16).IfElse":                         method_ptr_Int32x16_IfElse,
		"(*Int32x16).InterleaveHi":                   method_ptr_Int32x16_InterleaveHi,
		"(*Int32x16).InterleaveLo":                   method_ptr_Int32x16_InterleaveLo,
		"(*Int32x16).LeadingZeros":                   method_ptr_Int32x16_LeadingZeros,
		"(*Int32x16).Len":                            method_ptr_Int32x16_Len,
		"(*Int32x16).Less":                           method_ptr_Int32x16_Less,
		"(*Int32x16).LessEqual":                      method_ptr_Int32x16_LessEqual,
		"(*Int32x16).Lo":                             method_ptr_Int32x16_Lo,
		"(*Int32x16).LookupMod":                      method_ptr_Int32x16_LookupMod,
		"(*Int32x16).Masked":                         method_ptr_Int32x16_Masked,
		"(*Int32x16).Max":                            method_ptr_Int32x16_Max,
		"(*Int32x16).Min":                            method_ptr_Int32x16_Min,
		"(*Int32x16).Mul":                            method_ptr_Int32x16_Mul,
		"(*Int32x16).Neg":                            method_ptr_Int32x16_Neg,
		"(*Int32x16).Not":                            method_ptr_Int32x16_Not,
		"(*Int32x16).NotEqual":                       method_ptr_Int32x16_NotEqual,
		"(*Int32x16).OnesCount":                      method_ptr_Int32x16_OnesCount,
		"(*Int32x16).Or":                             method_ptr_Int32x16_Or,
		"(*Int32x16).ReduceMax":                      method_ptr_Int32x16_ReduceMax,
		"(*Int32x16).ReduceMin":                      method_ptr_Int32x16_ReduceMin,
		"(*Int32x16).ReduceSum":                      method_ptr_Int32x16_ReduceSum,
		"(*Int32x16).SaturateToInt16":                method_ptr_Int32x16_SaturateToInt16,
		"(*Int32x16).SaturateToInt8":                 method_ptr_Int32x16_SaturateToInt8,
		"(*Int32x16).SaturateToUint16":               method_ptr_Int32x16_SaturateToUint16,
		"(*Int32x16).SaturateToUint8":                method_ptr_Int32x16_SaturateToUint8,
		"(*Int32x16).SetHi":                          method_ptr_Int32x16_SetHi,
		"(*Int32x16).SetLo":                          method_ptr_Int32x16_SetLo,
		"(*Int32x16).ShiftAllLeft":                   method_ptr_Int32x16_ShiftAllLeft,
		"(*Int32x16).ShiftAllRight":                  method_ptr_Int32x16_ShiftAllRight,
		"(*Int32x16).ShiftLeft":                      method_ptr_Int32x16_ShiftLeft,
		"(*Int32x16).ShiftRight":                     method_ptr_Int32x16_ShiftRight,
		"(*Int32x16).Store":                          method_ptr_Int32x16_Store,
		"(*Int32x16).StoreArray":                     method_ptr_Int32x16_StoreArray,
		"(*Int32x16).StoreArrayMasked":               method_ptr_Int32x16_StoreArrayMasked,
		"(*Int32x16).StorePart":                      method_ptr_Int32x16_StorePart,
		"(*Int32x16).String":                         method_ptr_Int32x16_String,
		"(*Int32x16).Sub":                            method_ptr_Int32x16_Sub,
		"(*Int32x16).ToBits":                         method_ptr_Int32x16_ToBits,
		"(*Int32x16).ToMask":                         method_ptr_Int32x16_ToMask,
		"(*Int32x16).TruncToInt16":                   method_ptr_Int32x16_TruncToInt16,
		"(*Int32x16).TruncToInt8":                    method_ptr_Int32x16_TruncToInt8,
		"(*Int32x16).Xor":                            method_ptr_Int32x16_Xor,
		"(*Int32x4).Abs":                             method_ptr_Int32x4_Abs,
		"(*Int32x4).Add":                             method_ptr_Int32x4_Add,
		"(*Int32x4).And":                             method_ptr_Int32x4_And,
		"(*Int32x4).AndNot":                          method_ptr_Int32x4_AndNot,
		"(*Int32x4).Compress":                        method_ptr_Int32x4_Compress,
		"(*Int32x4).ConcatAddPairs":                  method_ptr_Int32x4_ConcatAddPairs,
		"(*Int32x4).ConcatEven":                      method_ptr_Int32x4_ConcatEven,
		"(*Int32x4).ConcatLookupMod":                 method_ptr_Int32x4_ConcatLookupMod,
		"(*Int32x4).ConcatOdd":                       method_ptr_Int32x4_ConcatOdd,
		"(*Int32x4).ConcatSaturateToInt16":           method_ptr_Int32x4_ConcatSaturateToInt16,
		"(*Int32x4).ConcatSaturateToUint16":          method_ptr_Int32x4_ConcatSaturateToUint16,
		"(*Int32x4).ConcatSubPairs":                  method_ptr_Int32x4_ConcatSubPairs,
		"(*Int32x4).ConvertToFloat32":                method_ptr_Int32x4_ConvertToFloat32,
		"(*Int32x4).ConvertToFloat64":                method_ptr_Int32x4_ConvertToFloat64,
		"(*Int32x4).ConvertToUint32":                 method_ptr_Int32x4_ConvertToUint32,
		"(*Int32x4).Elem":                            method_ptr_Int32x4_Elem,
		"(*Int32x4).Enlarge":                         method_ptr_Int32x4_Enlarge,
		"(*Int32x4).Equal":                           method_ptr_Int32x4_Equal,
		"(*Int32x4).Expand":                          method_ptr_Int32x4_Expand,
		"(*Int32x4).ExtendToInt64":                   method_ptr_Int32x4_ExtendToInt64,
		"(*Int32x4).Greater":                         method_ptr_Int32x4_Greater,
		"(*Int32x4).GreaterEqual":                    method_ptr_Int32x4_GreaterEqual,
		"(*Int32x4).HiToLo":                          method_ptr_Int32x4_HiToLo,
		"(*Int32x4).IfElse":                          method_ptr_Int32x4_IfElse,
		"(*Int32x4).InterleaveHi":                    method_ptr_Int32x4_InterleaveHi,
		"(*Int32x4).InterleaveLo":                    method_ptr_Int32x4_InterleaveLo,
		"(*Int32x4).IsZero":                          method_ptr_Int32x4_IsZero,
		"(*Int32x4).LeadingZeros":                    method_ptr_Int32x4_LeadingZeros,
		"(*Int32x4).Len":                             method_ptr_Int32x4_Len,
		"(*Int32x4).Less":                            method_ptr_Int32x4_Less,
		"(*Int32x4).LessEqual":                       method_ptr_Int32x4_LessEqual,
		"(*Int32x4).Masked":                          method_ptr_Int32x4_Masked,
		"(*Int32x4).Max":                             method_ptr_Int32x4_Max,
		"(*Int32x4).Min":                             method_ptr_Int32x4_Min,
		"(*Int32x4).Mul":                             method_ptr_Int32x4_Mul,
		"(*Int32x4).Neg":                             method_ptr_Int32x4_Neg,
		"(*Int32x4).Not":                             method_ptr_Int32x4_Not,
		"(*Int32x4).NotEqual":                        method_ptr_Int32x4_NotEqual,
		"(*Int32x4).OnesCount":                       method_ptr_Int32x4_OnesCount,
		"(*Int32x4).Or":                              method_ptr_Int32x4_Or,
		"(*Int32x4).ReduceMax":                       method_ptr_Int32x4_ReduceMax,
		"(*Int32x4).ReduceMin":                       method_ptr_Int32x4_ReduceMin,
		"(*Int32x4).ReduceSum":                       method_ptr_Int32x4_ReduceSum,
		"(*Int32x4).SaturateToInt16":                 method_ptr_Int32x4_SaturateToInt16,
		"(*Int32x4).SaturateToInt8":                  method_ptr_Int32x4_SaturateToInt8,
		"(*Int32x4).SaturateToUint16":                method_ptr_Int32x4_SaturateToUint16,
		"(*Int32x4).SaturateToUint8":                 method_ptr_Int32x4_SaturateToUint8,
		"(*Int32x4).SetElem":                         method_ptr_Int32x4_SetElem,
		"(*Int32x4).ShiftAllLeft":                    method_ptr_Int32x4_ShiftAllLeft,
		"(*Int32x4).ShiftAllRight":                   method_ptr_Int32x4_ShiftAllRight,
		"(*Int32x4).ShiftLeft":                       method_ptr_Int32x4_ShiftLeft,
		"(*Int32x4).ShiftRight":                      method_ptr_Int32x4_ShiftRight,
		"(*Int32x4).Store":                           method_ptr_Int32x4_Store,
		"(*Int32x4).StoreArray":                      method_ptr_Int32x4_StoreArray,
		"(*Int32x4).StoreArrayMasked":                method_ptr_Int32x4_StoreArrayMasked,
		"(*Int32x4).StorePart":                       method_ptr_Int32x4_StorePart,
		"(*Int32x4).String":                          method_ptr_Int32x4_String,
		"(*Int32x4).Sub":                             method_ptr_Int32x4_Sub,
		"(*Int32x4).ToBits":                          method_ptr_Int32x4_ToBits,
		"(*Int32x4).ToMask":                          method_ptr_Int32x4_ToMask,
		"(*Int32x4).TruncToInt16":                    method_ptr_Int32x4_TruncToInt16,
		"(*Int32x4).TruncToInt8":                     method_ptr_Int32x4_TruncToInt8,
		"(*Int32x4).Xor":                             method_ptr_Int32x4_Xor,
		"(*Int32x8).Abs":                             method_ptr_Int32x8_Abs,
		"(*Int32x8).Add":                             method_ptr_Int32x8_Add,
		"(*Int32x8).And":                             method_ptr_Int32x8_And,
		"(*Int32x8).AndNot":                          method_ptr_Int32x8_AndNot,
		"(*Int32x8).Compress":                        method_ptr_Int32x8_Compress,
		"(*Int32x8).ConcatAddPairsGrouped":           method_ptr_Int32x8_ConcatAddPairsGrouped,
		"(*Int32x8).ConcatEven":                      method_ptr_Int32x8_ConcatEven,
		"(*Int32x8).ConcatLookupMod":                 method_ptr_Int32x8_ConcatLookupMod,
		"(*Int32x8).ConcatOdd":                       method_ptr_Int32x8_ConcatOdd,
		"(*Int32x8).ConcatSaturateToInt16Grouped":    method_ptr_Int32x8_ConcatSaturateToInt16Grouped,
		"(*Int32x8).ConcatSaturateToUint16Grouped":   method_ptr_Int32x8_ConcatSaturateToUint16Grouped,
		"(*Int32x8).ConcatSubPairsGrouped":           method_ptr_Int32x8_ConcatSubPairsGrouped,
		"(*Int32x8).ConvertToFloat32":                method_ptr_Int32x8_ConvertToFloat32,
		"(*Int32x8).ConvertToFloat64":                method_ptr_Int32x8_ConvertToFloat64,
		"(*Int32x8).ConvertToUint32":                 method_ptr_Int32x8_ConvertToUint32,
		"(*Int32x8).Enlarge":                         method_ptr_Int32x8_Enlarge,
		"(*Int32x8).Equal":                           method_ptr_Int32x8_Equal,
		"(*Int32x8).Expand":                          method_ptr_Int32x8_Expand,
		"(*Int32x8).ExtendToInt64":                   method_ptr_Int32x8_ExtendToInt64,
		"(*Int32x8).Greater":                         method_ptr_Int32x8_Greater,
		"(*Int32x8).GreaterEqual":                    method_ptr_Int32x8_GreaterEqual,
		"(*Int32x8).Hi":                              method_ptr_Int32x8_Hi,
		"(*Int32x8).HiToLo":                          method_ptr_Int32x8_HiToLo,
		"(*Int32x8).IfElse":                          method_ptr_Int32x8_IfElse,
		"(*Int32x8).InterleaveHi":                    method_ptr_Int32x8_InterleaveHi,
		"(*Int32x8).InterleaveLo":                    method_ptr_Int32x8_InterleaveLo,
		"(*Int32x8).IsZero":                          method_ptr_Int32x8_IsZero,
		"(*Int32x8).LeadingZeros":                    method_ptr_Int32x8_LeadingZeros,
		"(*Int32x8).Len":                             method_ptr_Int32x8_Len,
		"(*Int32x8).Less":                            method_ptr_Int32x8_Less,
		"(*Int32x8).LessEqual":                       method_ptr_Int32x8_LessEqual,
		"(*Int32x8).Lo":                              method_ptr_Int32x8_Lo,
		"(*Int32x8).LookupMod":                       method_ptr_Int32x8_LookupMod,
		"(*Int32x8).Masked":                          method_ptr_Int32x8_Masked,
		"(*Int32x8).Max":                             method_ptr_Int32x8_Max,
		"(*Int32x8).Min":                             method_ptr_Int32x8_Min,
		"(*Int32x8).Mul":                             method_ptr_Int32x8_Mul,
		"(*Int32x8).Neg":                             method_ptr_Int32x8_Neg,
		"(*Int32x8).Not":                             method_ptr_Int32x8_Not,
		"(*Int32x8).NotEqual":                        method_ptr_Int32x8_NotEqual,
		"(*Int32x8).OnesCount":                       method_ptr_Int32x8_OnesCount,
		"(*Int32x8).Or":                              method_ptr_Int32x8_Or,
		"(*Int32x8).ReduceMax":                       method_ptr_Int32x8_ReduceMax,
		"(*Int32x8).ReduceMin":                       method_ptr_Int32x8_ReduceMin,
		"(*Int32x8).ReduceSum":                       method_ptr_Int32x8_ReduceSum,
		"(*Int32x8).SaturateToInt16":                 method_ptr_Int32x8_SaturateToInt16,
		"(*Int32x8).SaturateToInt8":                  method_ptr_Int32x8_SaturateToInt8,
		"(*Int32x8).SaturateToUint16":                method_ptr_Int32x8_SaturateToUint16,
		"(*Int32x8).SaturateToUint8":                 method_ptr_Int32x8_SaturateToUint8,
		"(*Int32x8).SetHi":                           method_ptr_Int32x8_SetHi,
		"(*Int32x8).SetLo":                           method_ptr_Int32x8_SetLo,
		"(*Int32x8).ShiftAllLeft":                    method_ptr_Int32x8_ShiftAllLeft,
		"(*Int32x8).ShiftAllRight":                   method_ptr_Int32x8_ShiftAllRight,
		"(*Int32x8).ShiftLeft":                       method_ptr_Int32x8_ShiftLeft,
		"(*Int32x8).ShiftRight":                      method_ptr_Int32x8_ShiftRight,
		"(*Int32x8).Store":                           method_ptr_Int32x8_Store,
		"(*Int32x8).StoreArray":                      method_ptr_Int32x8_StoreArray,
		"(*Int32x8).StoreArrayMasked":                method_ptr_Int32x8_StoreArrayMasked,
		"(*Int32x8).StorePart":                       method_ptr_Int32x8_StorePart,
		"(*Int32x8).String":                          method_ptr_Int32x8_String,
		"(*Int32x8).Sub":                             method_ptr_Int32x8_Sub,
		"(*Int32x8).ToBits":                          method_ptr_Int32x8_ToBits,
		"(*Int32x8).ToMask":                          method_ptr_Int32x8_ToMask,
		"(*Int32x8).TruncToInt16":                    method_ptr_Int32x8_TruncToInt16,
		"(*Int32x8).TruncToInt8":                     method_ptr_Int32x8_TruncToInt8,
		"(*Int32x8).Xor":                             method_ptr_Int32x8_Xor,
		"(*Int64x2).Abs":                             method_ptr_Int64x2_Abs,
		"(*Int64x2).Add":                             method_ptr_Int64x2_Add,
		"(*Int64x2).And":                             method_ptr_Int64x2_And,
		"(*Int64x2).AndNot":                          method_ptr_Int64x2_AndNot,
		"(*Int64x2).Compress":                        method_ptr_Int64x2_Compress,
		"(*Int64x2).ConcatEven":                      method_ptr_Int64x2_ConcatEven,
		"(*Int64x2).ConcatLookupMod":                 method_ptr_Int64x2_ConcatLookupMod,
		"(*Int64x2).ConcatOdd":                       method_ptr_Int64x2_ConcatOdd,
		"(*Int64x2).ConvertToFloat32":                method_ptr_Int64x2_ConvertToFloat32,
		"(*Int64x2).ConvertToFloat64":                method_ptr_Int64x2_ConvertToFloat64,
		"(*Int64x2).ConvertToUint64":                 method_ptr_Int64x2_ConvertToUint64,
		"(*Int64x2).Elem":                            method_ptr_Int64x2_Elem,
		"(*Int64x2).Enlarge":                         method_ptr_Int64x2_Enlarge,
		"(*Int64x2).Equal":                           method_ptr_Int64x2_Equal,
		"(*Int64x2).Expand":                          method_ptr_Int64x2_Expand,
		"(*Int64x2).Greater":                         method_ptr_Int64x2_Greater,
		"(*Int64x2).GreaterEqual":                    method_ptr_Int64x2_GreaterEqual,
		"(*Int64x2).HiToLo":                          method_ptr_Int64x2_HiToLo,
		"(*Int64x2).IfElse":                          method_ptr_Int64x2_IfElse,
		"(*Int64x2).InterleaveHi":                    method_ptr_Int64x2_InterleaveHi,
		"(*Int64x2).InterleaveLo":                    method_ptr_Int64x2_InterleaveLo,
		"(*Int64x2).IsZero":                          method_ptr_Int64x2_IsZero,
		"(*Int64x2).LeadingZeros":                    method_ptr_Int64x2_LeadingZeros,
		"(*Int64x2).Len":                             method_ptr_Int64x2_Len,
		"(*Int64x2).Less":                            method_ptr_Int64x2_Less,
		"(*Int64x2).LessEqual":                       method_ptr_Int64x2_LessEqual,
		"(*Int64x2).Masked":                          method_ptr_Int64x2_Masked,
		"(*Int64x2).Max":                             method_ptr_Int64x2_Max,
		"(*Int64x2).Min":                             method_ptr_Int64x2_Min,
		"(*Int64x2).Mul":                             method_ptr_Int64x2_Mul,
		"(*Int64x2).Neg":                             method_ptr_Int64x2_Neg,
		"(*Int64x2).Not":                             method_ptr_Int64x2_Not,
		"(*Int64x2).NotEqual":                        method_ptr_Int64x2_NotEqual,
		"(*Int64x2).OnesCount":                       method_ptr_Int64x2_OnesCount,
		"(*Int64x2).Or":                              method_ptr_Int64x2_Or,
		"(*Int64x2).ReduceMax":                       method_ptr_Int64x2_ReduceMax,
		"(*Int64x2).ReduceMin":                       method_ptr_Int64x2_ReduceMin,
		"(*Int64x2).SaturateToInt16":                 method_ptr_Int64x2_SaturateToInt16,
		"(*Int64x2).SaturateToInt32":                 method_ptr_Int64x2_SaturateToInt32,
		"(*Int64x2).SaturateToInt8":                  method_ptr_Int64x2_SaturateToInt8,
		"(*Int64x2).SaturateToUint16":                method_ptr_Int64x2_SaturateToUint16,
		"(*Int64x2).SaturateToUint32":                method_ptr_Int64x2_SaturateToUint32,
		"(*Int64x2).SaturateToUint8":                 method_ptr_Int64x2_SaturateToUint8,
		"(*Int64x2).SetElem":                         method_ptr_Int64x2_SetElem,
		"(*Int64x2).ShiftAllLeft":                    method_ptr_Int64x2_ShiftAllLeft,
		"(*Int64x2).ShiftAllRight":                   method_ptr_Int64x2_ShiftAllRight,
		"(*Int64x2).ShiftLeft":                       method_ptr_Int64x2_ShiftLeft,
		"(*Int64x2).ShiftRight":                      method_ptr_Int64x2_ShiftRight,
		"(*Int64x2).Store":                           method_ptr_Int64x2_Store,
		"(*Int64x2).StoreArray":                      method_ptr_Int64x2_StoreArray,
		"(*Int64x2).StoreArrayMasked":                method_ptr_Int64x2_StoreArrayMasked,
		"(*Int64x2).StorePart":                       method_ptr_Int64x2_StorePart,
		"(*Int64x2).String":                          method_ptr_Int64x2_String,
		"(*Int64x2).Sub":                             method_ptr_Int64x2_Sub,
		"(*Int64x2).ToBits":                          method_ptr_Int64x2_ToBits,
		"(*Int64x2).ToMask":                          method_ptr_Int64x2_ToMask,
		"(*Int64x2).TruncToInt16":                    method_ptr_Int64x2_TruncToInt16,
		"(*Int64x2).TruncToInt32":                    method_ptr_Int64x2_TruncToInt32,
		"(*Int64x2).TruncToInt8":                     method_ptr_Int64x2_TruncToInt8,
		"(*Int64x2).Xor":                             method_ptr_Int64x2_Xor,
		"(*Int64x4).Abs":                             method_ptr_Int64x4_Abs,
		"(*Int64x4).Add":                             method_ptr_Int64x4_Add,
		"(*Int64x4).And":                             method_ptr_Int64x4_And,
		"(*Int64x4).AndNot":                          method_ptr_Int64x4_AndNot,
		"(*Int64x4).Compress":                        method_ptr_Int64x4_Compress,
		"(*Int64x4).ConcatEven":                      method_ptr_Int64x4_ConcatEven,
		"(*Int64x4).ConcatLookupMod":                 method_ptr_Int64x4_ConcatLookupMod,
		"(*Int64x4).ConcatOdd":                       method_ptr_Int64x4_ConcatOdd,
		"(*Int64x4).ConvertToFloat32":                method_ptr_Int64x4_ConvertToFloat32,
		"(*Int64x4).ConvertToFloat64":                method_ptr_Int64x4_ConvertToFloat64,
		"(*Int64x4).ConvertToUint64":                 method_ptr_Int64x4_ConvertToUint64,
		"(*Int64x4).Enlarge":                         method_ptr_Int64x4_Enlarge,
		"(*Int64x4).Equal":                           method_ptr_Int64x4_Equal,
		"(*Int64x4).Expand":                          method_ptr_Int64x4_Expand,
		"(*Int64x4).Greater":                         method_ptr_Int64x4_Greater,
		"(*Int64x4).GreaterEqual":                    method_ptr_Int64x4_GreaterEqual,
		"(*Int64x4).Hi":                              method_ptr_Int64x4_Hi,
		"(*Int64x4).HiToLo":                          method_ptr_Int64x4_HiToLo,
		"(*Int64x4).IfElse":                          method_ptr_Int64x4_IfElse,
		"(*Int64x4).InterleaveHi":                    method_ptr_Int64x4_InterleaveHi,
		"(*Int64x4).InterleaveLo":                    method_ptr_Int64x4_InterleaveLo,
		"(*Int64x4).IsZero":                          method_ptr_Int64x4_IsZero,
		"(*Int64x4).LeadingZeros":                    method_ptr_Int64x4_LeadingZeros,
		"(*Int64x4).Len":                             method_ptr_Int64x4_Len,
		"(*Int64x4).Less":                            method_ptr_Int64x4_Less,
		"(*Int64x4).LessEqual":                       method_ptr_Int64x4_LessEqual,
		"(*Int64x4).Lo":                              method_ptr_Int64x4_Lo,
		"(*Int64x4).LookupMod":                       method_ptr_Int64x4_LookupMod,
		"(*Int64x4).Masked":                          method_ptr_Int64x4_Masked,
		"(*Int64x4).Max":                             method_ptr_Int64x4_Max,
		"(*Int64x4).Min":                             method_ptr_Int64x4_Min,
		"(*Int64x4).Mul":                             method_ptr_Int64x4_Mul,
		"(*Int64x4).Neg":                             method_ptr_Int64x4_Neg,
		"(*Int64x4).Not":                             method_ptr_Int64x4_Not,
		"(*Int64x4).NotEqual":                        method_ptr_Int64x4_NotEqual,
		"(*Int64x4).OnesCount":                       method_ptr_Int64x4_OnesCount,
		"(*Int64x4).Or":                              method_ptr_Int64x4_Or,
		"(*Int64x4).ReduceMax":                       method_ptr_Int64x4_ReduceMax,
		"(*Int64x4).ReduceMin":                       method_ptr_Int64x4_ReduceMin,
		"(*Int64x4).SaturateToInt16":                 method_ptr_Int64x4_SaturateToInt16,
		"(*Int64x4).SaturateToInt32":                 method_ptr_Int64x4_SaturateToInt32,
		"(*Int64x4).SaturateToInt8":                  method_ptr_Int64x4_SaturateToInt8,
		"(*Int64x4).SaturateToUint16":                method_ptr_Int64x4_SaturateToUint16,
		"(*Int64x4).SaturateToUint32":                method_ptr_Int64x4_SaturateToUint32,
		"(*Int64x4).SaturateToUint8":                 method_ptr_Int64x4_SaturateToUint8,
		"(*Int64x4).SetHi":                           method_ptr_Int64x4_SetHi,
		"(*Int64x4).SetLo":                           method_ptr_Int64x4_SetLo,
		"(*Int64x4).ShiftAllLeft":                    method_ptr_Int64x4_ShiftAllLeft,
		"(*Int64x4).ShiftAllRight":                   method_ptr_Int64x4_ShiftAllRight,
		"(*Int64x4).ShiftLeft":                       method_ptr_Int64x4_ShiftLeft,
		"(*Int64x4).ShiftRight":                      method_ptr_Int64x4_ShiftRight,
		"(*Int64x4).Store":                           method_ptr_Int64x4_Store,
		"(*Int64x4).StoreArray":                      method_ptr_Int64x4_StoreArray,
		"(*Int64x4).StoreArrayMasked":                method_ptr_Int64x4_StoreArrayMasked,
		"(*Int64x4).StorePart":                       method_ptr_Int64x4_StorePart,
		"(*Int64x4).String":                          method_ptr_Int64x4_String,
		"(*Int64x4).Sub":                             method_ptr_Int64x4_Sub,
		"(*Int64x4).ToBits":                          method_ptr_Int64x4_ToBits,
		"(*Int64x4).ToMask":                          method_ptr_Int64x4_ToMask,
		"(*Int64x4).TruncToInt16":                    method_ptr_Int64x4_TruncToInt16,
		"(*Int64x4).TruncToInt32":                    method_ptr_Int64x4_TruncToInt32,
		"(*Int64x4).TruncToInt8":                     method_ptr_Int64x4_TruncToInt8,
		"(*Int64x4).Xor":                             method_ptr_Int64x4_Xor,
		"(*Int64x8).Abs":                             method_ptr_Int64x8_Abs,
		"(*Int64x8).Add":                             method_ptr_Int64x8_Add,
		"(*Int64x8).And":                             method_ptr_Int64x8_And,
		"(*Int64x8).AndNot":                          method_ptr_Int64x8_AndNot,
		"(*Int64x8).Compress":                        method_ptr_Int64x8_Compress,
		"(*Int64x8).ConcatEven":                      method_ptr_Int64x8_ConcatEven,
		"(*Int64x8).ConcatLookupMod":                 method_ptr_Int64x8_ConcatLookupMod,
		"(*Int64x8).ConcatOdd":                       method_ptr_Int64x8_ConcatOdd,
		"(*Int64x8).ConvertToFloat32":                method_ptr_Int64x8_ConvertToFloat32,
		"(*Int64x8).ConvertToFloat64":                method_ptr_Int64x8_ConvertToFloat64,
		"(*Int64x8).ConvertToUint64":                 method_ptr_Int64x8_ConvertToUint64,
		"(*Int64x8).Equal":                           method_ptr_Int64x8_Equal,
		"(*Int64x8).Expand":                          method_ptr_Int64x8_Expand,
		"(*Int64x8).Greater":                         method_ptr_Int64x8_Greater,
		"(*Int64x8).GreaterEqual":                    method_ptr_Int64x8_GreaterEqual,
		"(*Int64x8).Hi":                              method_ptr_Int64x8_Hi,
		"(*Int64x8).HiToLo":                          method_ptr_Int64x8_HiToLo,
		"(*Int64x8).IfElse":                          method_ptr_Int64x8_IfElse,
		"(*Int64x8).InterleaveHi":                    method_ptr_Int64x8_InterleaveHi,
		"(*Int64x8).InterleaveLo":                    method_ptr_Int64x8_InterleaveLo,
		"(*Int64x8).LeadingZeros":                    method_ptr_Int64x8_LeadingZeros,
		"(*Int64x8).Len":                             method_ptr_Int64x8_Len,
		"(*Int64x8).Less":                            method_ptr_Int64x8_Less,
		"(*Int64x8).LessEqual":                       method_ptr_Int64x8_LessEqual,
		"(*Int64x8).Lo":                              method_ptr_Int64x8_Lo,
		"(*Int64x8).LookupMod":                       method_ptr_Int64x8_LookupMod,
		"(*Int64x8).Masked":                          method_ptr_Int64x8_Masked,
		"(*Int64x8).Max":                             method_ptr_Int64x8_Max,
		"(*Int64x8).Min":                             method_ptr_Int64x8_Min,
		"(*Int64x8).Mul":                             method_ptr_Int64x8_Mul,
		"(*Int64x8).Neg":                             method_ptr_Int64x8_Neg,
		"(*Int64x8).Not":                             method_ptr_Int64x8_Not,
		"(*Int64x8).NotEqual":                        method_ptr_Int64x8_NotEqual,
		"(*Int64x8).OnesCount":                       method_ptr_Int64x8_OnesCount,
		"(*Int64x8).Or":                              method_ptr_Int64x8_Or,
		"(*Int64x8).ReduceMax":                       method_ptr_Int64x8_ReduceMax,
		"(*Int64x8).ReduceMin":                       method_ptr_Int64x8_ReduceMin,
		"(*Int64x8).SaturateToInt16":                 method_ptr_Int64x8_SaturateToInt16,
		"(*Int64x8).SaturateToInt32":                 method_ptr_Int64x8_SaturateToInt32,
		"(*Int64x8).SaturateToInt8":                  method_ptr_Int64x8_SaturateToInt8,
		"(*Int64x8).SaturateToUint16":                method_ptr_Int64x8_SaturateToUint16,
		"(*Int64x8).SaturateToUint32":                method_ptr_Int64x8_SaturateToUint32,
		"(*Int64x8).SaturateToUint8":                 method_ptr_Int64x8_SaturateToUint8,
		"(*Int64x8).SetHi":                           method_ptr_Int64x8_SetHi,
		"(*Int64x8).SetLo":                           method_ptr_Int64x8_SetLo,
		"(*Int64x8).ShiftAllLeft":                    method_ptr_Int64x8_ShiftAllLeft,
		"(*Int64x8).ShiftAllRight":                   method_ptr_Int64x8_ShiftAllRight,
		"(*Int64x8).ShiftLeft":                       method_ptr_Int64x8_ShiftLeft,
		"(*Int64x8).ShiftRight":                      method_ptr_Int64x8_ShiftRight,
		"(*Int64x8).Store":                           method_ptr_Int64x8_Store,
		"(*Int64x8).StoreArray":                      method_ptr_Int64x8_StoreArray,
		"(*Int64x8).StoreArrayMasked":                method_ptr_Int64x8_StoreArrayMasked,
		"(*Int64x8).StorePart":                       method_ptr_Int64x8_StorePart,
		"(*Int64x8).String":                          method_ptr_Int64x8_String,
		"(*Int64x8).Sub":                             method_ptr_Int64x8_Sub,
		"(*Int64x8).ToBits":                          method_ptr_Int64x8_ToBits,
		"(*Int64x8).ToMask":                          method_ptr_Int64x8_ToMask,
		"(*Int64x8).TruncToInt16":                    method_ptr_Int64x8_TruncToInt16,
		"(*Int64x8).TruncToInt32":                    method_ptr_Int64x8_TruncToInt32,
		"(*Int64x8).TruncToInt8":                     method_ptr_Int64x8_TruncToInt8,
		"(*Int64x8).Xor":                             method_ptr_Int64x8_Xor,
		"(*Int8x16).Abs":                             method_ptr_Int8x16_Abs,
		"(*Int8x16).Add":                             method_ptr_Int8x16_Add,
		"(*Int8x16).AddSaturated":                    method_ptr_Int8x16_AddSaturated,
		"(*Int8x16).And":                             method_ptr_Int8x16_And,
		"(*Int8x16).AndNot":                          method_ptr_Int8x16_AndNot,
		"(*Int8x16).Compress":                        method_ptr_Int8x16_Compress,
		"(*Int8x16).ConcatEven":                      method_ptr_Int8x16_ConcatEven,
		"(*Int8x16).ConcatLookupMod":                 method_ptr_Int8x16_ConcatLookupMod,
		"(*Int8x16).ConcatOdd":                       method_ptr_Int8x16_ConcatOdd,
		"(*Int8x16).ConvertToUint8":                  method_ptr_Int8x16_ConvertToUint8,
		"(*Int8x16).Elem":                            method_ptr_Int8x16_Elem,
		"(*Int8x16).Enlarge":                         method_ptr_Int8x16_Enlarge,
		"(*Int8x16).Equal":                           method_ptr_Int8x16_Equal,
		"(*Int8x16).Expand":                          method_ptr_Int8x16_Expand,
		"(*Int8x16).ExtendToInt16":                   method_ptr_Int8x16_ExtendToInt16,
		"(*Int8x16).ExtendToInt32":                   method_ptr_Int8x16_ExtendToInt32,
		"(*Int8x16).ExtendToInt64":                   method_ptr_Int8x16_ExtendToInt64,
		"(*Int8x16).Greater":                         method_ptr_Int8x16_Greater,
		"(*Int8x16).GreaterEqual":                    method_ptr_Int8x16_GreaterEqual,
		"(*Int8x16).HiToLo":                          method_ptr_Int8x16_HiToLo,
		"(*Int8x16).IfElse":                          method_ptr_Int8x16_IfElse,
		"(*Int8x16).InterleaveHi":                    method_ptr_Int8x16_InterleaveHi,
		"(*Int8x16).InterleaveLo":                    method_ptr_Int8x16_InterleaveLo,
		"(*Int8x16).IsZero":                          method_ptr_Int8x16_IsZero,
		"(*Int8x16).Len":                             method_ptr_Int8x16_Len,
		"(*Int8x16).Less":                            method_ptr_Int8x16_Less,
		"(*Int8x16).LessEqual":                       method_ptr_Int8x16_LessEqual,
		"(*Int8x16).LookupMod":                       method_ptr_Int8x16_LookupMod,
		"(*Int8x16).LookupModOrZero":                 method_ptr_Int8x16_LookupModOrZero,
		"(*Int8x16).LookupOrZero":                    method_ptr_Int8x16_LookupOrZero,
		"(*Int8x16).Masked":                          method_ptr_Int8x16_Masked,
		"(*Int8x16).Max":                             method_ptr_Int8x16_Max,
		"(*Int8x16).Min":                             method_ptr_Int8x16_Min,
		"(*Int8x16).Mul":                             method_ptr_Int8x16_Mul,
		"(*Int8x16).Neg":                             method_ptr_Int8x16_Neg,
		"(*Int8x16).Not":                             method_ptr_Int8x16_Not,
		"(*Int8x16).NotEqual":                        method_ptr_Int8x16_NotEqual,
		"(*Int8x16).OnesCount":                       method_ptr_Int8x16_OnesCount,
		"(*Int8x16).Or":                              method_ptr_Int8x16_Or,
		"(*Int8x16).ReduceMax":                       method_ptr_Int8x16_ReduceMax,
		"(*Int8x16).ReduceMin":                       method_ptr_Int8x16_ReduceMin,
		"(*Int8x16).ReduceSum":                       method_ptr_Int8x16_ReduceSum,
		"(*Int8x16).SetElem":                         method_ptr_Int8x16_SetElem,
		"(*Int8x16).Store":                           method_ptr_Int8x16_Store,
		"(*Int8x16).StoreArray":                      method_ptr_Int8x16_StoreArray,
		"(*Int8x16).StorePart":                       method_ptr_Int8x16_StorePart,
		"(*Int8x16).String":                          method_ptr_Int8x16_String,
		"(*Int8x16).Sub":                             method_ptr_Int8x16_Sub,
		"(*Int8x16).SubSaturated":                    method_ptr_Int8x16_SubSaturated,
		"(*Int8x16).ToBits":                          method_ptr_Int8x16_ToBits,
		"(*Int8x16).ToMask":                          method_ptr_Int8x16_ToMask,
		"(*Int8x16).Xor":                             method_ptr_Int8x16_Xor,
		"(*Int8x32).Abs":                             method_ptr_Int8x32_Abs,
		"(*Int8x32).Add":                             method_ptr_Int8x32_Add,
		"(*Int8x32).AddSaturated":                    method_ptr_Int8x32_AddSaturated,
		"(*Int8x32).And":                             method_ptr_Int8x32_And,
		"(*Int8x32).AndNot":                          method_ptr_Int8x32_AndNot,
		"(*Int8x32).Compress":                        method_ptr_Int8x32_Compress,
		"(*Int8x32).ConcatEven":                      method_ptr_Int8x32_ConcatEven,
		"(*Int8x32).ConcatLookupMod":                 method_ptr_Int8x32_ConcatLookupMod,
		"(*Int8x32).ConcatOdd":                       method_ptr_Int8x32_ConcatOdd,
		"(*Int8x32).ConvertToUint8":                  method_ptr_Int8x32_ConvertToUint8,
		"(*Int8x32).Enlarge":                         method_ptr_Int8x32_Enlarge,
		"(*Int8x32).Equal":                           method_ptr_Int8x32_Equal,
		"(*Int8x32).Expand":                          method_ptr_Int8x32_Expand,
		"(*Int8x32).ExtendToInt16":                   method_ptr_Int8x32_ExtendToInt16,
		"(*Int8x32).ExtendToInt32":                   method_ptr_Int8x32_ExtendToInt32,
		"(*Int8x32).ExtendToInt64":                   method_ptr_Int8x32_ExtendToInt64,
		"(*Int8x32).Greater":                         method_ptr_Int8x32_Greater,
		"(*Int8x32).GreaterEqual":                    method_ptr_Int8x32_GreaterEqual,
		"(*Int8x32).Hi":                              method_ptr_Int8x32_Hi,
		"(*Int8x32).HiToLo":                          method_ptr_Int8x32_HiToLo,
		"(*Int8x32).IfElse":                          method_ptr_Int8x32_IfElse,
		"(*Int8x32).InterleaveHi":                    method_ptr_Int8x32_InterleaveHi,
		"(*Int8x32).InterleaveLo":                    method_ptr_Int8x32_InterleaveLo,
		"(*Int8x32).IsZero":                          method_ptr_Int8x32_IsZero,
		"(*Int8x32).Len":                             method_ptr_Int8x32_Len,
		"(*Int8x32).Less":                            method_ptr_Int8x32_Less,
		"(*Int8x32).LessEqual":                       method_ptr_Int8x32_LessEqual,
		"(*Int8x32).Lo":                              method_ptr_Int8x32_Lo,
		"(*Int8x32).LookupMod":                       method_ptr_Int8x32_LookupMod,
		"(*Int8x32).LookupModOrZeroGrouped":          method_ptr_Int8x32_LookupModOrZeroGrouped,
		"(*Int8x32).LookupOrZero":                    method_ptr_Int8x32_LookupOrZero,
		"(*Int8x32).Masked":                          method_ptr_Int8x32_Masked,
		"(*Int8x32).Max":                             method_ptr_Int8x32_Max,
		"(*Int8x32).Min":                             method_ptr_Int8x32_Min,
		"(*Int8x32).Mul":                             method_ptr_Int8x32_Mul,
		"(*Int8x32).Neg":                             method_ptr_Int8x32_Neg,
		"(*Int8x32).Not":                             method_ptr_Int8x32_Not,
		"(*Int8x32).NotEqual":                        method_ptr_Int8x32_NotEqual,
		"(*Int8x32).OnesCount":                       method_ptr_Int8x32_OnesCount,
		"(*Int8x32).Or":                              method_ptr_Int8x32_Or,
		"(*Int8x32).ReduceMax":                       method_ptr_Int8x32_ReduceMax,
		"(*Int8x32).ReduceMin":                       method_ptr_Int8x32_ReduceMin,
		"(*Int8x32).ReduceSum":                       method_ptr_Int8x32_ReduceSum,
		"(*Int8x32).SetHi":                           method_ptr_Int8x32_SetHi,
		"(*Int8x32).SetLo":                           method_ptr_Int8x32_SetLo,
		"(*Int8x32).Store":                           method_ptr_Int8x32_Store,
		"(*Int8x32).StoreArray":                      method_ptr_Int8x32_StoreArray,
		"(*Int8x32).StorePart":                       method_ptr_Int8x32_StorePart,
		"(*Int8x32).String":                          method_ptr_Int8x32_String,
		"(*Int8x32).Sub":                             method_ptr_Int8x32_Sub,
		"(*Int8x32).SubSaturated":                    method_ptr_Int8x32_SubSaturated,
		"(*Int8x32).ToBits":                          method_ptr_Int8x32_ToBits,
		"(*Int8x32).ToMask":                          method_ptr_Int8x32_ToMask,
		"(*Int8x32).Xor":                             method_ptr_Int8x32_Xor,
		"(*Int8x64).Abs":                             method_ptr_Int8x64_Abs,
		"(*Int8x64).Add":                             method_ptr_Int8x64_Add,
		"(*Int8x64).AddSaturated":                    method_ptr_Int8x64_AddSaturated,
		"(*Int8x64).And":                             method_ptr_Int8x64_And,
		"(*Int8x64).AndNot":                          method_ptr_Int8x64_AndNot,
		"(*Int8x64).Compress":                        method_ptr_Int8x64_Compress,
		"(*Int8x64).ConcatEven":                      method_ptr_Int8x64_ConcatEven,
		"(*Int8x64).ConcatLookupMod":                 method_ptr_Int8x64_ConcatLookupMod,
		"(*Int8x64).ConcatOdd":                       method_ptr_Int8x64_ConcatOdd,
		"(*Int8x64).ConvertToUint8":                  method_ptr_Int8x64_ConvertToUint8,
		"(*Int8x64).Equal":                           method_ptr_Int8x64_Equal,
		"(*Int8x64).Expand":                          method_ptr_Int8x64_Expand,
		"(*Int8x64).ExtendToInt16":                   method_ptr_Int8x64_ExtendToInt16,
		"(*Int8x64).ExtendToInt32":                   method_ptr_Int8x64_ExtendToInt32,
		"(*Int8x64).ExtendToInt64":                   method_ptr_Int8x64_ExtendToInt64,
		"(*Int8x64).Greater":                         method_ptr_Int8x64_Greater,
		"(*Int8x64).GreaterEqual":                    method_ptr_Int8x64_GreaterEqual,
		"(*Int8x64).Hi":                              method_ptr_Int8x64_Hi,
		"(*Int8x64).HiToLo":                          method_ptr_Int8x64_HiToLo,
		"(*Int8x64).IfElse":                          method_ptr_Int8x64_IfElse,
		"(*Int8x64).InterleaveHi":                    method_ptr_Int8x64_InterleaveHi,
		"(*Int8x64).InterleaveLo":                    method_ptr_Int8x64_InterleaveLo,
		"(*Int8x64).Len":                             method_ptr_Int8x64_Len,
		"(*Int8x64).Less":                            method_ptr_Int8x64_Less,
		"(*Int8x64).LessEqual":                       method_ptr_Int8x64_LessEqual,
		"(*Int8x64).Lo":                              method_ptr_Int8x64_Lo,
		"(*Int8x64).LookupMod":                       method_ptr_Int8x64_LookupMod,
		"(*Int8x64).LookupModOrZeroGrouped":          method_ptr_Int8x64_LookupModOrZeroGrouped,
		"(*Int8x64).LookupOrZero":                    method_ptr_Int8x64_LookupOrZero,
		"(*Int8x64).Masked":                          method_ptr_Int8x64_Masked,
		"(*Int8x64).Max":                             method_ptr_Int8x64_Max,
		"(*Int8x64).Min":                             method_ptr_Int8x64_Min,
		"(*Int8x64).Mul":                             method_ptr_Int8x64_Mul,
		"(*Int8x64).Neg":                             method_ptr_Int8x64_Neg,
		"(*Int8x64).Not":                             method_ptr_Int8x64_Not,
		"(*Int8x64).NotEqual":                        method_ptr_Int8x64_NotEqual,
		"(*Int8x64).OnesCount":                       method_ptr_Int8x64_OnesCount,
		"(*Int8x64).Or":                              method_ptr_Int8x64_Or,
		"(*Int8x64).ReduceMax":                       method_ptr_Int8x64_ReduceMax,
		"(*Int8x64).ReduceMin":                       method_ptr_Int8x64_ReduceMin,
		"(*Int8x64).ReduceSum":                       method_ptr_Int8x64_ReduceSum,
		"(*Int8x64).SetHi":                           method_ptr_Int8x64_SetHi,
		"(*Int8x64).SetLo":                           method_ptr_Int8x64_SetLo,
		"(*Int8x64).Store":                           method_ptr_Int8x64_Store,
		"(*Int8x64).StoreArray":                      method_ptr_Int8x64_StoreArray,
		"(*Int8x64).StoreArrayMasked":                method_ptr_Int8x64_StoreArrayMasked,
		"(*Int8x64).StorePart":                       method_ptr_Int8x64_StorePart,
		"(*Int8x64).String":                          method_ptr_Int8x64_String,
		"(*Int8x64).Sub":                             method_ptr_Int8x64_Sub,
		"(*Int8x64).SubSaturated":                    method_ptr_Int8x64_SubSaturated,
		"(*Int8x64).ToBits":                          method_ptr_Int8x64_ToBits,
		"(*Int8x64).ToMask":                          method_ptr_Int8x64_ToMask,
		"(*Int8x64).Xor":                             method_ptr_Int8x64_Xor,
		"(*Mask16x16).All":                           method_ptr_Mask16x16_All,
		"(*Mask16x16).And":                           method_ptr_Mask16x16_And,
		"(*Mask16x16).AndNot":                        method_ptr_Mask16x16_AndNot,
		"(*Mask16x16).Any":                           method_ptr_Mask16x16_Any,
		"(*Mask16x16).None":                          method_ptr_Mask16x16_None,
		"(*Mask16x16).Not":                           method_ptr_Mask16x16_Not,
		"(*Mask16x16).Or":                            method_ptr_Mask16x16_Or,
		"(*Mask16x16).String":                        method_ptr_Mask16x16_String,
		"(*Mask16x16).ToBits":                        method_ptr_Mask16x16_ToBits,
		"(*Mask16x16).ToInt16x16":                    method_ptr_Mask16x16_ToInt16x16,
		"(*Mask16x16).TrailingZeros":                 method_ptr_Mask16x16_TrailingZeros,
		"(*Mask16x16).Xor":                           method_ptr_Mask16x16_Xor,
		"(*Mask16x32).All":                           method_ptr_Mask16x32_All,
		"(*Mask16x32).And":                           method_ptr_Mask16x32_And,
		"(*Mask16x32).AndNot":                        method_ptr_Mask16x32_AndNot,
		"(*Mask16x32).Any":                           method_ptr_Mask16x32_Any,
		"(*Mask16x32).None":                          method_ptr_Mask16x32_None,
		"(*Mask16x32).Not":                           method_ptr_Mask16x32_Not,
		"(*Mask16x32).Or":                            method_ptr_Mask16x32_Or,
		"(*Mask16x32).String":                        method_ptr_Mask16x32_String,
		"(*Mask16x32).ToBits":                        method_ptr_Mask16x32_ToBits,
		"(*Mask16x32).ToInt16x32":                    method_ptr_Mask16x32_ToInt16x32,
		"(*Mask16x32).TrailingZeros":                 method_ptr_Mask16x32_TrailingZeros,
		"(*Mask16x32).Xor":                           method_ptr_Mask16x32_Xor,
		"(*Mask16x8).All":                            method_ptr_Mask16x8_All,
		"(*Mask16x8).And":                            method_ptr_Mask16x8_And,
		"(*Mask16x8).AndNot":                         method_ptr_Mask16x8_AndNot,
		"(*Mask16x8).Any":                            method_ptr_Mask16x8_Any,
		"(*Mask16x8).None":                           method_ptr_Mask16x8_None,
		"(*Mask16x8).Not":                            method_ptr_Mask16x8_Not,
		"(*Mask16x8).Or":                             method_ptr_Mask16x8_Or,
		"(*Mask16x8).String":                         method_ptr_Mask16x8_String,
		"(*Mask16x8).ToBits":                         method_ptr_Mask16x8_ToBits,
		"(*Mask16x8).ToInt16x8":                      method_ptr_Mask16x8_ToInt16x8,
		"(*Mask16x8).TrailingZeros":                  method_ptr_Mask16x8_TrailingZeros,
		"(*Mask16x8).Xor":                            method_ptr_Mask16x8_Xor,
		"(*Mask32x16).All":                           method_ptr_Mask32x16_All,
		"(*Mask32x16).And":                           method_ptr_Mask32x16_And,
		"(*Mask32x16).AndNot":                        method_ptr_Mask32x16_AndNot,
		"(*Mask32x16).Any":                           method_ptr_Mask32x16_Any,
		"(*Mask32x16).None":                          method_ptr_Mask32x16_None,
		"(*Mask32x16).Not":                           method_ptr_Mask32x16_Not,
		"(*Mask32x16).Or":                            method_ptr_Mask32x16_Or,
		"(*Mask32x16).String":                        method_ptr_Mask32x16_String,
		"(*Mask32x16).ToBits":                        method_ptr_Mask32x16_ToBits,
		"(*Mask32x16).ToInt32x16":                    method_ptr_Mask32x16_ToInt32x16,
		"(*Mask32x16).TrailingZeros":                 method_ptr_Mask32x16_TrailingZeros,
		"(*Mask32x16).Xor":                           method_ptr_Mask32x16_Xor,
		"(*Mask32x4).All":                            method_ptr_Mask32x4_All,
		"(*Mask32x4).And":                            method_ptr_Mask32x4_And,
		"(*Mask32x4).AndNot":                         method_ptr_Mask32x4_AndNot,
		"(*Mask32x4).Any":                            method_ptr_Mask32x4_Any,
		"(*Mask32x4).None":                           method_ptr_Mask32x4_None,
		"(*Mask32x4).Not":                            method_ptr_Mask32x4_Not,
		"(*Mask32x4).Or":                             method_ptr_Mask32x4_Or,
		"(*Mask32x4).String":                         method_ptr_Mask32x4_String,
		"(*Mask32x4).ToBits":                         method_ptr_Mask32x4_ToBits,
		"(*Mask32x4).ToInt32x4":                      method_ptr_Mask32x4_ToInt32x4,
		"(*Mask32x4).TrailingZeros":                  method_ptr_Mask32x4_TrailingZeros,
		"(*Mask32x4).Xor":                            method_ptr_Mask32x4_Xor,
		"(*Mask32x8).All":                            method_ptr_Mask32x8_All,
		"(*Mask32x8).And":                            method_ptr_Mask32x8_And,
		"(*Mask32x8).AndNot":                         method_ptr_Mask32x8_AndNot,
		"(*Mask32x8).Any":                            method_ptr_Mask32x8_Any,
		"(*Mask32x8).None":                           method_ptr_Mask32x8_None,
		"(*Mask32x8).Not":                            method_ptr_Mask32x8_Not,
		"(*Mask32x8).Or":                             method_ptr_Mask32x8_Or,
		"(*Mask32x8).String":                         method_ptr_Mask32x8_String,
		"(*Mask32x8).ToBits":                         method_ptr_Mask32x8_ToBits,
		"(*Mask32x8).ToInt32x8":                      method_ptr_Mask32x8_ToInt32x8,
		"(*Mask32x8).TrailingZeros":                  method_ptr_Mask32x8_TrailingZeros,
		"(*Mask32x8).Xor":                            method_ptr_Mask32x8_Xor,
		"(*Mask64x2).All":                            method_ptr_Mask64x2_All,
		"(*Mask64x2).And":                            method_ptr_Mask64x2_And,
		"(*Mask64x2).AndNot":                         method_ptr_Mask64x2_AndNot,
		"(*Mask64x2).Any":                            method_ptr_Mask64x2_Any,
		"(*Mask64x2).None":                           method_ptr_Mask64x2_None,
		"(*Mask64x2).Not":                            method_ptr_Mask64x2_Not,
		"(*Mask64x2).Or":                             method_ptr_Mask64x2_Or,
		"(*Mask64x2).String":                         method_ptr_Mask64x2_String,
		"(*Mask64x2).ToBits":                         method_ptr_Mask64x2_ToBits,
		"(*Mask64x2).ToInt64x2":                      method_ptr_Mask64x2_ToInt64x2,
		"(*Mask64x2).TrailingZeros":                  method_ptr_Mask64x2_TrailingZeros,
		"(*Mask64x2).Xor":                            method_ptr_Mask64x2_Xor,
		"(*Mask64x4).All":                            method_ptr_Mask64x4_All,
		"(*Mask64x4).And":                            method_ptr_Mask64x4_And,
		"(*Mask64x4).AndNot":                         method_ptr_Mask64x4_AndNot,
		"(*Mask64x4).Any":                            method_ptr_Mask64x4_Any,
		"(*Mask64x4).None":                           method_ptr_Mask64x4_None,
		"(*Mask64x4).Not":                            method_ptr_Mask64x4_Not,
		"(*Mask64x4).Or":                             method_ptr_Mask64x4_Or,
		"(*Mask64x4).String":                         method_ptr_Mask64x4_String,
		"(*Mask64x4).ToBits":                         method_ptr_Mask64x4_ToBits,
		"(*Mask64x4).ToInt64x4":                      method_ptr_Mask64x4_ToInt64x4,
		"(*Mask64x4).TrailingZeros":                  method_ptr_Mask64x4_TrailingZeros,
		"(*Mask64x4).Xor":                            method_ptr_Mask64x4_Xor,
		"(*Mask64x8).All":                            method_ptr_Mask64x8_All,
		"(*Mask64x8).And":                            method_ptr_Mask64x8_And,
		"(*Mask64x8).AndNot":                         method_ptr_Mask64x8_AndNot,
		"(*Mask64x8).Any":                            method_ptr_Mask64x8_Any,
		"(*Mask64x8).None":                           method_ptr_Mask64x8_None,
		"(*Mask64x8).Not":                            method_ptr_Mask64x8_Not,
		"(*Mask64x8).Or":                             method_ptr_Mask64x8_Or,
		"(*Mask64x8).String":                         method_ptr_Mask64x8_String,
		"(*Mask64x8).ToBits":                         method_ptr_Mask64x8_ToBits,
		"(*Mask64x8).ToInt64x8":                      method_ptr_Mask64x8_ToInt64x8,
		"(*Mask64x8).TrailingZeros":                  method_ptr_Mask64x8_TrailingZeros,
		"(*Mask64x8).Xor":                            method_ptr_Mask64x8_Xor,
		"(*Mask8x16).All":                            method_ptr_Mask8x16_All,
		"(*Mask8x16).And":                            method_ptr_Mask8x16_And,
		"(*Mask8x16).AndNot":                         method_ptr_Mask8x16_AndNot,
		"(*Mask8x16).Any":                            method_ptr_Mask8x16_Any,
		"(*Mask8x16).None":                           method_ptr_Mask8x16_None,
		"(*Mask8x16).Not":                            method_ptr_Mask8x16_Not,
		"(*Mask8x16).Or":                             method_ptr_Mask8x16_Or,
		"(*Mask8x16).String":                         method_ptr_Mask8x16_String,
		"(*Mask8x16).ToBits":                         method_ptr_Mask8x16_ToBits,
		"(*Mask8x16).ToInt8x16":                      method_ptr_Mask8x16_ToInt8x16,
		"(*Mask8x16).TrailingZeros":                  method_ptr_Mask8x16_TrailingZeros,
		"(*Mask8x16).Xor":                            method_ptr_Mask8x16_Xor,
		"(*Mask8x32).All":                            method_ptr_Mask8x32_All,
		"(*Mask8x32).And":                            method_ptr_Mask8x32_And,
		"(*Mask8x32).AndNot":                         method_ptr_Mask8x32_AndNot,
		"(*Mask8x32).Any":                            method_ptr_Mask8x32_Any,
		"(*Mask8x32).None":                           method_ptr_Mask8x32_None,
		"(*Mask8x32).Not":                            method_ptr_Mask8x32_Not,
		"(*Mask8x32).Or":                             method_ptr_Mask8x32_Or,
		"(*Mask8x32).String":                         method_ptr_Mask8x32_String,
		"(*Mask8x32).ToBits":                         method_ptr_Mask8x32_ToBits,
		"(*Mask8x32).ToInt8x32":                      method_ptr_Mask8x32_ToInt8x32,
		"(*Mask8x32).TrailingZeros":                  method_ptr_Mask8x32_TrailingZeros,
		"(*Mask8x32).Xor":                            method_ptr_Mask8x32_Xor,
		"(*Mask8x64).All":                            method_ptr_Mask8x64_All,
		"(*Mask8x64).And":                            method_ptr_Mask8x64_And,
		"(*Mask8x64).AndNot":                         method_ptr_Mask8x64_AndNot,
		"(*Mask8x64).Any":                            method_ptr_Mask8x64_Any,
		"(*Mask8x64).None":                           method_ptr_Mask8x64_None,
		"(*Mask8x64).Not":                            method_ptr_Mask8x64_Not,
		"(*Mask8x64).Or":                             method_ptr_Mask8x64_Or,
		"(*Mask8x64).String":                         method_ptr_Mask8x64_String,
		"(*Mask8x64).ToBits":                         method_ptr_Mask8x64_ToBits,
		"(*Mask8x64).ToInt8x64":                      method_ptr_Mask8x64_ToInt8x64,
		"(*Mask8x64).TrailingZeros":                  method_ptr_Mask8x64_TrailingZeros,
		"(*Mask8x64).Xor":                            method_ptr_Mask8x64_Xor,
		"(*Uint16x16).Add":                           method_ptr_Uint16x16_Add,
		"(*Uint16x16).AddSaturated":                  method_ptr_Uint16x16_AddSaturated,
		"(*Uint16x16).And":                           method_ptr_Uint16x16_And,
		"(*Uint16x16).AndNot":                        method_ptr_Uint16x16_AndNot,
		"(*Uint16x16).Average":                       method_ptr_Uint16x16_Average,
		"(*Uint16x16).BitsToInt16":                   method_ptr_Uint16x16_BitsToInt16,
		"(*Uint16x16).Compress":                      method_ptr_Uint16x16_Compress,
		"(*Uint16x16).ConcatAddPairsGrouped":         method_ptr_Uint16x16_ConcatAddPairsGrouped,
		"(*Uint16x16).ConcatEven":                    method_ptr_Uint16x16_ConcatEven,
		"(*Uint16x16).ConcatLookupMod":               method_ptr_Uint16x16_ConcatLookupMod,
		"(*Uint16x16).ConcatOdd":                     method_ptr_Uint16x16_ConcatOdd,
		"(*Uint16x16).ConcatSubPairsGrouped":         method_ptr_Uint16x16_ConcatSubPairsGrouped,
		"(*Uint16x16).ConvertToInt16":                method_ptr_Uint16x16_ConvertToInt16,
		"(*Uint16x16).Enlarge":                       method_ptr_Uint16x16_Enlarge,
		"(*Uint16x16).Equal":                         method_ptr_Uint16x16_Equal,
		"(*Uint16x16).Expand":                        method_ptr_Uint16x16_Expand,
		"(*Uint16x16).ExtendToUint32":                method_ptr_Uint16x16_ExtendToUint32,
		"(*Uint16x16).ExtendToUint64":                method_ptr_Uint16x16_ExtendToUint64,
		"(*Uint16x16).Greater":                       method_ptr_Uint16x16_Greater,
		"(*Uint16x16).GreaterEqual":                  method_ptr_Uint16x16_GreaterEqual,
		"(*Uint16x16).Hi":                            method_ptr_Uint16x16_Hi,
		"(*Uint16x16).HiToLo":                        method_ptr_Uint16x16_HiToLo,
		"(*Uint16x16).IfElse":                        method_ptr_Uint16x16_IfElse,
		"(*Uint16x16).InterleaveHi":                  method_ptr_Uint16x16_InterleaveHi,
		"(*Uint16x16).InterleaveLo":                  method_ptr_Uint16x16_InterleaveLo,
		"(*Uint16x16).IsZero":                        method_ptr_Uint16x16_IsZero,
		"(*Uint16x16).Len":                           method_ptr_Uint16x16_Len,
		"(*Uint16x16).Less":                          method_ptr_Uint16x16_Less,
		"(*Uint16x16).LessEqual":                     method_ptr_Uint16x16_LessEqual,
		"(*Uint16x16).Lo":                            method_ptr_Uint16x16_Lo,
		"(*Uint16x16).LookupMod":                     method_ptr_Uint16x16_LookupMod,
		"(*Uint16x16).Masked":                        method_ptr_Uint16x16_Masked,
		"(*Uint16x16).Max":                           method_ptr_Uint16x16_Max,
		"(*Uint16x16).Min":                           method_ptr_Uint16x16_Min,
		"(*Uint16x16).Mul":                           method_ptr_Uint16x16_Mul,
		"(*Uint16x16).Not":                           method_ptr_Uint16x16_Not,
		"(*Uint16x16).NotEqual":                      method_ptr_Uint16x16_NotEqual,
		"(*Uint16x16).OnesCount":                     method_ptr_Uint16x16_OnesCount,
		"(*Uint16x16).Or":                            method_ptr_Uint16x16_Or,
		"(*Uint16x16).ReduceMax":                     method_ptr_Uint16x16_ReduceMax,
		"(*Uint16x16).ReduceMin":                     method_ptr_Uint16x16_ReduceMin,
		"(*Uint16x16).ReduceSum":                     method_ptr_Uint16x16_ReduceSum,
		"(*Uint16x16).ReshapeToUint32s":              method_ptr_Uint16x16_ReshapeToUint32s,
		"(*Uint16x16).ReshapeToUint64s":              method_ptr_Uint16x16_ReshapeToUint64s,
		"(*Uint16x16).ReshapeToUint8s":               method_ptr_Uint16x16_ReshapeToUint8s,
		"(*Uint16x16).RotateAllLeft":                 method_ptr_Uint16x16_RotateAllLeft,
		"(*Uint16x16).RotateAllRight":                method_ptr_Uint16x16_RotateAllRight,
		"(*Uint16x16).SaturateToUint8":               method_ptr_Uint16x16_SaturateToUint8,
		"(*Uint16x16).SetHi":                         method_ptr_Uint16x16_SetHi,
		"(*Uint16x16).SetLo":                         method_ptr_Uint16x16_SetLo,
		"(*Uint16x16).ShiftAllLeft":                  method_ptr_Uint16x16_ShiftAllLeft,
		"(*Uint16x16).ShiftAllRight":                 method_ptr_Uint16x16_ShiftAllRight,
		"(*Uint16x16).ShiftLeft":                     method_ptr_Uint16x16_ShiftLeft,
		"(*Uint16x16).ShiftRight":                    method_ptr_Uint16x16_ShiftRight,
		"(*Uint16x16).Store":                         method_ptr_Uint16x16_Store,
		"(*Uint16x16).StoreArray":                    method_ptr_Uint16x16_StoreArray,
		"(*Uint16x16).StorePart":                     method_ptr_Uint16x16_StorePart,
		"(*Uint16x16).String":                        method_ptr_Uint16x16_String,
		"(*Uint16x16).Sub":                           method_ptr_Uint16x16_Sub,
		"(*Uint16x16).SubSaturated":                  method_ptr_Uint16x16_SubSaturated,
		"(*Uint16x16).TruncToUint8":                  method_ptr_Uint16x16_TruncToUint8,
		"(*Uint16x16).Xor":                           method_ptr_Uint16x16_Xor,
		"(*Uint16x32).Add":                           method_ptr_Uint16x32_Add,
		"(*Uint16x32).AddSaturated":                  method_ptr_Uint16x32_AddSaturated,
		"(*Uint16x32).And":                           method_ptr_Uint16x32_And,
		"(*Uint16x32).AndNot":                        method_ptr_Uint16x32_AndNot,
		"(*Uint16x32).Average":                       method_ptr_Uint16x32_Average,
		"(*Uint16x32).BitsToInt16":                   method_ptr_Uint16x32_BitsToInt16,
		"(*Uint16x32).Compress":                      method_ptr_Uint16x32_Compress,
		"(*Uint16x32).ConcatEven":                    method_ptr_Uint16x32_ConcatEven,
		"(*Uint16x32).ConcatLookupMod":               method_ptr_Uint16x32_ConcatLookupMod,
		"(*Uint16x32).ConcatOdd":                     method_ptr_Uint16x32_ConcatOdd,
		"(*Uint16x32).ConvertToInt16":                method_ptr_Uint16x32_ConvertToInt16,
		"(*Uint16x32).Equal":                         method_ptr_Uint16x32_Equal,
		"(*Uint16x32).Expand":                        method_ptr_Uint16x32_Expand,
		"(*Uint16x32).ExtendToUint32":                method_ptr_Uint16x32_ExtendToUint32,
		"(*Uint16x32).ExtendToUint64":                method_ptr_Uint16x32_ExtendToUint64,
		"(*Uint16x32).Greater":                       method_ptr_Uint16x32_Greater,
		"(*Uint16x32).GreaterEqual":                  method_ptr_Uint16x32_GreaterEqual,
		"(*Uint16x32).Hi":                            method_ptr_Uint16x32_Hi,
		"(*Uint16x32).HiToLo":                        method_ptr_Uint16x32_HiToLo,
		"(*Uint16x32).IfElse":                        method_ptr_Uint16x32_IfElse,
		"(*Uint16x32).InterleaveHi":                  method_ptr_Uint16x32_InterleaveHi,
		"(*Uint16x32).InterleaveLo":                  method_ptr_Uint16x32_InterleaveLo,
		"(*Uint16x32).Len":                           method_ptr_Uint16x32_Len,
		"(*Uint16x32).Less":                          method_ptr_Uint16x32_Less,
		"(*Uint16x32).LessEqual":                     method_ptr_Uint16x32_LessEqual,
		"(*Uint16x32).Lo":                            method_ptr_Uint16x32_Lo,
		"(*Uint16x32).LookupMod":                     method_ptr_Uint16x32_LookupMod,
		"(*Uint16x32).Masked":                        method_ptr_Uint16x32_Masked,
		"(*Uint16x32).Max":                           method_ptr_Uint16x32_Max,
		"(*Uint16x32).Min":                           method_ptr_Uint16x32_Min,
		"(*Uint16x32).Mul":                           method_ptr_Uint16x32_Mul,
		"(*Uint16x32).Not":                           method_ptr_Uint16x32_Not,
		"(*Uint16x32).NotEqual":                      method_ptr_Uint16x32_NotEqual,
		"(*Uint16x32).OnesCount":                     method_ptr_Uint16x32_OnesCount,
		"(*Uint16x32).Or":                            method_ptr_Uint16x32_Or,
		"(*Uint16x32).ReduceMax":                     method_ptr_Uint16x32_ReduceMax,
		"(*Uint16x32).ReduceMin":                     method_ptr_Uint16x32_ReduceMin,
		"(*Uint16x32).ReduceSum":                     method_ptr_Uint16x32_ReduceSum,
		"(*Uint16x32).ReshapeToUint32s":              method_ptr_Uint16x32_ReshapeToUint32s,
		"(*Uint16x32).ReshapeToUint64s":              method_ptr_Uint16x32_ReshapeToUint64s,
		"(*Uint16x32).ReshapeToUint8s":               method_ptr_Uint16x32_ReshapeToUint8s,
		"(*Uint16x32).RotateAllLeft":                 method_ptr_Uint16x32_RotateAllLeft,
		"(*Uint16x32).RotateAllRight":                method_ptr_Uint16x32_RotateAllRight,
		"(*Uint16x32).SaturateToUint8":               method_ptr_Uint16x32_SaturateToUint8,
		"(*Uint16x32).SetHi":                         method_ptr_Uint16x32_SetHi,
		"(*Uint16x32).SetLo":                         method_ptr_Uint16x32_SetLo,
		"(*Uint16x32).ShiftAllLeft":                  method_ptr_Uint16x32_ShiftAllLeft,
		"(*Uint16x32).ShiftAllRight":                 method_ptr_Uint16x32_ShiftAllRight,
		"(*Uint16x32).ShiftLeft":                     method_ptr_Uint16x32_ShiftLeft,
		"(*Uint16x32).ShiftRight":                    method_ptr_Uint16x32_ShiftRight,
		"(*Uint16x32).Store":                         method_ptr_Uint16x32_Store,
		"(*Uint16x32).StoreArray":                    method_ptr_Uint16x32_StoreArray,
		"(*Uint16x32).StoreArrayMasked":              method_ptr_Uint16x32_StoreArrayMasked,
		"(*Uint16x32).StorePart":                     method_ptr_Uint16x32_StorePart,
		"(*Uint16x32).String":                        method_ptr_Uint16x32_String,
		"(*Uint16x32).Sub":                           method_ptr_Uint16x32_Sub,
		"(*Uint16x32).SubSaturated":                  method_ptr_Uint16x32_SubSaturated,
		"(*Uint16x32).TruncToUint8":                  method_ptr_Uint16x32_TruncToUint8,
		"(*Uint16x32).Xor":                           method_ptr_Uint16x32_Xor,
		"(*Uint16x8).Add":                            method_ptr_Uint16x8_Add,
		"(*Uint16x8).AddSaturated":                   method_ptr_Uint16x8_AddSaturated,
		"(*Uint16x8).And":                            method_ptr_Uint16x8_And,
		"(*Uint16x8).AndNot":                         method_ptr_Uint16x8_AndNot,
		"(*Uint16x8).Average":                        method_ptr_Uint16x8_Average,
		"(*Uint16x8).BitsToInt16":                    method_ptr_Uint16x8_BitsToInt16,
		"(*Uint16x8).Compress":                       method_ptr_Uint16x8_Compress,
		"(*Uint16x8).ConcatAddPairs":                 method_ptr_Uint16x8_ConcatAddPairs,
		"(*Uint16x8).ConcatEven":                     method_ptr_Uint16x8_ConcatEven,
		"(*Uint16x8).ConcatLookupMod":                method_ptr_Uint16x8_ConcatLookupMod,
		"(*Uint16x8).ConcatOdd":                      method_ptr_Uint16x8_ConcatOdd,
		"(*Uint16x8).ConcatSubPairs":                 method_ptr_Uint16x8_ConcatSubPairs,
		"(*Uint16x8).ConvertToInt16":                 method_ptr_Uint16x8_ConvertToInt16,
		"(*Uint16x8).Elem":                           method_ptr_Uint16x8_Elem,
		"(*Uint16x8).Enlarge":                        method_ptr_Uint16x8_Enlarge,
		"(*Uint16x8).Equal":                          method_ptr_Uint16x8_Equal,
		"(*Uint16x8).Expand":                         method_ptr_Uint16x8_Expand,
		"(*Uint16x8).ExtendToUint32":                 method_ptr_Uint16x8_ExtendToUint32,
		"(*Uint16x8).ExtendToUint64":                 method_ptr_Uint16x8_ExtendToUint64,
		"(*Uint16x8).Greater":                        method_ptr_Uint16x8_Greater,
		"(*Uint16x8).GreaterEqual":                   method_ptr_Uint16x8_GreaterEqual,
		"(*Uint16x8).HiToLo":                         method_ptr_Uint16x8_HiToLo,
		"(*Uint16x8).IfElse":                         method_ptr_Uint16x8_IfElse,
		"(*Uint16x8).InterleaveHi":                   method_ptr_Uint16x8_InterleaveHi,
		"(*Uint16x8).InterleaveLo":                   method_ptr_Uint16x8_InterleaveLo,
		"(*Uint16x8).IsZero":                         method_ptr_Uint16x8_IsZero,
		"(*Uint16x8).Len":                            method_ptr_Uint16x8_Len,
		"(*Uint16x8).Less":                           method_ptr_Uint16x8_Less,
		"(*Uint16x8).LessEqual":                      method_ptr_Uint16x8_LessEqual,
		"(*Uint16x8).LookupMod":                      method_ptr_Uint16x8_LookupMod,
		"(*Uint16x8).Masked":                         method_ptr_Uint16x8_Masked,
		"(*Uint16x8).Max":                            method_ptr_Uint16x8_Max,
		"(*Uint16x8).Min":                            method_ptr_Uint16x8_Min,
		"(*Uint16x8).Mul":                            method_ptr_Uint16x8_Mul,
		"(*Uint16x8).Not":                            method_ptr_Uint16x8_Not,
		"(*Uint16x8).NotEqual":                       method_ptr_Uint16x8_NotEqual,
		"(*Uint16x8).OnesCount":                      method_ptr_Uint16x8_OnesCount,
		"(*Uint16x8).Or":                             method_ptr_Uint16x8_Or,
		"(*Uint16x8).ReduceMax":                      method_ptr_Uint16x8_ReduceMax,
		"(*Uint16x8).ReduceMin":                      method_ptr_Uint16x8_ReduceMin,
		"(*Uint16x8).ReduceSum":                      method_ptr_Uint16x8_ReduceSum,
		"(*Uint16x8).ReshapeToUint32s":               method_ptr_Uint16x8_ReshapeToUint32s,
		"(*Uint16x8).ReshapeToUint64s":               method_ptr_Uint16x8_ReshapeToUint64s,
		"(*Uint16x8).ReshapeToUint8s":                method_ptr_Uint16x8_ReshapeToUint8s,
		"(*Uint16x8).RotateAllLeft":                  method_ptr_Uint16x8_RotateAllLeft,
		"(*Uint16x8).RotateAllRight":                 method_ptr_Uint16x8_RotateAllRight,
		"(*Uint16x8).SaturateToUint8":                method_ptr_Uint16x8_SaturateToUint8,
		"(*Uint16x8).SetElem":                        method_ptr_Uint16x8_SetElem,
		"(*Uint16x8).ShiftAllLeft":                   method_ptr_Uint16x8_ShiftAllLeft,
		"(*Uint16x8).ShiftAllRight":                  method_ptr_Uint16x8_ShiftAllRight,
		"(*Uint16x8).ShiftLeft":                      method_ptr_Uint16x8_ShiftLeft,
		"(*Uint16x8).ShiftRight":                     method_ptr_Uint16x8_ShiftRight,
		"(*Uint16x8).Store":                          method_ptr_Uint16x8_Store,
		"(*Uint16x8).StoreArray":                     method_ptr_Uint16x8_StoreArray,
		"(*Uint16x8).StorePart":                      method_ptr_Uint16x8_StorePart,
		"(*Uint16x8).String":                         method_ptr_Uint16x8_String,
		"(*Uint16x8).Sub":                            method_ptr_Uint16x8_Sub,
		"(*Uint16x8).SubSaturated":                   method_ptr_Uint16x8_SubSaturated,
		"(*Uint16x8).TruncToUint8":                   method_ptr_Uint16x8_TruncToUint8,
		"(*Uint16x8).Xor":                            method_ptr_Uint16x8_Xor,
		"(*Uint32x16).Add":                           method_ptr_Uint32x16_Add,
		"(*Uint32x16).And":                           method_ptr_Uint32x16_And,
		"(*Uint32x16).AndNot":                        method_ptr_Uint32x16_AndNot,
		"(*Uint32x16).BitsToFloat32":                 method_ptr_Uint32x16_BitsToFloat32,
		"(*Uint32x16).BitsToInt32":                   method_ptr_Uint32x16_BitsToInt32,
		"(*Uint32x16).Compress":                      method_ptr_Uint32x16_Compress,
		"(*Uint32x16).ConcatEven":                    method_ptr_Uint32x16_ConcatEven,
		"(*Uint32x16).ConcatLookupMod":               method_ptr_Uint32x16_ConcatLookupMod,
		"(*Uint32x16).ConcatOdd":                     method_ptr_Uint32x16_ConcatOdd,
		"(*Uint32x16).ConvertToFloat32":              method_ptr_Uint32x16_ConvertToFloat32,
		"(*Uint32x16).ConvertToFloat64":              method_ptr_Uint32x16_ConvertToFloat64,
		"(*Uint32x16).ConvertToInt32":                method_ptr_Uint32x16_ConvertToInt32,
		"(*Uint32x16).Equal":                         method_ptr_Uint32x16_Equal,
		"(*Uint32x16).Expand":                        method_ptr_Uint32x16_Expand,
		"(*Uint32x16).ExtendToUint64":                method_ptr_Uint32x16_ExtendToUint64,
		"(*Uint32x16).Greater":                       method_ptr_Uint32x16_Greater,
		"(*Uint32x16).GreaterEqual":                  method_ptr_Uint32x16_GreaterEqual,
		"(*Uint32x16).Hi":                            method_ptr_Uint32x16_Hi,
		"(*Uint32x16).HiToLo":                        method_ptr_Uint32x16_HiToLo,
		"(*Uint32x16).IfElse":                        method_ptr_Uint32x16_IfElse,
		"(*Uint32x16).InterleaveHi":                  method_ptr_Uint32x16_InterleaveHi,
		"(*Uint32x16).InterleaveLo":                  method_ptr_Uint32x16_InterleaveLo,
		"(*Uint32x16).LeadingZeros":                  method_ptr_Uint32x16_LeadingZeros,
		"(*Uint32x16).Len":                           method_ptr_Uint32x16_Len,
		"(*Uint32x16).Less":                          method_ptr_Uint32x16_Less,
		"(*Uint32x16).LessEqual":                     method_ptr_Uint32x16_LessEqual,
		"(*Uint32x16).Lo":                            method_ptr_Uint32x16_Lo,
		"(*Uint32x16).LookupMod":                     method_ptr_Uint32x16_LookupMod,
		"(*Uint32x16).Masked":                        method_ptr_Uint32x16_Masked,
		"(*Uint32x16).Max":                           method_ptr_Uint32x16_Max,
		"(*Uint32x16).Min":                           method_ptr_Uint32x16_Min,
		"(*Uint32x16).Mul":                           method_ptr_Uint32x16_Mul,
		"(*Uint32x16).Not":                           method_ptr_Uint32x16_Not,
		"(*Uint32x16).NotEqual":                      method_ptr_Uint32x16_NotEqual,
		"(*Uint32x16).OnesCount":                     method_ptr_Uint32x16_OnesCount,
		"(*Uint32x16).Or":                            method_ptr_Uint32x16_Or,
		"(*Uint32x16).ReduceMax":                     method_ptr_Uint32x16_ReduceMax,
		"(*Uint32x16).ReduceMin":                     method_ptr_Uint32x16_ReduceMin,
		"(*Uint32x16).ReduceSum":                     method_ptr_Uint32x16_ReduceSum,
		"(*Uint32x16).ReshapeToUint16s":              method_ptr_Uint32x16_ReshapeToUint16s,
		"(*Uint32x16).ReshapeToUint64s":              method_ptr_Uint32x16_ReshapeToUint64s,
		"(*Uint32x16).ReshapeToUint8s":               method_ptr_Uint32x16_ReshapeToUint8s,
		"(*Uint32x16).RotateAllLeft":                 method_ptr_Uint32x16_RotateAllLeft,
		"(*Uint32x16).RotateAllRight":                method_ptr_Uint32x16_RotateAllRight,
		"(*Uint32x16).RotateLeft":                    method_ptr_Uint32x16_RotateLeft,
		"(*Uint32x16).RotateRight":                   method_ptr_Uint32x16_RotateRight,
		"(*Uint32x16).SaturateToUint16":              method_ptr_Uint32x16_SaturateToUint16,
		"(*Uint32x16).SaturateToUint8":               method_ptr_Uint32x16_SaturateToUint8,
		"(*Uint32x16).SetHi":                         method_ptr_Uint32x16_SetHi,
		"(*Uint32x16).SetLo":                         method_ptr_Uint32x16_SetLo,
		"(*Uint32x16).ShiftAllLeft":                  method_ptr_Uint32x16_ShiftAllLeft,
		"(*Uint32x16).ShiftAllRight":                 method_ptr_Uint32x16_ShiftAllRight,
		"(*Uint32x16).ShiftLeft":                     method_ptr_Uint32x16_ShiftLeft,
		"(*Uint32x16).ShiftRight":                    method_ptr_Uint32x16_ShiftRight,
		"(*Uint32x16).Store":                         method_ptr_Uint32x16_Store,
		"(*Uint32x16).StoreArray":                    method_ptr_Uint32x16_StoreArray,
		"(*Uint32x16).StoreArrayMasked":              method_ptr_Uint32x16_StoreArrayMasked,
		"(*Uint32x16).StorePart":                     method_ptr_Uint32x16_StorePart,
		"(*Uint32x16).String":                        method_ptr_Uint32x16_String,
		"(*Uint32x16).Sub":                           method_ptr_Uint32x16_Sub,
		"(*Uint32x16).TruncToUint16":                 method_ptr_Uint32x16_TruncToUint16,
		"(*Uint32x16).TruncToUint8":                  method_ptr_Uint32x16_TruncToUint8,
		"(*Uint32x16).Xor":                           method_ptr_Uint32x16_Xor,
		"(*Uint32x4).Add":                            method_ptr_Uint32x4_Add,
		"(*Uint32x4).And":                            method_ptr_Uint32x4_And,
		"(*Uint32x4).AndNot":                         method_ptr_Uint32x4_AndNot,
		"(*Uint32x4).BitsToFloat32":                  method_ptr_Uint32x4_BitsToFloat32,
		"(*Uint32x4).BitsToInt32":                    method_ptr_Uint32x4_BitsToInt32,
		"(*Uint32x4).Compress":                       method_ptr_Uint32x4_Compress,
		"(*Uint32x4).ConcatAddPairs":                 method_ptr_Uint32x4_ConcatAddPairs,
		"(*Uint32x4).ConcatEven":                     method_ptr_Uint32x4_ConcatEven,
		"(*Uint32x4).ConcatLookupMod":                method_ptr_Uint32x4_ConcatLookupMod,
		"(*Uint32x4).ConcatOdd":                      method_ptr_Uint32x4_ConcatOdd,
		"(*Uint32x4).ConcatSubPairs":                 method_ptr_Uint32x4_ConcatSubPairs,
		"(*Uint32x4).ConvertToFloat32":               method_ptr_Uint32x4_ConvertToFloat32,
		"(*Uint32x4).ConvertToFloat64":               method_ptr_Uint32x4_ConvertToFloat64,
		"(*Uint32x4).ConvertToInt32":                 method_ptr_Uint32x4_ConvertToInt32,
		"(*Uint32x4).Elem":                           method_ptr_Uint32x4_Elem,
		"(*Uint32x4).Enlarge":                        method_ptr_Uint32x4_Enlarge,
		"(*Uint32x4).Equal":                          method_ptr_Uint32x4_Equal,
		"(*Uint32x4).Expand":                         method_ptr_Uint32x4_Expand,
		"(*Uint32x4).ExtendToUint64":                 method_ptr_Uint32x4_ExtendToUint64,
		"(*Uint32x4).Greater":                        method_ptr_Uint32x4_Greater,
		"(*Uint32x4).GreaterEqual":                   method_ptr_Uint32x4_GreaterEqual,
		"(*Uint32x4).HiToLo":                         method_ptr_Uint32x4_HiToLo,
		"(*Uint32x4).IfElse":                         method_ptr_Uint32x4_IfElse,
		"(*Uint32x4).InterleaveHi":                   method_ptr_Uint32x4_InterleaveHi,
		"(*Uint32x4).InterleaveLo":                   method_ptr_Uint32x4_InterleaveLo,
		"(*Uint32x4).IsZero":                         method_ptr_Uint32x4_IsZero,
		"(*Uint32x4).LeadingZeros":                   method_ptr_Uint32x4_LeadingZeros,
		"(*Uint32x4).Len":                            method_ptr_Uint32x4_Len,
		"(*Uint32x4).Less":                           method_ptr_Uint32x4_Less,
		"(*Uint32x4).LessEqual":                      method_ptr_Uint32x4_LessEqual,
		"(*Uint32x4).Masked":                         method_ptr_Uint32x4_Masked,
		"(*Uint32x4).Max":                            method_ptr_Uint32x4_Max,
		"(*Uint32x4).Min":                            method_ptr_Uint32x4_Min,
		"(*Uint32x4).Mul":                            method_ptr_Uint32x4_Mul,
		"(*Uint32x4).Not":                            method_ptr_Uint32x4_Not,
		"(*Uint32x4).NotEqual":                       method_ptr_Uint32x4_NotEqual,
		"(*Uint32x4).OnesCount":                      method_ptr_Uint32x4_OnesCount,
		"(*Uint32x4).Or":                             method_ptr_Uint32x4_Or,
		"(*Uint32x4).ReduceMax":                      method_ptr_Uint32x4_ReduceMax,
		"(*Uint32x4).ReduceMin":                      method_ptr_Uint32x4_ReduceMin,
		"(*Uint32x4).ReduceSum":                      method_ptr_Uint32x4_ReduceSum,
		"(*Uint32x4).ReshapeToUint16s":               method_ptr_Uint32x4_ReshapeToUint16s,
		"(*Uint32x4).ReshapeToUint64s":               method_ptr_Uint32x4_ReshapeToUint64s,
		"(*Uint32x4).ReshapeToUint8s":                method_ptr_Uint32x4_ReshapeToUint8s,
		"(*Uint32x4).RotateAllLeft":                  method_ptr_Uint32x4_RotateAllLeft,
		"(*Uint32x4).RotateAllRight":                 method_ptr_Uint32x4_RotateAllRight,
		"(*Uint32x4).RotateLeft":                     method_ptr_Uint32x4_RotateLeft,
		"(*Uint32x4).RotateRight":                    method_ptr_Uint32x4_RotateRight,
		"(*Uint32x4).SaturateToUint16":               method_ptr_Uint32x4_SaturateToUint16,
		"(*Uint32x4).SaturateToUint8":                method_ptr_Uint32x4_SaturateToUint8,
		"(*Uint32x4).SetElem":                        method_ptr_Uint32x4_SetElem,
		"(*Uint32x4).ShiftAllLeft":                   method_ptr_Uint32x4_ShiftAllLeft,
		"(*Uint32x4).ShiftAllRight":                  method_ptr_Uint32x4_ShiftAllRight,
		"(*Uint32x4).ShiftLeft":                      method_ptr_Uint32x4_ShiftLeft,
		"(*Uint32x4).ShiftRight":                     method_ptr_Uint32x4_ShiftRight,
		"(*Uint32x4).Store":                          method_ptr_Uint32x4_Store,
		"(*Uint32x4).StoreArray":                     method_ptr_Uint32x4_StoreArray,
		"(*Uint32x4).StoreArrayMasked":               method_ptr_Uint32x4_StoreArrayMasked,
		"(*Uint32x4).StorePart":                      method_ptr_Uint32x4_StorePart,
		"(*Uint32x4).String":                         method_ptr_Uint32x4_String,
		"(*Uint32x4).Sub":                            method_ptr_Uint32x4_Sub,
		"(*Uint32x4).TruncToUint16":                  method_ptr_Uint32x4_TruncToUint16,
		"(*Uint32x4).TruncToUint8":                   method_ptr_Uint32x4_TruncToUint8,
		"(*Uint32x4).Xor":                            method_ptr_Uint32x4_Xor,
		"(*Uint32x8).Add":                            method_ptr_Uint32x8_Add,
		"(*Uint32x8).And":                            method_ptr_Uint32x8_And,
		"(*Uint32x8).AndNot":                         method_ptr_Uint32x8_AndNot,
		"(*Uint32x8).BitsToFloat32":                  method_ptr_Uint32x8_BitsToFloat32,
		"(*Uint32x8).BitsToInt32":                    method_ptr_Uint32x8_BitsToInt32,
		"(*Uint32x8).Compress":                       method_ptr_Uint32x8_Compress,
		"(*Uint32x8).ConcatAddPairsGrouped":          method_ptr_Uint32x8_ConcatAddPairsGrouped,
		"(*Uint32x8).ConcatEven":                     method_ptr_Uint32x8_ConcatEven,
		"(*Uint32x8).ConcatLookupMod":                method_ptr_Uint32x8_ConcatLookupMod,
		"(*Uint32x8).ConcatOdd":                      method_ptr_Uint32x8_ConcatOdd,
		"(*Uint32x8).ConcatSubPairsGrouped":          method_ptr_Uint32x8_ConcatSubPairsGrouped,
		"(*Uint32x8).ConvertToFloat32":               method_ptr_Uint32x8_ConvertToFloat32,
		"(*Uint32x8).ConvertToFloat64":               method_ptr_Uint32x8_ConvertToFloat64,
		"(*Uint32x8).ConvertToInt32":                 method_ptr_Uint32x8_ConvertToInt32,
		"(*Uint32x8).Enlarge":                        method_ptr_Uint32x8_Enlarge,
		"(*Uint32x8).Equal":                          method_ptr_Uint32x8_Equal,
		"(*Uint32x8).Expand":                         method_ptr_Uint32x8_Expand,
		"(*Uint32x8).ExtendToUint64":                 method_ptr_Uint32x8_ExtendToUint64,
		"(*Uint32x8).Greater":                        method_ptr_Uint32x8_Greater,
		"(*Uint32x8).GreaterEqual":                   method_ptr_Uint32x8_GreaterEqual,
		"(*Uint32x8).Hi":                             method_ptr_Uint32x8_Hi,
		"(*Uint32x8).HiToLo":                         method_ptr_Uint32x8_HiToLo,
		"(*Uint32x8).IfElse":                         method_ptr_Uint32x8_IfElse,
		"(*Uint32x8).InterleaveHi":                   method_ptr_Uint32x8_InterleaveHi,
		"(*Uint32x8).InterleaveLo":                   method_ptr_Uint32x8_InterleaveLo,
		"(*Uint32x8).IsZero":                         method_ptr_Uint32x8_IsZero,
		"(*Uint32x8).LeadingZeros":                   method_ptr_Uint32x8_LeadingZeros,
		"(*Uint32x8).Len":                            method_ptr_Uint32x8_Len,
		"(*Uint32x8).Less":                           method_ptr_Uint32x8_Less,
		"(*Uint32x8).LessEqual":                      method_ptr_Uint32x8_LessEqual,
		"(*Uint32x8).Lo":                             method_ptr_Uint32x8_Lo,
		"(*Uint32x8).LookupMod":                      method_ptr_Uint32x8_LookupMod,
		"(*Uint32x8).Masked":                         method_ptr_Uint32x8_Masked,
		"(*Uint32x8).Max":                            method_ptr_Uint32x8_Max,
		"(*Uint32x8).Min":                            method_ptr_Uint32x8_Min,
		"(*Uint32x8).Mul":                            method_ptr_Uint32x8_Mul,
		"(*Uint32x8).Not":                            method_ptr_Uint32x8_Not,
		"(*Uint32x8).NotEqual":                       method_ptr_Uint32x8_NotEqual,
		"(*Uint32x8).OnesCount":                      method_ptr_Uint32x8_OnesCount,
		"(*Uint32x8).Or":                             method_ptr_Uint32x8_Or,
		"(*Uint32x8).ReduceMax":                      method_ptr_Uint32x8_ReduceMax,
		"(*Uint32x8).ReduceMin":                      method_ptr_Uint32x8_ReduceMin,
		"(*Uint32x8).ReduceSum":                      method_ptr_Uint32x8_ReduceSum,
		"(*Uint32x8).ReshapeToUint16s":               method_ptr_Uint32x8_ReshapeToUint16s,
		"(*Uint32x8).ReshapeToUint64s":               method_ptr_Uint32x8_ReshapeToUint64s,
		"(*Uint32x8).ReshapeToUint8s":                method_ptr_Uint32x8_ReshapeToUint8s,
		"(*Uint32x8).RotateAllLeft":                  method_ptr_Uint32x8_RotateAllLeft,
		"(*Uint32x8).RotateAllRight":                 method_ptr_Uint32x8_RotateAllRight,
		"(*Uint32x8).RotateLeft":                     method_ptr_Uint32x8_RotateLeft,
		"(*Uint32x8).RotateRight":                    method_ptr_Uint32x8_RotateRight,
		"(*Uint32x8).SaturateToUint16":               method_ptr_Uint32x8_SaturateToUint16,
		"(*Uint32x8).SaturateToUint8":                method_ptr_Uint32x8_SaturateToUint8,
		"(*Uint32x8).SetHi":                          method_ptr_Uint32x8_SetHi,
		"(*Uint32x8).SetLo":                          method_ptr_Uint32x8_SetLo,
		"(*Uint32x8).ShiftAllLeft":                   method_ptr_Uint32x8_ShiftAllLeft,
		"(*Uint32x8).ShiftAllRight":                  method_ptr_Uint32x8_ShiftAllRight,
		"(*Uint32x8).ShiftLeft":                      method_ptr_Uint32x8_ShiftLeft,
		"(*Uint32x8).ShiftRight":                     method_ptr_Uint32x8_ShiftRight,
		"(*Uint32x8).Store":                          method_ptr_Uint32x8_Store,
		"(*Uint32x8).StoreArray":                     method_ptr_Uint32x8_StoreArray,
		"(*Uint32x8).StoreArrayMasked":               method_ptr_Uint32x8_StoreArrayMasked,
		"(*Uint32x8).StorePart":                      method_ptr_Uint32x8_StorePart,
		"(*Uint32x8).String":                         method_ptr_Uint32x8_String,
		"(*Uint32x8).Sub":                            method_ptr_Uint32x8_Sub,
		"(*Uint32x8).TruncToUint16":                  method_ptr_Uint32x8_TruncToUint16,
		"(*Uint32x8).TruncToUint8":                   method_ptr_Uint32x8_TruncToUint8,
		"(*Uint32x8).Xor":                            method_ptr_Uint32x8_Xor,
		"(*Uint64x2).Add":                            method_ptr_Uint64x2_Add,
		"(*Uint64x2).And":                            method_ptr_Uint64x2_And,
		"(*Uint64x2).AndNot":                         method_ptr_Uint64x2_AndNot,
		"(*Uint64x2).BitsToFloat64":                  method_ptr_Uint64x2_BitsToFloat64,
		"(*Uint64x2).BitsToInt64":                    method_ptr_Uint64x2_BitsToInt64,
		"(*Uint64x2).CarrylessMulEven":               method_ptr_Uint64x2_CarrylessMulEven,
		"(*Uint64x2).CarrylessMulEvenOdd":            method_ptr_Uint64x2_CarrylessMulEvenOdd,
		"(*Uint64x2).CarrylessMulOdd":                method_ptr_Uint64x2_CarrylessMulOdd,
		"(*Uint64x2).CarrylessMulOddEven":            method_ptr_Uint64x2_CarrylessMulOddEven,
		"(*Uint64x2).Compress":                       method_ptr_Uint64x2_Compress,
		"(*Uint64x2).ConcatEven":                     method_ptr_Uint64x2_ConcatEven,
		"(*Uint64x2).ConcatLookupMod":                method_ptr_Uint64x2_ConcatLookupMod,
		"(*Uint64x2).ConcatOdd":                      method_ptr_Uint64x2_ConcatOdd,
		"(*Uint64x2).ConvertToFloat32":               method_ptr_Uint64x2_ConvertToFloat32,
		"(*Uint64x2).ConvertToFloat64":               method_ptr_Uint64x2_ConvertToFloat64,
		"(*Uint64x2).ConvertToInt64":                 method_ptr_Uint64x2_ConvertToInt64,
		"(*Uint64x2).Elem":                           method_ptr_Uint64x2_Elem,
		"(*Uint64x2).Enlarge":                        method_ptr_Uint64x2_Enlarge,
		"(*Uint64x2).Equal":                          method_ptr_Uint64x2_Equal,
		"(*Uint64x2).Expand":                         method_ptr_Uint64x2_Expand,
		"(*Uint64x2).Greater":                        method_ptr_Uint64x2_Greater,
		"(*Uint64x2).GreaterEqual":                   method_ptr_Uint64x2_GreaterEqual,
		"(*Uint64x2).HiToLo":                         method_ptr_Uint64x2_HiToLo,
		"(*Uint64x2).IfElse":                         method_ptr_Uint64x2_IfElse,
		"(*Uint64x2).InterleaveHi":                   method_ptr_Uint64x2_InterleaveHi,
		"(*Uint64x2).InterleaveLo":                   method_ptr_Uint64x2_InterleaveLo,
		"(*Uint64x2).IsZero":                         method_ptr_Uint64x2_IsZero,
		"(*Uint64x2).LeadingZeros":                   method_ptr_Uint64x2_LeadingZeros,
		"(*Uint64x2).Len":                            method_ptr_Uint64x2_Len,
		"(*Uint64x2).Less":                           method_ptr_Uint64x2_Less,
		"(*Uint64x2).LessEqual":                      method_ptr_Uint64x2_LessEqual,
		"(*Uint64x2).Masked":                         method_ptr_Uint64x2_Masked,
		"(*Uint64x2).Max":                            method_ptr_Uint64x2_Max,
		"(*Uint64x2).Min":                            method_ptr_Uint64x2_Min,
		"(*Uint64x2).Mul":                            method_ptr_Uint64x2_Mul,
		"(*Uint64x2).Not":                            method_ptr_Uint64x2_Not,
		"(*Uint64x2).NotEqual":                       method_ptr_Uint64x2_NotEqual,
		"(*Uint64x2).OnesCount":                      method_ptr_Uint64x2_OnesCount,
		"(*Uint64x2).Or":                             method_ptr_Uint64x2_Or,
		"(*Uint64x2).ReduceMax":                      method_ptr_Uint64x2_ReduceMax,
		"(*Uint64x2).ReduceMin":                      method_ptr_Uint64x2_ReduceMin,
		"(*Uint64x2).ReshapeToUint16s":               method_ptr_Uint64x2_ReshapeToUint16s,
		"(*Uint64x2).ReshapeToUint32s":               method_ptr_Uint64x2_ReshapeToUint32s,
		"(*Uint64x2).ReshapeToUint8s":                method_ptr_Uint64x2_ReshapeToUint8s,
		"(*Uint64x2).RotateAllLeft":                  method_ptr_Uint64x2_RotateAllLeft,
		"(*Uint64x2).RotateAllRight":                 method_ptr_Uint64x2_RotateAllRight,
		"(*Uint64x2).RotateLeft":                     method_ptr_Uint64x2_RotateLeft,
		"(*Uint64x2).RotateRight":                    method_ptr_Uint64x2_RotateRight,
		"(*Uint64x2).SaturateToUint16":               method_ptr_Uint64x2_SaturateToUint16,
		"(*Uint64x2).SaturateToUint32":               method_ptr_Uint64x2_SaturateToUint32,
		"(*Uint64x2).SaturateToUint8":                method_ptr_Uint64x2_SaturateToUint8,
		"(*Uint64x2).SetElem":                        method_ptr_Uint64x2_SetElem,
		"(*Uint64x2).ShiftAllLeft":                   method_ptr_Uint64x2_ShiftAllLeft,
		"(*Uint64x2).ShiftAllRight":                  method_ptr_Uint64x2_ShiftAllRight,
		"(*Uint64x2).ShiftLeft":                      method_ptr_Uint64x2_ShiftLeft,
		"(*Uint64x2).ShiftRight":                     method_ptr_Uint64x2_ShiftRight,
		"(*Uint64x2).Store":                          method_ptr_Uint64x2_Store,
		"(*Uint64x2).StoreArray":                     method_ptr_Uint64x2_StoreArray,
		"(*Uint64x2).StoreArrayMasked":               method_ptr_Uint64x2_StoreArrayMasked,
		"(*Uint64x2).StorePart":                      method_ptr_Uint64x2_StorePart,
		"(*Uint64x2).String":                         method_ptr_Uint64x2_String,
		"(*Uint64x2).Sub":                            method_ptr_Uint64x2_Sub,
		"(*Uint64x2).TruncToUint16":                  method_ptr_Uint64x2_TruncToUint16,
		"(*Uint64x2).TruncToUint32":                  method_ptr_Uint64x2_TruncToUint32,
		"(*Uint64x2).TruncToUint8":                   method_ptr_Uint64x2_TruncToUint8,
		"(*Uint64x2).Xor":                            method_ptr_Uint64x2_Xor,
		"(*Uint64x4).Add":                            method_ptr_Uint64x4_Add,
		"(*Uint64x4).And":                            method_ptr_Uint64x4_And,
		"(*Uint64x4).AndNot":                         method_ptr_Uint64x4_AndNot,
		"(*Uint64x4).BitsToFloat64":                  method_ptr_Uint64x4_BitsToFloat64,
		"(*Uint64x4).BitsToInt64":                    method_ptr_Uint64x4_BitsToInt64,
		"(*Uint64x4).CarrylessMulEven":               method_ptr_Uint64x4_CarrylessMulEven,
		"(*Uint64x4).CarrylessMulEvenOdd":            method_ptr_Uint64x4_CarrylessMulEvenOdd,
		"(*Uint64x4).CarrylessMulOdd":                method_ptr_Uint64x4_CarrylessMulOdd,
		"(*Uint64x4).CarrylessMulOddEven":            method_ptr_Uint64x4_CarrylessMulOddEven,
		"(*Uint64x4).Compress":                       method_ptr_Uint64x4_Compress,
		"(*Uint64x4).ConcatEven":                     method_ptr_Uint64x4_ConcatEven,
		"(*Uint64x4).ConcatLookupMod":                method_ptr_Uint64x4_ConcatLookupMod,
		"(*Uint64x4).ConcatOdd":                      method_ptr_Uint64x4_ConcatOdd,
		"(*Uint64x4).ConvertToFloat32":               method_ptr_Uint64x4_ConvertToFloat32,
		"(*Uint64x4).ConvertToFloat64":               method_ptr_Uint64x4_ConvertToFloat64,
		"(*Uint64x4).ConvertToInt64":                 method_ptr_Uint64x4_ConvertToInt64,
		"(*Uint64x4).Enlarge":                        method_ptr_Uint64x4_Enlarge,
		"(*Uint64x4).Equal":                          method_ptr_Uint64x4_Equal,
		"(*Uint64x4).Expand":                         method_ptr_Uint64x4_Expand,
		"(*Uint64x4).Greater":                        method_ptr_Uint64x4_Greater,
		"(*Uint64x4).GreaterEqual":                   method_ptr_Uint64x4_GreaterEqual,
		"(*Uint64x4).Hi":                             method_ptr_Uint64x4_Hi,
		"(*Uint64x4).HiToLo":                         method_ptr_Uint64x4_HiToLo,
		"(*Uint64x4).IfElse":                         method_ptr_Uint64x4_IfElse,
		"(*Uint64x4).InterleaveHi":                   method_ptr_Uint64x4_InterleaveHi,
		"(*Uint64x4).InterleaveLo":                   method_ptr_Uint64x4_InterleaveLo,
		"(*Uint64x4).IsZero":                         method_ptr_Uint64x4_IsZero,
		"(*Uint64x4).LeadingZeros":                   method_ptr_Uint64x4_LeadingZeros,
		"(*Uint64x4).Len":                            method_ptr_Uint64x4_Len,
		"(*Uint64x4).Less":                           method_ptr_Uint64x4_Less,
		"(*Uint64x4).LessEqual":                      method_ptr_Uint64x4_LessEqual,
		"(*Uint64x4).Lo":                             method_ptr_Uint64x4_Lo,
		"(*Uint64x4).LookupMod":                      method_ptr_Uint64x4_LookupMod,
		"(*Uint64x4).Masked":                         method_ptr_Uint64x4_Masked,
		"(*Uint64x4).Max":                            method_ptr_Uint64x4_Max,
		"(*Uint64x4).Min":                            method_ptr_Uint64x4_Min,
		"(*Uint64x4).Mul":                            method_ptr_Uint64x4_Mul,
		"(*Uint64x4).Not":                            method_ptr_Uint64x4_Not,
		"(*Uint64x4).NotEqual":                       method_ptr_Uint64x4_NotEqual,
		"(*Uint64x4).OnesCount":                      method_ptr_Uint64x4_OnesCount,
		"(*Uint64x4).Or":                             method_ptr_Uint64x4_Or,
		"(*Uint64x4).ReduceMax":                      method_ptr_Uint64x4_ReduceMax,
		"(*Uint64x4).ReduceMin":                      method_ptr_Uint64x4_ReduceMin,
		"(*Uint64x4).ReshapeToUint16s":               method_ptr_Uint64x4_ReshapeToUint16s,
		"(*Uint64x4).ReshapeToUint32s":               method_ptr_Uint64x4_ReshapeToUint32s,
		"(*Uint64x4).ReshapeToUint8s":                method_ptr_Uint64x4_ReshapeToUint8s,
		"(*Uint64x4).RotateAllLeft":                  method_ptr_Uint64x4_RotateAllLeft,
		"(*Uint64x4).RotateAllRight":                 method_ptr_Uint64x4_RotateAllRight,
		"(*Uint64x4).RotateLeft":                     method_ptr_Uint64x4_RotateLeft,
		"(*Uint64x4).RotateRight":                    method_ptr_Uint64x4_RotateRight,
		"(*Uint64x4).SaturateToUint16":               method_ptr_Uint64x4_SaturateToUint16,
		"(*Uint64x4).SaturateToUint32":               method_ptr_Uint64x4_SaturateToUint32,
		"(*Uint64x4).SaturateToUint8":                method_ptr_Uint64x4_SaturateToUint8,
		"(*Uint64x4).SetHi":                          method_ptr_Uint64x4_SetHi,
		"(*Uint64x4).SetLo":                          method_ptr_Uint64x4_SetLo,
		"(*Uint64x4).ShiftAllLeft":                   method_ptr_Uint64x4_ShiftAllLeft,
		"(*Uint64x4).ShiftAllRight":                  method_ptr_Uint64x4_ShiftAllRight,
		"(*Uint64x4).ShiftLeft":                      method_ptr_Uint64x4_ShiftLeft,
		"(*Uint64x4).ShiftRight":                     method_ptr_Uint64x4_ShiftRight,
		"(*Uint64x4).Store":                          method_ptr_Uint64x4_Store,
		"(*Uint64x4).StoreArray":                     method_ptr_Uint64x4_StoreArray,
		"(*Uint64x4).StoreArrayMasked":               method_ptr_Uint64x4_StoreArrayMasked,
		"(*Uint64x4).StorePart":                      method_ptr_Uint64x4_StorePart,
		"(*Uint64x4).String":                         method_ptr_Uint64x4_String,
		"(*Uint64x4).Sub":                            method_ptr_Uint64x4_Sub,
		"(*Uint64x4).TruncToUint16":                  method_ptr_Uint64x4_TruncToUint16,
		"(*Uint64x4).TruncToUint32":                  method_ptr_Uint64x4_TruncToUint32,
		"(*Uint64x4).TruncToUint8":                   method_ptr_Uint64x4_TruncToUint8,
		"(*Uint64x4).Xor":                            method_ptr_Uint64x4_Xor,
		"(*Uint64x8).Add":                            method_ptr_Uint64x8_Add,
		"(*Uint64x8).And":                            method_ptr_Uint64x8_And,
		"(*Uint64x8).AndNot":                         method_ptr_Uint64x8_AndNot,
		"(*Uint64x8).BitsToFloat64":                  method_ptr_Uint64x8_BitsToFloat64,
		"(*Uint64x8).BitsToInt64":                    method_ptr_Uint64x8_BitsToInt64,
		"(*Uint64x8).CarrylessMulEven":               method_ptr_Uint64x8_CarrylessMulEven,
		"(*Uint64x8).CarrylessMulEvenOdd":            method_ptr_Uint64x8_CarrylessMulEvenOdd,
		"(*Uint64x8).CarrylessMulOdd":                method_ptr_Uint64x8_CarrylessMulOdd,
		"(*Uint64x8).CarrylessMulOddEven":            method_ptr_Uint64x8_CarrylessMulOddEven,
		"(*Uint64x8).Compress":                       method_ptr_Uint64x8_Compress,
		"(*Uint64x8).ConcatEven":                     method_ptr_Uint64x8_ConcatEven,
		"(*Uint64x8).ConcatLookupMod":                method_ptr_Uint64x8_ConcatLookupMod,
		"(*Uint64x8).ConcatOdd":                      method_ptr_Uint64x8_ConcatOdd,
		"(*Uint64x8).ConvertToFloat32":               method_ptr_Uint64x8_ConvertToFloat32,
		"(*Uint64x8).ConvertToFloat64":               method_ptr_Uint64x8_ConvertToFloat64,
		"(*Uint64x8).ConvertToInt64":                 method_ptr_Uint64x8_ConvertToInt64,
		"(*Uint64x8).Equal":                          method_ptr_Uint64x8_Equal,
		"(*Uint64x8).Expand":                         method_ptr_Uint64x8_Expand,
		"(*Uint64x8).Greater":                        method_ptr_Uint64x8_Greater,
		"(*Uint64x8).GreaterEqual":                   method_ptr_Uint64x8_GreaterEqual,
		"(*Uint64x8).Hi":                             method_ptr_Uint64x8_Hi,
		"(*Uint64x8).HiToLo":                         method_ptr_Uint64x8_HiToLo,
		"(*Uint64x8).IfElse":                         method_ptr_Uint64x8_IfElse,
		"(*Uint64x8).InterleaveHi":                   method_ptr_Uint64x8_InterleaveHi,
		"(*Uint64x8).InterleaveLo":                   method_ptr_Uint64x8_InterleaveLo,
		"(*Uint64x8).LeadingZeros":                   method_ptr_Uint64x8_LeadingZeros,
		"(*Uint64x8).Len":                            method_ptr_Uint64x8_Len,
		"(*Uint64x8).Less":                           method_ptr_Uint64x8_Less,
		"(*Uint64x8).LessEqual":                      method_ptr_Uint64x8_LessEqual,
		"(*Uint64x8).Lo":                             method_ptr_Uint64x8_Lo,
		"(*Uint64x8).LookupMod":                      method_ptr_Uint64x8_LookupMod,
		"(*Uint64x8).Masked":                         method_ptr_Uint64x8_Masked,
		"(*Uint64x8).Max":                            method_ptr_Uint64x8_Max,
		"(*Uint64x8).Min":                            method_ptr_Uint64x8_Min,
		"(*Uint64x8).Mul":                            method_ptr_Uint64x8_Mul,
		"(*Uint64x8).Not":                            method_ptr_Uint64x8_Not,
		"(*Uint64x8).NotEqual":                       method_ptr_Uint64x8_NotEqual,
		"(*Uint64x8).OnesCount":                      method_ptr_Uint64x8_OnesCount,
		"(*Uint64x8).Or":                             method_ptr_Uint64x8_Or,
		"(*Uint64x8).ReduceMax":                      method_ptr_Uint64x8_ReduceMax,
		"(*Uint64x8).ReduceMin":                      method_ptr_Uint64x8_ReduceMin,
		"(*Uint64x8).ReshapeToUint16s":               method_ptr_Uint64x8_ReshapeToUint16s,
		"(*Uint64x8).ReshapeToUint32s":               method_ptr_Uint64x8_ReshapeToUint32s,
		"(*Uint64x8).ReshapeToUint8s":                method_ptr_Uint64x8_ReshapeToUint8s,
		"(*Uint64x8).RotateAllLeft":                  method_ptr_Uint64x8_RotateAllLeft,
		"(*Uint64x8).RotateAllRight":                 method_ptr_Uint64x8_RotateAllRight,
		"(*Uint64x8).RotateLeft":                     method_ptr_Uint64x8_RotateLeft,
		"(*Uint64x8).RotateRight":                    method_ptr_Uint64x8_RotateRight,
		"(*Uint64x8).SaturateToUint16":               method_ptr_Uint64x8_SaturateToUint16,
		"(*Uint64x8).SaturateToUint32":               method_ptr_Uint64x8_SaturateToUint32,
		"(*Uint64x8).SaturateToUint8":                method_ptr_Uint64x8_SaturateToUint8,
		"(*Uint64x8).SetHi":                          method_ptr_Uint64x8_SetHi,
		"(*Uint64x8).SetLo":                          method_ptr_Uint64x8_SetLo,
		"(*Uint64x8).ShiftAllLeft":                   method_ptr_Uint64x8_ShiftAllLeft,
		"(*Uint64x8).ShiftAllRight":                  method_ptr_Uint64x8_ShiftAllRight,
		"(*Uint64x8).ShiftLeft":                      method_ptr_Uint64x8_ShiftLeft,
		"(*Uint64x8).ShiftRight":                     method_ptr_Uint64x8_ShiftRight,
		"(*Uint64x8).Store":                          method_ptr_Uint64x8_Store,
		"(*Uint64x8).StoreArray":                     method_ptr_Uint64x8_StoreArray,
		"(*Uint64x8).StoreArrayMasked":               method_ptr_Uint64x8_StoreArrayMasked,
		"(*Uint64x8).StorePart":                      method_ptr_Uint64x8_StorePart,
		"(*Uint64x8).String":                         method_ptr_Uint64x8_String,
		"(*Uint64x8).Sub":                            method_ptr_Uint64x8_Sub,
		"(*Uint64x8).TruncToUint16":                  method_ptr_Uint64x8_TruncToUint16,
		"(*Uint64x8).TruncToUint32":                  method_ptr_Uint64x8_TruncToUint32,
		"(*Uint64x8).TruncToUint8":                   method_ptr_Uint64x8_TruncToUint8,
		"(*Uint64x8).Xor":                            method_ptr_Uint64x8_Xor,
		"(*Uint8x16).Add":                            method_ptr_Uint8x16_Add,
		"(*Uint8x16).AddSaturated":                   method_ptr_Uint8x16_AddSaturated,
		"(*Uint8x16).And":                            method_ptr_Uint8x16_And,
		"(*Uint8x16).AndNot":                         method_ptr_Uint8x16_AndNot,
		"(*Uint8x16).Average":                        method_ptr_Uint8x16_Average,
		"(*Uint8x16).BitsToInt8":                     method_ptr_Uint8x16_BitsToInt8,
		"(*Uint8x16).Compress":                       method_ptr_Uint8x16_Compress,
		"(*Uint8x16).ConcatEven":                     method_ptr_Uint8x16_ConcatEven,
		"(*Uint8x16).ConcatLookupMod":                method_ptr_Uint8x16_ConcatLookupMod,
		"(*Uint8x16).ConcatOdd":                      method_ptr_Uint8x16_ConcatOdd,
		"(*Uint8x16).ConcatWindow":                   method_ptr_Uint8x16_ConcatWindow,
		"(*Uint8x16).ConvertToInt8":                  method_ptr_Uint8x16_ConvertToInt8,
		"(*Uint8x16).DotProductPairsSaturated":       method_ptr_Uint8x16_DotProductPairsSaturated,
		"(*Uint8x16).Elem":                           method_ptr_Uint8x16_Elem,
		"(*Uint8x16).Enlarge":                        method_ptr_Uint8x16_Enlarge,
		"(*Uint8x16).Equal":                          method_ptr_Uint8x16_Equal,
		"(*Uint8x16).Expand":                         method_ptr_Uint8x16_Expand,
		"(*Uint8x16).ExtendToUint16":                 method_ptr_Uint8x16_ExtendToUint16,
		"(*Uint8x16).ExtendToUint32":                 method_ptr_Uint8x16_ExtendToUint32,
		"(*Uint8x16).ExtendToUint64":                 method_ptr_Uint8x16_ExtendToUint64,
		"(*Uint8x16).Greater":                        method_ptr_Uint8x16_Greater,
		"(*Uint8x16).GreaterEqual":                   method_ptr_Uint8x16_GreaterEqual,
		"(*Uint8x16).HiToLo":                         method_ptr_Uint8x16_HiToLo,
		"(*Uint8x16).IfElse":                         method_ptr_Uint8x16_IfElse,
		"(*Uint8x16).InterleaveHi":                   method_ptr_Uint8x16_InterleaveHi,
		"(*Uint8x16).InterleaveLo":                   method_ptr_Uint8x16_InterleaveLo,
		"(*Uint8x16).IsZero":                         method_ptr_Uint8x16_IsZero,
		"(*Uint8x16).Len":                            method_ptr_Uint8x16_Len,
		"(*Uint8x16).Less":                           method_ptr_Uint8x16_Less,
		"(*Uint8x16).LessEqual":                      method_ptr_Uint8x16_LessEqual,
		"(*Uint8x16).LookupMod":                      method_ptr_Uint8x16_LookupMod,
		"(*Uint8x16).LookupModOrZero":                method_ptr_Uint8x16_LookupModOrZero,
		"(*Uint8x16).LookupOrZero":                   method_ptr_Uint8x16_LookupOrZero,
		"(*Uint8x16).Masked":                         method_ptr_Uint8x16_Masked,
		"(*Uint8x16).Max":                            method_ptr_Uint8x16_Max,
		"(*Uint8x16).Min":                            method_ptr_Uint8x16_Min,
		"(*Uint8x16).Mul":                            method_ptr_Uint8x16_Mul,
		"(*Uint8x16).Not":                            method_ptr_Uint8x16_Not,
		"(*Uint8x16).NotEqual":                       method_ptr_Uint8x16_NotEqual,
		"(*Uint8x16).OnesCount":                      method_ptr_Uint8x16_OnesCount,
		"(*Uint8x16).Or":                             method_ptr_Uint8x16_Or,
		"(*Uint8x16).ReduceMax":                      method_ptr_Uint8x16_ReduceMax,
		"(*Uint8x16).ReduceMin":                      method_ptr_Uint8x16_ReduceMin,
		"(*Uint8x16).ReduceSum":                      method_ptr_Uint8x16_ReduceSum,
		"(*Uint8x16).ReshapeToUint16s":               method_ptr_Uint8x16_ReshapeToUint16s,
		"(*Uint8x16).ReshapeToUint32s":               method_ptr_Uint8x16_ReshapeToUint32s,
		"(*Uint8x16).ReshapeToUint64s":               method_ptr_Uint8x16_ReshapeToUint64s,
		"(*Uint8x16).SetElem":                        method_ptr_Uint8x16_SetElem,
		"(*Uint8x16).Store":                          method_ptr_Uint8x16_Store,
		"(*Uint8x16).StoreArray":                     method_ptr_Uint8x16_StoreArray,
		"(*Uint8x16).StorePart":                      method_ptr_Uint8x16_StorePart,
		"(*Uint8x16).String":                         method_ptr_Uint8x16_String,
		"(*Uint8x16).Sub":                            method_ptr_Uint8x16_Sub,
		"(*Uint8x16).SubSaturated":                   method_ptr_Uint8x16_SubSaturated,
		"(*Uint8x16).SumOf8AbsDiff":                  method_ptr_Uint8x16_SumOf8AbsDiff,
		"(*Uint8x16).Xor":                            method_ptr_Uint8x16_Xor,
		"(*Uint8x32).Add":                            method_ptr_Uint8x32_Add,
		"(*Uint8x32).AddSaturated":                   method_ptr_Uint8x32_AddSaturated,
		"(*Uint8x32).And":                            method_ptr_Uint8x32_And,
		"(*Uint8x32).AndNot":                         method_ptr_Uint8x32_AndNot,
		"(*Uint8x32).Average":                        method_ptr_Uint8x32_Average,
		"(*Uint8x32).BitsToInt8":                     method_ptr_Uint8x32_BitsToInt8,
		"(*Uint8x32).Compress":                       method_ptr_Uint8x32_Compress,
		"(*Uint8x32).ConcatEven":                     method_ptr_Uint8x32_ConcatEven,
		"(*Uint8x32).ConcatLookupMod":                method_ptr_Uint8x32_ConcatLookupMod,
		"(*Uint8x32).ConcatOdd":                      method_ptr_Uint8x32_ConcatOdd,
		"(*Uint8x32).ConcatWindowGrouped":            method_ptr_Uint8x32_ConcatWindowGrouped,
		"(*Uint8x32).ConvertToInt8":                  method_ptr_Uint8x32_ConvertToInt8,
		"(*Uint8x32).DotProductPairsSaturated":       method_ptr_Uint8x32_DotProductPairsSaturated,
		"(*Uint8x32).Enlarge":                        method_ptr_Uint8x32_Enlarge,
		"(*Uint8x32).Equal":                          method_ptr_Uint8x32_Equal,
		"(*Uint8x32).Expand":                         method_ptr_Uint8x32_Expand,
		"(*Uint8x32).ExtendToUint16":                 method_ptr_Uint8x32_ExtendToUint16,
		"(*Uint8x32).ExtendToUint32":                 method_ptr_Uint8x32_ExtendToUint32,
		"(*Uint8x32).ExtendToUint64":                 method_ptr_Uint8x32_ExtendToUint64,
		"(*Uint8x32).Greater":                        method_ptr_Uint8x32_Greater,
		"(*Uint8x32).GreaterEqual":                   method_ptr_Uint8x32_GreaterEqual,
		"(*Uint8x32).Hi":                             method_ptr_Uint8x32_Hi,
		"(*Uint8x32).HiToLo":                         method_ptr_Uint8x32_HiToLo,
		"(*Uint8x32).IfElse":                         method_ptr_Uint8x32_IfElse,
		"(*Uint8x32).InterleaveHi":                   method_ptr_Uint8x32_InterleaveHi,
		"(*Uint8x32).InterleaveLo":                   method_ptr_Uint8x32_InterleaveLo,
		"(*Uint8x32).IsZero":                         method_ptr_Uint8x32_IsZero,
		"(*Uint8x32).Len":                            method_ptr_Uint8x32_Len,
		"(*Uint8x32).Less":                           method_ptr_Uint8x32_Less,
		"(*Uint8x32).LessEqual":                      method_ptr_Uint8x32_LessEqual,
		"(*Uint8x32).Lo":                             method_ptr_Uint8x32_Lo,
		"(*Uint8x32).LookupMod":                      method_ptr_Uint8x32_LookupMod,
		"(*Uint8x32).LookupModOrZeroGrouped":         method_ptr_Uint8x32_LookupModOrZeroGrouped,
		"(*Uint8x32).LookupOrZero":                   method_ptr_Uint8x32_LookupOrZero,
		"(*Uint8x32).Masked":                         method_ptr_Uint8x32_Masked,
		"(*Uint8x32).Max":                            method_ptr_Uint8x32_Max,
		"(*Uint8x32).Min":                            method_ptr_Uint8x32_Min,
		"(*Uint8x32).Mul":                            method_ptr_Uint8x32_Mul,
		"(*Uint8x32).Not":                            method_ptr_Uint8x32_Not,
		"(*Uint8x32).NotEqual":                       method_ptr_Uint8x32_NotEqual,
		"(*Uint8x32).OnesCount":                      method_ptr_Uint8x32_OnesCount,
		"(*Uint8x32).Or":                             method_ptr_Uint8x32_Or,
		"(*Uint8x32).ReduceMax":                      method_ptr_Uint8x32_ReduceMax,
		"(*Uint8x32).ReduceMin":                      method_ptr_Uint8x32_ReduceMin,
		"(*Uint8x32).ReduceSum":                      method_ptr_Uint8x32_ReduceSum,
		"(*Uint8x32).ReshapeToUint16s":               method_ptr_Uint8x32_ReshapeToUint16s,
		"(*Uint8x32).ReshapeToUint32s":               method_ptr_Uint8x32_ReshapeToUint32s,
		"(*Uint8x32).ReshapeToUint64s":               method_ptr_Uint8x32_ReshapeToUint64s,
		"(*Uint8x32).SetHi":                          method_ptr_Uint8x32_SetHi,
		"(*Uint8x32).SetLo":                          method_ptr_Uint8x32_SetLo,
		"(*Uint8x32).Store":                          method_ptr_Uint8x32_Store,
		"(*Uint8x32).StoreArray":                     method_ptr_Uint8x32_StoreArray,
		"(*Uint8x32).StorePart":                      method_ptr_Uint8x32_StorePart,
		"(*Uint8x32).String":                         method_ptr_Uint8x32_String,
		"(*Uint8x32).Sub":                            method_ptr_Uint8x32_Sub,
		"(*Uint8x32).SubSaturated":                   method_ptr_Uint8x32_SubSaturated,
		"(*Uint8x32).SumOf8AbsDiff":                  method_ptr_Uint8x32_SumOf8AbsDiff,
		"(*Uint8x32).Xor":                            method_ptr_Uint8x32_Xor,
		"(*Uint8x64).Add":                            method_ptr_Uint8x64_Add,
		"(*Uint8x64).AddSaturated":                   method_ptr_Uint8x64_AddSaturated,
		"(*Uint8x64).And":                            method_ptr_Uint8x64_And,
		"(*Uint8x64).AndNot":                         method_ptr_Uint8x64_AndNot,
		"(*Uint8x64).Average":                        method_ptr_Uint8x64_Average,
		"(*Uint8x64).BitsToInt8":                     method_ptr_Uint8x64_BitsToInt8,
		"(*Uint8x64).Compress":                       method_ptr_Uint8x64_Compress,
		"(*Uint8x64).ConcatEven":                     method_ptr_Uint8x64_ConcatEven,
		"(*Uint8x64).ConcatLookupMod":                method_ptr_Uint8x64_ConcatLookupMod,
		"(*Uint8x64).ConcatOdd":                      method_ptr_Uint8x64_ConcatOdd,
		"(*Uint8x64).ConcatWindowGrouped":            method_ptr_Uint8x64_ConcatWindowGrouped,
		"(*Uint8x64).ConvertToInt8":                  method_ptr_Uint8x64_ConvertToInt8,
		"(*Uint8x64).DotProductPairsSaturated":       method_ptr_Uint8x64_DotProductPairsSaturated,
		"(*Uint8x64).Equal":                          method_ptr_Uint8x64_Equal,
		"(*Uint8x64).Expand":                         method_ptr_Uint8x64_Expand,
		"(*Uint8x64).ExtendToUint16":                 method_ptr_Uint8x64_ExtendToUint16,
		"(*Uint8x64).ExtendToUint32":                 method_ptr_Uint8x64_ExtendToUint32,
		"(*Uint8x64).ExtendToUint64":                 method_ptr_Uint8x64_ExtendToUint64,
		"(*Uint8x64).Greater":                        method_ptr_Uint8x64_Greater,
		"(*Uint8x64).GreaterEqual":                   method_ptr_Uint8x64_GreaterEqual,
		"(*Uint8x64).Hi":                             method_ptr_Uint8x64_Hi,
		"(*Uint8x64).HiToLo":                         method_ptr_Uint8x64_HiToLo,
		"(*Uint8x64).IfElse":                         method_ptr_Uint8x64_IfElse,
		"(*Uint8x64).InterleaveHi":                   method_ptr_Uint8x64_InterleaveHi,
		"(*Uint8x64).InterleaveLo":                   method_ptr_Uint8x64_InterleaveLo,
		"(*Uint8x64).Len":                            method_ptr_Uint8x64_Len,
		"(*Uint8x64).Less":                           method_ptr_Uint8x64_Less,
		"(*Uint8x64).LessEqual":                      method_ptr_Uint8x64_LessEqual,
		"(*Uint8x64).Lo":                             method_ptr_Uint8x64_Lo,
		"(*Uint8x64).LookupMod":                      method_ptr_Uint8x64_LookupMod,
		"(*Uint8x64).LookupModOrZeroGrouped":         method_ptr_Uint8x64_LookupModOrZeroGrouped,
		"(*Uint8x64).LookupOrZero":                   method_ptr_Uint8x64_LookupOrZero,
		"(*Uint8x64).Masked":                         method_ptr_Uint8x64_Masked,
		"(*Uint8x64).Max":                            method_ptr_Uint8x64_Max,
		"(*Uint8x64).Min":                            method_ptr_Uint8x64_Min,
		"(*Uint8x64).Mul":                            method_ptr_Uint8x64_Mul,
		"(*Uint8x64).Not":                            method_ptr_Uint8x64_Not,
		"(*Uint8x64).NotEqual":                       method_ptr_Uint8x64_NotEqual,
		"(*Uint8x64).OnesCount":                      method_ptr_Uint8x64_OnesCount,
		"(*Uint8x64).Or":                             method_ptr_Uint8x64_Or,
		"(*Uint8x64).ReduceMax":                      method_ptr_Uint8x64_ReduceMax,
		"(*Uint8x64).ReduceMin":                      method_ptr_Uint8x64_ReduceMin,
		"(*Uint8x64).ReduceSum":                      method_ptr_Uint8x64_ReduceSum,
		"(*Uint8x64).ReshapeToUint16s":               method_ptr_Uint8x64_ReshapeToUint16s,
		"(*Uint8x64).ReshapeToUint32s":               method_ptr_Uint8x64_ReshapeToUint32s,
		"(*Uint8x64).ReshapeToUint64s":               method_ptr_Uint8x64_ReshapeToUint64s,
		"(*Uint8x64).SetHi":                          method_ptr_Uint8x64_SetHi,
		"(*Uint8x64).SetLo":                          method_ptr_Uint8x64_SetLo,
		"(*Uint8x64).Store":                          method_ptr_Uint8x64_Store,
		"(*Uint8x64).StoreArray":                     method_ptr_Uint8x64_StoreArray,
		"(*Uint8x64).StoreArrayMasked":               method_ptr_Uint8x64_StoreArrayMasked,
		"(*Uint8x64).StorePart":                      method_ptr_Uint8x64_StorePart,
		"(*Uint8x64).String":                         method_ptr_Uint8x64_String,
		"(*Uint8x64).Sub":                            method_ptr_Uint8x64_Sub,
		"(*Uint8x64).SubSaturated":                   method_ptr_Uint8x64_SubSaturated,
		"(*Uint8x64).SumOf8AbsDiff":                  method_ptr_Uint8x64_SumOf8AbsDiff,
		"(*Uint8x64).Xor":                            method_ptr_Uint8x64_Xor,
		"(*X86Features).AVX":                         method_ptr_X86Features_AVX,
		"(*X86Features).AVX2":                        method_ptr_X86Features_AVX2,
		"(*X86Features).AVX2CLMUL":                   method_ptr_X86Features_AVX2CLMUL,
		"(*X86Features).AVX512":                      method_ptr_X86Features_AVX512,
		"(*X86Features).AVX512BITALG":                method_ptr_X86Features_AVX512BITALG,
		"(*X86Features).AVX512CLMUL":                 method_ptr_X86Features_AVX512CLMUL,
		"(*X86Features).AVX512VBMI":                  method_ptr_X86Features_AVX512VBMI,
		"(*X86Features).AVX512VBMI2":                 method_ptr_X86Features_AVX512VBMI2,
		"(*X86Features).AVX512VPOPCNTDQ":             method_ptr_X86Features_AVX512VPOPCNTDQ,
		"(*X86Features).AVXCLMUL":                    method_ptr_X86Features_AVXCLMUL,
		"(*X86Features).FMA":                         method_ptr_X86Features_FMA,
		"(ARM64Features).PMULL":                      method_ARM64Features_PMULL,
		"(Float32x16).Abs":                           method_Float32x16_Abs,
		"(Float32x16).Add":                           method_Float32x16_Add,
		"(Float32x16).Ceil":                          method_Float32x16_Ceil,
		"(Float32x16).Compress":                      method_Float32x16_Compress,
		"(Float32x16).ConcatEven":                    method_Float32x16_ConcatEven,
		"(Float32x16).ConcatLookupMod":               method_Float32x16_ConcatLookupMod,
		"(Float32x16).ConcatOdd":                     method_Float32x16_ConcatOdd,
		"(Float32x16).ConvertToFloat64":              method_Float32x16_ConvertToFloat64,
		"(Float32x16).ConvertToInt32":                method_Float32x16_ConvertToInt32,
		"(Float32x16).ConvertToInt64":                method_Float32x16_ConvertToInt64,
		"(Float32x16).ConvertToUint32":               method_Float32x16_ConvertToUint32,
		"(Float32x16).ConvertToUint64":               method_Float32x16_ConvertToUint64,
		"(Float32x16).Div":                           method_Float32x16_Div,
		"(Float32x16).Equal":                         method_Float32x16_Equal,
		"(Float32x16).Expand":                        method_Float32x16_Expand,
		"(Float32x16).Floor":                         method_Float32x16_Floor,
		"(Float32x16).Greater":                       method_Float32x16_Greater,
		"(Float32x16).GreaterEqual":                  method_Float32x16_GreaterEqual,
		"(Float32x16).Hi":                            method_Float32x16_Hi,
		"(Float32x16).HiToLo":                        method_Float32x16_HiToLo,
		"(Float32x16).IfElse":                        method_Float32x16_IfElse,
		"(Float32x16).InterleaveHi":                  method_Float32x16_InterleaveHi,
		"(Float32x16).InterleaveLo":                  method_Float32x16_InterleaveLo,
		"(Float32x16).IsNaN":                         method_Float32x16_IsNaN,
		"(Float32x16).Len":                           method_Float32x16_Len,
		"(Float32x16).Less":                          method_Float32x16_Less,
		"(Float32x16).LessEqual":                     method_Float32x16_LessEqual,
		"(Float32x16).Lo":                            method_Float32x16_Lo,
		"(Float32x16).LookupMod":                     method_Float32x16_LookupMod,
		"(Float32x16).Masked":                        method_Float32x16_Masked,
		"(Float32x16).Max":                           method_Float32x16_Max,
		"(Float32x16).Min":                           method_Float32x16_Min,
		"(Float32x16).Mul":                           method_Float32x16_Mul,
		"(Float32x16).MulAdd":                        method_Float32x16_MulAdd,
		"(Float32x16).Neg":                           method_Float32x16_Neg,
		"(Float32x16).NotEqual":                      method_Float32x16_NotEqual,
		"(Float32x16).ReduceMax":                     method_Float32x16_ReduceMax,
		"(Float32x16).ReduceMin":                     method_Float32x16_ReduceMin,
		"(Float32x16).ReduceSum":                     method_Float32x16_ReduceSum,
		"(Float32x16).Round":                         method_Float32x16_Round,
		"(Float32x16).SetHi":                         method_Float32x16_SetHi,
		"(Float32x16).SetLo":                         method_Float32x16_SetLo,
		"(Float32x16).Sqrt":                          method_Float32x16_Sqrt,
		"(Float32x16).Store":                         method_Float32x16_Store,
		"(Float32x16).StoreArray":                    method_Float32x16_StoreArray,
		"(Float32x16).StoreArrayMasked":              method_Float32x16_StoreArrayMasked,
		"(Float32x16).StorePart":                     method_Float32x16_StorePart,
		"(Float32x16).String":                        method_Float32x16_String,
		"(Float32x16).Sub":                           method_Float32x16_Sub,
		"(Float32x16).ToBits":                        method_Float32x16_ToBits,
		"(Float32x16).Trunc":                         method_Float32x16_Trunc,
		"(Float32x4).Abs":                            method_Float32x4_Abs,
		"(Float32x4).Add":                            method_Float32x4_Add,
		"(Float32x4).Ceil":                           method_Float32x4_Ceil,
		"(Float32x4).Compress":                       method_Float32x4_Compress,
		"(Float32x4).ConcatAddPairs":                 method_Float32x4_ConcatAddPairs,
		"(Float32x4).ConcatEven":                     method_Float32x4_ConcatEven,
		"(Float32x4).ConcatLookupMod":                method_Float32x4_ConcatLookupMod,
		"(Float32x4).ConcatOdd":                      method_Float32x4_ConcatOdd,
		"(Float32x4).ConcatSubPairs":                 method_Float32x4_ConcatSubPairs,
		"(Float32x4).ConvertToFloat64":               method_Float32x4_ConvertToFloat64,
		"(Float32x4).ConvertToInt32":                 method_Float32x4_ConvertToInt32,
		"(Float32x4).ConvertToInt64":                 method_Float32x4_ConvertToInt64,
		"(Float32x4).ConvertToUint32":                method_Float32x4_ConvertToUint32,
		"(Float32x4).ConvertToUint64":                method_Float32x4_ConvertToUint64,
		"(Float32x4).Div":                            method_Float32x4_Div,
		"(Float32x4).Elem":                           method_Float32x4_Elem,
		"(Float32x4).Enlarge":                        method_Float32x4_Enlarge,
		"(Float32x4).Equal":                          method_Float32x4_Equal,
		"(Float32x4).Expand":                         method_Float32x4_Expand,
		"(Float32x4).Floor":                          method_Float32x4_Floor,
		"(Float32x4).Greater":                        method_Float32x4_Greater,
		"(Float32x4).GreaterEqual":                   method_Float32x4_GreaterEqual,
		"(Float32x4).HiToLo":                         method_Float32x4_HiToLo,
		"(Float32x4).IfElse":                         method_Float32x4_IfElse,
		"(Float32x4).InterleaveHi":                   method_Float32x4_InterleaveHi,
		"(Float32x4).InterleaveLo":                   method_Float32x4_InterleaveLo,
		"(Float32x4).IsNaN":                          method_Float32x4_IsNaN,
		"(Float32x4).Len":                            method_Float32x4_Len,
		"(Float32x4).Less":                           method_Float32x4_Less,
		"(Float32x4).LessEqual":                      method_Float32x4_LessEqual,
		"(Float32x4).Masked":                         method_Float32x4_Masked,
		"(Float32x4).Max":                            method_Float32x4_Max,
		"(Float32x4).Min":                            method_Float32x4_Min,
		"(Float32x4).Mul":                            method_Float32x4_Mul,
		"(Float32x4).MulAdd":                         method_Float32x4_MulAdd,
		"(Float32x4).Neg":                            method_Float32x4_Neg,
		"(Float32x4).NotEqual":                       method_Float32x4_NotEqual,
		"(Float32x4).ReduceMax":                      method_Float32x4_ReduceMax,
		"(Float32x4).ReduceMin":                      method_Float32x4_ReduceMin,
		"(Float32x4).ReduceSum":                      method_Float32x4_ReduceSum,
		"(Float32x4).Round":                          method_Float32x4_Round,
		"(Float32x4).SetElem":                        method_Float32x4_SetElem,
		"(Float32x4).Sqrt":                           method_Float32x4_Sqrt,
		"(Float32x4).Store":                          method_Float32x4_Store,
		"(Float32x4).StoreArray":                     method_Float32x4_StoreArray,
		"(Float32x4).StoreArrayMasked":               method_Float32x4_StoreArrayMasked,
		"(Float32x4).StorePart":                      method_Float32x4_StorePart,
		"(Float32x4).String":                         method_Float32x4_String,
		"(Float32x4).Sub":                            method_Float32x4_Sub,
		"(Float32x4).ToBits":                         method_Float32x4_ToBits,
		"(Float32x4).Trunc":                          method_Float32x4_Trunc,
		"(Float32x8).Abs":                            method_Float32x8_Abs,
		"(Float32x8).Add":                            method_Float32x8_Add,
		"(Float32x8).Ceil":                           method_Float32x8_Ceil,
		"(Float32x8).Compress":                       method_Float32x8_Compress,
		"(Float32x8).ConcatAddPairsGrouped":          method_Float32x8_ConcatAddPairsGrouped,
		"(Float32x8).ConcatEven":                     method_Float32x8_ConcatEven,
		"(Float32x8).ConcatLookupMod":                method_Float32x8_ConcatLookupMod,
		"(Float32x8).ConcatOdd":                      method_Float32x8_ConcatOdd,
		"(Float32x8).ConcatSubPairsGrouped":          method_Float32x8_ConcatSubPairsGrouped,
		"(Float32x8).ConvertToFloat64":               method_Float32x8_ConvertToFloat64,
		"(Float32x8).ConvertToInt32":                 method_Float32x8_ConvertToInt32,
		"(Float32x8).ConvertToInt64":                 method_Float32x8_ConvertToInt64,
		"(Float32x8).ConvertToUint32":                method_Float32x8_ConvertToUint32,
		"(Float32x8).ConvertToUint64":                method_Float32x8_ConvertToUint64,
		"(Float32x8).Div":                            method_Float32x8_Div,
		"(Float32x8).Enlarge":                        method_Float32x8_Enlarge,
		"(Float32x8).Equal":                          method_Float32x8_Equal,
		"(Float32x8).Expand":                         method_Float32x8_Expand,
		"(Float32x8).Floor":                          method_Float32x8_Floor,
		"(Float32x8).Greater":                        method_Float32x8_Greater,
		"(Float32x8).GreaterEqual":                   method_Float32x8_GreaterEqual,
		"(Float32x8).Hi":                             method_Float32x8_Hi,
		"(Float32x8).HiToLo":                         method_Float32x8_HiToLo,
		"(Float32x8).IfElse":                         method_Float32x8_IfElse,
		"(Float32x8).InterleaveHi":                   method_Float32x8_InterleaveHi,
		"(Float32x8).InterleaveLo":                   method_Float32x8_InterleaveLo,
		"(Float32x8).IsNaN":                          method_Float32x8_IsNaN,
		"(Float32x8).Len":                            method_Float32x8_Len,
		"(Float32x8).Less":                           method_Float32x8_Less,
		"(Float32x8).LessEqual":                      method_Float32x8_LessEqual,
		"(Float32x8).Lo":                             method_Float32x8_Lo,
		"(Float32x8).LookupMod":                      method_Float32x8_LookupMod,
		"(Float32x8).Masked":                         method_Float32x8_Masked,
		"(Float32x8).Max":                            method_Float32x8_Max,
		"(Float32x8).Min":                            method_Float32x8_Min,
		"(Float32x8).Mul":                            method_Float32x8_Mul,
		"(Float32x8).MulAdd":                         method_Float32x8_MulAdd,
		"(Float32x8).Neg":                            method_Float32x8_Neg,
		"(Float32x8).NotEqual":                       method_Float32x8_NotEqual,
		"(Float32x8).ReduceMax":                      method_Float32x8_ReduceMax,
		"(Float32x8).ReduceMin":                      method_Float32x8_ReduceMin,
		"(Float32x8).ReduceSum":                      method_Float32x8_ReduceSum,
		"(Float32x8).Round":                          method_Float32x8_Round,
		"(Float32x8).SetHi":                          method_Float32x8_SetHi,
		"(Float32x8).SetLo":                          method_Float32x8_SetLo,
		"(Float32x8).Sqrt":                           method_Float32x8_Sqrt,
		"(Float32x8).Store":                          method_Float32x8_Store,
		"(Float32x8).StoreArray":                     method_Float32x8_StoreArray,
		"(Float32x8).StoreArrayMasked":               method_Float32x8_StoreArrayMasked,
		"(Float32x8).StorePart":                      method_Float32x8_StorePart,
		"(Float32x8).String":                         method_Float32x8_String,
		"(Float32x8).Sub":                            method_Float32x8_Sub,
		"(Float32x8).ToBits":                         method_Float32x8_ToBits,
		"(Float32x8).Trunc":                          method_Float32x8_Trunc,
		"(Float64x2).Abs":                            method_Float64x2_Abs,
		"(Float64x2).Add":                            method_Float64x2_Add,
		"(Float64x2).Ceil":                           method_Float64x2_Ceil,
		"(Float64x2).Compress":                       method_Float64x2_Compress,
		"(Float64x2).ConcatAddPairs":                 method_Float64x2_ConcatAddPairs,
		"(Float64x2).ConcatEven":                     method_Float64x2_ConcatEven,
		"(Float64x2).ConcatLookupMod":                method_Float64x2_ConcatLookupMod,
		"(Float64x2).ConcatOdd":                      method_Float64x2_ConcatOdd,
		"(Float64x2).ConcatSubPairs":                 method_Float64x2_ConcatSubPairs,
		"(Float64x2).ConvertToFloat32":               method_Float64x2_ConvertToFloat32,
		"(Float64x2).ConvertToInt32":                 method_Float64x2_ConvertToInt32,
		"(Float64x2).ConvertToInt64":                 method_Float64x2_ConvertToInt64,
		"(Float64x2).ConvertToUint32":                method_Float64x2_ConvertToUint32,
		"(Float64x2).ConvertToUint64":                method_Float64x2_ConvertToUint64,
		"(Float64x2).Div":                            method_Float64x2_Div,
		"(Float64x2).Elem":                           method_Float64x2_Elem,
		"(Float64x2).Enlarge":                        method_Float64x2_Enlarge,
		"(Float64x2).Equal":                          method_Float64x2_Equal,
		"(Float64x2).Expand":                         method_Float64x2_Expand,
		"(Float64x2).Floor":                          method_Float64x2_Floor,
		"(Float64x2).Greater":                        method_Float64x2_Greater,
		"(Float64x2).GreaterEqual":                   method_Float64x2_GreaterEqual,
		"(Float64x2).HiToLo":                         method_Float64x2_HiToLo,
		"(Float64x2).IfElse":                         method_Float64x2_IfElse,
		"(Float64x2).InterleaveHi":                   method_Float64x2_InterleaveHi,
		"(Float64x2).InterleaveLo":                   method_Float64x2_InterleaveLo,
		"(Float64x2).IsNaN":                          method_Float64x2_IsNaN,
		"(Float64x2).Len":                            method_Float64x2_Len,
		"(Float64x2).Less":                           method_Float64x2_Less,
		"(Float64x2).LessEqual":                      method_Float64x2_LessEqual,
		"(Float64x2).Masked":                         method_Float64x2_Masked,
		"(Float64x2).Max":                            method_Float64x2_Max,
		"(Float64x2).Min":                            method_Float64x2_Min,
		"(Float64x2).Mul":                            method_Float64x2_Mul,
		"(Float64x2).MulAdd":                         method_Float64x2_MulAdd,
		"(Float64x2).Neg":                            method_Float64x2_Neg,
		"(Float64x2).NotEqual":                       method_Float64x2_NotEqual,
		"(Float64x2).ReduceMax":                      method_Float64x2_ReduceMax,
		"(Float64x2).ReduceMin":                      method_Float64x2_ReduceMin,
		"(Float64x2).ReduceSum":                      method_Float64x2_ReduceSum,
		"(Float64x2).Round":                          method_Float64x2_Round,
		"(Float64x2).SetElem":                        method_Float64x2_SetElem,
		"(Float64x2).Sqrt":                           method_Float64x2_Sqrt,
		"(Float64x2).Store":                          method_Float64x2_Store,
		"(Float64x2).StoreArray":                     method_Float64x2_StoreArray,
		"(Float64x2).StoreArrayMasked":               method_Float64x2_StoreArrayMasked,
		"(Float64x2).StorePart":                      method_Float64x2_StorePart,
		"(Float64x2).String":                         method_Float64x2_String,
		"(Float64x2).Sub":                            method_Float64x2_Sub,
		"(Float64x2).ToBits":                         method_Float64x2_ToBits,
		"(Float64x2).Trunc":                          method_Float64x2_Trunc,
		"(Float64x4).Abs":                            method_Float64x4_Abs,
		"(Float64x4).Add":                            method_Float64x4_Add,
		"(Float64x4).Ceil":                           method_Float64x4_Ceil,
		"(Float64x4).Compress":                       method_Float64x4_Compress,
		"(Float64x4).ConcatAddPairsGrouped":          method_Float64x4_ConcatAddPairsGrouped,
		"(Float64x4).ConcatEven":                     method_Float64x4_ConcatEven,
		"(Float64x4).ConcatLookupMod":                method_Float64x4_ConcatLookupMod,
		"(Float64x4).ConcatOdd":                      method_Float64x4_ConcatOdd,
		"(Float64x4).ConcatSubPairsGrouped":          method_Float64x4_ConcatSubPairsGrouped,
		"(Float64x4).ConvertToFloat32":               method_Float64x4_ConvertToFloat32,
		"(Float64x4).ConvertToInt32":                 method_Float64x4_ConvertToInt32,
		"(Float64x4).ConvertToInt64":                 method_Float64x4_ConvertToInt64,
		"(Float64x4).ConvertToUint32":                method_Float64x4_ConvertToUint32,
		"(Float64x4).ConvertToUint64":                method_Float64x4_ConvertToUint64,
		"(Float64x4).Div":                            method_Float64x4_Div,
		"(Float64x4).Enlarge":                        method_Float64x4_Enlarge,
		"(Float64x4).Equal":                          method_Float64x4_Equal,
		"(Float64x4).Expand":                         method_Float64x4_Expand,
		"(Float64x4).Floor":                          method_Float64x4_Floor,
		"(Float64x4).Greater":                        method_Float64x4_Greater,
		"(Float64x4).GreaterEqual":                   method_Float64x4_GreaterEqual,
		"(Float64x4).Hi":                             method_Float64x4_Hi,
		"(Float64x4).HiToLo":                         method_Float64x4_HiToLo,
		"(Float64x4).IfElse":                         method_Float64x4_IfElse,
		"(Float64x4).InterleaveHi":                   method_Float64x4_InterleaveHi,
		"(Float64x4).InterleaveLo":                   method_Float64x4_InterleaveLo,
		"(Float64x4).IsNaN":                          method_Float64x4_IsNaN,
		"(Float64x4).Len":                            method_Float64x4_Len,
		"(Float64x4).Less":                           method_Float64x4_Less,
		"(Float64x4).LessEqual":                      method_Float64x4_LessEqual,
		"(Float64x4).Lo":                             method_Float64x4_Lo,
		"(Float64x4).LookupMod":                      method_Float64x4_LookupMod,
		"(Float64x4).Masked":                         method_Float64x4_Masked,
		"(Float64x4).Max":                            method_Float64x4_Max,
		"(Float64x4).Min":                            method_Float64x4_Min,
		"(Float64x4).Mul":                            method_Float64x4_Mul,
		"(Float64x4).MulAdd":                         method_Float64x4_MulAdd,
		"(Float64x4).Neg":                            method_Float64x4_Neg,
		"(Float64x4).NotEqual":                       method_Float64x4_NotEqual,
		"(Float64x4).ReduceMax":                      method_Float64x4_ReduceMax,
		"(Float64x4).ReduceMin":                      method_Float64x4_ReduceMin,
		"(Float64x4).ReduceSum":                      method_Float64x4_ReduceSum,
		"(Float64x4).Round":                          method_Float64x4_Round,
		"(Float64x4).SetHi":                          method_Float64x4_SetHi,
		"(Float64x4).SetLo":                          method_Float64x4_SetLo,
		"(Float64x4).Sqrt":                           method_Float64x4_Sqrt,
		"(Float64x4).Store":                          method_Float64x4_Store,
		"(Float64x4).StoreArray":                     method_Float64x4_StoreArray,
		"(Float64x4).StoreArrayMasked":               method_Float64x4_StoreArrayMasked,
		"(Float64x4).StorePart":                      method_Float64x4_StorePart,
		"(Float64x4).String":                         method_Float64x4_String,
		"(Float64x4).Sub":                            method_Float64x4_Sub,
		"(Float64x4).ToBits":                         method_Float64x4_ToBits,
		"(Float64x4).Trunc":                          method_Float64x4_Trunc,
		"(Float64x8).Abs":                            method_Float64x8_Abs,
		"(Float64x8).Add":                            method_Float64x8_Add,
		"(Float64x8).Ceil":                           method_Float64x8_Ceil,
		"(Float64x8).Compress":                       method_Float64x8_Compress,
		"(Float64x8).ConcatEven":                     method_Float64x8_ConcatEven,
		"(Float64x8).ConcatLookupMod":                method_Float64x8_ConcatLookupMod,
		"(Float64x8).ConcatOdd":                      method_Float64x8_ConcatOdd,
		"(Float64x8).ConvertToFloat32":               method_Float64x8_ConvertToFloat32,
		"(Float64x8).ConvertToInt32":                 method_Float64x8_ConvertToInt32,
		"(Float64x8).ConvertToInt64":                 method_Float64x8_ConvertToInt64,
		"(Float64x8).ConvertToUint32":                method_Float64x8_ConvertToUint32,
		"(Float64x8).ConvertToUint64":                method_Float64x8_ConvertToUint64,
		"(Float64x8).Div":                            method_Float64x8_Div,
		"(Float64x8).Equal":                          method_Float64x8_Equal,
		"(Float64x8).Expand":                         method_Float64x8_Expand,
		"(Float64x8).Floor":                          method_Float64x8_Floor,
		"(Float64x8).Greater":                        method_Float64x8_Greater,
		"(Float64x8).GreaterEqual":                   method_Float64x8_GreaterEqual,
		"(Float64x8).Hi":                             method_Float64x8_Hi,
		"(Float64x8).HiToLo":                         method_Float64x8_HiToLo,
		"(Float64x8).IfElse":                         method_Float64x8_IfElse,
		"(Float64x8).InterleaveHi":                   method_Float64x8_InterleaveHi,
		"(Float64x8).InterleaveLo":                   method_Float64x8_InterleaveLo,
		"(Float64x8).IsNaN":                          method_Float64x8_IsNaN,
		"(Float64x8).Len":                            method_Float64x8_Len,
		"(Float64x8).Less":                           method_Float64x8_Less,
		"(Float64x8).LessEqual":                      method_Float64x8_LessEqual,
		"(Float64x8).Lo":                             method_Float64x8_Lo,
		"(Float64x8).LookupMod":                      method_Float64x8_LookupMod,
		"(Float64x8).Masked":                         method_Float64x8_Masked,
		"(Float64x8).Max":                            method_Float64x8_Max,
		"(Float64x8).Min":                            method_Float64x8_Min,
		"(Float64x8).Mul":                            method_Float64x8_Mul,
		"(Float64x8).MulAdd":                         method_Float64x8_MulAdd,
		"(Float64x8).Neg":                            method_Float64x8_Neg,
		"(Float64x8).NotEqual":                       method_Float64x8_NotEqual,
		"(Float64x8).ReduceMax":                      method_Float64x8_ReduceMax,
		"(Float64x8).ReduceMin":                      method_Float64x8_ReduceMin,
		"(Float64x8).ReduceSum":                      method_Float64x8_ReduceSum,
		"(Float64x8).Round":                          method_Float64x8_Round,
		"(Float64x8).SetHi":                          method_Float64x8_SetHi,
		"(Float64x8).SetLo":                          method_Float64x8_SetLo,
		"(Float64x8).Sqrt":                           method_Float64x8_Sqrt,
		"(Float64x8).Store":                          method_Float64x8_Store,
		"(Float64x8).StoreArray":                     method_Float64x8_StoreArray,
		"(Float64x8).StoreArrayMasked":               method_Float64x8_StoreArrayMasked,
		"(Float64x8).StorePart":                      method_Float64x8_StorePart,
		"(Float64x8).String":                         method_Float64x8_String,
		"(Float64x8).Sub":                            method_Float64x8_Sub,
		"(Float64x8).ToBits":                         method_Float64x8_ToBits,
		"(Float64x8).Trunc":                          method_Float64x8_Trunc,
		"(Int16x16).Abs":                             method_Int16x16_Abs,
		"(Int16x16).Add":                             method_Int16x16_Add,
		"(Int16x16).AddSaturated":                    method_Int16x16_AddSaturated,
		"(Int16x16).And":                             method_Int16x16_And,
		"(Int16x16).AndNot":                          method_Int16x16_AndNot,
		"(Int16x16).Compress":                        method_Int16x16_Compress,
		"(Int16x16).ConcatAddPairsGrouped":           method_Int16x16_ConcatAddPairsGrouped,
		"(Int16x16).ConcatAddPairsSaturatedGrouped":  method_Int16x16_ConcatAddPairsSaturatedGrouped,
		"(Int16x16).ConcatEven":                      method_Int16x16_ConcatEven,
		"(Int16x16).ConcatLookupMod":                 method_Int16x16_ConcatLookupMod,
		"(Int16x16).ConcatOdd":                       method_Int16x16_ConcatOdd,
		"(Int16x16).ConcatSubPairsGrouped":           method_Int16x16_ConcatSubPairsGrouped,
		"(Int16x16).ConcatSubPairsSaturatedGrouped":  method_Int16x16_ConcatSubPairsSaturatedGrouped,
		"(Int16x16).ConvertToUint16":                 method_Int16x16_ConvertToUint16,
		"(Int16x16).DotProductPairs":                 method_Int16x16_DotProductPairs,
		"(Int16x16).Enlarge":                         method_Int16x16_Enlarge,
		"(Int16x16).Equal":                           method_Int16x16_Equal,
		"(Int16x16).Expand":                          method_Int16x16_Expand,
		"(Int16x16).ExtendToInt32":                   method_Int16x16_ExtendToInt32,
		"(Int16x16).ExtendToInt64":                   method_Int16x16_ExtendToInt64,
		"(Int16x16).Greater":                         method_Int16x16_Greater,
		"(Int16x16).GreaterEqual":                    method_Int16x16_GreaterEqual,
		"(Int16x16).Hi":                              method_Int16x16_Hi,
		"(Int16x16).HiToLo":                          method_Int16x16_HiToLo,
		"(Int16x16).IfElse":                          method_Int16x16_IfElse,
		"(Int16x16).InterleaveHi":                    method_Int16x16_InterleaveHi,
		"(Int16x16).InterleaveLo":                    method_Int16x16_InterleaveLo,
		"(Int16x16).IsZero":                          method_Int16x16_IsZero,
		"(Int16x16).Len":                             method_Int16x16_Len,
		"(Int16x16).Less":                            method_Int16x16_Less,
		"(Int16x16).LessEqual":                       method_Int16x16_LessEqual,
		"(Int16x16).Lo":                              method_Int16x16_Lo,
		"(Int16x16).LookupMod":                       method_Int16x16_LookupMod,
		"(Int16x16).Masked":                          method_Int16x16_Masked,
		"(Int16x16).Max":                             method_Int16x16_Max,
		"(Int16x16).Min":                             method_Int16x16_Min,
		"(Int16x16).Mul":                             method_Int16x16_Mul,
		"(Int16x16).Neg":                             method_Int16x16_Neg,
		"(Int16x16).Not":                             method_Int16x16_Not,
		"(Int16x16).NotEqual":                        method_Int16x16_NotEqual,
		"(Int16x16).OnesCount":                       method_Int16x16_OnesCount,
		"(Int16x16).Or":                              method_Int16x16_Or,
		"(Int16x16).ReduceMax":                       method_Int16x16_ReduceMax,
		"(Int16x16).ReduceMin":                       method_Int16x16_ReduceMin,
		"(Int16x16).ReduceSum":                       method_Int16x16_ReduceSum,
		"(Int16x16).SaturateToInt8":                  method_Int16x16_SaturateToInt8,
		"(Int16x16).SaturateToUint8":                 method_Int16x16_SaturateToUint8,
		"(Int16x16).SetHi":                           method_Int16x16_SetHi,
		"(Int16x16).SetLo":                           method_Int16x16_SetLo,
		"(Int16x16).ShiftAllLeft":                    method_Int16x16_ShiftAllLeft,
		"(Int16x16).ShiftAllRight":                   method_Int16x16_ShiftAllRight,
		"(Int16x16).ShiftLeft":                       method_Int16x16_ShiftLeft,
		"(Int16x16).ShiftRight":                      method_Int16x16_ShiftRight,
		"(Int16x16).Store":                           method_Int16x16_Store,
		"(Int16x16).StoreArray":                      method_Int16x16_StoreArray,
		"(Int16x16).StorePart":                       method_Int16x16_StorePart,
		"(Int16x16).String":                          method_Int16x16_String,
		"(Int16x16).Sub":                             method_Int16x16_Sub,
		"(Int16x16).SubSaturated":                    method_Int16x16_SubSaturated,
		"(Int16x16).ToBits":                          method_Int16x16_ToBits,
		"(Int16x16).ToMask":                          method_Int16x16_ToMask,
		"(Int16x16).TruncToInt8":                     method_Int16x16_TruncToInt8,
		"(Int16x16).Xor":                             method_Int16x16_Xor,
		"(Int16x32).Abs":                             method_Int16x32_Abs,
		"(Int16x32).Add":                             method_Int16x32_Add,
		"(Int16x32).AddSaturated":                    method_Int16x32_AddSaturated,
		"(Int16x32).And":                             method_Int16x32_And,
		"(Int16x32).AndNot":                          method_Int16x32_AndNot,
		"(Int16x32).Compress":                        method_Int16x32_Compress,
		"(Int16x32).ConcatEven":                      method_Int16x32_ConcatEven,
		"(Int16x32).ConcatLookupMod":                 method_Int16x32_ConcatLookupMod,
		"(Int16x32).ConcatOdd":                       method_Int16x32_ConcatOdd,
		"(Int16x32).ConvertToUint16":                 method_Int16x32_ConvertToUint16,
		"(Int16x32).DotProductPairs":                 method_Int16x32_DotProductPairs,
		"(Int16x32).Equal":                           method_Int16x32_Equal,
		"(Int16x32).Expand":                          method_Int16x32_Expand,
		"(Int16x32).ExtendToInt32":                   method_Int16x32_ExtendToInt32,
		"(Int16x32).ExtendToInt64":                   method_Int16x32_ExtendToInt64,
		"(Int16x32).Greater":                         method_Int16x32_Greater,
		"(Int16x32).GreaterEqual":                    method_Int16x32_GreaterEqual,
		"(Int16x32).Hi":                              method_Int16x32_Hi,
		"(Int16x32).HiToLo":                          method_Int16x32_HiToLo,
		"(Int16x32).IfElse":                          method_Int16x32_IfElse,
		"(Int16x32).InterleaveHi":                    method_Int16x32_InterleaveHi,
		"(Int16x32).InterleaveLo":                    method_Int16x32_InterleaveLo,
		"(Int16x32).Len":                             method_Int16x32_Len,
		"(Int16x32).Less":                            method_Int16x32_Less,
		"(Int16x32).LessEqual":                       method_Int16x32_LessEqual,
		"(Int16x32).Lo":                              method_Int16x32_Lo,
		"(Int16x32).LookupMod":                       method_Int16x32_LookupMod,
		"(Int16x32).Masked":                          method_Int16x32_Masked,
		"(Int16x32).Max":                             method_Int16x32_Max,
		"(Int16x32).Min":                             method_Int16x32_Min,
		"(Int16x32).Mul":                             method_Int16x32_Mul,
		"(Int16x32).Neg":                             method_Int16x32_Neg,
		"(Int16x32).Not":                             method_Int16x32_Not,
		"(Int16x32).NotEqual":                        method_Int16x32_NotEqual,
		"(Int16x32).OnesCount":                       method_Int16x32_OnesCount,
		"(Int16x32).Or":                              method_Int16x32_Or,
		"(Int16x32).ReduceMax":                       method_Int16x32_ReduceMax,
		"(Int16x32).ReduceMin":                       method_Int16x32_ReduceMin,
		"(Int16x32).ReduceSum":                       method_Int16x32_ReduceSum,
		"(Int16x32).SaturateToInt8":                  method_Int16x32_SaturateToInt8,
		"(Int16x32).SaturateToUint8":                 method_Int16x32_SaturateToUint8,
		"(Int16x32).SetHi":                           method_Int16x32_SetHi,
		"(Int16x32).SetLo":                           method_Int16x32_SetLo,
		"(Int16x32).ShiftAllLeft":                    method_Int16x32_ShiftAllLeft,
		"(Int16x32).ShiftAllRight":                   method_Int16x32_ShiftAllRight,
		"(Int16x32).ShiftLeft":                       method_Int16x32_ShiftLeft,
		"(Int16x32).ShiftRight":                      method_Int16x32_ShiftRight,
		"(Int16x32).Store":                           method_Int16x32_Store,
		"(Int16x32).StoreArray":                      method_Int16x32_StoreArray,
		"(Int16x32).StoreArrayMasked":                method_Int16x32_StoreArrayMasked,
		"(Int16x32).StorePart":                       method_Int16x32_StorePart,
		"(Int16x32).String":                          method_Int16x32_String,
		"(Int16x32).Sub":                             method_Int16x32_Sub,
		"(Int16x32).SubSaturated":                    method_Int16x32_SubSaturated,
		"(Int16x32).ToBits":                          method_Int16x32_ToBits,
		"(Int16x32).ToMask":                          method_Int16x32_ToMask,
		"(Int16x32).TruncToInt8":                     method_Int16x32_TruncToInt8,
		"(Int16x32).Xor":                             method_Int16x32_Xor,
		"(Int16x8).Abs":                              method_Int16x8_Abs,
		"(Int16x8).Add":                              method_Int16x8_Add,
		"(Int16x8).AddSaturated":                     method_Int16x8_AddSaturated,
		"(Int16x8).And":                              method_Int16x8_And,
		"(Int16x8).AndNot":                           method_Int16x8_AndNot,
		"(Int16x8).Compress":                         method_Int16x8_Compress,
		"(Int16x8).ConcatAddPairs":                   method_Int16x8_ConcatAddPairs,
		"(Int16x8).ConcatAddPairsSaturated":          method_Int16x8_ConcatAddPairsSaturated,
		"(Int16x8).ConcatEven":                       method_Int16x8_ConcatEven,
		"(Int16x8).ConcatLookupMod":                  method_Int16x8_ConcatLookupMod,
		"(Int16x8).ConcatOdd":                        method_Int16x8_ConcatOdd,
		"(Int16x8).ConcatSubPairs":                   method_Int16x8_ConcatSubPairs,
		"(Int16x8).ConcatSubPairsSaturated":          method_Int16x8_ConcatSubPairsSaturated,
		"(Int16x8).ConvertToUint16":                  method_Int16x8_ConvertToUint16,
		"(Int16x8).DotProductPairs":                  method_Int16x8_DotProductPairs,
		"(Int16x8).Elem":                             method_Int16x8_Elem,
		"(Int16x8).Enlarge":                          method_Int16x8_Enlarge,
		"(Int16x8).Equal":                            method_Int16x8_Equal,
		"(Int16x8).Expand":                           method_Int16x8_Expand,
		"(Int16x8).ExtendToInt32":                    method_Int16x8_ExtendToInt32,
		"(Int16x8).ExtendToInt64":                    method_Int16x8_ExtendToInt64,
		"(Int16x8).Greater":                          method_Int16x8_Greater,
		"(Int16x8).GreaterEqual":                     method_Int16x8_GreaterEqual,
		"(Int16x8).HiToLo":                           method_Int16x8_HiToLo,
		"(Int16x8).IfElse":                           method_Int16x8_IfElse,
		"(Int16x8).InterleaveHi":                     method_Int16x8_InterleaveHi,
		"(Int16x8).InterleaveLo":                     method_Int16x8_InterleaveLo,
		"(Int16x8).IsZero":                           method_Int16x8_IsZero,
		"(Int16x8).Len":                              method_Int16x8_Len,
		"(Int16x8).Less":                             method_Int16x8_Less,
		"(Int16x8).LessEqual":                        method_Int16x8_LessEqual,
		"(Int16x8).LookupMod":                        method_Int16x8_LookupMod,
		"(Int16x8).Masked":                           method_Int16x8_Masked,
		"(Int16x8).Max":                              method_Int16x8_Max,
		"(Int16x8).Min":                              method_Int16x8_Min,
		"(Int16x8).Mul":                              method_Int16x8_Mul,
		"(Int16x8).Neg":                              method_Int16x8_Neg,
		"(Int16x8).Not":                              method_Int16x8_Not,
		"(Int16x8).NotEqual":                         method_Int16x8_NotEqual,
		"(Int16x8).OnesCount":                        method_Int16x8_OnesCount,
		"(Int16x8).Or":                               method_Int16x8_Or,
		"(Int16x8).ReduceMax":                        method_Int16x8_ReduceMax,
		"(Int16x8).ReduceMin":                        method_Int16x8_ReduceMin,
		"(Int16x8).ReduceSum":                        method_Int16x8_ReduceSum,
		"(Int16x8).SaturateToInt8":                   method_Int16x8_SaturateToInt8,
		"(Int16x8).SaturateToUint8":                  method_Int16x8_SaturateToUint8,
		"(Int16x8).SetElem":                          method_Int16x8_SetElem,
		"(Int16x8).ShiftAllLeft":                     method_Int16x8_ShiftAllLeft,
		"(Int16x8).ShiftAllRight":                    method_Int16x8_ShiftAllRight,
		"(Int16x8).ShiftLeft":                        method_Int16x8_ShiftLeft,
		"(Int16x8).ShiftRight":                       method_Int16x8_ShiftRight,
		"(Int16x8).Store":                            method_Int16x8_Store,
		"(Int16x8).StoreArray":                       method_Int16x8_StoreArray,
		"(Int16x8).StorePart":                        method_Int16x8_StorePart,
		"(Int16x8).String":                           method_Int16x8_String,
		"(Int16x8).Sub":                              method_Int16x8_Sub,
		"(Int16x8).SubSaturated":                     method_Int16x8_SubSaturated,
		"(Int16x8).ToBits":                           method_Int16x8_ToBits,
		"(Int16x8).ToMask":                           method_Int16x8_ToMask,
		"(Int16x8).TruncToInt8":                      method_Int16x8_TruncToInt8,
		"(Int16x8).Xor":                              method_Int16x8_Xor,
		"(Int32x16).Abs":                             method_Int32x16_Abs,
		"(Int32x16).Add":                             method_Int32x16_Add,
		"(Int32x16).And":                             method_Int32x16_And,
		"(Int32x16).AndNot":                          method_Int32x16_AndNot,
		"(Int32x16).Compress":                        method_Int32x16_Compress,
		"(Int32x16).ConcatEven":                      method_Int32x16_ConcatEven,
		"(Int32x16).ConcatLookupMod":                 method_Int32x16_ConcatLookupMod,
		"(Int32x16).ConcatOdd":                       method_Int32x16_ConcatOdd,
		"(Int32x16).ConcatSaturateToInt16Grouped":    method_Int32x16_ConcatSaturateToInt16Grouped,
		"(Int32x16).ConcatSaturateToUint16Grouped":   method_Int32x16_ConcatSaturateToUint16Grouped,
		"(Int32x16).ConvertToFloat32":                method_Int32x16_ConvertToFloat32,
		"(Int32x16).ConvertToFloat64":                method_Int32x16_ConvertToFloat64,
		"(Int32x16).ConvertToUint32":                 method_Int32x16_ConvertToUint32,
		"(Int32x16).Equal":                           method_Int32x16_Equal,
		"(Int32x16).Expand":                          method_Int32x16_Expand,
		"(Int32x16).ExtendToInt64":                   method_Int32x16_ExtendToInt64,
		"(Int32x16).Greater":                         method_Int32x16_Greater,
		"(Int32x16).GreaterEqual":                    method_Int32x16_GreaterEqual,
		"(Int32x16).Hi":                              method_Int32x16_Hi,
		"(Int32x16).HiToLo":                          method_Int32x16_HiToLo,
		"(Int32x16).IfElse":                          method_Int32x16_IfElse,
		"(Int32x16).InterleaveHi":                    method_Int32x16_InterleaveHi,
		"(Int32x16).InterleaveLo":                    method_Int32x16_InterleaveLo,
		"(Int32x16).LeadingZeros":                    method_Int32x16_LeadingZeros,
		"(Int32x16).Len":                             method_Int32x16_Len,
		"(Int32x16).Less":                            method_Int32x16_Less,
		"(Int32x16).LessEqual":                       method_Int32x16_LessEqual,
		"(Int32x16).Lo":                              method_Int32x16_Lo,
		"(Int32x16).LookupMod":                       method_Int32x16_LookupMod,
		"(Int32x16).Masked":                          method_Int32x16_Masked,
		"(Int32x16).Max":                             method_Int32x16_Max,
		"(Int32x16).Min":                             method_Int32x16_Min,
		"(Int32x16).Mul":                             method_Int32x16_Mul,
		"(Int32x16).Neg":                             method_Int32x16_Neg,
		"(Int32x16).Not":                             method_Int32x16_Not,
		"(Int32x16).NotEqual":                        method_Int32x16_NotEqual,
		"(Int32x16).OnesCount":                       method_Int32x16_OnesCount,
		"(Int32x16).Or":                              method_Int32x16_Or,
		"(Int32x16).ReduceMax":                       method_Int32x16_ReduceMax,
		"(Int32x16).ReduceMin":                       method_Int32x16_ReduceMin,
		"(Int32x16).ReduceSum":                       method_Int32x16_ReduceSum,
		"(Int32x16).SaturateToInt16":                 method_Int32x16_SaturateToInt16,
		"(Int32x16).SaturateToInt8":                  method_Int32x16_SaturateToInt8,
		"(Int32x16).SaturateToUint16":                method_Int32x16_SaturateToUint16,
		"(Int32x16).SaturateToUint8":                 method_Int32x16_SaturateToUint8,
		"(Int32x16).SetHi":                           method_Int32x16_SetHi,
		"(Int32x16).SetLo":                           method_Int32x16_SetLo,
		"(Int32x16).ShiftAllLeft":                    method_Int32x16_ShiftAllLeft,
		"(Int32x16).ShiftAllRight":                   method_Int32x16_ShiftAllRight,
		"(Int32x16).ShiftLeft":                       method_Int32x16_ShiftLeft,
		"(Int32x16).ShiftRight":                      method_Int32x16_ShiftRight,
		"(Int32x16).Store":                           method_Int32x16_Store,
		"(Int32x16).StoreArray":                      method_Int32x16_StoreArray,
		"(Int32x16).StoreArrayMasked":                method_Int32x16_StoreArrayMasked,
		"(Int32x16).StorePart":                       method_Int32x16_StorePart,
		"(Int32x16).String":                          method_Int32x16_String,
		"(Int32x16).Sub":                             method_Int32x16_Sub,
		"(Int32x16).ToBits":                          method_Int32x16_ToBits,
		"(Int32x16).ToMask":                          method_Int32x16_ToMask,
		"(Int32x16).TruncToInt16":                    method_Int32x16_TruncToInt16,
		"(Int32x16).TruncToInt8":                     method_Int32x16_TruncToInt8,
		"(Int32x16).Xor":                             method_Int32x16_Xor,
		"(Int32x4).Abs":                              method_Int32x4_Abs,
		"(Int32x4).Add":                              method_Int32x4_Add,
		"(Int32x4).And":                              method_Int32x4_And,
		"(Int32x4).AndNot":                           method_Int32x4_AndNot,
		"(Int32x4).Compress":                         method_Int32x4_Compress,
		"(Int32x4).ConcatAddPairs":                   method_Int32x4_ConcatAddPairs,
		"(Int32x4).ConcatEven":                       method_Int32x4_ConcatEven,
		"(Int32x4).ConcatLookupMod":                  method_Int32x4_ConcatLookupMod,
		"(Int32x4).ConcatOdd":                        method_Int32x4_ConcatOdd,
		"(Int32x4).ConcatSaturateToInt16":            method_Int32x4_ConcatSaturateToInt16,
		"(Int32x4).ConcatSaturateToUint16":           method_Int32x4_ConcatSaturateToUint16,
		"(Int32x4).ConcatSubPairs":                   method_Int32x4_ConcatSubPairs,
		"(Int32x4).ConvertToFloat32":                 method_Int32x4_ConvertToFloat32,
		"(Int32x4).ConvertToFloat64":                 method_Int32x4_ConvertToFloat64,
		"(Int32x4).ConvertToUint32":                  method_Int32x4_ConvertToUint32,
		"(Int32x4).Elem":                             method_Int32x4_Elem,
		"(Int32x4).Enlarge":                          method_Int32x4_Enlarge,
		"(Int32x4).Equal":                            method_Int32x4_Equal,
		"(Int32x4).Expand":                           method_Int32x4_Expand,
		"(Int32x4).ExtendToInt64":                    method_Int32x4_ExtendToInt64,
		"(Int32x4).Greater":                          method_Int32x4_Greater,
		"(Int32x4).GreaterEqual":                     method_Int32x4_GreaterEqual,
		"(Int32x4).HiToLo":                           method_Int32x4_HiToLo,
		"(Int32x4).IfElse":                           method_Int32x4_IfElse,
		"(Int32x4).InterleaveHi":                     method_Int32x4_InterleaveHi,
		"(Int32x4).InterleaveLo":                     method_Int32x4_InterleaveLo,
		"(Int32x4).IsZero":                           method_Int32x4_IsZero,
		"(Int32x4).LeadingZeros":                     method_Int32x4_LeadingZeros,
		"(Int32x4).Len":                              method_Int32x4_Len,
		"(Int32x4).Less":                             method_Int32x4_Less,
		"(Int32x4).LessEqual":                        method_Int32x4_LessEqual,
		"(Int32x4).Masked":                           method_Int32x4_Masked,
		"(Int32x4).Max":                              method_Int32x4_Max,
		"(Int32x4).Min":                              method_Int32x4_Min,
		"(Int32x4).Mul":                              method_Int32x4_Mul,
		"(Int32x4).Neg":                              method_Int32x4_Neg,
		"(Int32x4).Not":                              method_Int32x4_Not,
		"(Int32x4).NotEqual":                         method_Int32x4_NotEqual,
		"(Int32x4).OnesCount":                        method_Int32x4_OnesCount,
		"(Int32x4).Or":                               method_Int32x4_Or,
		"(Int32x4).ReduceMax":                        method_Int32x4_ReduceMax,
		"(Int32x4).ReduceMin":                        method_Int32x4_ReduceMin,
		"(Int32x4).ReduceSum":                        method_Int32x4_ReduceSum,
		"(Int32x4).SaturateToInt16":                  method_Int32x4_SaturateToInt16,
		"(Int32x4).SaturateToInt8":                   method_Int32x4_SaturateToInt8,
		"(Int32x4).SaturateToUint16":                 method_Int32x4_SaturateToUint16,
		"(Int32x4).SaturateToUint8":                  method_Int32x4_SaturateToUint8,
		"(Int32x4).SetElem":                          method_Int32x4_SetElem,
		"(Int32x4).ShiftAllLeft":                     method_Int32x4_ShiftAllLeft,
		"(Int32x4).ShiftAllRight":                    method_Int32x4_ShiftAllRight,
		"(Int32x4).ShiftLeft":                        method_Int32x4_ShiftLeft,
		"(Int32x4).ShiftRight":                       method_Int32x4_ShiftRight,
		"(Int32x4).Store":                            method_Int32x4_Store,
		"(Int32x4).StoreArray":                       method_Int32x4_StoreArray,
		"(Int32x4).StoreArrayMasked":                 method_Int32x4_StoreArrayMasked,
		"(Int32x4).StorePart":                        method_Int32x4_StorePart,
		"(Int32x4).String":                           method_Int32x4_String,
		"(Int32x4).Sub":                              method_Int32x4_Sub,
		"(Int32x4).ToBits":                           method_Int32x4_ToBits,
		"(Int32x4).ToMask":                           method_Int32x4_ToMask,
		"(Int32x4).TruncToInt16":                     method_Int32x4_TruncToInt16,
		"(Int32x4).TruncToInt8":                      method_Int32x4_TruncToInt8,
		"(Int32x4).Xor":                              method_Int32x4_Xor,
		"(Int32x8).Abs":                              method_Int32x8_Abs,
		"(Int32x8).Add":                              method_Int32x8_Add,
		"(Int32x8).And":                              method_Int32x8_And,
		"(Int32x8).AndNot":                           method_Int32x8_AndNot,
		"(Int32x8).Compress":                         method_Int32x8_Compress,
		"(Int32x8).ConcatAddPairsGrouped":            method_Int32x8_ConcatAddPairsGrouped,
		"(Int32x8).ConcatEven":                       method_Int32x8_ConcatEven,
		"(Int32x8).ConcatLookupMod":                  method_Int32x8_ConcatLookupMod,
		"(Int32x8).ConcatOdd":                        method_Int32x8_ConcatOdd,
		"(Int32x8).ConcatSaturateToInt16Grouped":     method_Int32x8_ConcatSaturateToInt16Grouped,
		"(Int32x8).ConcatSaturateToUint16Grouped":    method_Int32x8_ConcatSaturateToUint16Grouped,
		"(Int32x8).ConcatSubPairsGrouped":            method_Int32x8_ConcatSubPairsGrouped,
		"(Int32x8).ConvertToFloat32":                 method_Int32x8_ConvertToFloat32,
		"(Int32x8).ConvertToFloat64":                 method_Int32x8_ConvertToFloat64,
		"(Int32x8).ConvertToUint32":                  method_Int32x8_ConvertToUint32,
		"(Int32x8).Enlarge":                          method_Int32x8_Enlarge,
		"(Int32x8).Equal":                            method_Int32x8_Equal,
		"(Int32x8).Expand":                           method_Int32x8_Expand,
		"(Int32x8).ExtendToInt64":                    method_Int32x8_ExtendToInt64,
		"(Int32x8).Greater":                          method_Int32x8_Greater,
		"(Int32x8).GreaterEqual":                     method_Int32x8_GreaterEqual,
		"(Int32x8).Hi":                               method_Int32x8_Hi,
		"(Int32x8).HiToLo":                           method_Int32x8_HiToLo,
		"(Int32x8).IfElse":                           method_Int32x8_IfElse,
		"(Int32x8).InterleaveHi":                     method_Int32x8_InterleaveHi,
		"(Int32x8).InterleaveLo":                     method_Int32x8_InterleaveLo,
		"(Int32x8).IsZero":                           method_Int32x8_IsZero,
		"(Int32x8).LeadingZeros":                     method_Int32x8_LeadingZeros,
		"(Int32x8).Len":                              method_Int32x8_Len,
		"(Int32x8).Less":                             method_Int32x8_Less,
		"(Int32x8).LessEqual":                        method_Int32x8_LessEqual,
		"(Int32x8).Lo":                               method_Int32x8_Lo,
		"(Int32x8).LookupMod":                        method_Int32x8_LookupMod,
		"(Int32x8).Masked":                           method_Int32x8_Masked,
		"(Int32x8).Max":                              method_Int32x8_Max,
		"(Int32x8).Min":                              method_Int32x8_Min,
		"(Int32x8).Mul":                              method_Int32x8_Mul,
		"(Int32x8).Neg":                              method_Int32x8_Neg,
		"(Int32x8).Not":                              method_Int32x8_Not,
		"(Int32x8).NotEqual":                         method_Int32x8_NotEqual,
		"(Int32x8).OnesCount":                        method_Int32x8_OnesCount,
		"(Int32x8).Or":                               method_Int32x8_Or,
		"(Int32x8).ReduceMax":                        method_Int32x8_ReduceMax,
		"(Int32x8).ReduceMin":                        method_Int32x8_ReduceMin,
		"(Int32x8).ReduceSum":                        method_Int32x8_ReduceSum,
		"(Int32x8).SaturateToInt16":                  method_Int32x8_SaturateToInt16,
		"(Int32x8).SaturateToInt8":                   method_Int32x8_SaturateToInt8,
		"(Int32x8).SaturateToUint16":                 method_Int32x8_SaturateToUint16,
		"(Int32x8).SaturateToUint8":                  method_Int32x8_SaturateToUint8,
		"(Int32x8).SetHi":                            method_Int32x8_SetHi,
		"(Int32x8).SetLo":                            method_Int32x8_SetLo,
		"(Int32x8).ShiftAllLeft":                     method_Int32x8_ShiftAllLeft,
		"(Int32x8).ShiftAllRight":                    method_Int32x8_ShiftAllRight,
		"(Int32x8).ShiftLeft":                        method_Int32x8_ShiftLeft,
		"(Int32x8).ShiftRight":                       method_Int32x8_ShiftRight,
		"(Int32x8).Store":                            method_Int32x8_Store,
		"(Int32x8).StoreArray":                       method_Int32x8_StoreArray,
		"(Int32x8).StoreArrayMasked":                 method_Int32x8_StoreArrayMasked,
		"(Int32x8).StorePart":                        method_Int32x8_StorePart,
		"(Int32x8).String":                           method_Int32x8_String,
		"(Int32x8).Sub":                              method_Int32x8_Sub,
		"(Int32x8).ToBits":                           method_Int32x8_ToBits,
		"(Int32x8).ToMask":                           method_Int32x8_ToMask,
		"(Int32x8).TruncToInt16":                     method_Int32x8_TruncToInt16,
		"(Int32x8).TruncToInt8":                      method_Int32x8_TruncToInt8,
		"(Int32x8).Xor":                              method_Int32x8_Xor,
		"(Int64x2).Abs":                              method_Int64x2_Abs,
		"(Int64x2).Add":                              method_Int64x2_Add,
		"(Int64x2).And":                              method_Int64x2_And,
		"(Int64x2).AndNot":                           method_Int64x2_AndNot,
		"(Int64x2).Compress":                         method_Int64x2_Compress,
		"(Int64x2).ConcatEven":                       method_Int64x2_ConcatEven,
		"(Int64x2).ConcatLookupMod":                  method_Int64x2_ConcatLookupMod,
		"(Int64x2).ConcatOdd":                        method_Int64x2_ConcatOdd,
		"(Int64x2).ConvertToFloat32":                 method_Int64x2_ConvertToFloat32,
		"(Int64x2).ConvertToFloat64":                 method_Int64x2_ConvertToFloat64,
		"(Int64x2).ConvertToUint64":                  method_Int64x2_ConvertToUint64,
		"(Int64x2).Elem":                             method_Int64x2_Elem,
		"(Int64x2).Enlarge":                          method_Int64x2_Enlarge,
		"(Int64x2).Equal":                            method_Int64x2_Equal,
		"(Int64x2).Expand":                           method_Int64x2_Expand,
		"(Int64x2).Greater":                          method_Int64x2_Greater,
		"(Int64x2).GreaterEqual":                     method_Int64x2_GreaterEqual,
		"(Int64x2).HiToLo":                           method_Int64x2_HiToLo,
		"(Int64x2).IfElse":                           method_Int64x2_IfElse,
		"(Int64x2).InterleaveHi":                     method_Int64x2_InterleaveHi,
		"(Int64x2).InterleaveLo":                     method_Int64x2_InterleaveLo,
		"(Int64x2).IsZero":                           method_Int64x2_IsZero,
		"(Int64x2).LeadingZeros":                     method_Int64x2_LeadingZeros,
		"(Int64x2).Len":                              method_Int64x2_Len,
		"(Int64x2).Less":                             method_Int64x2_Less,
		"(Int64x2).LessEqual":                        method_Int64x2_LessEqual,
		"(Int64x2).Masked":                           method_Int64x2_Masked,
		"(Int64x2).Max":                              method_Int64x2_Max,
		"(Int64x2).Min":                              method_Int64x2_Min,
		"(Int64x2).Mul":                              method_Int64x2_Mul,
		"(Int64x2).Neg":                              method_Int64x2_Neg,
		"(Int64x2).Not":                              method_Int64x2_Not,
		"(Int64x2).NotEqual":                         method_Int64x2_NotEqual,
		"(Int64x2).OnesCount":                        method_Int64x2_OnesCount,
		"(Int64x2).Or":                               method_Int64x2_Or,
		"(Int64x2).ReduceMax":                        method_Int64x2_ReduceMax,
		"(Int64x2).ReduceMin":                        method_Int64x2_ReduceMin,
		"(Int64x2).SaturateToInt16":                  method_Int64x2_SaturateToInt16,
		"(Int64x2).SaturateToInt32":                  method_Int64x2_SaturateToInt32,
		"(Int64x2).SaturateToInt8":                   method_Int64x2_SaturateToInt8,
		"(Int64x2).SaturateToUint16":                 method_Int64x2_SaturateToUint16,
		"(Int64x2).SaturateToUint32":                 method_Int64x2_SaturateToUint32,
		"(Int64x2).SaturateToUint8":                  method_Int64x2_SaturateToUint8,
		"(Int64x2).SetElem":                          method_Int64x2_SetElem,
		"(Int64x2).ShiftAllLeft":                     method_Int64x2_ShiftAllLeft,
		"(Int64x2).ShiftAllRight":                    method_Int64x2_ShiftAllRight,
		"(Int64x2).ShiftLeft":                        method_Int64x2_ShiftLeft,
		"(Int64x2).ShiftRight":                       method_Int64x2_ShiftRight,
		"(Int64x2).Store":                            method_Int64x2_Store,
		"(Int64x2).StoreArray":                       method_Int64x2_StoreArray,
		"(Int64x2).StoreArrayMasked":                 method_Int64x2_StoreArrayMasked,
		"(Int64x2).StorePart":                        method_Int64x2_StorePart,
		"(Int64x2).String":                           method_Int64x2_String,
		"(Int64x2).Sub":                              method_Int64x2_Sub,
		"(Int64x2).ToBits":                           method_Int64x2_ToBits,
		"(Int64x2).ToMask":                           method_Int64x2_ToMask,
		"(Int64x2).TruncToInt16":                     method_Int64x2_TruncToInt16,
		"(Int64x2).TruncToInt32":                     method_Int64x2_TruncToInt32,
		"(Int64x2).TruncToInt8":                      method_Int64x2_TruncToInt8,
		"(Int64x2).Xor":                              method_Int64x2_Xor,
		"(Int64x4).Abs":                              method_Int64x4_Abs,
		"(Int64x4).Add":                              method_Int64x4_Add,
		"(Int64x4).And":                              method_Int64x4_And,
		"(Int64x4).AndNot":                           method_Int64x4_AndNot,
		"(Int64x4).Compress":                         method_Int64x4_Compress,
		"(Int64x4).ConcatEven":                       method_Int64x4_ConcatEven,
		"(Int64x4).ConcatLookupMod":                  method_Int64x4_ConcatLookupMod,
		"(Int64x4).ConcatOdd":                        method_Int64x4_ConcatOdd,
		"(Int64x4).ConvertToFloat32":                 method_Int64x4_ConvertToFloat32,
		"(Int64x4).ConvertToFloat64":                 method_Int64x4_ConvertToFloat64,
		"(Int64x4).ConvertToUint64":                  method_Int64x4_ConvertToUint64,
		"(Int64x4).Enlarge":                          method_Int64x4_Enlarge,
		"(Int64x4).Equal":                            method_Int64x4_Equal,
		"(Int64x4).Expand":                           method_Int64x4_Expand,
		"(Int64x4).Greater":                          method_Int64x4_Greater,
		"(Int64x4).GreaterEqual":                     method_Int64x4_GreaterEqual,
		"(Int64x4).Hi":                               method_Int64x4_Hi,
		"(Int64x4).HiToLo":                           method_Int64x4_HiToLo,
		"(Int64x4).IfElse":                           method_Int64x4_IfElse,
		"(Int64x4).InterleaveHi":                     method_Int64x4_InterleaveHi,
		"(Int64x4).InterleaveLo":                     method_Int64x4_InterleaveLo,
		"(Int64x4).IsZero":                           method_Int64x4_IsZero,
		"(Int64x4).LeadingZeros":                     method_Int64x4_LeadingZeros,
		"(Int64x4).Len":                              method_Int64x4_Len,
		"(Int64x4).Less":                             method_Int64x4_Less,
		"(Int64x4).LessEqual":                        method_Int64x4_LessEqual,
		"(Int64x4).Lo":                               method_Int64x4_Lo,
		"(Int64x4).LookupMod":                        method_Int64x4_LookupMod,
		"(Int64x4).Masked":                           method_Int64x4_Masked,
		"(Int64x4).Max":                              method_Int64x4_Max,
		"(Int64x4).Min":                              method_Int64x4_Min,
		"(Int64x4).Mul":                              method_Int64x4_Mul,
		"(Int64x4).Neg":                              method_Int64x4_Neg,
		"(Int64x4).Not":                              method_Int64x4_Not,
		"(Int64x4).NotEqual":                         method_Int64x4_NotEqual,
		"(Int64x4).OnesCount":                        method_Int64x4_OnesCount,
		"(Int64x4).Or":                               method_Int64x4_Or,
		"(Int64x4).ReduceMax":                        method_Int64x4_ReduceMax,
		"(Int64x4).ReduceMin":                        method_Int64x4_ReduceMin,
		"(Int64x4).SaturateToInt16":                  method_Int64x4_SaturateToInt16,
		"(Int64x4).SaturateToInt32":                  method_Int64x4_SaturateToInt32,
		"(Int64x4).SaturateToInt8":                   method_Int64x4_SaturateToInt8,
		"(Int64x4).SaturateToUint16":                 method_Int64x4_SaturateToUint16,
		"(Int64x4).SaturateToUint32":                 method_Int64x4_SaturateToUint32,
		"(Int64x4).SaturateToUint8":                  method_Int64x4_SaturateToUint8,
		"(Int64x4).SetHi":                            method_Int64x4_SetHi,
		"(Int64x4).SetLo":                            method_Int64x4_SetLo,
		"(Int64x4).ShiftAllLeft":                     method_Int64x4_ShiftAllLeft,
		"(Int64x4).ShiftAllRight":                    method_Int64x4_ShiftAllRight,
		"(Int64x4).ShiftLeft":                        method_Int64x4_ShiftLeft,
		"(Int64x4).ShiftRight":                       method_Int64x4_ShiftRight,
		"(Int64x4).Store":                            method_Int64x4_Store,
		"(Int64x4).StoreArray":                       method_Int64x4_StoreArray,
		"(Int64x4).StoreArrayMasked":                 method_Int64x4_StoreArrayMasked,
		"(Int64x4).StorePart":                        method_Int64x4_StorePart,
		"(Int64x4).String":                           method_Int64x4_String,
		"(Int64x4).Sub":                              method_Int64x4_Sub,
		"(Int64x4).ToBits":                           method_Int64x4_ToBits,
		"(Int64x4).ToMask":                           method_Int64x4_ToMask,
		"(Int64x4).TruncToInt16":                     method_Int64x4_TruncToInt16,
		"(Int64x4).TruncToInt32":                     method_Int64x4_TruncToInt32,
		"(Int64x4).TruncToInt8":                      method_Int64x4_TruncToInt8,
		"(Int64x4).Xor":                              method_Int64x4_Xor,
		"(Int64x8).Abs":                              method_Int64x8_Abs,
		"(Int64x8).Add":                              method_Int64x8_Add,
		"(Int64x8).And":                              method_Int64x8_And,
		"(Int64x8).AndNot":                           method_Int64x8_AndNot,
		"(Int64x8).Compress":                         method_Int64x8_Compress,
		"(Int64x8).ConcatEven":                       method_Int64x8_ConcatEven,
		"(Int64x8).ConcatLookupMod":                  method_Int64x8_ConcatLookupMod,
		"(Int64x8).ConcatOdd":                        method_Int64x8_ConcatOdd,
		"(Int64x8).ConvertToFloat32":                 method_Int64x8_ConvertToFloat32,
		"(Int64x8).ConvertToFloat64":                 method_Int64x8_ConvertToFloat64,
		"(Int64x8).ConvertToUint64":                  method_Int64x8_ConvertToUint64,
		"(Int64x8).Equal":                            method_Int64x8_Equal,
		"(Int64x8).Expand":                           method_Int64x8_Expand,
		"(Int64x8).Greater":                          method_Int64x8_Greater,
		"(Int64x8).GreaterEqual":                     method_Int64x8_GreaterEqual,
		"(Int64x8).Hi":                               method_Int64x8_Hi,
		"(Int64x8).HiToLo":                           method_Int64x8_HiToLo,
		"(Int64x8).IfElse":                           method_Int64x8_IfElse,
		"(Int64x8).InterleaveHi":                     method_Int64x8_InterleaveHi,
		"(Int64x8).InterleaveLo":                     method_Int64x8_InterleaveLo,
		"(Int64x8).LeadingZeros":                     method_Int64x8_LeadingZeros,
		"(Int64x8).Len":                              method_Int64x8_Len,
		"(Int64x8).Less":                             method_Int64x8_Less,
		"(Int64x8).LessEqual":                        method_Int64x8_LessEqual,
		"(Int64x8).Lo":                               method_Int64x8_Lo,
		"(Int64x8).LookupMod":                        method_Int64x8_LookupMod,
		"(Int64x8).Masked":                           method_Int64x8_Masked,
		"(Int64x8).Max":                              method_Int64x8_Max,
		"(Int64x8).Min":                              method_Int64x8_Min,
		"(Int64x8).Mul":                              method_Int64x8_Mul,
		"(Int64x8).Neg":                              method_Int64x8_Neg,
		"(Int64x8).Not":                              method_Int64x8_Not,
		"(Int64x8).NotEqual":                         method_Int64x8_NotEqual,
		"(Int64x8).OnesCount":                        method_Int64x8_OnesCount,
		"(Int64x8).Or":                               method_Int64x8_Or,
		"(Int64x8).ReduceMax":                        method_Int64x8_ReduceMax,
		"(Int64x8).ReduceMin":                        method_Int64x8_ReduceMin,
		"(Int64x8).SaturateToInt16":                  method_Int64x8_SaturateToInt16,
		"(Int64x8).SaturateToInt32":                  method_Int64x8_SaturateToInt32,
		"(Int64x8).SaturateToInt8":                   method_Int64x8_SaturateToInt8,
		"(Int64x8).SaturateToUint16":                 method_Int64x8_SaturateToUint16,
		"(Int64x8).SaturateToUint32":                 method_Int64x8_SaturateToUint32,
		"(Int64x8).SaturateToUint8":                  method_Int64x8_SaturateToUint8,
		"(Int64x8).SetHi":                            method_Int64x8_SetHi,
		"(Int64x8).SetLo":                            method_Int64x8_SetLo,
		"(Int64x8).ShiftAllLeft":                     method_Int64x8_ShiftAllLeft,
		"(Int64x8).ShiftAllRight":                    method_Int64x8_ShiftAllRight,
		"(Int64x8).ShiftLeft":                        method_Int64x8_ShiftLeft,
		"(Int64x8).ShiftRight":                       method_Int64x8_ShiftRight,
		"(Int64x8).Store":                            method_Int64x8_Store,
		"(Int64x8).StoreArray":                       method_Int64x8_StoreArray,
		"(Int64x8).StoreArrayMasked":                 method_Int64x8_StoreArrayMasked,
		"(Int64x8).StorePart":                        method_Int64x8_StorePart,
		"(Int64x8).String":                           method_Int64x8_String,
		"(Int64x8).Sub":                              method_Int64x8_Sub,
		"(Int64x8).ToBits":                           method_Int64x8_ToBits,
		"(Int64x8).ToMask":                           method_Int64x8_ToMask,
		"(Int64x8).TruncToInt16":                     method_Int64x8_TruncToInt16,
		"(Int64x8).TruncToInt32":                     method_Int64x8_TruncToInt32,
		"(Int64x8).TruncToInt8":                      method_Int64x8_TruncToInt8,
		"(Int64x8).Xor":                              method_Int64x8_Xor,
		"(Int8x16).Abs":                              method_Int8x16_Abs,
		"(Int8x16).Add":                              method_Int8x16_Add,
		"(Int8x16).AddSaturated":                     method_Int8x16_AddSaturated,
		"(Int8x16).And":                              method_Int8x16_And,
		"(Int8x16).AndNot":                           method_Int8x16_AndNot,
		"(Int8x16).Compress":                         method_Int8x16_Compress,
		"(Int8x16).ConcatEven":                       method_Int8x16_ConcatEven,
		"(Int8x16).ConcatLookupMod":                  method_Int8x16_ConcatLookupMod,
		"(Int8x16).ConcatOdd":                        method_Int8x16_ConcatOdd,
		"(Int8x16).ConvertToUint8":                   method_Int8x16_ConvertToUint8,
		"(Int8x16).Elem":                             method_Int8x16_Elem,
		"(Int8x16).Enlarge":                          method_Int8x16_Enlarge,
		"(Int8x16).Equal":                            method_Int8x16_Equal,
		"(Int8x16).Expand":                           method_Int8x16_Expand,
		"(Int8x16).ExtendToInt16":                    method_Int8x16_ExtendToInt16,
		"(Int8x16).ExtendToInt32":                    method_Int8x16_ExtendToInt32,
		"(Int8x16).ExtendToInt64":                    method_Int8x16_ExtendToInt64,
		"(Int8x16).Greater":                          method_Int8x16_Greater,
		"(Int8x16).GreaterEqual":                     method_Int8x16_GreaterEqual,
		"(Int8x16).HiToLo":                           method_Int8x16_HiToLo,
		"(Int8x16).IfElse":                           method_Int8x16_IfElse,
		"(Int8x16).InterleaveHi":                     method_Int8x16_InterleaveHi,
		"(Int8x16).InterleaveLo":                     method_Int8x16_InterleaveLo,
		"(Int8x16).IsZero":                           method_Int8x16_IsZero,
		"(Int8x16).Len":                              method_Int8x16_Len,
		"(Int8x16).Less":                             method_Int8x16_Less,
		"(Int8x16).LessEqual":                        method_Int8x16_LessEqual,
		"(Int8x16).LookupMod":                        method_Int8x16_LookupMod,
		"(Int8x16).LookupModOrZero":                  method_Int8x16_LookupModOrZero,
		"(Int8x16).LookupOrZero":                     method_Int8x16_LookupOrZero,
		"(Int8x16).Masked":                           method_Int8x16_Masked,
		"(Int8x16).Max":                              method_Int8x16_Max,
		"(Int8x16).Min":                              method_Int8x16_Min,
		"(Int8x16).Mul":                              method_Int8x16_Mul,
		"(Int8x16).Neg":                              method_Int8x16_Neg,
		"(Int8x16).Not":                              method_Int8x16_Not,
		"(Int8x16).NotEqual":                         method_Int8x16_NotEqual,
		"(Int8x16).OnesCount":                        method_Int8x16_OnesCount,
		"(Int8x16).Or":                               method_Int8x16_Or,
		"(Int8x16).ReduceMax":                        method_Int8x16_ReduceMax,
		"(Int8x16).ReduceMin":                        method_Int8x16_ReduceMin,
		"(Int8x16).ReduceSum":                        method_Int8x16_ReduceSum,
		"(Int8x16).SetElem":                          method_Int8x16_SetElem,
		"(Int8x16).Store":                            method_Int8x16_Store,
		"(Int8x16).StoreArray":                       method_Int8x16_StoreArray,
		"(Int8x16).StorePart":                        method_Int8x16_StorePart,
		"(Int8x16).String":                           method_Int8x16_String,
		"(Int8x16).Sub":                              method_Int8x16_Sub,
		"(Int8x16).SubSaturated":                     method_Int8x16_SubSaturated,
		"(Int8x16).ToBits":                           method_Int8x16_ToBits,
		"(Int8x16).ToMask":                           method_Int8x16_ToMask,
		"(Int8x16).Xor":                              method_Int8x16_Xor,
		"(Int8x32).Abs":                              method_Int8x32_Abs,
		"(Int8x32).Add":                              method_Int8x32_Add,
		"(Int8x32).AddSaturated":                     method_Int8x32_AddSaturated,
		"(Int8x32).And":                              method_Int8x32_And,
		"(Int8x32).AndNot":                           method_Int8x32_AndNot,
		"(Int8x32).Compress":                         method_Int8x32_Compress,
		"(Int8x32).ConcatEven":                       method_Int8x32_ConcatEven,
		"(Int8x32).ConcatLookupMod":                  method_Int8x32_ConcatLookupMod,
		"(Int8x32).ConcatOdd":                        method_Int8x32_ConcatOdd,
		"(Int8x32).ConvertToUint8":                   method_Int8x32_ConvertToUint8,
		"(Int8x32).Enlarge":                          method_Int8x32_Enlarge,
		"(Int8x32).Equal":                            method_Int8x32_Equal,
		"(Int8x32).Expand":                           method_Int8x32_Expand,
		"(Int8x32).ExtendToInt16":                    method_Int8x32_ExtendToInt16,
		"(Int8x32).ExtendToInt32":                    method_Int8x32_ExtendToInt32,
		"(Int8x32).ExtendToInt64":                    method_Int8x32_ExtendToInt64,
		"(Int8x32).Greater":                          method_Int8x32_Greater,
		"(Int8x32).GreaterEqual":                     method_Int8x32_GreaterEqual,
		"(Int8x32).Hi":                               method_Int8x32_Hi,
		"(Int8x32).HiToLo":                           method_Int8x32_HiToLo,
		"(Int8x32).IfElse":                           method_Int8x32_IfElse,
		"(Int8x32).InterleaveHi":                     method_Int8x32_InterleaveHi,
		"(Int8x32).InterleaveLo":                     method_Int8x32_InterleaveLo,
		"(Int8x32).IsZero":                           method_Int8x32_IsZero,
		"(Int8x32).Len":                              method_Int8x32_Len,
		"(Int8x32).Less":                             method_Int8x32_Less,
		"(Int8x32).LessEqual":                        method_Int8x32_LessEqual,
		"(Int8x32).Lo":                               method_Int8x32_Lo,
		"(Int8x32).LookupMod":                        method_Int8x32_LookupMod,
		"(Int8x32).LookupModOrZeroGrouped":           method_Int8x32_LookupModOrZeroGrouped,
		"(Int8x32).LookupOrZero":                     method_Int8x32_LookupOrZero,
		"(Int8x32).Masked":                           method_Int8x32_Masked,
		"(Int8x32).Max":                              method_Int8x32_Max,
		"(Int8x32).Min":                              method_Int8x32_Min,
		"(Int8x32).Mul":                              method_Int8x32_Mul,
		"(Int8x32).Neg":                              method_Int8x32_Neg,
		"(Int8x32).Not":                              method_Int8x32_Not,
		"(Int8x32).NotEqual":                         method_Int8x32_NotEqual,
		"(Int8x32).OnesCount":                        method_Int8x32_OnesCount,
		"(Int8x32).Or":                               method_Int8x32_Or,
		"(Int8x32).ReduceMax":                        method_Int8x32_ReduceMax,
		"(Int8x32).ReduceMin":                        method_Int8x32_ReduceMin,
		"(Int8x32).ReduceSum":                        method_Int8x32_ReduceSum,
		"(Int8x32).SetHi":                            method_Int8x32_SetHi,
		"(Int8x32).SetLo":                            method_Int8x32_SetLo,
		"(Int8x32).Store":                            method_Int8x32_Store,
		"(Int8x32).StoreArray":                       method_Int8x32_StoreArray,
		"(Int8x32).StorePart":                        method_Int8x32_StorePart,
		"(Int8x32).String":                           method_Int8x32_String,
		"(Int8x32).Sub":                              method_Int8x32_Sub,
		"(Int8x32).SubSaturated":                     method_Int8x32_SubSaturated,
		"(Int8x32).ToBits":                           method_Int8x32_ToBits,
		"(Int8x32).ToMask":                           method_Int8x32_ToMask,
		"(Int8x32).Xor":                              method_Int8x32_Xor,
		"(Int8x64).Abs":                              method_Int8x64_Abs,
		"(Int8x64).Add":                              method_Int8x64_Add,
		"(Int8x64).AddSaturated":                     method_Int8x64_AddSaturated,
		"(Int8x64).And":                              method_Int8x64_And,
		"(Int8x64).AndNot":                           method_Int8x64_AndNot,
		"(Int8x64).Compress":                         method_Int8x64_Compress,
		"(Int8x64).ConcatEven":                       method_Int8x64_ConcatEven,
		"(Int8x64).ConcatLookupMod":                  method_Int8x64_ConcatLookupMod,
		"(Int8x64).ConcatOdd":                        method_Int8x64_ConcatOdd,
		"(Int8x64).ConvertToUint8":                   method_Int8x64_ConvertToUint8,
		"(Int8x64).Equal":                            method_Int8x64_Equal,
		"(Int8x64).Expand":                           method_Int8x64_Expand,
		"(Int8x64).ExtendToInt16":                    method_Int8x64_ExtendToInt16,
		"(Int8x64).ExtendToInt32":                    method_Int8x64_ExtendToInt32,
		"(Int8x64).ExtendToInt64":                    method_Int8x64_ExtendToInt64,
		"(Int8x64).Greater":                          method_Int8x64_Greater,
		"(Int8x64).GreaterEqual":                     method_Int8x64_GreaterEqual,
		"(Int8x64).Hi":                               method_Int8x64_Hi,
		"(Int8x64).HiToLo":                           method_Int8x64_HiToLo,
		"(Int8x64).IfElse":                           method_Int8x64_IfElse,
		"(Int8x64).InterleaveHi":                     method_Int8x64_InterleaveHi,
		"(Int8x64).InterleaveLo":                     method_Int8x64_InterleaveLo,
		"(Int8x64).Len":                              method_Int8x64_Len,
		"(Int8x64).Less":                             method_Int8x64_Less,
		"(Int8x64).LessEqual":                        method_Int8x64_LessEqual,
		"(Int8x64).Lo":                               method_Int8x64_Lo,
		"(Int8x64).LookupMod":                        method_Int8x64_LookupMod,
		"(Int8x64).LookupModOrZeroGrouped":           method_Int8x64_LookupModOrZeroGrouped,
		"(Int8x64).LookupOrZero":                     method_Int8x64_LookupOrZero,
		"(Int8x64).Masked":                           method_Int8x64_Masked,
		"(Int8x64).Max":                              method_Int8x64_Max,
		"(Int8x64).Min":                              method_Int8x64_Min,
		"(Int8x64).Mul":                              method_Int8x64_Mul,
		"(Int8x64).Neg":                              method_Int8x64_Neg,
		"(Int8x64).Not":                              method_Int8x64_Not,
		"(Int8x64).NotEqual":                         method_Int8x64_NotEqual,
		"(Int8x64).OnesCount":                        method_Int8x64_OnesCount,
		"(Int8x64).Or":                               method_Int8x64_Or,
		"(Int8x64).ReduceMax":                        method_Int8x64_ReduceMax,
		"(Int8x64).ReduceMin":                        method_Int8x64_ReduceMin,
		"(Int8x64).ReduceSum":                        method_Int8x64_ReduceSum,
		"(Int8x64).SetHi":                            method_Int8x64_SetHi,
		"(Int8x64).SetLo":                            method_Int8x64_SetLo,
		"(Int8x64).Store":                            method_Int8x64_Store,
		"(Int8x64).StoreArray":                       method_Int8x64_StoreArray,
		"(Int8x64).StoreArrayMasked":                 method_Int8x64_StoreArrayMasked,
		"(Int8x64).StorePart":                        method_Int8x64_StorePart,
		"(Int8x64).String":                           method_Int8x64_String,
		"(Int8x64).Sub":                              method_Int8x64_Sub,
		"(Int8x64).SubSaturated":                     method_Int8x64_SubSaturated,
		"(Int8x64).ToBits":                           method_Int8x64_ToBits,
		"(Int8x64).ToMask":                           method_Int8x64_ToMask,
		"(Int8x64).Xor":                              method_Int8x64_Xor,
		"(Mask16x16).All":                            method_Mask16x16_All,
		"(Mask16x16).And":                            method_Mask16x16_And,
		"(Mask16x16).AndNot":                         method_Mask16x16_AndNot,
		"(Mask16x16).Any":                            method_Mask16x16_Any,
		"(Mask16x16).None":                           method_Mask16x16_None,
		"(Mask16x16).Not":                            method_Mask16x16_Not,
		"(Mask16x16).Or":                             method_Mask16x16_Or,
		"(Mask16x16).String":                         method_Mask16x16_String,
		"(Mask16x16).ToBits":                         method_Mask16x16_ToBits,
		"(Mask16x16).ToInt16x16":                     method_Mask16x16_ToInt16x16,
		"(Mask16x16).TrailingZeros":                  method_Mask16x16_TrailingZeros,
		"(Mask16x16).Xor":                            method_Mask16x16_Xor,
		"(Mask16x32).All":                            method_Mask16x32_All,
		"(Mask16x32).And":                            method_Mask16x32_And,
		"(Mask16x32).AndNot":                         method_Mask16x32_AndNot,
		"(Mask16x32).Any":                            method_Mask16x32_Any,
		"(Mask16x32).None":                           method_Mask16x32_None,
		"(Mask16x32).Not":                            method_Mask16x32_Not,
		"(Mask16x32).Or":                             method_Mask16x32_Or,
		"(Mask16x32).String":                         method_Mask16x32_String,
		"(Mask16x32).ToBits":                         method_Mask16x32_ToBits,
		"(Mask16x32).ToInt16x32":                     method_Mask16x32_ToInt16x32,
		"(Mask16x32).TrailingZeros":                  method_Mask16x32_TrailingZeros,
		"(Mask16x32).Xor":                            method_Mask16x32_Xor,
		"(Mask16x8).All":                             method_Mask16x8_All,
		"(Mask16x8).And":                             method_Mask16x8_And,
		"(Mask16x8).AndNot":                          method_Mask16x8_AndNot,
		"(Mask16x8).Any":                             method_Mask16x8_Any,
		"(Mask16x8).None":                            method_Mask16x8_None,
		"(Mask16x8).Not":                             method_Mask16x8_Not,
		"(Mask16x8).Or":                              method_Mask16x8_Or,
		"(Mask16x8).String":                          method_Mask16x8_String,
		"(Mask16x8).ToBits":                          method_Mask16x8_ToBits,
		"(Mask16x8).ToInt16x8":                       method_Mask16x8_ToInt16x8,
		"(Mask16x8).TrailingZeros":                   method_Mask16x8_TrailingZeros,
		"(Mask16x8).Xor":                             method_Mask16x8_Xor,
		"(Mask32x16).All":                            method_Mask32x16_All,
		"(Mask32x16).And":                            method_Mask32x16_And,
		"(Mask32x16).AndNot":                         method_Mask32x16_AndNot,
		"(Mask32x16).Any":                            method_Mask32x16_Any,
		"(Mask32x16).None":                           method_Mask32x16_None,
		"(Mask32x16).Not":                            method_Mask32x16_Not,
		"(Mask32x16).Or":                             method_Mask32x16_Or,
		"(Mask32x16).String":                         method_Mask32x16_String,
		"(Mask32x16).ToBits":                         method_Mask32x16_ToBits,
		"(Mask32x16).ToInt32x16":                     method_Mask32x16_ToInt32x16,
		"(Mask32x16).TrailingZeros":                  method_Mask32x16_TrailingZeros,
		"(Mask32x16).Xor":                            method_Mask32x16_Xor,
		"(Mask32x4).All":                             method_Mask32x4_All,
		"(Mask32x4).And":                             method_Mask32x4_And,
		"(Mask32x4).AndNot":                          method_Mask32x4_AndNot,
		"(Mask32x4).Any":                             method_Mask32x4_Any,
		"(Mask32x4).None":                            method_Mask32x4_None,
		"(Mask32x4).Not":                             method_Mask32x4_Not,
		"(Mask32x4).Or":                              method_Mask32x4_Or,
		"(Mask32x4).String":                          method_Mask32x4_String,
		"(Mask32x4).ToBits":                          method_Mask32x4_ToBits,
		"(Mask32x4).ToInt32x4":                       method_Mask32x4_ToInt32x4,
		"(Mask32x4).TrailingZeros":                   method_Mask32x4_TrailingZeros,
		"(Mask32x4).Xor":                             method_Mask32x4_Xor,
		"(Mask32x8).All":                             method_Mask32x8_All,
		"(Mask32x8).And":                             method_Mask32x8_And,
		"(Mask32x8).AndNot":                          method_Mask32x8_AndNot,
		"(Mask32x8).Any":                             method_Mask32x8_Any,
		"(Mask32x8).None":                            method_Mask32x8_None,
		"(Mask32x8).Not":                             method_Mask32x8_Not,
		"(Mask32x8).Or":                              method_Mask32x8_Or,
		"(Mask32x8).String":                          method_Mask32x8_String,
		"(Mask32x8).ToBits":                          method_Mask32x8_ToBits,
		"(Mask32x8).ToInt32x8":                       method_Mask32x8_ToInt32x8,
		"(Mask32x8).TrailingZeros":                   method_Mask32x8_TrailingZeros,
		"(Mask32x8).Xor":                             method_Mask32x8_Xor,
		"(Mask64x2).All":                             method_Mask64x2_All,
		"(Mask64x2).And":                             method_Mask64x2_And,
		"(Mask64x2).AndNot":                          method_Mask64x2_AndNot,
		"(Mask64x2).Any":                             method_Mask64x2_Any,
		"(Mask64x2).None":                            method_Mask64x2_None,
		"(Mask64x2).Not":                             method_Mask64x2_Not,
		"(Mask64x2).Or":                              method_Mask64x2_Or,
		"(Mask64x2).String":                          method_Mask64x2_String,
		"(Mask64x2).ToBits":                          method_Mask64x2_ToBits,
		"(Mask64x2).ToInt64x2":                       method_Mask64x2_ToInt64x2,
		"(Mask64x2).TrailingZeros":                   method_Mask64x2_TrailingZeros,
		"(Mask64x2).Xor":                             method_Mask64x2_Xor,
		"(Mask64x4).All":                             method_Mask64x4_All,
		"(Mask64x4).And":                             method_Mask64x4_And,
		"(Mask64x4).AndNot":                          method_Mask64x4_AndNot,
		"(Mask64x4).Any":                             method_Mask64x4_Any,
		"(Mask64x4).None":                            method_Mask64x4_None,
		"(Mask64x4).Not":                             method_Mask64x4_Not,
		"(Mask64x4).Or":                              method_Mask64x4_Or,
		"(Mask64x4).String":                          method_Mask64x4_String,
		"(Mask64x4).ToBits":                          method_Mask64x4_ToBits,
		"(Mask64x4).ToInt64x4":                       method_Mask64x4_ToInt64x4,
		"(Mask64x4).TrailingZeros":                   method_Mask64x4_TrailingZeros,
		"(Mask64x4).Xor":                             method_Mask64x4_Xor,
		"(Mask64x8).All":                             method_Mask64x8_All,
		"(Mask64x8).And":                             method_Mask64x8_And,
		"(Mask64x8).AndNot":                          method_Mask64x8_AndNot,
		"(Mask64x8).Any":                             method_Mask64x8_Any,
		"(Mask64x8).None":                            method_Mask64x8_None,
		"(Mask64x8).Not":                             method_Mask64x8_Not,
		"(Mask64x8).Or":                              method_Mask64x8_Or,
		"(Mask64x8).String":                          method_Mask64x8_String,
		"(Mask64x8).ToBits":                          method_Mask64x8_ToBits,
		"(Mask64x8).ToInt64x8":                       method_Mask64x8_ToInt64x8,
		"(Mask64x8).TrailingZeros":                   method_Mask64x8_TrailingZeros,
		"(Mask64x8).Xor":                             method_Mask64x8_Xor,
		"(Mask8x16).All":                             method_Mask8x16_All,
		"(Mask8x16).And":                             method_Mask8x16_And,
		"(Mask8x16).AndNot":                          method_Mask8x16_AndNot,
		"(Mask8x16).Any":                             method_Mask8x16_Any,
		"(Mask8x16).None":                            method_Mask8x16_None,
		"(Mask8x16).Not":                             method_Mask8x16_Not,
		"(Mask8x16).Or":                              method_Mask8x16_Or,
		"(Mask8x16).String":                          method_Mask8x16_String,
		"(Mask8x16).ToBits":                          method_Mask8x16_ToBits,
		"(Mask8x16).ToInt8x16":                       method_Mask8x16_ToInt8x16,
		"(Mask8x16).TrailingZeros":                   method_Mask8x16_TrailingZeros,
		"(Mask8x16).Xor":                             method_Mask8x16_Xor,
		"(Mask8x32).All":                             method_Mask8x32_All,
		"(Mask8x32).And":                             method_Mask8x32_And,
		"(Mask8x32).AndNot":                          method_Mask8x32_AndNot,
		"(Mask8x32).Any":                             method_Mask8x32_Any,
		"(Mask8x32).None":                            method_Mask8x32_None,
		"(Mask8x32).Not":                             method_Mask8x32_Not,
		"(Mask8x32).Or":                              method_Mask8x32_Or,
		"(Mask8x32).String":                          method_Mask8x32_String,
		"(Mask8x32).ToBits":                          method_Mask8x32_ToBits,
		"(Mask8x32).ToInt8x32":                       method_Mask8x32_ToInt8x32,
		"(Mask8x32).TrailingZeros":                   method_Mask8x32_TrailingZeros,
		"(Mask8x32).Xor":                             method_Mask8x32_Xor,
		"(Mask8x64).All":                             method_Mask8x64_All,
		"(Mask8x64).And":                             method_Mask8x64_And,
		"(Mask8x64).AndNot":                          method_Mask8x64_AndNot,
		"(Mask8x64).Any":                             method_Mask8x64_Any,
		"(Mask8x64).None":                            method_Mask8x64_None,
		"(Mask8x64).Not":                             method_Mask8x64_Not,
		"(Mask8x64).Or":                              method_Mask8x64_Or,
		"(Mask8x64).String":                          method_Mask8x64_String,
		"(Mask8x64).ToBits":                          method_Mask8x64_ToBits,
		"(Mask8x64).ToInt8x64":                       method_Mask8x64_ToInt8x64,
		"(Mask8x64).TrailingZeros":                   method_Mask8x64_TrailingZeros,
		"(Mask8x64).Xor":                             method_Mask8x64_Xor,
		"(Uint16x16).Add":                            method_Uint16x16_Add,
		"(Uint16x16).AddSaturated":                   method_Uint16x16_AddSaturated,
		"(Uint16x16).And":                            method_Uint16x16_And,
		"(Uint16x16).AndNot":                         method_Uint16x16_AndNot,
		"(Uint16x16).Average":                        method_Uint16x16_Average,
		"(Uint16x16).BitsToInt16":                    method_Uint16x16_BitsToInt16,
		"(Uint16x16).Compress":                       method_Uint16x16_Compress,
		"(Uint16x16).ConcatAddPairsGrouped":          method_Uint16x16_ConcatAddPairsGrouped,
		"(Uint16x16).ConcatEven":                     method_Uint16x16_ConcatEven,
		"(Uint16x16).ConcatLookupMod":                method_Uint16x16_ConcatLookupMod,
		"(Uint16x16).ConcatOdd":                      method_Uint16x16_ConcatOdd,
		"(Uint16x16).ConcatSubPairsGrouped":          method_Uint16x16_ConcatSubPairsGrouped,
		"(Uint16x16).ConvertToInt16":                 method_Uint16x16_ConvertToInt16,
		"(Uint16x16).Enlarge":                        method_Uint16x16_Enlarge,
		"(Uint16x16).Equal":                          method_Uint16x16_Equal,
		"(Uint16x16).Expand":                         method_Uint16x16_Expand,
		"(Uint16x16).ExtendToUint32":                 method_Uint16x16_ExtendToUint32,
		"(Uint16x16).ExtendToUint64":                 method_Uint16x16_ExtendToUint64,
		"(Uint16x16).Greater":                        method_Uint16x16_Greater,
		"(Uint16x16).GreaterEqual":                   method_Uint16x16_GreaterEqual,
		"(Uint16x16).Hi":                             method_Uint16x16_Hi,
		"(Uint16x16).HiToLo":                         method_Uint16x16_HiToLo,
		"(Uint16x16).IfElse":                         method_Uint16x16_IfElse,
		"(Uint16x16).InterleaveHi":                   method_Uint16x16_InterleaveHi,
		"(Uint16x16).InterleaveLo":                   method_Uint16x16_InterleaveLo,
		"(Uint16x16).IsZero":                         method_Uint16x16_IsZero,
		"(Uint16x16).Len":                            method_Uint16x16_Len,
		"(Uint16x16).Less":                           method_Uint16x16_Less,
		"(Uint16x16).LessEqual":                      method_Uint16x16_LessEqual,
		"(Uint16x16).Lo":                             method_Uint16x16_Lo,
		"(Uint16x16).LookupMod":                      method_Uint16x16_LookupMod,
		"(Uint16x16).Masked":                         method_Uint16x16_Masked,
		"(Uint16x16).Max":                            method_Uint16x16_Max,
		"(Uint16x16).Min":                            method_Uint16x16_Min,
		"(Uint16x16).Mul":                            method_Uint16x16_Mul,
		"(Uint16x16).Not":                            method_Uint16x16_Not,
		"(Uint16x16).NotEqual":                       method_Uint16x16_NotEqual,
		"(Uint16x16).OnesCount":                      method_Uint16x16_OnesCount,
		"(Uint16x16).Or":                             method_Uint16x16_Or,
		"(Uint16x16).ReduceMax":                      method_Uint16x16_ReduceMax,
		"(Uint16x16).ReduceMin":                      method_Uint16x16_ReduceMin,
		"(Uint16x16).ReduceSum":                      method_Uint16x16_ReduceSum,
		"(Uint16x16).ReshapeToUint32s":               method_Uint16x16_ReshapeToUint32s,
		"(Uint16x16).ReshapeToUint64s":               method_Uint16x16_ReshapeToUint64s,
		"(Uint16x16).ReshapeToUint8s":                method_Uint16x16_ReshapeToUint8s,
		"(Uint16x16).RotateAllLeft":                  method_Uint16x16_RotateAllLeft,
		"(Uint16x16).RotateAllRight":                 method_Uint16x16_RotateAllRight,
		"(Uint16x16).SaturateToUint8":                method_Uint16x16_SaturateToUint8,
		"(Uint16x16).SetHi":                          method_Uint16x16_SetHi,
		"(Uint16x16).SetLo":                          method_Uint16x16_SetLo,
		"(Uint16x16).ShiftAllLeft":                   method_Uint16x16_ShiftAllLeft,
		"(Uint16x16).ShiftAllRight":                  method_Uint16x16_ShiftAllRight,
		"(Uint16x16).ShiftLeft":                      method_Uint16x16_ShiftLeft,
		"(Uint16x16).ShiftRight":                     method_Uint16x16_ShiftRight,
		"(Uint16x16).Store":                          method_Uint16x16_Store,
		"(Uint16x16).StoreArray":                     method_Uint16x16_StoreArray,
		"(Uint16x16).StorePart":                      method_Uint16x16_StorePart,
		"(Uint16x16).String":                         method_Uint16x16_String,
		"(Uint16x16).Sub":                            method_Uint16x16_Sub,
		"(Uint16x16).SubSaturated":                   method_Uint16x16_SubSaturated,
		"(Uint16x16).TruncToUint8":                   method_Uint16x16_TruncToUint8,
		"(Uint16x16).Xor":                            method_Uint16x16_Xor,
		"(Uint16x32).Add":                            method_Uint16x32_Add,
		"(Uint16x32).AddSaturated":                   method_Uint16x32_AddSaturated,
		"(Uint16x32).And":                            method_Uint16x32_And,
		"(Uint16x32).AndNot":                         method_Uint16x32_AndNot,
		"(Uint16x32).Average":                        method_Uint16x32_Average,
		"(Uint16x32).BitsToInt16":                    method_Uint16x32_BitsToInt16,
		"(Uint16x32).Compress":                       method_Uint16x32_Compress,
		"(Uint16x32).ConcatEven":                     method_Uint16x32_ConcatEven,
		"(Uint16x32).ConcatLookupMod":                method_Uint16x32_ConcatLookupMod,
		"(Uint16x32).ConcatOdd":                      method_Uint16x32_ConcatOdd,
		"(Uint16x32).ConvertToInt16":                 method_Uint16x32_ConvertToInt16,
		"(Uint16x32).Equal":                          method_Uint16x32_Equal,
		"(Uint16x32).Expand":                         method_Uint16x32_Expand,
		"(Uint16x32).ExtendToUint32":                 method_Uint16x32_ExtendToUint32,
		"(Uint16x32).ExtendToUint64":                 method_Uint16x32_ExtendToUint64,
		"(Uint16x32).Greater":                        method_Uint16x32_Greater,
		"(Uint16x32).GreaterEqual":                   method_Uint16x32_GreaterEqual,
		"(Uint16x32).Hi":                             method_Uint16x32_Hi,
		"(Uint16x32).HiToLo":                         method_Uint16x32_HiToLo,
		"(Uint16x32).IfElse":                         method_Uint16x32_IfElse,
		"(Uint16x32).InterleaveHi":                   method_Uint16x32_InterleaveHi,
		"(Uint16x32).InterleaveLo":                   method_Uint16x32_InterleaveLo,
		"(Uint16x32).Len":                            method_Uint16x32_Len,
		"(Uint16x32).Less":                           method_Uint16x32_Less,
		"(Uint16x32).LessEqual":                      method_Uint16x32_LessEqual,
		"(Uint16x32).Lo":                             method_Uint16x32_Lo,
		"(Uint16x32).LookupMod":                      method_Uint16x32_LookupMod,
		"(Uint16x32).Masked":                         method_Uint16x32_Masked,
		"(Uint16x32).Max":                            method_Uint16x32_Max,
		"(Uint16x32).Min":                            method_Uint16x32_Min,
		"(Uint16x32).Mul":                            method_Uint16x32_Mul,
		"(Uint16x32).Not":                            method_Uint16x32_Not,
		"(Uint16x32).NotEqual":                       method_Uint16x32_NotEqual,
		"(Uint16x32).OnesCount":                      method_Uint16x32_OnesCount,
		"(Uint16x32).Or":                             method_Uint16x32_Or,
		"(Uint16x32).ReduceMax":                      method_Uint16x32_ReduceMax,
		"(Uint16x32).ReduceMin":                      method_Uint16x32_ReduceMin,
		"(Uint16x32).ReduceSum":                      method_Uint16x32_ReduceSum,
		"(Uint16x32).ReshapeToUint32s":               method_Uint16x32_ReshapeToUint32s,
		"(Uint16x32).ReshapeToUint64s":               method_Uint16x32_ReshapeToUint64s,
		"(Uint16x32).ReshapeToUint8s":                method_Uint16x32_ReshapeToUint8s,
		"(Uint16x32).RotateAllLeft":                  method_Uint16x32_RotateAllLeft,
		"(Uint16x32).RotateAllRight":                 method_Uint16x32_RotateAllRight,
		"(Uint16x32).SaturateToUint8":                method_Uint16x32_SaturateToUint8,
		"(Uint16x32).SetHi":                          method_Uint16x32_SetHi,
		"(Uint16x32).SetLo":                          method_Uint16x32_SetLo,
		"(Uint16x32).ShiftAllLeft":                   method_Uint16x32_ShiftAllLeft,
		"(Uint16x32).ShiftAllRight":                  method_Uint16x32_ShiftAllRight,
		"(Uint16x32).ShiftLeft":                      method_Uint16x32_ShiftLeft,
		"(Uint16x32).ShiftRight":                     method_Uint16x32_ShiftRight,
		"(Uint16x32).Store":                          method_Uint16x32_Store,
		"(Uint16x32).StoreArray":                     method_Uint16x32_StoreArray,
		"(Uint16x32).StoreArrayMasked":               method_Uint16x32_StoreArrayMasked,
		"(Uint16x32).StorePart":                      method_Uint16x32_StorePart,
		"(Uint16x32).String":                         method_Uint16x32_String,
		"(Uint16x32).Sub":                            method_Uint16x32_Sub,
		"(Uint16x32).SubSaturated":                   method_Uint16x32_SubSaturated,
		"(Uint16x32).TruncToUint8":                   method_Uint16x32_TruncToUint8,
		"(Uint16x32).Xor":                            method_Uint16x32_Xor,
		"(Uint16x8).Add":                             method_Uint16x8_Add,
		"(Uint16x8).AddSaturated":                    method_Uint16x8_AddSaturated,
		"(Uint16x8).And":                             method_Uint16x8_And,
		"(Uint16x8).AndNot":                          method_Uint16x8_AndNot,
		"(Uint16x8).Average":                         method_Uint16x8_Average,
		"(Uint16x8).BitsToInt16":                     method_Uint16x8_BitsToInt16,
		"(Uint16x8).Compress":                        method_Uint16x8_Compress,
		"(Uint16x8).ConcatAddPairs":                  method_Uint16x8_ConcatAddPairs,
		"(Uint16x8).ConcatEven":                      method_Uint16x8_ConcatEven,
		"(Uint16x8).ConcatLookupMod":                 method_Uint16x8_ConcatLookupMod,
		"(Uint16x8).ConcatOdd":                       method_Uint16x8_ConcatOdd,
		"(Uint16x8).ConcatSubPairs":                  method_Uint16x8_ConcatSubPairs,
		"(Uint16x8).ConvertToInt16":                  method_Uint16x8_ConvertToInt16,
		"(Uint16x8).Elem":                            method_Uint16x8_Elem,
		"(Uint16x8).Enlarge":                         method_Uint16x8_Enlarge,
		"(Uint16x8).Equal":                           method_Uint16x8_Equal,
		"(Uint16x8).Expand":                          method_Uint16x8_Expand,
		"(Uint16x8).ExtendToUint32":                  method_Uint16x8_ExtendToUint32,
		"(Uint16x8).ExtendToUint64":                  method_Uint16x8_ExtendToUint64,
		"(Uint16x8).Greater":                         method_Uint16x8_Greater,
		"(Uint16x8).GreaterEqual":                    method_Uint16x8_GreaterEqual,
		"(Uint16x8).HiToLo":                          method_Uint16x8_HiToLo,
		"(Uint16x8).IfElse":                          method_Uint16x8_IfElse,
		"(Uint16x8).InterleaveHi":                    method_Uint16x8_InterleaveHi,
		"(Uint16x8).InterleaveLo":                    method_Uint16x8_InterleaveLo,
		"(Uint16x8).IsZero":                          method_Uint16x8_IsZero,
		"(Uint16x8).Len":                             method_Uint16x8_Len,
		"(Uint16x8).Less":                            method_Uint16x8_Less,
		"(Uint16x8).LessEqual":                       method_Uint16x8_LessEqual,
		"(Uint16x8).LookupMod":                       method_Uint16x8_LookupMod,
		"(Uint16x8).Masked":                          method_Uint16x8_Masked,
		"(Uint16x8).Max":                             method_Uint16x8_Max,
		"(Uint16x8).Min":                             method_Uint16x8_Min,
		"(Uint16x8).Mul":                             method_Uint16x8_Mul,
		"(Uint16x8).Not":                             method_Uint16x8_Not,
		"(Uint16x8).NotEqual":                        method_Uint16x8_NotEqual,
		"(Uint16x8).OnesCount":                       method_Uint16x8_OnesCount,
		"(Uint16x8).Or":                              method_Uint16x8_Or,
		"(Uint16x8).ReduceMax":                       method_Uint16x8_ReduceMax,
		"(Uint16x8).ReduceMin":                       method_Uint16x8_ReduceMin,
		"(Uint16x8).ReduceSum":                       method_Uint16x8_ReduceSum,
		"(Uint16x8).ReshapeToUint32s":                method_Uint16x8_ReshapeToUint32s,
		"(Uint16x8).ReshapeToUint64s":                method_Uint16x8_ReshapeToUint64s,
		"(Uint16x8).ReshapeToUint8s":                 method_Uint16x8_ReshapeToUint8s,
		"(Uint16x8).RotateAllLeft":                   method_Uint16x8_RotateAllLeft,
		"(Uint16x8).RotateAllRight":                  method_Uint16x8_RotateAllRight,
		"(Uint16x8).SaturateToUint8":                 method_Uint16x8_SaturateToUint8,
		"(Uint16x8).SetElem":                         method_Uint16x8_SetElem,
		"(Uint16x8).ShiftAllLeft":                    method_Uint16x8_ShiftAllLeft,
		"(Uint16x8).ShiftAllRight":                   method_Uint16x8_ShiftAllRight,
		"(Uint16x8).ShiftLeft":                       method_Uint16x8_ShiftLeft,
		"(Uint16x8).ShiftRight":                      method_Uint16x8_ShiftRight,
		"(Uint16x8).Store":                           method_Uint16x8_Store,
		"(Uint16x8).StoreArray":                      method_Uint16x8_StoreArray,
		"(Uint16x8).StorePart":                       method_Uint16x8_StorePart,
		"(Uint16x8).String":                          method_Uint16x8_String,
		"(Uint16x8).Sub":                             method_Uint16x8_Sub,
		"(Uint16x8).SubSaturated":                    method_Uint16x8_SubSaturated,
		"(Uint16x8).TruncToUint8":                    method_Uint16x8_TruncToUint8,
		"(Uint16x8).Xor":                             method_Uint16x8_Xor,
		"(Uint32x16).Add":                            method_Uint32x16_Add,
		"(Uint32x16).And":                            method_Uint32x16_And,
		"(Uint32x16).AndNot":                         method_Uint32x16_AndNot,
		"(Uint32x16).BitsToFloat32":                  method_Uint32x16_BitsToFloat32,
		"(Uint32x16).BitsToInt32":                    method_Uint32x16_BitsToInt32,
		"(Uint32x16).Compress":                       method_Uint32x16_Compress,
		"(Uint32x16).ConcatEven":                     method_Uint32x16_ConcatEven,
		"(Uint32x16).ConcatLookupMod":                method_Uint32x16_ConcatLookupMod,
		"(Uint32x16).ConcatOdd":                      method_Uint32x16_ConcatOdd,
		"(Uint32x16).ConvertToFloat32":               method_Uint32x16_ConvertToFloat32,
		"(Uint32x16).ConvertToFloat64":               method_Uint32x16_ConvertToFloat64,
		"(Uint32x16).ConvertToInt32":                 method_Uint32x16_ConvertToInt32,
		"(Uint32x16).Equal":                          method_Uint32x16_Equal,
		"(Uint32x16).Expand":                         method_Uint32x16_Expand,
		"(Uint32x16).ExtendToUint64":                 method_Uint32x16_ExtendToUint64,
		"(Uint32x16).Greater":                        method_Uint32x16_Greater,
		"(Uint32x16).GreaterEqual":                   method_Uint32x16_GreaterEqual,
		"(Uint32x16).Hi":                             method_Uint32x16_Hi,
		"(Uint32x16).HiToLo":                         method_Uint32x16_HiToLo,
		"(Uint32x16).IfElse":                         method_Uint32x16_IfElse,
		"(Uint32x16).InterleaveHi":                   method_Uint32x16_InterleaveHi,
		"(Uint32x16).InterleaveLo":                   method_Uint32x16_InterleaveLo,
		"(Uint32x16).LeadingZeros":                   method_Uint32x16_LeadingZeros,
		"(Uint32x16).Len":                            method_Uint32x16_Len,
		"(Uint32x16).Less":                           method_Uint32x16_Less,
		"(Uint32x16).LessEqual":                      method_Uint32x16_LessEqual,
		"(Uint32x16).Lo":                             method_Uint32x16_Lo,
		"(Uint32x16).LookupMod":                      method_Uint32x16_LookupMod,
		"(Uint32x16).Masked":                         method_Uint32x16_Masked,
		"(Uint32x16).Max":                            method_Uint32x16_Max,
		"(Uint32x16).Min":                            method_Uint32x16_Min,
		"(Uint32x16).Mul":                            method_Uint32x16_Mul,
		"(Uint32x16).Not":                            method_Uint32x16_Not,
		"(Uint32x16).NotEqual":                       method_Uint32x16_NotEqual,
		"(Uint32x16).OnesCount":                      method_Uint32x16_OnesCount,
		"(Uint32x16).Or":                             method_Uint32x16_Or,
		"(Uint32x16).ReduceMax":                      method_Uint32x16_ReduceMax,
		"(Uint32x16).ReduceMin":                      method_Uint32x16_ReduceMin,
		"(Uint32x16).ReduceSum":                      method_Uint32x16_ReduceSum,
		"(Uint32x16).ReshapeToUint16s":               method_Uint32x16_ReshapeToUint16s,
		"(Uint32x16).ReshapeToUint64s":               method_Uint32x16_ReshapeToUint64s,
		"(Uint32x16).ReshapeToUint8s":                method_Uint32x16_ReshapeToUint8s,
		"(Uint32x16).RotateAllLeft":                  method_Uint32x16_RotateAllLeft,
		"(Uint32x16).RotateAllRight":                 method_Uint32x16_RotateAllRight,
		"(Uint32x16).RotateLeft":                     method_Uint32x16_RotateLeft,
		"(Uint32x16).RotateRight":                    method_Uint32x16_RotateRight,
		"(Uint32x16).SaturateToUint16":               method_Uint32x16_SaturateToUint16,
		"(Uint32x16).SaturateToUint8":                method_Uint32x16_SaturateToUint8,
		"(Uint32x16).SetHi":                          method_Uint32x16_SetHi,
		"(Uint32x16).SetLo":                          method_Uint32x16_SetLo,
		"(Uint32x16).ShiftAllLeft":                   method_Uint32x16_ShiftAllLeft,
		"(Uint32x16).ShiftAllRight":                  method_Uint32x16_ShiftAllRight,
		"(Uint32x16).ShiftLeft":                      method_Uint32x16_ShiftLeft,
		"(Uint32x16).ShiftRight":                     method_Uint32x16_ShiftRight,
		"(Uint32x16).Store":                          method_Uint32x16_Store,
		"(Uint32x16).StoreArray":                     method_Uint32x16_StoreArray,
		"(Uint32x16).StoreArrayMasked":               method_Uint32x16_StoreArrayMasked,
		"(Uint32x16).StorePart":                      method_Uint32x16_StorePart,
		"(Uint32x16).String":                         method_Uint32x16_String,
		"(Uint32x16).Sub":                            method_Uint32x16_Sub,
		"(Uint32x16).TruncToUint16":                  method_Uint32x16_TruncToUint16,
		"(Uint32x16).TruncToUint8":                   method_Uint32x16_TruncToUint8,
		"(Uint32x16).Xor":                            method_Uint32x16_Xor,
		"(Uint32x4).Add":                             method_Uint32x4_Add,
		"(Uint32x4).And":                             method_Uint32x4_And,
		"(Uint32x4).AndNot":                          method_Uint32x4_AndNot,
		"(Uint32x4).BitsToFloat32":                   method_Uint32x4_BitsToFloat32,
		"(Uint32x4).BitsToInt32":                     method_Uint32x4_BitsToInt32,
		"(Uint32x4).Compress":                        method_Uint32x4_Compress,
		"(Uint32x4).ConcatAddPairs":                  method_Uint32x4_ConcatAddPairs,
		"(Uint32x4).ConcatEven":                      method_Uint32x4_ConcatEven,
		"(Uint32x4).ConcatLookupMod":                 method_Uint32x4_ConcatLookupMod,
		"(Uint32x4).ConcatOdd":                       method_Uint32x4_ConcatOdd,
		"(Uint32x4).ConcatSubPairs":                  method_Uint32x4_ConcatSubPairs,
		"(Uint32x4).ConvertToFloat32":                method_Uint32x4_ConvertToFloat32,
		"(Uint32x4).ConvertToFloat64":                method_Uint32x4_ConvertToFloat64,
		"(Uint32x4).ConvertToInt32":                  method_Uint32x4_ConvertToInt32,
		"(Uint32x4).Elem":                            method_Uint32x4_Elem,
		"(Uint32x4).Enlarge":                         method_Uint32x4_Enlarge,
		"(Uint32x4).Equal":                           method_Uint32x4_Equal,
		"(Uint32x4).Expand":                          method_Uint32x4_Expand,
		"(Uint32x4).ExtendToUint64":                  method_Uint32x4_ExtendToUint64,
		"(Uint32x4).Greater":                         method_Uint32x4_Greater,
		"(Uint32x4).GreaterEqual":                    method_Uint32x4_GreaterEqual,
		"(Uint32x4).HiToLo":                          method_Uint32x4_HiToLo,
		"(Uint32x4).IfElse":                          method_Uint32x4_IfElse,
		"(Uint32x4).InterleaveHi":                    method_Uint32x4_InterleaveHi,
		"(Uint32x4).InterleaveLo":                    method_Uint32x4_InterleaveLo,
		"(Uint32x4).IsZero":                          method_Uint32x4_IsZero,
		"(Uint32x4).LeadingZeros":                    method_Uint32x4_LeadingZeros,
		"(Uint32x4).Len":                             method_Uint32x4_Len,
		"(Uint32x4).Less":                            method_Uint32x4_Less,
		"(Uint32x4).LessEqual":                       method_Uint32x4_LessEqual,
		"(Uint32x4).Masked":                          method_Uint32x4_Masked,
		"(Uint32x4).Max":                             method_Uint32x4_Max,
		"(Uint32x4).Min":                             method_Uint32x4_Min,
		"(Uint32x4).Mul":                             method_Uint32x4_Mul,
		"(Uint32x4).Not":                             method_Uint32x4_Not,
		"(Uint32x4).NotEqual":                        method_Uint32x4_NotEqual,
		"(Uint32x4).OnesCount":                       method_Uint32x4_OnesCount,
		"(Uint32x4).Or":                              method_Uint32x4_Or,
		"(Uint32x4).ReduceMax":                       method_Uint32x4_ReduceMax,
		"(Uint32x4).ReduceMin":                       method_Uint32x4_ReduceMin,
		"(Uint32x4).ReduceSum":                       method_Uint32x4_ReduceSum,
		"(Uint32x4).ReshapeToUint16s":                method_Uint32x4_ReshapeToUint16s,
		"(Uint32x4).ReshapeToUint64s":                method_Uint32x4_ReshapeToUint64s,
		"(Uint32x4).ReshapeToUint8s":                 method_Uint32x4_ReshapeToUint8s,
		"(Uint32x4).RotateAllLeft":                   method_Uint32x4_RotateAllLeft,
		"(Uint32x4).RotateAllRight":                  method_Uint32x4_RotateAllRight,
		"(Uint32x4).RotateLeft":                      method_Uint32x4_RotateLeft,
		"(Uint32x4).RotateRight":                     method_Uint32x4_RotateRight,
		"(Uint32x4).SaturateToUint16":                method_Uint32x4_SaturateToUint16,
		"(Uint32x4).SaturateToUint8":                 method_Uint32x4_SaturateToUint8,
		"(Uint32x4).SetElem":                         method_Uint32x4_SetElem,
		"(Uint32x4).ShiftAllLeft":                    method_Uint32x4_ShiftAllLeft,
		"(Uint32x4).ShiftAllRight":                   method_Uint32x4_ShiftAllRight,
		"(Uint32x4).ShiftLeft":                       method_Uint32x4_ShiftLeft,
		"(Uint32x4).ShiftRight":                      method_Uint32x4_ShiftRight,
		"(Uint32x4).Store":                           method_Uint32x4_Store,
		"(Uint32x4).StoreArray":                      method_Uint32x4_StoreArray,
		"(Uint32x4).StoreArrayMasked":                method_Uint32x4_StoreArrayMasked,
		"(Uint32x4).StorePart":                       method_Uint32x4_StorePart,
		"(Uint32x4).String":                          method_Uint32x4_String,
		"(Uint32x4).Sub":                             method_Uint32x4_Sub,
		"(Uint32x4).TruncToUint16":                   method_Uint32x4_TruncToUint16,
		"(Uint32x4).TruncToUint8":                    method_Uint32x4_TruncToUint8,
		"(Uint32x4).Xor":                             method_Uint32x4_Xor,
		"(Uint32x8).Add":                             method_Uint32x8_Add,
		"(Uint32x8).And":                             method_Uint32x8_And,
		"(Uint32x8).AndNot":                          method_Uint32x8_AndNot,
		"(Uint32x8).BitsToFloat32":                   method_Uint32x8_BitsToFloat32,
		"(Uint32x8).BitsToInt32":                     method_Uint32x8_BitsToInt32,
		"(Uint32x8).Compress":                        method_Uint32x8_Compress,
		"(Uint32x8).ConcatAddPairsGrouped":           method_Uint32x8_ConcatAddPairsGrouped,
		"(Uint32x8).ConcatEven":                      method_Uint32x8_ConcatEven,
		"(Uint32x8).ConcatLookupMod":                 method_Uint32x8_ConcatLookupMod,
		"(Uint32x8).ConcatOdd":                       method_Uint32x8_ConcatOdd,
		"(Uint32x8).ConcatSubPairsGrouped":           method_Uint32x8_ConcatSubPairsGrouped,
		"(Uint32x8).ConvertToFloat32":                method_Uint32x8_ConvertToFloat32,
		"(Uint32x8).ConvertToFloat64":                method_Uint32x8_ConvertToFloat64,
		"(Uint32x8).ConvertToInt32":                  method_Uint32x8_ConvertToInt32,
		"(Uint32x8).Enlarge":                         method_Uint32x8_Enlarge,
		"(Uint32x8).Equal":                           method_Uint32x8_Equal,
		"(Uint32x8).Expand":                          method_Uint32x8_Expand,
		"(Uint32x8).ExtendToUint64":                  method_Uint32x8_ExtendToUint64,
		"(Uint32x8).Greater":                         method_Uint32x8_Greater,
		"(Uint32x8).GreaterEqual":                    method_Uint32x8_GreaterEqual,
		"(Uint32x8).Hi":                              method_Uint32x8_Hi,
		"(Uint32x8).HiToLo":                          method_Uint32x8_HiToLo,
		"(Uint32x8).IfElse":                          method_Uint32x8_IfElse,
		"(Uint32x8).InterleaveHi":                    method_Uint32x8_InterleaveHi,
		"(Uint32x8).InterleaveLo":                    method_Uint32x8_InterleaveLo,
		"(Uint32x8).IsZero":                          method_Uint32x8_IsZero,
		"(Uint32x8).LeadingZeros":                    method_Uint32x8_LeadingZeros,
		"(Uint32x8).Len":                             method_Uint32x8_Len,
		"(Uint32x8).Less":                            method_Uint32x8_Less,
		"(Uint32x8).LessEqual":                       method_Uint32x8_LessEqual,
		"(Uint32x8).Lo":                              method_Uint32x8_Lo,
		"(Uint32x8).LookupMod":                       method_Uint32x8_LookupMod,
		"(Uint32x8).Masked":                          method_Uint32x8_Masked,
		"(Uint32x8).Max":                             method_Uint32x8_Max,
		"(Uint32x8).Min":                             method_Uint32x8_Min,
		"(Uint32x8).Mul":                             method_Uint32x8_Mul,
		"(Uint32x8).Not":                             method_Uint32x8_Not,
		"(Uint32x8).NotEqual":                        method_Uint32x8_NotEqual,
		"(Uint32x8).OnesCount":                       method_Uint32x8_OnesCount,
		"(Uint32x8).Or":                              method_Uint32x8_Or,
		"(Uint32x8).ReduceMax":                       method_Uint32x8_ReduceMax,
		"(Uint32x8).ReduceMin":                       method_Uint32x8_ReduceMin,
		"(Uint32x8).ReduceSum":                       method_Uint32x8_ReduceSum,
		"(Uint32x8).ReshapeToUint16s":                method_Uint32x8_ReshapeToUint16s,
		"(Uint32x8).ReshapeToUint64s":                method_Uint32x8_ReshapeToUint64s,
		"(Uint32x8).ReshapeToUint8s":                 method_Uint32x8_ReshapeToUint8s,
		"(Uint32x8).RotateAllLeft":                   method_Uint32x8_RotateAllLeft,
		"(Uint32x8).RotateAllRight":                  method_Uint32x8_RotateAllRight,
		"(Uint32x8).RotateLeft":                      method_Uint32x8_RotateLeft,
		"(Uint32x8).RotateRight":                     method_Uint32x8_RotateRight,
		"(Uint32x8).SaturateToUint16":                method_Uint32x8_SaturateToUint16,
		"(Uint32x8).SaturateToUint8":                 method_Uint32x8_SaturateToUint8,
		"(Uint32x8).SetHi":                           method_Uint32x8_SetHi,
		"(Uint32x8).SetLo":                           method_Uint32x8_SetLo,
		"(Uint32x8).ShiftAllLeft":                    method_Uint32x8_ShiftAllLeft,
		"(Uint32x8).ShiftAllRight":                   method_Uint32x8_ShiftAllRight,
		"(Uint32x8).ShiftLeft":                       method_Uint32x8_ShiftLeft,
		"(Uint32x8).ShiftRight":                      method_Uint32x8_ShiftRight,
		"(Uint32x8).Store":                           method_Uint32x8_Store,
		"(Uint32x8).StoreArray":                      method_Uint32x8_StoreArray,
		"(Uint32x8).StoreArrayMasked":                method_Uint32x8_StoreArrayMasked,
		"(Uint32x8).StorePart":                       method_Uint32x8_StorePart,
		"(Uint32x8).String":                          method_Uint32x8_String,
		"(Uint32x8).Sub":                             method_Uint32x8_Sub,
		"(Uint32x8).TruncToUint16":                   method_Uint32x8_TruncToUint16,
		"(Uint32x8).TruncToUint8":                    method_Uint32x8_TruncToUint8,
		"(Uint32x8).Xor":                             method_Uint32x8_Xor,
		"(Uint64x2).Add":                             method_Uint64x2_Add,
		"(Uint64x2).And":                             method_Uint64x2_And,
		"(Uint64x2).AndNot":                          method_Uint64x2_AndNot,
		"(Uint64x2).BitsToFloat64":                   method_Uint64x2_BitsToFloat64,
		"(Uint64x2).BitsToInt64":                     method_Uint64x2_BitsToInt64,
		"(Uint64x2).CarrylessMulEven":                method_Uint64x2_CarrylessMulEven,
		"(Uint64x2).CarrylessMulEvenOdd":             method_Uint64x2_CarrylessMulEvenOdd,
		"(Uint64x2).CarrylessMulOdd":                 method_Uint64x2_CarrylessMulOdd,
		"(Uint64x2).CarrylessMulOddEven":             method_Uint64x2_CarrylessMulOddEven,
		"(Uint64x2).Compress":                        method_Uint64x2_Compress,
		"(Uint64x2).ConcatEven":                      method_Uint64x2_ConcatEven,
		"(Uint64x2).ConcatLookupMod":                 method_Uint64x2_ConcatLookupMod,
		"(Uint64x2).ConcatOdd":                       method_Uint64x2_ConcatOdd,
		"(Uint64x2).ConvertToFloat32":                method_Uint64x2_ConvertToFloat32,
		"(Uint64x2).ConvertToFloat64":                method_Uint64x2_ConvertToFloat64,
		"(Uint64x2).ConvertToInt64":                  method_Uint64x2_ConvertToInt64,
		"(Uint64x2).Elem":                            method_Uint64x2_Elem,
		"(Uint64x2).Enlarge":                         method_Uint64x2_Enlarge,
		"(Uint64x2).Equal":                           method_Uint64x2_Equal,
		"(Uint64x2).Expand":                          method_Uint64x2_Expand,
		"(Uint64x2).Greater":                         method_Uint64x2_Greater,
		"(Uint64x2).GreaterEqual":                    method_Uint64x2_GreaterEqual,
		"(Uint64x2).HiToLo":                          method_Uint64x2_HiToLo,
		"(Uint64x2).IfElse":                          method_Uint64x2_IfElse,
		"(Uint64x2).InterleaveHi":                    method_Uint64x2_InterleaveHi,
		"(Uint64x2).InterleaveLo":                    method_Uint64x2_InterleaveLo,
		"(Uint64x2).IsZero":                          method_Uint64x2_IsZero,
		"(Uint64x2).LeadingZeros":                    method_Uint64x2_LeadingZeros,
		"(Uint64x2).Len":                             method_Uint64x2_Len,
		"(Uint64x2).Less":                            method_Uint64x2_Less,
		"(Uint64x2).LessEqual":                       method_Uint64x2_LessEqual,
		"(Uint64x2).Masked":                          method_Uint64x2_Masked,
		"(Uint64x2).Max":                             method_Uint64x2_Max,
		"(Uint64x2).Min":                             method_Uint64x2_Min,
		"(Uint64x2).Mul":                             method_Uint64x2_Mul,
		"(Uint64x2).Not":                             method_Uint64x2_Not,
		"(Uint64x2).NotEqual":                        method_Uint64x2_NotEqual,
		"(Uint64x2).OnesCount":                       method_Uint64x2_OnesCount,
		"(Uint64x2).Or":                              method_Uint64x2_Or,
		"(Uint64x2).ReduceMax":                       method_Uint64x2_ReduceMax,
		"(Uint64x2).ReduceMin":                       method_Uint64x2_ReduceMin,
		"(Uint64x2).ReshapeToUint16s":                method_Uint64x2_ReshapeToUint16s,
		"(Uint64x2).ReshapeToUint32s":                method_Uint64x2_ReshapeToUint32s,
		"(Uint64x2).ReshapeToUint8s":                 method_Uint64x2_ReshapeToUint8s,
		"(Uint64x2).RotateAllLeft":                   method_Uint64x2_RotateAllLeft,
		"(Uint64x2).RotateAllRight":                  method_Uint64x2_RotateAllRight,
		"(Uint64x2).RotateLeft":                      method_Uint64x2_RotateLeft,
		"(Uint64x2).RotateRight":                     method_Uint64x2_RotateRight,
		"(Uint64x2).SaturateToUint16":                method_Uint64x2_SaturateToUint16,
		"(Uint64x2).SaturateToUint32":                method_Uint64x2_SaturateToUint32,
		"(Uint64x2).SaturateToUint8":                 method_Uint64x2_SaturateToUint8,
		"(Uint64x2).SetElem":                         method_Uint64x2_SetElem,
		"(Uint64x2).ShiftAllLeft":                    method_Uint64x2_ShiftAllLeft,
		"(Uint64x2).ShiftAllRight":                   method_Uint64x2_ShiftAllRight,
		"(Uint64x2).ShiftLeft":                       method_Uint64x2_ShiftLeft,
		"(Uint64x2).ShiftRight":                      method_Uint64x2_ShiftRight,
		"(Uint64x2).Store":                           method_Uint64x2_Store,
		"(Uint64x2).StoreArray":                      method_Uint64x2_StoreArray,
		"(Uint64x2).StoreArrayMasked":                method_Uint64x2_StoreArrayMasked,
		"(Uint64x2).StorePart":                       method_Uint64x2_StorePart,
		"(Uint64x2).String":                          method_Uint64x2_String,
		"(Uint64x2).Sub":                             method_Uint64x2_Sub,
		"(Uint64x2).TruncToUint16":                   method_Uint64x2_TruncToUint16,
		"(Uint64x2).TruncToUint32":                   method_Uint64x2_TruncToUint32,
		"(Uint64x2).TruncToUint8":                    method_Uint64x2_TruncToUint8,
		"(Uint64x2).Xor":                             method_Uint64x2_Xor,
		"(Uint64x4).Add":                             method_Uint64x4_Add,
		"(Uint64x4).And":                             method_Uint64x4_And,
		"(Uint64x4).AndNot":                          method_Uint64x4_AndNot,
		"(Uint64x4).BitsToFloat64":                   method_Uint64x4_BitsToFloat64,
		"(Uint64x4).BitsToInt64":                     method_Uint64x4_BitsToInt64,
		"(Uint64x4).CarrylessMulEven":                method_Uint64x4_CarrylessMulEven,
		"(Uint64x4).CarrylessMulEvenOdd":             method_Uint64x4_CarrylessMulEvenOdd,
		"(Uint64x4).CarrylessMulOdd":                 method_Uint64x4_CarrylessMulOdd,
		"(Uint64x4).CarrylessMulOddEven":             method_Uint64x4_CarrylessMulOddEven,
		"(Uint64x4).Compress":                        method_Uint64x4_Compress,
		"(Uint64x4).ConcatEven":                      method_Uint64x4_ConcatEven,
		"(Uint64x4).ConcatLookupMod":                 method_Uint64x4_ConcatLookupMod,
		"(Uint64x4).ConcatOdd":                       method_Uint64x4_ConcatOdd,
		"(Uint64x4).ConvertToFloat32":                method_Uint64x4_ConvertToFloat32,
		"(Uint64x4).ConvertToFloat64":                method_Uint64x4_ConvertToFloat64,
		"(Uint64x4).ConvertToInt64":                  method_Uint64x4_ConvertToInt64,
		"(Uint64x4).Enlarge":                         method_Uint64x4_Enlarge,
		"(Uint64x4).Equal":                           method_Uint64x4_Equal,
		"(Uint64x4).Expand":                          method_Uint64x4_Expand,
		"(Uint64x4).Greater":                         method_Uint64x4_Greater,
		"(Uint64x4).GreaterEqual":                    method_Uint64x4_GreaterEqual,
		"(Uint64x4).Hi":                              method_Uint64x4_Hi,
		"(Uint64x4).HiToLo":                          method_Uint64x4_HiToLo,
		"(Uint64x4).IfElse":                          method_Uint64x4_IfElse,
		"(Uint64x4).InterleaveHi":                    method_Uint64x4_InterleaveHi,
		"(Uint64x4).InterleaveLo":                    method_Uint64x4_InterleaveLo,
		"(Uint64x4).IsZero":                          method_Uint64x4_IsZero,
		"(Uint64x4).LeadingZeros":                    method_Uint64x4_LeadingZeros,
		"(Uint64x4).Len":                             method_Uint64x4_Len,
		"(Uint64x4).Less":                            method_Uint64x4_Less,
		"(Uint64x4).LessEqual":                       method_Uint64x4_LessEqual,
		"(Uint64x4).Lo":                              method_Uint64x4_Lo,
		"(Uint64x4).LookupMod":                       method_Uint64x4_LookupMod,
		"(Uint64x4).Masked":                          method_Uint64x4_Masked,
		"(Uint64x4).Max":                             method_Uint64x4_Max,
		"(Uint64x4).Min":                             method_Uint64x4_Min,
		"(Uint64x4).Mul":                             method_Uint64x4_Mul,
		"(Uint64x4).Not":                             method_Uint64x4_Not,
		"(Uint64x4).NotEqual":                        method_Uint64x4_NotEqual,
		"(Uint64x4).OnesCount":                       method_Uint64x4_OnesCount,
		"(Uint64x4).Or":                              method_Uint64x4_Or,
		"(Uint64x4).ReduceMax":                       method_Uint64x4_ReduceMax,
		"(Uint64x4).ReduceMin":                       method_Uint64x4_ReduceMin,
		"(Uint64x4).ReshapeToUint16s":                method_Uint64x4_ReshapeToUint16s,
		"(Uint64x4).ReshapeToUint32s":                method_Uint64x4_ReshapeToUint32s,
		"(Uint64x4).ReshapeToUint8s":                 method_Uint64x4_ReshapeToUint8s,
		"(Uint64x4).RotateAllLeft":                   method_Uint64x4_RotateAllLeft,
		"(Uint64x4).RotateAllRight":                  method_Uint64x4_RotateAllRight,
		"(Uint64x4).RotateLeft":                      method_Uint64x4_RotateLeft,
		"(Uint64x4).RotateRight":                     method_Uint64x4_RotateRight,
		"(Uint64x4).SaturateToUint16":                method_Uint64x4_SaturateToUint16,
		"(Uint64x4).SaturateToUint32":                method_Uint64x4_SaturateToUint32,
		"(Uint64x4).SaturateToUint8":                 method_Uint64x4_SaturateToUint8,
		"(Uint64x4).SetHi":                           method_Uint64x4_SetHi,
		"(Uint64x4).SetLo":                           method_Uint64x4_SetLo,
		"(Uint64x4).ShiftAllLeft":                    method_Uint64x4_ShiftAllLeft,
		"(Uint64x4).ShiftAllRight":                   method_Uint64x4_ShiftAllRight,
		"(Uint64x4).ShiftLeft":                       method_Uint64x4_ShiftLeft,
		"(Uint64x4).ShiftRight":                      method_Uint64x4_ShiftRight,
		"(Uint64x4).Store":                           method_Uint64x4_Store,
		"(Uint64x4).StoreArray":                      method_Uint64x4_StoreArray,
		"(Uint64x4).StoreArrayMasked":                method_Uint64x4_StoreArrayMasked,
		"(Uint64x4).StorePart":                       method_Uint64x4_StorePart,
		"(Uint64x4).String":                          method_Uint64x4_String,
		"(Uint64x4).Sub":                             method_Uint64x4_Sub,
		"(Uint64x4).TruncToUint16":                   method_Uint64x4_TruncToUint16,
		"(Uint64x4).TruncToUint32":                   method_Uint64x4_TruncToUint32,
		"(Uint64x4).TruncToUint8":                    method_Uint64x4_TruncToUint8,
		"(Uint64x4).Xor":                             method_Uint64x4_Xor,
		"(Uint64x8).Add":                             method_Uint64x8_Add,
		"(Uint64x8).And":                             method_Uint64x8_And,
		"(Uint64x8).AndNot":                          method_Uint64x8_AndNot,
		"(Uint64x8).BitsToFloat64":                   method_Uint64x8_BitsToFloat64,
		"(Uint64x8).BitsToInt64":                     method_Uint64x8_BitsToInt64,
		"(Uint64x8).CarrylessMulEven":                method_Uint64x8_CarrylessMulEven,
		"(Uint64x8).CarrylessMulEvenOdd":             method_Uint64x8_CarrylessMulEvenOdd,
		"(Uint64x8).CarrylessMulOdd":                 method_Uint64x8_CarrylessMulOdd,
		"(Uint64x8).CarrylessMulOddEven":             method_Uint64x8_CarrylessMulOddEven,
		"(Uint64x8).Compress":                        method_Uint64x8_Compress,
		"(Uint64x8).ConcatEven":                      method_Uint64x8_ConcatEven,
		"(Uint64x8).ConcatLookupMod":                 method_Uint64x8_ConcatLookupMod,
		"(Uint64x8).ConcatOdd":                       method_Uint64x8_ConcatOdd,
		"(Uint64x8).ConvertToFloat32":                method_Uint64x8_ConvertToFloat32,
		"(Uint64x8).ConvertToFloat64":                method_Uint64x8_ConvertToFloat64,
		"(Uint64x8).ConvertToInt64":                  method_Uint64x8_ConvertToInt64,
		"(Uint64x8).Equal":                           method_Uint64x8_Equal,
		"(Uint64x8).Expand":                          method_Uint64x8_Expand,
		"(Uint64x8).Greater":                         method_Uint64x8_Greater,
		"(Uint64x8).GreaterEqual":                    method_Uint64x8_GreaterEqual,
		"(Uint64x8).Hi":                              method_Uint64x8_Hi,
		"(Uint64x8).HiToLo":                          method_Uint64x8_HiToLo,
		"(Uint64x8).IfElse":                          method_Uint64x8_IfElse,
		"(Uint64x8).InterleaveHi":                    method_Uint64x8_InterleaveHi,
		"(Uint64x8).InterleaveLo":                    method_Uint64x8_InterleaveLo,
		"(Uint64x8).LeadingZeros":                    method_Uint64x8_LeadingZeros,
		"(Uint64x8).Len":                             method_Uint64x8_Len,
		"(Uint64x8).Less":                            method_Uint64x8_Less,
		"(Uint64x8).LessEqual":                       method_Uint64x8_LessEqual,
		"(Uint64x8).Lo":                              method_Uint64x8_Lo,
		"(Uint64x8).LookupMod":                       method_Uint64x8_LookupMod,
		"(Uint64x8).Masked":                          method_Uint64x8_Masked,
		"(Uint64x8).Max":                             method_Uint64x8_Max,
		"(Uint64x8).Min":                             method_Uint64x8_Min,
		"(Uint64x8).Mul":                             method_Uint64x8_Mul,
		"(Uint64x8).Not":                             method_Uint64x8_Not,
		"(Uint64x8).NotEqual":                        method_Uint64x8_NotEqual,
		"(Uint64x8).OnesCount":                       method_Uint64x8_OnesCount,
		"(Uint64x8).Or":                              method_Uint64x8_Or,
		"(Uint64x8).ReduceMax":                       method_Uint64x8_ReduceMax,
		"(Uint64x8).ReduceMin":                       method_Uint64x8_ReduceMin,
		"(Uint64x8).ReshapeToUint16s":                method_Uint64x8_ReshapeToUint16s,
		"(Uint64x8).ReshapeToUint32s":                method_Uint64x8_ReshapeToUint32s,
		"(Uint64x8).ReshapeToUint8s":                 method_Uint64x8_ReshapeToUint8s,
		"(Uint64x8).RotateAllLeft":                   method_Uint64x8_RotateAllLeft,
		"(Uint64x8).RotateAllRight":                  method_Uint64x8_RotateAllRight,
		"(Uint64x8).RotateLeft":                      method_Uint64x8_RotateLeft,
		"(Uint64x8).RotateRight":                     method_Uint64x8_RotateRight,
		"(Uint64x8).SaturateToUint16":                method_Uint64x8_SaturateToUint16,
		"(Uint64x8).SaturateToUint32":                method_Uint64x8_SaturateToUint32,
		"(Uint64x8).SaturateToUint8":                 method_Uint64x8_SaturateToUint8,
		"(Uint64x8).SetHi":                           method_Uint64x8_SetHi,
		"(Uint64x8).SetLo":                           method_Uint64x8_SetLo,
		"(Uint64x8).ShiftAllLeft":                    method_Uint64x8_ShiftAllLeft,
		"(Uint64x8).ShiftAllRight":                   method_Uint64x8_ShiftAllRight,
		"(Uint64x8).ShiftLeft":                       method_Uint64x8_ShiftLeft,
		"(Uint64x8).ShiftRight":                      method_Uint64x8_ShiftRight,
		"(Uint64x8).Store":                           method_Uint64x8_Store,
		"(Uint64x8).StoreArray":                      method_Uint64x8_StoreArray,
		"(Uint64x8).StoreArrayMasked":                method_Uint64x8_StoreArrayMasked,
		"(Uint64x8).StorePart":                       method_Uint64x8_StorePart,
		"(Uint64x8).String":                          method_Uint64x8_String,
		"(Uint64x8).Sub":                             method_Uint64x8_Sub,
		"(Uint64x8).TruncToUint16":                   method_Uint64x8_TruncToUint16,
		"(Uint64x8).TruncToUint32":                   method_Uint64x8_TruncToUint32,
		"(Uint64x8).TruncToUint8":                    method_Uint64x8_TruncToUint8,
		"(Uint64x8).Xor":                             method_Uint64x8_Xor,
		"(Uint8x16).Add":                             method_Uint8x16_Add,
		"(Uint8x16).AddSaturated":                    method_Uint8x16_AddSaturated,
		"(Uint8x16).And":                             method_Uint8x16_And,
		"(Uint8x16).AndNot":                          method_Uint8x16_AndNot,
		"(Uint8x16).Average":                         method_Uint8x16_Average,
		"(Uint8x16).BitsToInt8":                      method_Uint8x16_BitsToInt8,
		"(Uint8x16).Compress":                        method_Uint8x16_Compress,
		"(Uint8x16).ConcatEven":                      method_Uint8x16_ConcatEven,
		"(Uint8x16).ConcatLookupMod":                 method_Uint8x16_ConcatLookupMod,
		"(Uint8x16).ConcatOdd":                       method_Uint8x16_ConcatOdd,
		"(Uint8x16).ConcatWindow":                    method_Uint8x16_ConcatWindow,
		"(Uint8x16).ConvertToInt8":                   method_Uint8x16_ConvertToInt8,
		"(Uint8x16).DotProductPairsSaturated":        method_Uint8x16_DotProductPairsSaturated,
		"(Uint8x16).Elem":                            method_Uint8x16_Elem,
		"(Uint8x16).Enlarge":                         method_Uint8x16_Enlarge,
		"(Uint8x16).Equal":                           method_Uint8x16_Equal,
		"(Uint8x16).Expand":                          method_Uint8x16_Expand,
		"(Uint8x16).ExtendToUint16":                  method_Uint8x16_ExtendToUint16,
		"(Uint8x16).ExtendToUint32":                  method_Uint8x16_ExtendToUint32,
		"(Uint8x16).ExtendToUint64":                  method_Uint8x16_ExtendToUint64,
		"(Uint8x16).Greater":                         method_Uint8x16_Greater,
		"(Uint8x16).GreaterEqual":                    method_Uint8x16_GreaterEqual,
		"(Uint8x16).HiToLo":                          method_Uint8x16_HiToLo,
		"(Uint8x16).IfElse":                          method_Uint8x16_IfElse,
		"(Uint8x16).InterleaveHi":                    method_Uint8x16_InterleaveHi,
		"(Uint8x16).InterleaveLo":                    method_Uint8x16_InterleaveLo,
		"(Uint8x16).IsZero":                          method_Uint8x16_IsZero,
		"(Uint8x16).Len":                             method_Uint8x16_Len,
		"(Uint8x16).Less":                            method_Uint8x16_Less,
		"(Uint8x16).LessEqual":                       method_Uint8x16_LessEqual,
		"(Uint8x16).LookupMod":                       method_Uint8x16_LookupMod,
		"(Uint8x16).LookupModOrZero":                 method_Uint8x16_LookupModOrZero,
		"(Uint8x16).LookupOrZero":                    method_Uint8x16_LookupOrZero,
		"(Uint8x16).Masked":                          method_Uint8x16_Masked,
		"(Uint8x16).Max":                             method_Uint8x16_Max,
		"(Uint8x16).Min":                             method_Uint8x16_Min,
		"(Uint8x16).Mul":                             method_Uint8x16_Mul,
		"(Uint8x16).Not":                             method_Uint8x16_Not,
		"(Uint8x16).NotEqual":                        method_Uint8x16_NotEqual,
		"(Uint8x16).OnesCount":                       method_Uint8x16_OnesCount,
		"(Uint8x16).Or":                              method_Uint8x16_Or,
		"(Uint8x16).ReduceMax":                       method_Uint8x16_ReduceMax,
		"(Uint8x16).ReduceMin":                       method_Uint8x16_ReduceMin,
		"(Uint8x16).ReduceSum":                       method_Uint8x16_ReduceSum,
		"(Uint8x16).ReshapeToUint16s":                method_Uint8x16_ReshapeToUint16s,
		"(Uint8x16).ReshapeToUint32s":                method_Uint8x16_ReshapeToUint32s,
		"(Uint8x16).ReshapeToUint64s":                method_Uint8x16_ReshapeToUint64s,
		"(Uint8x16).SetElem":                         method_Uint8x16_SetElem,
		"(Uint8x16).Store":                           method_Uint8x16_Store,
		"(Uint8x16).StoreArray":                      method_Uint8x16_StoreArray,
		"(Uint8x16).StorePart":                       method_Uint8x16_StorePart,
		"(Uint8x16).String":                          method_Uint8x16_String,
		"(Uint8x16).Sub":                             method_Uint8x16_Sub,
		"(Uint8x16).SubSaturated":                    method_Uint8x16_SubSaturated,
		"(Uint8x16).SumOf8AbsDiff":                   method_Uint8x16_SumOf8AbsDiff,
		"(Uint8x16).Xor":                             method_Uint8x16_Xor,
		"(Uint8x32).Add":                             method_Uint8x32_Add,
		"(Uint8x32).AddSaturated":                    method_Uint8x32_AddSaturated,
		"(Uint8x32).And":                             method_Uint8x32_And,
		"(Uint8x32).AndNot":                          method_Uint8x32_AndNot,
		"(Uint8x32).Average":                         method_Uint8x32_Average,
		"(Uint8x32).BitsToInt8":                      method_Uint8x32_BitsToInt8,
		"(Uint8x32).Compress":                        method_Uint8x32_Compress,
		"(Uint8x32).ConcatEven":                      method_Uint8x32_ConcatEven,
		"(Uint8x32).ConcatLookupMod":                 method_Uint8x32_ConcatLookupMod,
		"(Uint8x32).ConcatOdd":                       method_Uint8x32_ConcatOdd,
		"(Uint8x32).ConcatWindowGrouped":             method_Uint8x32_ConcatWindowGrouped,
		"(Uint8x32).ConvertToInt8":                   method_Uint8x32_ConvertToInt8,
		"(Uint8x32).DotProductPairsSaturated":        method_Uint8x32_DotProductPairsSaturated,
		"(Uint8x32).Enlarge":                         method_Uint8x32_Enlarge,
		"(Uint8x32).Equal":                           method_Uint8x32_Equal,
		"(Uint8x32).Expand":                          method_Uint8x32_Expand,
		"(Uint8x32).ExtendToUint16":                  method_Uint8x32_ExtendToUint16,
		"(Uint8x32).ExtendToUint32":                  method_Uint8x32_ExtendToUint32,
		"(Uint8x32).ExtendToUint64":                  method_Uint8x32_ExtendToUint64,
		"(Uint8x32).Greater":                         method_Uint8x32_Greater,
		"(Uint8x32).GreaterEqual":                    method_Uint8x32_GreaterEqual,
		"(Uint8x32).Hi":                              method_Uint8x32_Hi,
		"(Uint8x32).HiToLo":                          method_Uint8x32_HiToLo,
		"(Uint8x32).IfElse":                          method_Uint8x32_IfElse,
		"(Uint8x32).InterleaveHi":                    method_Uint8x32_InterleaveHi,
		"(Uint8x32).InterleaveLo":                    method_Uint8x32_InterleaveLo,
		"(Uint8x32).IsZero":                          method_Uint8x32_IsZero,
		"(Uint8x32).Len":                             method_Uint8x32_Len,
		"(Uint8x32).Less":                            method_Uint8x32_Less,
		"(Uint8x32).LessEqual":                       method_Uint8x32_LessEqual,
		"(Uint8x32).Lo":                              method_Uint8x32_Lo,
		"(Uint8x32).LookupMod":                       method_Uint8x32_LookupMod,
		"(Uint8x32).LookupModOrZeroGrouped":          method_Uint8x32_LookupModOrZeroGrouped,
		"(Uint8x32).LookupOrZero":                    method_Uint8x32_LookupOrZero,
		"(Uint8x32).Masked":                          method_Uint8x32_Masked,
		"(Uint8x32).Max":                             method_Uint8x32_Max,
		"(Uint8x32).Min":                             method_Uint8x32_Min,
		"(Uint8x32).Mul":                             method_Uint8x32_Mul,
		"(Uint8x32).Not":                             method_Uint8x32_Not,
		"(Uint8x32).NotEqual":                        method_Uint8x32_NotEqual,
		"(Uint8x32).OnesCount":                       method_Uint8x32_OnesCount,
		"(Uint8x32).Or":                              method_Uint8x32_Or,
		"(Uint8x32).ReduceMax":                       method_Uint8x32_ReduceMax,
		"(Uint8x32).ReduceMin":                       method_Uint8x32_ReduceMin,
		"(Uint8x32).ReduceSum":                       method_Uint8x32_ReduceSum,
		"(Uint8x32).ReshapeToUint16s":                method_Uint8x32_ReshapeToUint16s,
		"(Uint8x32).ReshapeToUint32s":                method_Uint8x32_ReshapeToUint32s,
		"(Uint8x32).ReshapeToUint64s":                method_Uint8x32_ReshapeToUint64s,
		"(Uint8x32).SetHi":                           method_Uint8x32_SetHi,
		"(Uint8x32).SetLo":                           method_Uint8x32_SetLo,
		"(Uint8x32).Store":                           method_Uint8x32_Store,
		"(Uint8x32).StoreArray":                      method_Uint8x32_StoreArray,
		"(Uint8x32).StorePart":                       method_Uint8x32_StorePart,
		"(Uint8x32).String":                          method_Uint8x32_String,
		"(Uint8x32).Sub":                             method_Uint8x32_Sub,
		"(Uint8x32).SubSaturated":                    method_Uint8x32_SubSaturated,
		"(Uint8x32).SumOf8AbsDiff":                   method_Uint8x32_SumOf8AbsDiff,
		"(Uint8x32).Xor":                             method_Uint8x32_Xor,
		"(Uint8x64).Add":                             method_Uint8x64_Add,
		"(Uint8x64).AddSaturated":                    method_Uint8x64_AddSaturated,
		"(Uint8x64).And":                             method_Uint8x64_And,
		"(Uint8x64).AndNot":                          method_Uint8x64_AndNot,
		"(Uint8x64).Average":                         method_Uint8x64_Average,
		"(Uint8x64).BitsToInt8":                      method_Uint8x64_BitsToInt8,
		"(Uint8x64).Compress":                        method_Uint8x64_Compress,
		"(Uint8x64).ConcatEven":                      method_Uint8x64_ConcatEven,
		"(Uint8x64).ConcatLookupMod":                 method_Uint8x64_ConcatLookupMod,
		"(Uint8x64).ConcatOdd":                       method_Uint8x64_ConcatOdd,
		"(Uint8x64).ConcatWindowGrouped":             method_Uint8x64_ConcatWindowGrouped,
		"(Uint8x64).ConvertToInt8":                   method_Uint8x64_ConvertToInt8,
		"(Uint8x64).DotProductPairsSaturated":        method_Uint8x64_DotProductPairsSaturated,
		"(Uint8x64).Equal":                           method_Uint8x64_Equal,
		"(Uint8x64).Expand":                          method_Uint8x64_Expand,
		"(Uint8x64).ExtendToUint16":                  method_Uint8x64_ExtendToUint16,
		"(Uint8x64).ExtendToUint32":                  method_Uint8x64_ExtendToUint32,
		"(Uint8x64).ExtendToUint64":                  method_Uint8x64_ExtendToUint64,
		"(Uint8x64).Greater":                         method_Uint8x64_Greater,
		"(Uint8x64).GreaterEqual":                    method_Uint8x64_GreaterEqual,
		"(Uint8x64).Hi":                              method_Uint8x64_Hi,
		"(Uint8x64).HiToLo":                          method_Uint8x64_HiToLo,
		"(Uint8x64).IfElse":                          method_Uint8x64_IfElse,
		"(Uint8x64).InterleaveHi":                    method_Uint8x64_InterleaveHi,
		"(Uint8x64).InterleaveLo":                    method_Uint8x64_InterleaveLo,
		"(Uint8x64).Len":                             method_Uint8x64_Len,
		"(Uint8x64).Less":                            method_Uint8x64_Less,
		"(Uint8x64).LessEqual":                       method_Uint8x64_LessEqual,
		"(Uint8x64).Lo":                              method_Uint8x64_Lo,
		"(Uint8x64).LookupMod":                       method_Uint8x64_LookupMod,
		"(Uint8x64).LookupModOrZeroGrouped":          method_Uint8x64_LookupModOrZeroGrouped,
		"(Uint8x64).LookupOrZero":                    method_Uint8x64_LookupOrZero,
		"(Uint8x64).Masked":                          method_Uint8x64_Masked,
		"(Uint8x64).Max":                             method_Uint8x64_Max,
		"(Uint8x64).Min":                             method_Uint8x64_Min,
		"(Uint8x64).Mul":                             method_Uint8x64_Mul,
		"(Uint8x64).Not":                             method_Uint8x64_Not,
		"(Uint8x64).NotEqual":                        method_Uint8x64_NotEqual,
		"(Uint8x64).OnesCount":                       method_Uint8x64_OnesCount,
		"(Uint8x64).Or":                              method_Uint8x64_Or,
		"(Uint8x64).ReduceMax":                       method_Uint8x64_ReduceMax,
		"(Uint8x64).ReduceMin":                       method_Uint8x64_ReduceMin,
		"(Uint8x64).ReduceSum":                       method_Uint8x64_ReduceSum,
		"(Uint8x64).ReshapeToUint16s":                method_Uint8x64_ReshapeToUint16s,
		"(Uint8x64).ReshapeToUint32s":                method_Uint8x64_ReshapeToUint32s,
		"(Uint8x64).ReshapeToUint64s":                method_Uint8x64_ReshapeToUint64s,
		"(Uint8x64).SetHi":                           method_Uint8x64_SetHi,
		"(Uint8x64).SetLo":                           method_Uint8x64_SetLo,
		"(Uint8x64).Store":                           method_Uint8x64_Store,
		"(Uint8x64).StoreArray":                      method_Uint8x64_StoreArray,
		"(Uint8x64).StoreArrayMasked":                method_Uint8x64_StoreArrayMasked,
		"(Uint8x64).StorePart":                       method_Uint8x64_StorePart,
		"(Uint8x64).String":                          method_Uint8x64_String,
		"(Uint8x64).Sub":                             method_Uint8x64_Sub,
		"(Uint8x64).SubSaturated":                    method_Uint8x64_SubSaturated,
		"(Uint8x64).SumOf8AbsDiff":                   method_Uint8x64_SumOf8AbsDiff,
		"(Uint8x64).Xor":                             method_Uint8x64_Xor,
		"(X86Features).AVX":                          method_X86Features_AVX,
		"(X86Features).AVX2":                         method_X86Features_AVX2,
		"(X86Features).AVX2CLMUL":                    method_X86Features_AVX2CLMUL,
		"(X86Features).AVX512":                       method_X86Features_AVX512,
		"(X86Features).AVX512BITALG":                 method_X86Features_AVX512BITALG,
		"(X86Features).AVX512CLMUL":                  method_X86Features_AVX512CLMUL,
		"(X86Features).AVX512VBMI":                   method_X86Features_AVX512VBMI,
		"(X86Features).AVX512VBMI2":                  method_X86Features_AVX512VBMI2,
		"(X86Features).AVX512VPOPCNTDQ":              method_X86Features_AVX512VPOPCNTDQ,
		"(X86Features).AVXCLMUL":                     method_X86Features_AVXCLMUL,
		"(X86Features).FMA":                          method_X86Features_FMA,
		"BroadcastFloat32x16":                        func_BroadcastFloat32x16,
		"BroadcastFloat32x4":                         func_BroadcastFloat32x4,
		"BroadcastFloat32x8":                         func_BroadcastFloat32x8,
		"BroadcastFloat64x2":                         func_BroadcastFloat64x2,
		"BroadcastFloat64x4":                         func_BroadcastFloat64x4,
		"BroadcastFloat64x8":                         func_BroadcastFloat64x8,
		"BroadcastInt16x16":                          func_BroadcastInt16x16,
		"BroadcastInt16x32":                          func_BroadcastInt16x32,
		"BroadcastInt16x8":                           func_BroadcastInt16x8,
		"BroadcastInt32x16":                          func_BroadcastInt32x16,
		"BroadcastInt32x4":                           func_BroadcastInt32x4,
		"BroadcastInt32x8":                           func_BroadcastInt32x8,
		"BroadcastInt64x2":                           func_BroadcastInt64x2,
		"BroadcastInt64x4":                           func_BroadcastInt64x4,
		"BroadcastInt64x8":                           func_BroadcastInt64x8,
		"BroadcastInt8x16":                           func_BroadcastInt8x16,
		"BroadcastInt8x32":                           func_BroadcastInt8x32,
		"BroadcastInt8x64":                           func_BroadcastInt8x64,
		"BroadcastUint16x16":                         func_BroadcastUint16x16,
		"BroadcastUint16x32":                         func_BroadcastUint16x32,
		"BroadcastUint16x8":                          func_BroadcastUint16x8,
		"BroadcastUint32x16":                         func_BroadcastUint32x16,
		"BroadcastUint32x4":                          func_BroadcastUint32x4,
		"BroadcastUint32x8":                          func_BroadcastUint32x8,
		"BroadcastUint64x2":                          func_BroadcastUint64x2,
		"BroadcastUint64x4":                          func_BroadcastUint64x4,
		"BroadcastUint64x8":                          func_BroadcastUint64x8,
		"BroadcastUint8x16":                          func_BroadcastUint8x16,
		"BroadcastUint8x32":                          func_BroadcastUint8x32,
		"BroadcastUint8x64":                          func_BroadcastUint8x64,
		"LoadFloat32x16":                             func_LoadFloat32x16,
		"LoadFloat32x16Array":                        func_LoadFloat32x16Array,
		"LoadFloat32x4":                              func_LoadFloat32x4,
		"LoadFloat32x4Array":                         func_LoadFloat32x4Array,
		"LoadFloat32x8":                              func_LoadFloat32x8,
		"LoadFloat32x8Array":                         func_LoadFloat32x8Array,
		"LoadFloat64x2":                              func_LoadFloat64x2,
		"LoadFloat64x2Array":                         func_LoadFloat64x2Array,
		"LoadFloat64x4":                              func_LoadFloat64x4,
		"LoadFloat64x4Array":                         func_LoadFloat64x4Array,
		"LoadFloat64x8":                              func_LoadFloat64x8,
		"LoadFloat64x8Array":                         func_LoadFloat64x8Array,
		"LoadInt16x16":                               func_LoadInt16x16,
		"LoadInt16x16Array":                          func_LoadInt16x16Array,
		"LoadInt16x32":                               func_LoadInt16x32,
		"LoadInt16x32Array":                          func_LoadInt16x32Array,
		"LoadInt16x8":                                func_LoadInt16x8,
		"LoadInt16x8Array":                           func_LoadInt16x8Array,
		"LoadInt32x16":                               func_LoadInt32x16,
		"LoadInt32x16Array":                          func_LoadInt32x16Array,
		"LoadInt32x4":                                func_LoadInt32x4,
		"LoadInt32x4Array":                           func_LoadInt32x4Array,
		"LoadInt32x8":                                func_LoadInt32x8,
		"LoadInt32x8Array":                           func_LoadInt32x8Array,
		"LoadInt64x2":                                func_LoadInt64x2,
		"LoadInt64x2Array":                           func_LoadInt64x2Array,
		"LoadInt64x4":                                func_LoadInt64x4,
		"LoadInt64x4Array":                           func_LoadInt64x4Array,
		"LoadInt64x8":                                func_LoadInt64x8,
		"LoadInt64x8Array":                           func_LoadInt64x8Array,
		"LoadInt8x16":                                func_LoadInt8x16,
		"LoadInt8x16Array":                           func_LoadInt8x16Array,
		"LoadInt8x32":                                func_LoadInt8x32,
		"LoadInt8x32Array":                           func_LoadInt8x32Array,
		"LoadInt8x64":                                func_LoadInt8x64,
		"LoadInt8x64Array":                           func_LoadInt8x64Array,
		"LoadUint16x16":                              func_LoadUint16x16,
		"LoadUint16x16Array":                         func_LoadUint16x16Array,
		"LoadUint16x32":                              func_LoadUint16x32,
		"LoadUint16x32Array":                         func_LoadUint16x32Array,
		"LoadUint16x8":                               func_LoadUint16x8,
		"LoadUint16x8Array":                          func_LoadUint16x8Array,
		"LoadUint32x16":                              func_LoadUint32x16,
		"LoadUint32x16Array":                         func_LoadUint32x16Array,
		"LoadUint32x4":                               func_LoadUint32x4,
		"LoadUint32x4Array":                          func_LoadUint32x4Array,
		"LoadUint32x8":                               func_LoadUint32x8,
		"LoadUint32x8Array":                          func_LoadUint32x8Array,
		"LoadUint64x2":                               func_LoadUint64x2,
		"LoadUint64x2Array":                          func_LoadUint64x2Array,
		"LoadUint64x4":                               func_LoadUint64x4,
		"LoadUint64x4Array":                          func_LoadUint64x4Array,
		"LoadUint64x8":                               func_LoadUint64x8,
		"LoadUint64x8Array":                          func_LoadUint64x8Array,
		"LoadUint8x16":                               func_LoadUint8x16,
		"LoadUint8x16Array":                          func_LoadUint8x16Array,
		"LoadUint8x32":                               func_LoadUint8x32,
		"LoadUint8x32Array":                          func_LoadUint8x32Array,
		"LoadUint8x64":                               func_LoadUint8x64,
		"LoadUint8x64Array":                          func_LoadUint8x64Array,
		"Mask16x16FromBits":                          func_Mask16x16FromBits,
		"Mask16x32FromBits":                          func_Mask16x32FromBits,
		"Mask16x8FromBits":                           func_Mask16x8FromBits,
		"Mask32x16FromBits":                          func_Mask32x16FromBits,
		"Mask32x4FromBits":                           func_Mask32x4FromBits,
		"Mask32x8FromBits":                           func_Mask32x8FromBits,
		"Mask64x2FromBits":                           func_Mask64x2FromBits,
		"Mask64x4FromBits":                           func_Mask64x4FromBits,
		"Mask64x8FromBits":                           func_Mask64x8FromBits,
		"Mask8x16FromBits":                           func_Mask8x16FromBits,
		"Mask8x32FromBits":                           func_Mask8x32FromBits,
		"Mask8x64FromBits":                           func_Mask8x64FromBits,
	})
}

func method_ARM64Features_PMULL(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ARM64Features.PMULL(reg.DirectCallArg[q.ARM64Features](ctx, 0)))
}

func method_ptr_ARM64Features_PMULL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ARM64Features).PMULL(reg.DirectCallArg[*q.ARM64Features](ctx, 0)))
}

func func_BroadcastFloat32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat32x16(reg.DirectCallArg[float32](ctx, 0)))
}

func func_BroadcastFloat32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat32x4(reg.DirectCallArg[float32](ctx, 0)))
}

func func_BroadcastFloat32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat32x8(reg.DirectCallArg[float32](ctx, 0)))
}

func func_BroadcastFloat64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat64x2(reg.DirectCallArg[float64](ctx, 0)))
}

func func_BroadcastFloat64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat64x4(reg.DirectCallArg[float64](ctx, 0)))
}

func func_BroadcastFloat64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastFloat64x8(reg.DirectCallArg[float64](ctx, 0)))
}

func func_BroadcastInt16x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt16x16(reg.DirectCallArg[int16](ctx, 0)))
}

func func_BroadcastInt16x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt16x32(reg.DirectCallArg[int16](ctx, 0)))
}

func func_BroadcastInt16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt16x8(reg.DirectCallArg[int16](ctx, 0)))
}

func func_BroadcastInt32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt32x16(reg.DirectCallArg[int32](ctx, 0)))
}

func func_BroadcastInt32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt32x4(reg.DirectCallArg[int32](ctx, 0)))
}

func func_BroadcastInt32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt32x8(reg.DirectCallArg[int32](ctx, 0)))
}

func func_BroadcastInt64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt64x2(reg.DirectCallArg[int64](ctx, 0)))
}

func func_BroadcastInt64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt64x4(reg.DirectCallArg[int64](ctx, 0)))
}

func func_BroadcastInt64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt64x8(reg.DirectCallArg[int64](ctx, 0)))
}

func func_BroadcastInt8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt8x16(reg.DirectCallArg[int8](ctx, 0)))
}

func func_BroadcastInt8x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt8x32(reg.DirectCallArg[int8](ctx, 0)))
}

func func_BroadcastInt8x64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastInt8x64(reg.DirectCallArg[int8](ctx, 0)))
}

func func_BroadcastUint16x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint16x16(reg.DirectCallArg[uint16](ctx, 0)))
}

func func_BroadcastUint16x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint16x32(reg.DirectCallArg[uint16](ctx, 0)))
}

func func_BroadcastUint16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint16x8(reg.DirectCallArg[uint16](ctx, 0)))
}

func func_BroadcastUint32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint32x16(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_BroadcastUint32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint32x4(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_BroadcastUint32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint32x8(reg.DirectCallArg[uint32](ctx, 0)))
}

func func_BroadcastUint64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint64x2(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_BroadcastUint64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint64x4(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_BroadcastUint64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint64x8(reg.DirectCallArg[uint64](ctx, 0)))
}

func func_BroadcastUint8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint8x16(reg.DirectCallArg[uint8](ctx, 0)))
}

func func_BroadcastUint8x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint8x32(reg.DirectCallArg[uint8](ctx, 0)))
}

func func_BroadcastUint8x64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.BroadcastUint8x64(reg.DirectCallArg[uint8](ctx, 0)))
}

func method_Float32x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Abs(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Abs(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Add(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Add(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Ceil(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Ceil(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Compress(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Float32x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Compress(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Float32x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConcatEven(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConcatEven(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConcatLookupMod(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_ptr_Float32x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConcatLookupMod(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_Float32x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConcatOdd(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConcatOdd(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConvertToFloat64(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConvertToFloat64(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConvertToInt32(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConvertToInt32(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConvertToInt64(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConvertToInt64(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConvertToUint32(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConvertToUint32(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ConvertToUint64(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ConvertToUint64(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Div(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Div(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Equal(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Equal(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Expand(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Float32x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Expand(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Float32x16_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Floor(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Floor(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Greater(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Greater(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.GreaterEqual(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).GreaterEqual(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Hi(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Hi(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.HiToLo(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).HiToLo(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.IfElse(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1), reg.DirectCallArg[q.Float32x16](ctx, 2)))
}

func method_ptr_Float32x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).IfElse(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1), reg.DirectCallArg[q.Float32x16](ctx, 2)))
}

func method_Float32x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.InterleaveHi(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).InterleaveHi(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.InterleaveLo(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).InterleaveLo(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.IsNaN(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).IsNaN(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Len(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Len(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Less(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Less(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.LessEqual(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).LessEqual(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Lo(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Lo(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.LookupMod(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Float32x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).LookupMod(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Float32x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Masked(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Float32x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Masked(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Float32x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Max(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Max(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Min(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Min(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Mul(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Mul(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.MulAdd(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1), reg.DirectCallArg[q.Float32x16](ctx, 2)))
}

func method_ptr_Float32x16_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).MulAdd(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1), reg.DirectCallArg[q.Float32x16](ctx, 2)))
}

func method_Float32x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Neg(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Neg(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.NotEqual(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).NotEqual(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ReduceMax(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ReduceMax(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ReduceMin(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ReduceMin(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ReduceSum(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ReduceSum(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Round(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Round(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.SetHi(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).SetHi(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.SetLo(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).SetLo(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x16_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Sqrt(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Sqrt(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Store(ctx reg.DirectCallContext) {
	q.Float32x16.Store(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_ptr_Float32x16_Store(ctx reg.DirectCallContext) {
	(*q.Float32x16).Store(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_Float32x16_StoreArray(ctx reg.DirectCallContext) {
	q.Float32x16.StoreArray(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[*[16]float32](ctx, 1))
}

func method_ptr_Float32x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Float32x16).StoreArray(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[*[16]float32](ctx, 1))
}

func method_Float32x16_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Float32x16.StoreArrayMasked(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[*[16]float32](ctx, 1), reg.DirectCallArg[q.Mask32x16](ctx, 2))
}

func method_ptr_Float32x16_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Float32x16).StoreArrayMasked(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[*[16]float32](ctx, 1), reg.DirectCallArg[q.Mask32x16](ctx, 2))
}

func method_Float32x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.StorePart(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_ptr_Float32x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).StorePart(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_Float32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.String(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).String(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Sub(reg.DirectCallArg[q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_ptr_Float32x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Sub(reg.DirectCallArg[*q.Float32x16](ctx, 0), reg.DirectCallArg[q.Float32x16](ctx, 1)))
}

func method_Float32x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.ToBits(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).ToBits(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
}

func method_Float32x16_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x16.Trunc(reg.DirectCallArg[q.Float32x16](ctx, 0)))
}

func method_ptr_Float32x16_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x16).Trunc(reg.DirectCallArg[*q.Float32x16](ctx, 0)))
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

func method_Float32x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Compress(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Float32x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Compress(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_Float32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatAddPairs(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatAddPairs(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatEven(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatEven(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatLookupMod(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_ptr_Float32x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatLookupMod(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_Float32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatOdd(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatOdd(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConcatSubPairs(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConcatSubPairs(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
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

func method_Float32x4_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConvertToInt64(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConvertToInt64(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConvertToUint32(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConvertToUint32(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.ConvertToUint64(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).ConvertToUint64(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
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

func method_Float32x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Enlarge(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Enlarge(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
}

func method_Float32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Equal(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Equal(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.Expand(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Float32x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).Expand(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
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

func method_Float32x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.InterleaveHi(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).InterleaveHi(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.InterleaveLo(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).InterleaveLo(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x4_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x4.IsNaN(reg.DirectCallArg[q.Float32x4](ctx, 0)))
}

func method_ptr_Float32x4_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x4).IsNaN(reg.DirectCallArg[*q.Float32x4](ctx, 0)))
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

func method_Float32x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Float32x4.StoreArrayMasked(reg.DirectCallArg[q.Float32x4](ctx, 0), reg.DirectCallArg[*[4]float32](ctx, 1), reg.DirectCallArg[q.Mask32x4](ctx, 2))
}

func method_ptr_Float32x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Float32x4).StoreArrayMasked(reg.DirectCallArg[*q.Float32x4](ctx, 0), reg.DirectCallArg[*[4]float32](ctx, 1), reg.DirectCallArg[q.Mask32x4](ctx, 2))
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

func method_Float32x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Abs(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Abs(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Add(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Add(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Ceil(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Ceil(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Compress(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Float32x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Compress(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Float32x8_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConcatAddPairsGrouped(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConcatAddPairsGrouped(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConcatEven(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConcatEven(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConcatLookupMod(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_ptr_Float32x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConcatLookupMod(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_Float32x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConcatOdd(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConcatOdd(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConcatSubPairsGrouped(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConcatSubPairsGrouped(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConvertToFloat64(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConvertToFloat64(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConvertToInt32(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConvertToInt32(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConvertToInt64(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConvertToInt64(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConvertToUint32(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConvertToUint32(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ConvertToUint64(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ConvertToUint64(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Div(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Div(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Enlarge(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Enlarge(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Equal(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Equal(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Expand(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Float32x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Expand(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Float32x8_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Floor(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Floor(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Greater(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Greater(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.GreaterEqual(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).GreaterEqual(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Hi(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Hi(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.HiToLo(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).HiToLo(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.IfElse(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1), reg.DirectCallArg[q.Float32x8](ctx, 2)))
}

func method_ptr_Float32x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).IfElse(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1), reg.DirectCallArg[q.Float32x8](ctx, 2)))
}

func method_Float32x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.InterleaveHi(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).InterleaveHi(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.InterleaveLo(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).InterleaveLo(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.IsNaN(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).IsNaN(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Len(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Len(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Less(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Less(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.LessEqual(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).LessEqual(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Lo(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Lo(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.LookupMod(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Float32x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).LookupMod(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Float32x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Masked(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Float32x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Masked(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Float32x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Max(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Max(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Min(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Min(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Mul(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Mul(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.MulAdd(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1), reg.DirectCallArg[q.Float32x8](ctx, 2)))
}

func method_ptr_Float32x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).MulAdd(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1), reg.DirectCallArg[q.Float32x8](ctx, 2)))
}

func method_Float32x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Neg(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Neg(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.NotEqual(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).NotEqual(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ReduceMax(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ReduceMax(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ReduceMin(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ReduceMin(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ReduceSum(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ReduceSum(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Round(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Round(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.SetHi(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).SetHi(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.SetLo(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_ptr_Float32x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).SetLo(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x4](ctx, 1)))
}

func method_Float32x8_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Sqrt(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Sqrt(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Store(ctx reg.DirectCallContext) {
	q.Float32x8.Store(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_ptr_Float32x8_Store(ctx reg.DirectCallContext) {
	(*q.Float32x8).Store(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1))
}

func method_Float32x8_StoreArray(ctx reg.DirectCallContext) {
	q.Float32x8.StoreArray(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[*[8]float32](ctx, 1))
}

func method_ptr_Float32x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Float32x8).StoreArray(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[*[8]float32](ctx, 1))
}

func method_Float32x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Float32x8.StoreArrayMasked(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[*[8]float32](ctx, 1), reg.DirectCallArg[q.Mask32x8](ctx, 2))
}

func method_ptr_Float32x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Float32x8).StoreArrayMasked(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[*[8]float32](ctx, 1), reg.DirectCallArg[q.Mask32x8](ctx, 2))
}

func method_Float32x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.StorePart(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_ptr_Float32x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).StorePart(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[[]float32](ctx, 1)))
}

func method_Float32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.String(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).String(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Sub(reg.DirectCallArg[q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_ptr_Float32x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Sub(reg.DirectCallArg[*q.Float32x8](ctx, 0), reg.DirectCallArg[q.Float32x8](ctx, 1)))
}

func method_Float32x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.ToBits(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).ToBits(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
}

func method_Float32x8_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float32x8.Trunc(reg.DirectCallArg[q.Float32x8](ctx, 0)))
}

func method_ptr_Float32x8_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float32x8).Trunc(reg.DirectCallArg[*q.Float32x8](ctx, 0)))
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

func method_Float64x2_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Compress(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Float64x2_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Compress(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Float64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatAddPairs(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatAddPairs(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatEven(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatEven(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatLookupMod(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_ptr_Float64x2_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatLookupMod(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_Float64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatOdd(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatOdd(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConcatSubPairs(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConcatSubPairs(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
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

func method_Float64x2_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.ConvertToUint32(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).ConvertToUint32(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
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

func method_Float64x2_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Enlarge(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Enlarge(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
}

func method_Float64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Equal(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Equal(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.Expand(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Float64x2_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).Expand(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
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

func method_Float64x2_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.InterleaveHi(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).InterleaveHi(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.InterleaveLo(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x2_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).InterleaveLo(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x2_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x2.IsNaN(reg.DirectCallArg[q.Float64x2](ctx, 0)))
}

func method_ptr_Float64x2_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x2).IsNaN(reg.DirectCallArg[*q.Float64x2](ctx, 0)))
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

func method_Float64x2_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Float64x2.StoreArrayMasked(reg.DirectCallArg[q.Float64x2](ctx, 0), reg.DirectCallArg[*[2]float64](ctx, 1), reg.DirectCallArg[q.Mask64x2](ctx, 2))
}

func method_ptr_Float64x2_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Float64x2).StoreArrayMasked(reg.DirectCallArg[*q.Float64x2](ctx, 0), reg.DirectCallArg[*[2]float64](ctx, 1), reg.DirectCallArg[q.Mask64x2](ctx, 2))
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

func method_Float64x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Abs(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Abs(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Add(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Add(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Ceil(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Ceil(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Compress(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Float64x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Compress(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Float64x4_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConcatAddPairsGrouped(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConcatAddPairsGrouped(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConcatEven(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConcatEven(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConcatLookupMod(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_ptr_Float64x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConcatLookupMod(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_Float64x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConcatOdd(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConcatOdd(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConcatSubPairsGrouped(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConcatSubPairsGrouped(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConvertToFloat32(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConvertToFloat32(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConvertToInt32(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConvertToInt32(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConvertToInt64(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConvertToInt64(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConvertToUint32(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConvertToUint32(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ConvertToUint64(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ConvertToUint64(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Div(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Div(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Enlarge(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Enlarge(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Equal(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Equal(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Expand(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Float64x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Expand(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Float64x4_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Floor(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Floor(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Greater(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Greater(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.GreaterEqual(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).GreaterEqual(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Hi(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Hi(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.HiToLo(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).HiToLo(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.IfElse(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1), reg.DirectCallArg[q.Float64x4](ctx, 2)))
}

func method_ptr_Float64x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).IfElse(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1), reg.DirectCallArg[q.Float64x4](ctx, 2)))
}

func method_Float64x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.InterleaveHi(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).InterleaveHi(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.InterleaveLo(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).InterleaveLo(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.IsNaN(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).IsNaN(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Len(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Len(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Less(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Less(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.LessEqual(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).LessEqual(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Lo(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Lo(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.LookupMod(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Float64x4_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).LookupMod(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Float64x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Masked(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Float64x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Masked(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Float64x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Max(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Max(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Min(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Min(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Mul(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Mul(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.MulAdd(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1), reg.DirectCallArg[q.Float64x4](ctx, 2)))
}

func method_ptr_Float64x4_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).MulAdd(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1), reg.DirectCallArg[q.Float64x4](ctx, 2)))
}

func method_Float64x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Neg(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Neg(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.NotEqual(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).NotEqual(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ReduceMax(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ReduceMax(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ReduceMin(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ReduceMin(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ReduceSum(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ReduceSum(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Round(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Round(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.SetHi(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x4_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).SetHi(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x4_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.SetLo(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_ptr_Float64x4_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).SetLo(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x2](ctx, 1)))
}

func method_Float64x4_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Sqrt(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Sqrt(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Store(ctx reg.DirectCallContext) {
	q.Float64x4.Store(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_ptr_Float64x4_Store(ctx reg.DirectCallContext) {
	(*q.Float64x4).Store(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_Float64x4_StoreArray(ctx reg.DirectCallContext) {
	q.Float64x4.StoreArray(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[*[4]float64](ctx, 1))
}

func method_ptr_Float64x4_StoreArray(ctx reg.DirectCallContext) {
	(*q.Float64x4).StoreArray(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[*[4]float64](ctx, 1))
}

func method_Float64x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Float64x4.StoreArrayMasked(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[*[4]float64](ctx, 1), reg.DirectCallArg[q.Mask64x4](ctx, 2))
}

func method_ptr_Float64x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Float64x4).StoreArrayMasked(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[*[4]float64](ctx, 1), reg.DirectCallArg[q.Mask64x4](ctx, 2))
}

func method_Float64x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.StorePart(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_ptr_Float64x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).StorePart(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_Float64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.String(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).String(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Sub(reg.DirectCallArg[q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Sub(reg.DirectCallArg[*q.Float64x4](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.ToBits(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).ToBits(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x4_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x4.Trunc(reg.DirectCallArg[q.Float64x4](ctx, 0)))
}

func method_ptr_Float64x4_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x4).Trunc(reg.DirectCallArg[*q.Float64x4](ctx, 0)))
}

func method_Float64x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Abs(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Abs(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Add(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Add(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Ceil(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Ceil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Ceil(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Compress(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Float64x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Compress(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Float64x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConcatEven(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConcatEven(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConcatLookupMod(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_ptr_Float64x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConcatLookupMod(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_Float64x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConcatOdd(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConcatOdd(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConvertToFloat32(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConvertToFloat32(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConvertToInt32(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConvertToInt32(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConvertToInt64(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConvertToInt64(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConvertToUint32(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConvertToUint32(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ConvertToUint64(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ConvertToUint64(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Div(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Div(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Div(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Div(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Equal(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Equal(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Expand(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Float64x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Expand(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Float64x8_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Floor(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Floor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Floor(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Greater(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Greater(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.GreaterEqual(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).GreaterEqual(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Hi(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Hi(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.HiToLo(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).HiToLo(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.IfElse(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1), reg.DirectCallArg[q.Float64x8](ctx, 2)))
}

func method_ptr_Float64x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).IfElse(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1), reg.DirectCallArg[q.Float64x8](ctx, 2)))
}

func method_Float64x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.InterleaveHi(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).InterleaveHi(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.InterleaveLo(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).InterleaveLo(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.IsNaN(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_IsNaN(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).IsNaN(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Len(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Len(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Less(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Less(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.LessEqual(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).LessEqual(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Lo(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Lo(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.LookupMod(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Float64x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).LookupMod(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Float64x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Masked(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Float64x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Masked(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Float64x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Max(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Max(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Min(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Min(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Mul(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Mul(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.MulAdd(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1), reg.DirectCallArg[q.Float64x8](ctx, 2)))
}

func method_ptr_Float64x8_MulAdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).MulAdd(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1), reg.DirectCallArg[q.Float64x8](ctx, 2)))
}

func method_Float64x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Neg(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Neg(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.NotEqual(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).NotEqual(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ReduceMax(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ReduceMax(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ReduceMin(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ReduceMin(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ReduceSum(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ReduceSum(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Round(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Round(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Round(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Round(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.SetHi(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).SetHi(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.SetLo(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_ptr_Float64x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).SetLo(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x4](ctx, 1)))
}

func method_Float64x8_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Sqrt(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Sqrt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Sqrt(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Store(ctx reg.DirectCallContext) {
	q.Float64x8.Store(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_ptr_Float64x8_Store(ctx reg.DirectCallContext) {
	(*q.Float64x8).Store(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1))
}

func method_Float64x8_StoreArray(ctx reg.DirectCallContext) {
	q.Float64x8.StoreArray(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[*[8]float64](ctx, 1))
}

func method_ptr_Float64x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Float64x8).StoreArray(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[*[8]float64](ctx, 1))
}

func method_Float64x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Float64x8.StoreArrayMasked(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[*[8]float64](ctx, 1), reg.DirectCallArg[q.Mask64x8](ctx, 2))
}

func method_ptr_Float64x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Float64x8).StoreArrayMasked(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[*[8]float64](ctx, 1), reg.DirectCallArg[q.Mask64x8](ctx, 2))
}

func method_Float64x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.StorePart(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_ptr_Float64x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).StorePart(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[[]float64](ctx, 1)))
}

func method_Float64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.String(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).String(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Sub(reg.DirectCallArg[q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_ptr_Float64x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Sub(reg.DirectCallArg[*q.Float64x8](ctx, 0), reg.DirectCallArg[q.Float64x8](ctx, 1)))
}

func method_Float64x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.ToBits(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).ToBits(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Float64x8_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Float64x8.Trunc(reg.DirectCallArg[q.Float64x8](ctx, 0)))
}

func method_ptr_Float64x8_Trunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Float64x8).Trunc(reg.DirectCallArg[*q.Float64x8](ctx, 0)))
}

func method_Int16x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Abs(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Abs(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Add(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Add(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.AddSaturated(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).AddSaturated(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.And(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).And(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.AndNot(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).AndNot(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Compress(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Int16x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Compress(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Int16x16_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatAddPairsGrouped(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatAddPairsGrouped(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ConcatAddPairsSaturatedGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatAddPairsSaturatedGrouped(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_ConcatAddPairsSaturatedGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatAddPairsSaturatedGrouped(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatEven(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatEven(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatLookupMod(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1), reg.DirectCallArg[q.Uint16x16](ctx, 2)))
}

func method_ptr_Int16x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatLookupMod(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1), reg.DirectCallArg[q.Uint16x16](ctx, 2)))
}

func method_Int16x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatOdd(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatOdd(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatSubPairsGrouped(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatSubPairsGrouped(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ConcatSubPairsSaturatedGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConcatSubPairsSaturatedGrouped(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_ConcatSubPairsSaturatedGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConcatSubPairsSaturatedGrouped(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ConvertToUint16(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ConvertToUint16(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.DotProductPairs(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).DotProductPairs(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Enlarge(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Enlarge(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Equal(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Equal(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Expand(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Int16x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Expand(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Int16x16_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ExtendToInt32(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ExtendToInt32(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ExtendToInt64(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ExtendToInt64(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Greater(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Greater(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.GreaterEqual(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).GreaterEqual(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Hi(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Hi(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.HiToLo(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).HiToLo(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.IfElse(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1), reg.DirectCallArg[q.Int16x16](ctx, 2)))
}

func method_ptr_Int16x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).IfElse(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1), reg.DirectCallArg[q.Int16x16](ctx, 2)))
}

func method_Int16x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.InterleaveHi(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).InterleaveHi(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.InterleaveLo(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).InterleaveLo(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.IsZero(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).IsZero(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Len(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Len(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Less(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Less(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.LessEqual(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).LessEqual(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Lo(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Lo(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.LookupMod(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Int16x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).LookupMod(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Int16x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Masked(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Int16x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Masked(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Int16x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Max(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Max(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Min(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Min(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Mul(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Mul(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Neg(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Neg(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Not(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Not(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.NotEqual(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).NotEqual(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.OnesCount(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).OnesCount(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Or(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Or(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ReduceMax(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ReduceMax(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ReduceMin(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ReduceMin(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ReduceSum(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ReduceSum(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.SaturateToInt8(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).SaturateToInt8(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.SaturateToUint8(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).SaturateToUint8(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.SetHi(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).SetHi(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.SetLo(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).SetLo(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ShiftAllLeft(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ShiftAllLeft(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ShiftAllRight(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ShiftAllRight(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ShiftLeft(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Int16x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ShiftLeft(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Int16x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ShiftRight(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Int16x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ShiftRight(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Int16x16_Store(ctx reg.DirectCallContext) {
	q.Int16x16.Store(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_ptr_Int16x16_Store(ctx reg.DirectCallContext) {
	(*q.Int16x16).Store(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_Int16x16_StoreArray(ctx reg.DirectCallContext) {
	q.Int16x16.StoreArray(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[*[16]int16](ctx, 1))
}

func method_ptr_Int16x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int16x16).StoreArray(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[*[16]int16](ctx, 1))
}

func method_Int16x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.StorePart(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_ptr_Int16x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).StorePart(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_Int16x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.String(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).String(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Sub(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Sub(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.SubSaturated(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).SubSaturated(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ToBits(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ToBits(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.ToMask(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).ToMask(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.TruncToInt8(reg.DirectCallArg[q.Int16x16](ctx, 0)))
}

func method_ptr_Int16x16_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).TruncToInt8(reg.DirectCallArg[*q.Int16x16](ctx, 0)))
}

func method_Int16x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x16.Xor(reg.DirectCallArg[q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x16).Xor(reg.DirectCallArg[*q.Int16x16](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x32_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Abs(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Abs(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Add(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Add(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.AddSaturated(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).AddSaturated(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.And(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).And(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.AndNot(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).AndNot(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Compress(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Int16x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Compress(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Int16x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ConcatEven(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ConcatEven(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ConcatLookupMod(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1), reg.DirectCallArg[q.Uint16x32](ctx, 2)))
}

func method_ptr_Int16x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ConcatLookupMod(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1), reg.DirectCallArg[q.Uint16x32](ctx, 2)))
}

func method_Int16x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ConcatOdd(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ConcatOdd(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ConvertToUint16(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ConvertToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ConvertToUint16(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.DotProductPairs(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_DotProductPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).DotProductPairs(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Equal(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Equal(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Expand(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Int16x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Expand(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Int16x32_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ExtendToInt32(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ExtendToInt32(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ExtendToInt64(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ExtendToInt64(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Greater(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Greater(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.GreaterEqual(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).GreaterEqual(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Hi(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Hi(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.HiToLo(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).HiToLo(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.IfElse(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1), reg.DirectCallArg[q.Int16x32](ctx, 2)))
}

func method_ptr_Int16x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).IfElse(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1), reg.DirectCallArg[q.Int16x32](ctx, 2)))
}

func method_Int16x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.InterleaveHi(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).InterleaveHi(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.InterleaveLo(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).InterleaveLo(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Len(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Len(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Less(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Less(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.LessEqual(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).LessEqual(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Lo(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Lo(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.LookupMod(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Int16x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).LookupMod(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Int16x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Masked(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Int16x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Masked(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Int16x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Max(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Max(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Min(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Min(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Mul(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Mul(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Neg(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Neg(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Not(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Not(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.NotEqual(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).NotEqual(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.OnesCount(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).OnesCount(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Or(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Or(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ReduceMax(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ReduceMax(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ReduceMin(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ReduceMin(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ReduceSum(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ReduceSum(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.SaturateToInt8(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).SaturateToInt8(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.SaturateToUint8(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).SaturateToUint8(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.SetHi(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).SetHi(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.SetLo(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_ptr_Int16x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).SetLo(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x16](ctx, 1)))
}

func method_Int16x32_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ShiftAllLeft(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16x32_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ShiftAllLeft(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16x32_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ShiftAllRight(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int16x32_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ShiftAllRight(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int16x32_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ShiftLeft(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Int16x32_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ShiftLeft(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Int16x32_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ShiftRight(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Int16x32_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ShiftRight(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Int16x32_Store(ctx reg.DirectCallContext) {
	q.Int16x32.Store(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_ptr_Int16x32_Store(ctx reg.DirectCallContext) {
	(*q.Int16x32).Store(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1))
}

func method_Int16x32_StoreArray(ctx reg.DirectCallContext) {
	q.Int16x32.StoreArray(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[*[32]int16](ctx, 1))
}

func method_ptr_Int16x32_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int16x32).StoreArray(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[*[32]int16](ctx, 1))
}

func method_Int16x32_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int16x32.StoreArrayMasked(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[*[32]int16](ctx, 1), reg.DirectCallArg[q.Mask16x32](ctx, 2))
}

func method_ptr_Int16x32_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int16x32).StoreArrayMasked(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[*[32]int16](ctx, 1), reg.DirectCallArg[q.Mask16x32](ctx, 2))
}

func method_Int16x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.StorePart(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_ptr_Int16x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).StorePart(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[[]int16](ctx, 1)))
}

func method_Int16x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.String(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).String(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Sub(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Sub(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.SubSaturated(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).SubSaturated(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_Int16x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ToBits(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ToBits(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.ToMask(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).ToMask(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.TruncToInt8(reg.DirectCallArg[q.Int16x32](ctx, 0)))
}

func method_ptr_Int16x32_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).TruncToInt8(reg.DirectCallArg[*q.Int16x32](ctx, 0)))
}

func method_Int16x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x32.Xor(reg.DirectCallArg[q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
}

func method_ptr_Int16x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x32).Xor(reg.DirectCallArg[*q.Int16x32](ctx, 0), reg.DirectCallArg[q.Int16x32](ctx, 1)))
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

func method_Int16x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Compress(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Int16x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Compress(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Int16x8_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatAddPairs(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatAddPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatAddPairs(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatAddPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatAddPairsSaturated(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatAddPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatAddPairsSaturated(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatEven(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatEven(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatLookupMod(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_ptr_Int16x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatLookupMod(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_Int16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatOdd(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatOdd(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatSubPairs(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatSubPairs(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_ConcatSubPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ConcatSubPairsSaturated(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_ConcatSubPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ConcatSubPairsSaturated(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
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

func method_Int16x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Enlarge(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Enlarge(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Equal(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_ptr_Int16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Equal(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Int16x8](ctx, 1)))
}

func method_Int16x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.Expand(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Int16x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).Expand(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Int16x8_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ExtendToInt32(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ExtendToInt32(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
}

func method_Int16x8_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ExtendToInt64(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ExtendToInt64(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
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

func method_Int16x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.IsZero(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).IsZero(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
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

func method_Int16x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.LookupMod(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Int16x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).LookupMod(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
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

func method_Int16x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.OnesCount(reg.DirectCallArg[q.Int16x8](ctx, 0)))
}

func method_ptr_Int16x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).OnesCount(reg.DirectCallArg[*q.Int16x8](ctx, 0)))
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

func method_Int16x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ShiftLeft(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Int16x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ShiftLeft(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Int16x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int16x8.ShiftRight(reg.DirectCallArg[q.Int16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Int16x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int16x8).ShiftRight(reg.DirectCallArg[*q.Int16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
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

func method_Int32x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Abs(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Abs(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Add(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Add(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.And(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).And(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.AndNot(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).AndNot(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Compress(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Int32x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Compress(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Int32x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConcatEven(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConcatEven(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConcatLookupMod(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_ptr_Int32x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConcatLookupMod(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_Int32x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConcatOdd(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConcatOdd(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_ConcatSaturateToInt16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConcatSaturateToInt16Grouped(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_ConcatSaturateToInt16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConcatSaturateToInt16Grouped(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_ConcatSaturateToUint16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConcatSaturateToUint16Grouped(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_ConcatSaturateToUint16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConcatSaturateToUint16Grouped(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConvertToFloat32(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConvertToFloat32(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConvertToFloat64(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConvertToFloat64(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ConvertToUint32(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ConvertToUint32(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Equal(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Equal(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Expand(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Int32x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Expand(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Int32x16_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ExtendToInt64(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ExtendToInt64(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Greater(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Greater(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.GreaterEqual(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).GreaterEqual(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Hi(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Hi(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.HiToLo(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).HiToLo(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.IfElse(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1), reg.DirectCallArg[q.Int32x16](ctx, 2)))
}

func method_ptr_Int32x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).IfElse(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1), reg.DirectCallArg[q.Int32x16](ctx, 2)))
}

func method_Int32x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.InterleaveHi(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).InterleaveHi(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.InterleaveLo(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).InterleaveLo(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.LeadingZeros(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).LeadingZeros(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Len(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Len(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Less(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Less(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.LessEqual(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).LessEqual(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Lo(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Lo(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.LookupMod(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Int32x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).LookupMod(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Int32x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Masked(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Int32x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Masked(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Int32x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Max(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Max(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Min(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Min(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Mul(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Mul(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Neg(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Neg(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Not(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Not(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.NotEqual(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).NotEqual(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.OnesCount(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).OnesCount(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Or(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Or(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ReduceMax(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ReduceMax(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ReduceMin(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ReduceMin(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ReduceSum(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ReduceSum(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.SaturateToInt16(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).SaturateToInt16(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.SaturateToInt8(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).SaturateToInt8(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.SaturateToUint16(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).SaturateToUint16(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.SaturateToUint8(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).SaturateToUint8(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.SetHi(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).SetHi(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.SetLo(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).SetLo(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ShiftAllLeft(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ShiftAllLeft(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ShiftAllRight(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ShiftAllRight(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ShiftLeft(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Int32x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ShiftLeft(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Int32x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ShiftRight(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Int32x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ShiftRight(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Int32x16_Store(ctx reg.DirectCallContext) {
	q.Int32x16.Store(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_ptr_Int32x16_Store(ctx reg.DirectCallContext) {
	(*q.Int32x16).Store(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_Int32x16_StoreArray(ctx reg.DirectCallContext) {
	q.Int32x16.StoreArray(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[*[16]int32](ctx, 1))
}

func method_ptr_Int32x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int32x16).StoreArray(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[*[16]int32](ctx, 1))
}

func method_Int32x16_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int32x16.StoreArrayMasked(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[*[16]int32](ctx, 1), reg.DirectCallArg[q.Mask32x16](ctx, 2))
}

func method_ptr_Int32x16_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int32x16).StoreArrayMasked(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[*[16]int32](ctx, 1), reg.DirectCallArg[q.Mask32x16](ctx, 2))
}

func method_Int32x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.StorePart(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_ptr_Int32x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).StorePart(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_Int32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.String(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).String(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Sub(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Sub(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_Int32x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ToBits(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ToBits(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.ToMask(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).ToMask(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.TruncToInt16(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).TruncToInt16(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.TruncToInt8(reg.DirectCallArg[q.Int32x16](ctx, 0)))
}

func method_ptr_Int32x16_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).TruncToInt8(reg.DirectCallArg[*q.Int32x16](ctx, 0)))
}

func method_Int32x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x16.Xor(reg.DirectCallArg[q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
}

func method_ptr_Int32x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x16).Xor(reg.DirectCallArg[*q.Int32x16](ctx, 0), reg.DirectCallArg[q.Int32x16](ctx, 1)))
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

func method_Int32x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Compress(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Int32x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Compress(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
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

func method_Int32x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatLookupMod(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_ptr_Int32x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatLookupMod(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_Int32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatOdd(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatOdd(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatSaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatSaturateToInt16(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatSaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatSaturateToInt16(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatSaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatSaturateToUint16(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatSaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatSaturateToUint16(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ConcatSubPairs(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ConcatSubPairs(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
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

func method_Int32x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Enlarge(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Enlarge(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Equal(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Equal(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Expand(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Int32x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Expand(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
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

func method_Int32x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.IsZero(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).IsZero(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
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

func method_Int32x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.OnesCount(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).OnesCount(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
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

func method_Int32x4_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SaturateToInt8(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SaturateToInt8(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SaturateToUint16(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SaturateToUint16(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.SaturateToUint8(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).SaturateToUint8(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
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

func method_Int32x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ShiftLeft(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Int32x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ShiftLeft(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Int32x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.ShiftRight(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Int32x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).ShiftRight(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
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

func method_Int32x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int32x4.StoreArrayMasked(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[*[4]int32](ctx, 1), reg.DirectCallArg[q.Mask32x4](ctx, 2))
}

func method_ptr_Int32x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int32x4).StoreArrayMasked(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[*[4]int32](ctx, 1), reg.DirectCallArg[q.Mask32x4](ctx, 2))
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

func method_Int32x4_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.TruncToInt8(reg.DirectCallArg[q.Int32x4](ctx, 0)))
}

func method_ptr_Int32x4_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).TruncToInt8(reg.DirectCallArg[*q.Int32x4](ctx, 0)))
}

func method_Int32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x4.Xor(reg.DirectCallArg[q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x4).Xor(reg.DirectCallArg[*q.Int32x4](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Abs(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Abs(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Add(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Add(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.And(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).And(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.AndNot(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).AndNot(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Compress(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Int32x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Compress(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Int32x8_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatAddPairsGrouped(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatAddPairsGrouped(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatEven(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatEven(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatLookupMod(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_ptr_Int32x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatLookupMod(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_Int32x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatOdd(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatOdd(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ConcatSaturateToInt16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatSaturateToInt16Grouped(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_ConcatSaturateToInt16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatSaturateToInt16Grouped(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ConcatSaturateToUint16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatSaturateToUint16Grouped(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_ConcatSaturateToUint16Grouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatSaturateToUint16Grouped(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConcatSubPairsGrouped(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConcatSubPairsGrouped(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConvertToFloat32(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConvertToFloat32(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConvertToFloat64(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConvertToFloat64(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ConvertToUint32(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ConvertToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ConvertToUint32(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Enlarge(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Enlarge(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Equal(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Equal(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Expand(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Int32x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Expand(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Int32x8_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ExtendToInt64(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ExtendToInt64(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Greater(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Greater(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.GreaterEqual(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).GreaterEqual(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Hi(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Hi(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.HiToLo(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).HiToLo(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.IfElse(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1), reg.DirectCallArg[q.Int32x8](ctx, 2)))
}

func method_ptr_Int32x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).IfElse(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1), reg.DirectCallArg[q.Int32x8](ctx, 2)))
}

func method_Int32x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.InterleaveHi(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).InterleaveHi(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.InterleaveLo(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).InterleaveLo(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.IsZero(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).IsZero(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.LeadingZeros(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).LeadingZeros(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Len(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Len(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Less(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Less(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.LessEqual(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).LessEqual(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Lo(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Lo(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.LookupMod(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Int32x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).LookupMod(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Int32x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Masked(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Int32x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Masked(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Int32x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Max(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Max(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Min(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Min(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Mul(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Mul(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Neg(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Neg(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Not(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Not(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.NotEqual(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).NotEqual(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.OnesCount(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).OnesCount(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Or(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Or(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ReduceMax(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ReduceMax(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ReduceMin(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ReduceMin(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ReduceSum(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ReduceSum(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.SaturateToInt16(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).SaturateToInt16(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.SaturateToInt8(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).SaturateToInt8(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.SaturateToUint16(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).SaturateToUint16(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.SaturateToUint8(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).SaturateToUint8(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.SetHi(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).SetHi(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.SetLo(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_ptr_Int32x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).SetLo(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x4](ctx, 1)))
}

func method_Int32x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ShiftAllLeft(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ShiftAllLeft(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ShiftAllRight(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int32x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ShiftAllRight(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int32x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ShiftLeft(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Int32x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ShiftLeft(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Int32x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ShiftRight(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Int32x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ShiftRight(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Int32x8_Store(ctx reg.DirectCallContext) {
	q.Int32x8.Store(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_ptr_Int32x8_Store(ctx reg.DirectCallContext) {
	(*q.Int32x8).Store(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1))
}

func method_Int32x8_StoreArray(ctx reg.DirectCallContext) {
	q.Int32x8.StoreArray(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[*[8]int32](ctx, 1))
}

func method_ptr_Int32x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int32x8).StoreArray(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[*[8]int32](ctx, 1))
}

func method_Int32x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int32x8.StoreArrayMasked(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[*[8]int32](ctx, 1), reg.DirectCallArg[q.Mask32x8](ctx, 2))
}

func method_ptr_Int32x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int32x8).StoreArrayMasked(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[*[8]int32](ctx, 1), reg.DirectCallArg[q.Mask32x8](ctx, 2))
}

func method_Int32x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.StorePart(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_ptr_Int32x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).StorePart(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[[]int32](ctx, 1)))
}

func method_Int32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.String(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).String(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Sub(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Sub(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_Int32x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ToBits(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ToBits(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.ToMask(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).ToMask(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.TruncToInt16(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).TruncToInt16(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.TruncToInt8(reg.DirectCallArg[q.Int32x8](ctx, 0)))
}

func method_ptr_Int32x8_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).TruncToInt8(reg.DirectCallArg[*q.Int32x8](ctx, 0)))
}

func method_Int32x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int32x8.Xor(reg.DirectCallArg[q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
}

func method_ptr_Int32x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int32x8).Xor(reg.DirectCallArg[*q.Int32x8](ctx, 0), reg.DirectCallArg[q.Int32x8](ctx, 1)))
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

func method_Int64x2_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Compress(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Int64x2_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Compress(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Int64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConcatEven(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConcatEven(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConcatLookupMod(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_ptr_Int64x2_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConcatLookupMod(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_Int64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConcatOdd(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConcatOdd(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ConvertToFloat32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ConvertToFloat32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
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

func method_Int64x2_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Enlarge(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Enlarge(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Equal(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Equal(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Expand(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Int64x2_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Expand(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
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

func method_Int64x2_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.IsZero(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).IsZero(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.LeadingZeros(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).LeadingZeros(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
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

func method_Int64x2_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Max(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Max(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Min(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Min(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x2_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Mul(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Mul(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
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

func method_Int64x2_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.OnesCount(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).OnesCount(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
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

func method_Int64x2_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToInt16(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToInt16(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToInt32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToInt32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToInt8(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToInt8(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToUint16(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToUint16(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToUint32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToUint32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.SaturateToUint8(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).SaturateToUint8(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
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

func method_Int64x2_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ShiftLeft(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Int64x2_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ShiftLeft(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Int64x2_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.ShiftRight(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Int64x2_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).ShiftRight(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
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

func method_Int64x2_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int64x2.StoreArrayMasked(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[*[2]int64](ctx, 1), reg.DirectCallArg[q.Mask64x2](ctx, 2))
}

func method_ptr_Int64x2_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int64x2).StoreArrayMasked(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[*[2]int64](ctx, 1), reg.DirectCallArg[q.Mask64x2](ctx, 2))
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

func method_Int64x2_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.TruncToInt16(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).TruncToInt16(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.TruncToInt32(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).TruncToInt32(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.TruncToInt8(reg.DirectCallArg[q.Int64x2](ctx, 0)))
}

func method_ptr_Int64x2_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).TruncToInt8(reg.DirectCallArg[*q.Int64x2](ctx, 0)))
}

func method_Int64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x2.Xor(reg.DirectCallArg[q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x2).Xor(reg.DirectCallArg[*q.Int64x2](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Abs(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Abs(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Add(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Add(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.And(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).And(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.AndNot(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).AndNot(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Compress(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Int64x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Compress(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Int64x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ConcatEven(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ConcatEven(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ConcatLookupMod(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_ptr_Int64x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ConcatLookupMod(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_Int64x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ConcatOdd(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ConcatOdd(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ConvertToFloat32(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ConvertToFloat32(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ConvertToFloat64(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ConvertToFloat64(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ConvertToUint64(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ConvertToUint64(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Enlarge(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Enlarge(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Equal(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Equal(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Expand(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Int64x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Expand(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Int64x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Greater(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Greater(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.GreaterEqual(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).GreaterEqual(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Hi(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Hi(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.HiToLo(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).HiToLo(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.IfElse(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1), reg.DirectCallArg[q.Int64x4](ctx, 2)))
}

func method_ptr_Int64x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).IfElse(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1), reg.DirectCallArg[q.Int64x4](ctx, 2)))
}

func method_Int64x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.InterleaveHi(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).InterleaveHi(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.InterleaveLo(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).InterleaveLo(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.IsZero(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).IsZero(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.LeadingZeros(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).LeadingZeros(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Len(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Len(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Less(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Less(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.LessEqual(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).LessEqual(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Lo(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Lo(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.LookupMod(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Int64x4_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).LookupMod(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Int64x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Masked(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Int64x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Masked(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Int64x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Max(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Max(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Min(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Min(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Mul(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Mul(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Neg(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Neg(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Not(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Not(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.NotEqual(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).NotEqual(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.OnesCount(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).OnesCount(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Or(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Or(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ReduceMax(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ReduceMax(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ReduceMin(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ReduceMin(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SaturateToInt16(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SaturateToInt16(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SaturateToInt32(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SaturateToInt32(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SaturateToInt8(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SaturateToInt8(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SaturateToUint16(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SaturateToUint16(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SaturateToUint32(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SaturateToUint32(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SaturateToUint8(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SaturateToUint8(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SetHi(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x4_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SetHi(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x4_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.SetLo(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_ptr_Int64x4_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).SetLo(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x2](ctx, 1)))
}

func method_Int64x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ShiftAllLeft(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ShiftAllLeft(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ShiftAllRight(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ShiftAllRight(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ShiftLeft(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Int64x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ShiftLeft(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Int64x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ShiftRight(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Int64x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ShiftRight(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Int64x4_Store(ctx reg.DirectCallContext) {
	q.Int64x4.Store(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_ptr_Int64x4_Store(ctx reg.DirectCallContext) {
	(*q.Int64x4).Store(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_Int64x4_StoreArray(ctx reg.DirectCallContext) {
	q.Int64x4.StoreArray(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[*[4]int64](ctx, 1))
}

func method_ptr_Int64x4_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int64x4).StoreArray(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[*[4]int64](ctx, 1))
}

func method_Int64x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int64x4.StoreArrayMasked(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[*[4]int64](ctx, 1), reg.DirectCallArg[q.Mask64x4](ctx, 2))
}

func method_ptr_Int64x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int64x4).StoreArrayMasked(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[*[4]int64](ctx, 1), reg.DirectCallArg[q.Mask64x4](ctx, 2))
}

func method_Int64x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.StorePart(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_ptr_Int64x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).StorePart(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_Int64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.String(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).String(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Sub(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Sub(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ToBits(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ToBits(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.ToMask(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).ToMask(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.TruncToInt16(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).TruncToInt16(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.TruncToInt32(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).TruncToInt32(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.TruncToInt8(reg.DirectCallArg[q.Int64x4](ctx, 0)))
}

func method_ptr_Int64x4_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).TruncToInt8(reg.DirectCallArg[*q.Int64x4](ctx, 0)))
}

func method_Int64x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x4.Xor(reg.DirectCallArg[q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x4).Xor(reg.DirectCallArg[*q.Int64x4](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Abs(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Abs(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Add(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Add(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.And(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).And(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.AndNot(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).AndNot(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Compress(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Int64x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Compress(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Int64x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ConcatEven(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ConcatEven(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ConcatLookupMod(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_ptr_Int64x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ConcatLookupMod(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_Int64x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ConcatOdd(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ConcatOdd(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ConvertToFloat32(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ConvertToFloat32(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ConvertToFloat64(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ConvertToFloat64(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ConvertToUint64(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ConvertToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ConvertToUint64(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Equal(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Equal(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Expand(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Int64x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Expand(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Int64x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Greater(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Greater(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.GreaterEqual(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).GreaterEqual(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Hi(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Hi(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.HiToLo(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).HiToLo(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.IfElse(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1), reg.DirectCallArg[q.Int64x8](ctx, 2)))
}

func method_ptr_Int64x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).IfElse(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1), reg.DirectCallArg[q.Int64x8](ctx, 2)))
}

func method_Int64x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.InterleaveHi(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).InterleaveHi(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.InterleaveLo(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).InterleaveLo(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.LeadingZeros(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).LeadingZeros(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Len(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Len(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Less(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Less(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.LessEqual(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).LessEqual(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Lo(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Lo(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.LookupMod(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Int64x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).LookupMod(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Int64x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Masked(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Int64x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Masked(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Int64x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Max(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Max(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Min(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Min(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Mul(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Mul(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Neg(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Neg(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Not(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Not(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.NotEqual(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).NotEqual(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.OnesCount(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).OnesCount(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Or(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Or(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ReduceMax(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ReduceMax(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ReduceMin(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ReduceMin(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SaturateToInt16(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_SaturateToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SaturateToInt16(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SaturateToInt32(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_SaturateToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SaturateToInt32(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SaturateToInt8(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_SaturateToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SaturateToInt8(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SaturateToUint16(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SaturateToUint16(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SaturateToUint32(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SaturateToUint32(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SaturateToUint8(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SaturateToUint8(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SetHi(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SetHi(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.SetLo(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_ptr_Int64x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).SetLo(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x4](ctx, 1)))
}

func method_Int64x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ShiftAllLeft(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ShiftAllLeft(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ShiftAllRight(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Int64x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ShiftAllRight(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Int64x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ShiftLeft(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Int64x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ShiftLeft(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Int64x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ShiftRight(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Int64x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ShiftRight(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Int64x8_Store(ctx reg.DirectCallContext) {
	q.Int64x8.Store(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_ptr_Int64x8_Store(ctx reg.DirectCallContext) {
	(*q.Int64x8).Store(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1))
}

func method_Int64x8_StoreArray(ctx reg.DirectCallContext) {
	q.Int64x8.StoreArray(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[*[8]int64](ctx, 1))
}

func method_ptr_Int64x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int64x8).StoreArray(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[*[8]int64](ctx, 1))
}

func method_Int64x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int64x8.StoreArrayMasked(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[*[8]int64](ctx, 1), reg.DirectCallArg[q.Mask64x8](ctx, 2))
}

func method_ptr_Int64x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int64x8).StoreArrayMasked(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[*[8]int64](ctx, 1), reg.DirectCallArg[q.Mask64x8](ctx, 2))
}

func method_Int64x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.StorePart(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_ptr_Int64x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).StorePart(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[[]int64](ctx, 1)))
}

func method_Int64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.String(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).String(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Sub(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Sub(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_Int64x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ToBits(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ToBits(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.ToMask(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).ToMask(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.TruncToInt16(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_TruncToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).TruncToInt16(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.TruncToInt32(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_TruncToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).TruncToInt32(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.TruncToInt8(reg.DirectCallArg[q.Int64x8](ctx, 0)))
}

func method_ptr_Int64x8_TruncToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).TruncToInt8(reg.DirectCallArg[*q.Int64x8](ctx, 0)))
}

func method_Int64x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int64x8.Xor(reg.DirectCallArg[q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
}

func method_ptr_Int64x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int64x8).Xor(reg.DirectCallArg[*q.Int64x8](ctx, 0), reg.DirectCallArg[q.Int64x8](ctx, 1)))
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

func method_Int8x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Compress(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Int8x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Compress(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Int8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatEven(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatEven(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ConcatLookupMod(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
}

func method_ptr_Int8x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ConcatLookupMod(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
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

func method_Int8x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Enlarge(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Enlarge(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Equal(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Equal(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.Expand(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Int8x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).Expand(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Int8x16_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ExtendToInt16(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ExtendToInt16(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ExtendToInt32(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ExtendToInt32(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
}

func method_Int8x16_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.ExtendToInt64(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).ExtendToInt64(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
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

func method_Int8x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.IsZero(reg.DirectCallArg[q.Int8x16](ctx, 0)))
}

func method_ptr_Int8x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).IsZero(reg.DirectCallArg[*q.Int8x16](ctx, 0)))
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

func method_Int8x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.LookupMod(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Int8x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).LookupMod(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Int8x16_LookupModOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x16.LookupModOrZero(reg.DirectCallArg[q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x16_LookupModOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x16).LookupModOrZero(reg.DirectCallArg[*q.Int8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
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

func method_Int8x32_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Abs(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Abs(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Add(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Add(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.AddSaturated(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).AddSaturated(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.And(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).And(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.AndNot(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).AndNot(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Compress(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Int8x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Compress(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Int8x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ConcatEven(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ConcatEven(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ConcatLookupMod(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1), reg.DirectCallArg[q.Uint8x32](ctx, 2)))
}

func method_ptr_Int8x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ConcatLookupMod(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1), reg.DirectCallArg[q.Uint8x32](ctx, 2)))
}

func method_Int8x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ConcatOdd(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ConcatOdd(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ConvertToUint8(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ConvertToUint8(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Enlarge(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Enlarge(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Equal(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Equal(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Expand(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Int8x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Expand(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Int8x32_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ExtendToInt16(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ExtendToInt16(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ExtendToInt32(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ExtendToInt32(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ExtendToInt64(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ExtendToInt64(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Greater(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Greater(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.GreaterEqual(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).GreaterEqual(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Hi(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Hi(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.HiToLo(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).HiToLo(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.IfElse(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1), reg.DirectCallArg[q.Int8x32](ctx, 2)))
}

func method_ptr_Int8x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).IfElse(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1), reg.DirectCallArg[q.Int8x32](ctx, 2)))
}

func method_Int8x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.InterleaveHi(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).InterleaveHi(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.InterleaveLo(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).InterleaveLo(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.IsZero(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).IsZero(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Len(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Len(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Less(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Less(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.LessEqual(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).LessEqual(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Lo(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Lo(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.LookupMod(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Int8x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).LookupMod(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Int8x32_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.LookupModOrZeroGrouped(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).LookupModOrZeroGrouped(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.LookupOrZero(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Int8x32_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).LookupOrZero(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Int8x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Masked(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Int8x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Masked(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Int8x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Max(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Max(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Min(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Min(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Mul(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Mul(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Neg(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Neg(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Not(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Not(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.NotEqual(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).NotEqual(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.OnesCount(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).OnesCount(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Or(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Or(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ReduceMax(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ReduceMax(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ReduceMin(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ReduceMin(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ReduceSum(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ReduceSum(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.SetHi(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).SetHi(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.SetLo(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Int8x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).SetLo(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Int8x32_Store(ctx reg.DirectCallContext) {
	q.Int8x32.Store(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_ptr_Int8x32_Store(ctx reg.DirectCallContext) {
	(*q.Int8x32).Store(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_Int8x32_StoreArray(ctx reg.DirectCallContext) {
	q.Int8x32.StoreArray(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[*[32]int8](ctx, 1))
}

func method_ptr_Int8x32_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int8x32).StoreArray(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[*[32]int8](ctx, 1))
}

func method_Int8x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.StorePart(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_ptr_Int8x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).StorePart(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_Int8x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.String(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).String(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Sub(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Sub(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.SubSaturated(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).SubSaturated(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ToBits(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ToBits(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.ToMask(reg.DirectCallArg[q.Int8x32](ctx, 0)))
}

func method_ptr_Int8x32_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).ToMask(reg.DirectCallArg[*q.Int8x32](ctx, 0)))
}

func method_Int8x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x32.Xor(reg.DirectCallArg[q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x32).Xor(reg.DirectCallArg[*q.Int8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x64_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Abs(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_Abs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Abs(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Add(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Add(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.AddSaturated(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).AddSaturated(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.And(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).And(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.AndNot(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).AndNot(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Compress(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Int8x64_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Compress(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Int8x64_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ConcatEven(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ConcatEven(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ConcatLookupMod(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1), reg.DirectCallArg[q.Uint8x64](ctx, 2)))
}

func method_ptr_Int8x64_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ConcatLookupMod(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1), reg.DirectCallArg[q.Uint8x64](ctx, 2)))
}

func method_Int8x64_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ConcatOdd(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ConcatOdd(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ConvertToUint8(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ConvertToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ConvertToUint8(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Equal(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Equal(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Expand(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Int8x64_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Expand(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Int8x64_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ExtendToInt16(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ExtendToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ExtendToInt16(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ExtendToInt32(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ExtendToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ExtendToInt32(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ExtendToInt64(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ExtendToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ExtendToInt64(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Greater(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Greater(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.GreaterEqual(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).GreaterEqual(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Hi(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Hi(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.HiToLo(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).HiToLo(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.IfElse(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1), reg.DirectCallArg[q.Int8x64](ctx, 2)))
}

func method_ptr_Int8x64_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).IfElse(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1), reg.DirectCallArg[q.Int8x64](ctx, 2)))
}

func method_Int8x64_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.InterleaveHi(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).InterleaveHi(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.InterleaveLo(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).InterleaveLo(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Len(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Len(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Less(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Less(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.LessEqual(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).LessEqual(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Lo(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Lo(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.LookupMod(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Int8x64_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).LookupMod(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Int8x64_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.LookupModOrZeroGrouped(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).LookupModOrZeroGrouped(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.LookupOrZero(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Int8x64_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).LookupOrZero(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Int8x64_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Masked(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Int8x64_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Masked(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Int8x64_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Max(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Max(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Min(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Min(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Mul(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Mul(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Neg(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_Neg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Neg(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Not(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Not(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.NotEqual(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).NotEqual(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.OnesCount(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).OnesCount(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Or(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Or(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ReduceMax(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ReduceMax(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ReduceMin(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ReduceMin(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ReduceSum(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ReduceSum(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.SetHi(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x64_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).SetHi(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x64_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.SetLo(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Int8x64_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).SetLo(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Int8x64_Store(ctx reg.DirectCallContext) {
	q.Int8x64.Store(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_ptr_Int8x64_Store(ctx reg.DirectCallContext) {
	(*q.Int8x64).Store(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1))
}

func method_Int8x64_StoreArray(ctx reg.DirectCallContext) {
	q.Int8x64.StoreArray(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[*[64]int8](ctx, 1))
}

func method_ptr_Int8x64_StoreArray(ctx reg.DirectCallContext) {
	(*q.Int8x64).StoreArray(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[*[64]int8](ctx, 1))
}

func method_Int8x64_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Int8x64.StoreArrayMasked(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[*[64]int8](ctx, 1), reg.DirectCallArg[q.Mask8x64](ctx, 2))
}

func method_ptr_Int8x64_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Int8x64).StoreArrayMasked(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[*[64]int8](ctx, 1), reg.DirectCallArg[q.Mask8x64](ctx, 2))
}

func method_Int8x64_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.StorePart(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_ptr_Int8x64_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).StorePart(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[[]int8](ctx, 1)))
}

func method_Int8x64_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.String(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).String(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Sub(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Sub(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.SubSaturated(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).SubSaturated(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Int8x64_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ToBits(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ToBits(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.ToMask(reg.DirectCallArg[q.Int8x64](ctx, 0)))
}

func method_ptr_Int8x64_ToMask(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).ToMask(reg.DirectCallArg[*q.Int8x64](ctx, 0)))
}

func method_Int8x64_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Int8x64.Xor(reg.DirectCallArg[q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Int8x64_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Int8x64).Xor(reg.DirectCallArg[*q.Int8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func func_LoadFloat32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x16(reg.DirectCallArg[[]float32](ctx, 0)))
}

func func_LoadFloat32x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x16Array(reg.DirectCallArg[*[16]float32](ctx, 0)))
}

func func_LoadFloat32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x4(reg.DirectCallArg[[]float32](ctx, 0)))
}

func func_LoadFloat32x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x4Array(reg.DirectCallArg[*[4]float32](ctx, 0)))
}

func func_LoadFloat32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x8(reg.DirectCallArg[[]float32](ctx, 0)))
}

func func_LoadFloat32x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat32x8Array(reg.DirectCallArg[*[8]float32](ctx, 0)))
}

func func_LoadFloat64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x2(reg.DirectCallArg[[]float64](ctx, 0)))
}

func func_LoadFloat64x2Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x2Array(reg.DirectCallArg[*[2]float64](ctx, 0)))
}

func func_LoadFloat64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x4(reg.DirectCallArg[[]float64](ctx, 0)))
}

func func_LoadFloat64x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x4Array(reg.DirectCallArg[*[4]float64](ctx, 0)))
}

func func_LoadFloat64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x8(reg.DirectCallArg[[]float64](ctx, 0)))
}

func func_LoadFloat64x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadFloat64x8Array(reg.DirectCallArg[*[8]float64](ctx, 0)))
}

func func_LoadInt16x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x16(reg.DirectCallArg[[]int16](ctx, 0)))
}

func func_LoadInt16x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x16Array(reg.DirectCallArg[*[16]int16](ctx, 0)))
}

func func_LoadInt16x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x32(reg.DirectCallArg[[]int16](ctx, 0)))
}

func func_LoadInt16x32Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x32Array(reg.DirectCallArg[*[32]int16](ctx, 0)))
}

func func_LoadInt16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x8(reg.DirectCallArg[[]int16](ctx, 0)))
}

func func_LoadInt16x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt16x8Array(reg.DirectCallArg[*[8]int16](ctx, 0)))
}

func func_LoadInt32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x16(reg.DirectCallArg[[]int32](ctx, 0)))
}

func func_LoadInt32x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x16Array(reg.DirectCallArg[*[16]int32](ctx, 0)))
}

func func_LoadInt32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x4(reg.DirectCallArg[[]int32](ctx, 0)))
}

func func_LoadInt32x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x4Array(reg.DirectCallArg[*[4]int32](ctx, 0)))
}

func func_LoadInt32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x8(reg.DirectCallArg[[]int32](ctx, 0)))
}

func func_LoadInt32x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt32x8Array(reg.DirectCallArg[*[8]int32](ctx, 0)))
}

func func_LoadInt64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x2(reg.DirectCallArg[[]int64](ctx, 0)))
}

func func_LoadInt64x2Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x2Array(reg.DirectCallArg[*[2]int64](ctx, 0)))
}

func func_LoadInt64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x4(reg.DirectCallArg[[]int64](ctx, 0)))
}

func func_LoadInt64x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x4Array(reg.DirectCallArg[*[4]int64](ctx, 0)))
}

func func_LoadInt64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x8(reg.DirectCallArg[[]int64](ctx, 0)))
}

func func_LoadInt64x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt64x8Array(reg.DirectCallArg[*[8]int64](ctx, 0)))
}

func func_LoadInt8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x16(reg.DirectCallArg[[]int8](ctx, 0)))
}

func func_LoadInt8x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x16Array(reg.DirectCallArg[*[16]int8](ctx, 0)))
}

func func_LoadInt8x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x32(reg.DirectCallArg[[]int8](ctx, 0)))
}

func func_LoadInt8x32Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x32Array(reg.DirectCallArg[*[32]int8](ctx, 0)))
}

func func_LoadInt8x64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x64(reg.DirectCallArg[[]int8](ctx, 0)))
}

func func_LoadInt8x64Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadInt8x64Array(reg.DirectCallArg[*[64]int8](ctx, 0)))
}

func func_LoadUint16x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x16(reg.DirectCallArg[[]uint16](ctx, 0)))
}

func func_LoadUint16x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x16Array(reg.DirectCallArg[*[16]uint16](ctx, 0)))
}

func func_LoadUint16x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x32(reg.DirectCallArg[[]uint16](ctx, 0)))
}

func func_LoadUint16x32Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x32Array(reg.DirectCallArg[*[32]uint16](ctx, 0)))
}

func func_LoadUint16x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x8(reg.DirectCallArg[[]uint16](ctx, 0)))
}

func func_LoadUint16x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint16x8Array(reg.DirectCallArg[*[8]uint16](ctx, 0)))
}

func func_LoadUint32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x16(reg.DirectCallArg[[]uint32](ctx, 0)))
}

func func_LoadUint32x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x16Array(reg.DirectCallArg[*[16]uint32](ctx, 0)))
}

func func_LoadUint32x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x4(reg.DirectCallArg[[]uint32](ctx, 0)))
}

func func_LoadUint32x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x4Array(reg.DirectCallArg[*[4]uint32](ctx, 0)))
}

func func_LoadUint32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x8(reg.DirectCallArg[[]uint32](ctx, 0)))
}

func func_LoadUint32x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint32x8Array(reg.DirectCallArg[*[8]uint32](ctx, 0)))
}

func func_LoadUint64x2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x2(reg.DirectCallArg[[]uint64](ctx, 0)))
}

func func_LoadUint64x2Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x2Array(reg.DirectCallArg[*[2]uint64](ctx, 0)))
}

func func_LoadUint64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x4(reg.DirectCallArg[[]uint64](ctx, 0)))
}

func func_LoadUint64x4Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x4Array(reg.DirectCallArg[*[4]uint64](ctx, 0)))
}

func func_LoadUint64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x8(reg.DirectCallArg[[]uint64](ctx, 0)))
}

func func_LoadUint64x8Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint64x8Array(reg.DirectCallArg[*[8]uint64](ctx, 0)))
}

func func_LoadUint8x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x16(reg.DirectCallArg[[]uint8](ctx, 0)))
}

func func_LoadUint8x16Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x16Array(reg.DirectCallArg[*[16]uint8](ctx, 0)))
}

func func_LoadUint8x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x32(reg.DirectCallArg[[]uint8](ctx, 0)))
}

func func_LoadUint8x32Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x32Array(reg.DirectCallArg[*[32]uint8](ctx, 0)))
}

func func_LoadUint8x64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x64(reg.DirectCallArg[[]uint8](ctx, 0)))
}

func func_LoadUint8x64Array(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadUint8x64Array(reg.DirectCallArg[*[64]uint8](ctx, 0)))
}

func method_Mask16x16_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.All(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).All(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.And(reg.DirectCallArg[q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Mask16x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).And(reg.DirectCallArg[*q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Mask16x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.AndNot(reg.DirectCallArg[q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Mask16x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).AndNot(reg.DirectCallArg[*q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Mask16x16_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.Any(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).Any(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.None(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).None(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.Not(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).Not(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.Or(reg.DirectCallArg[q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Mask16x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).Or(reg.DirectCallArg[*q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Mask16x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.String(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).String(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.ToBits(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).ToBits(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_ToInt16x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.ToInt16x16(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_ToInt16x16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).ToInt16x16(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.TrailingZeros(reg.DirectCallArg[q.Mask16x16](ctx, 0)))
}

func method_ptr_Mask16x16_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).TrailingZeros(reg.DirectCallArg[*q.Mask16x16](ctx, 0)))
}

func method_Mask16x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16.Xor(reg.DirectCallArg[q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Mask16x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x16).Xor(reg.DirectCallArg[*q.Mask16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func func_Mask16x16FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x16FromBits(reg.DirectCallArg[uint16](ctx, 0)))
}

func method_Mask16x32_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.All(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).All(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.And(reg.DirectCallArg[q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Mask16x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).And(reg.DirectCallArg[*q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Mask16x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.AndNot(reg.DirectCallArg[q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Mask16x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).AndNot(reg.DirectCallArg[*q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Mask16x32_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.Any(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).Any(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.None(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).None(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.Not(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).Not(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.Or(reg.DirectCallArg[q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Mask16x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).Or(reg.DirectCallArg[*q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Mask16x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.String(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).String(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.ToBits(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).ToBits(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_ToInt16x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.ToInt16x32(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_ToInt16x32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).ToInt16x32(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.TrailingZeros(reg.DirectCallArg[q.Mask16x32](ctx, 0)))
}

func method_ptr_Mask16x32_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).TrailingZeros(reg.DirectCallArg[*q.Mask16x32](ctx, 0)))
}

func method_Mask16x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32.Xor(reg.DirectCallArg[q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Mask16x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x32).Xor(reg.DirectCallArg[*q.Mask16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func func_Mask16x32FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x32FromBits(reg.DirectCallArg[uint32](ctx, 0)))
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

func method_Mask16x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8.ToBits(reg.DirectCallArg[q.Mask16x8](ctx, 0)))
}

func method_ptr_Mask16x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask16x8).ToBits(reg.DirectCallArg[*q.Mask16x8](ctx, 0)))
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

func func_Mask16x8FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask16x8FromBits(reg.DirectCallArg[uint8](ctx, 0)))
}

func method_Mask32x16_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.All(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).All(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.And(reg.DirectCallArg[q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Mask32x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).And(reg.DirectCallArg[*q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Mask32x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.AndNot(reg.DirectCallArg[q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Mask32x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).AndNot(reg.DirectCallArg[*q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Mask32x16_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.Any(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).Any(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.None(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).None(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.Not(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).Not(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.Or(reg.DirectCallArg[q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Mask32x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).Or(reg.DirectCallArg[*q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Mask32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.String(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).String(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.ToBits(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).ToBits(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_ToInt32x16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.ToInt32x16(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_ToInt32x16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).ToInt32x16(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.TrailingZeros(reg.DirectCallArg[q.Mask32x16](ctx, 0)))
}

func method_ptr_Mask32x16_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).TrailingZeros(reg.DirectCallArg[*q.Mask32x16](ctx, 0)))
}

func method_Mask32x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16.Xor(reg.DirectCallArg[q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Mask32x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x16).Xor(reg.DirectCallArg[*q.Mask32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func func_Mask32x16FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x16FromBits(reg.DirectCallArg[uint16](ctx, 0)))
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

func method_Mask32x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4.ToBits(reg.DirectCallArg[q.Mask32x4](ctx, 0)))
}

func method_ptr_Mask32x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x4).ToBits(reg.DirectCallArg[*q.Mask32x4](ctx, 0)))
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

func func_Mask32x4FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x4FromBits(reg.DirectCallArg[uint8](ctx, 0)))
}

func method_Mask32x8_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.All(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).All(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.And(reg.DirectCallArg[q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Mask32x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).And(reg.DirectCallArg[*q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Mask32x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.AndNot(reg.DirectCallArg[q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Mask32x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).AndNot(reg.DirectCallArg[*q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Mask32x8_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.Any(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).Any(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.None(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).None(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.Not(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).Not(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.Or(reg.DirectCallArg[q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Mask32x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).Or(reg.DirectCallArg[*q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Mask32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.String(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).String(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.ToBits(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).ToBits(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_ToInt32x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.ToInt32x8(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_ToInt32x8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).ToInt32x8(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.TrailingZeros(reg.DirectCallArg[q.Mask32x8](ctx, 0)))
}

func method_ptr_Mask32x8_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).TrailingZeros(reg.DirectCallArg[*q.Mask32x8](ctx, 0)))
}

func method_Mask32x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8.Xor(reg.DirectCallArg[q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Mask32x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask32x8).Xor(reg.DirectCallArg[*q.Mask32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func func_Mask32x8FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask32x8FromBits(reg.DirectCallArg[uint8](ctx, 0)))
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

func method_Mask64x2_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2.ToBits(reg.DirectCallArg[q.Mask64x2](ctx, 0)))
}

func method_ptr_Mask64x2_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x2).ToBits(reg.DirectCallArg[*q.Mask64x2](ctx, 0)))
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

func func_Mask64x2FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x2FromBits(reg.DirectCallArg[uint8](ctx, 0)))
}

func method_Mask64x4_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.All(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).All(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.And(reg.DirectCallArg[q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Mask64x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).And(reg.DirectCallArg[*q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Mask64x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.AndNot(reg.DirectCallArg[q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Mask64x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).AndNot(reg.DirectCallArg[*q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Mask64x4_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.Any(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).Any(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.None(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).None(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.Not(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).Not(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.Or(reg.DirectCallArg[q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Mask64x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).Or(reg.DirectCallArg[*q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Mask64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.String(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).String(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.ToBits(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).ToBits(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_ToInt64x4(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.ToInt64x4(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_ToInt64x4(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).ToInt64x4(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.TrailingZeros(reg.DirectCallArg[q.Mask64x4](ctx, 0)))
}

func method_ptr_Mask64x4_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).TrailingZeros(reg.DirectCallArg[*q.Mask64x4](ctx, 0)))
}

func method_Mask64x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4.Xor(reg.DirectCallArg[q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Mask64x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x4).Xor(reg.DirectCallArg[*q.Mask64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func func_Mask64x4FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x4FromBits(reg.DirectCallArg[uint8](ctx, 0)))
}

func method_Mask64x8_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.All(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).All(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.And(reg.DirectCallArg[q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Mask64x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).And(reg.DirectCallArg[*q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Mask64x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.AndNot(reg.DirectCallArg[q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Mask64x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).AndNot(reg.DirectCallArg[*q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Mask64x8_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.Any(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).Any(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.None(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).None(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.Not(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).Not(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.Or(reg.DirectCallArg[q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Mask64x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).Or(reg.DirectCallArg[*q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Mask64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.String(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).String(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.ToBits(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).ToBits(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_ToInt64x8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.ToInt64x8(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_ToInt64x8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).ToInt64x8(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.TrailingZeros(reg.DirectCallArg[q.Mask64x8](ctx, 0)))
}

func method_ptr_Mask64x8_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).TrailingZeros(reg.DirectCallArg[*q.Mask64x8](ctx, 0)))
}

func method_Mask64x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8.Xor(reg.DirectCallArg[q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Mask64x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask64x8).Xor(reg.DirectCallArg[*q.Mask64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func func_Mask64x8FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask64x8FromBits(reg.DirectCallArg[uint8](ctx, 0)))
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

func method_Mask8x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16.ToBits(reg.DirectCallArg[q.Mask8x16](ctx, 0)))
}

func method_ptr_Mask8x16_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x16).ToBits(reg.DirectCallArg[*q.Mask8x16](ctx, 0)))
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

func func_Mask8x16FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x16FromBits(reg.DirectCallArg[uint16](ctx, 0)))
}

func method_Mask8x32_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.All(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).All(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.And(reg.DirectCallArg[q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Mask8x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).And(reg.DirectCallArg[*q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Mask8x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.AndNot(reg.DirectCallArg[q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Mask8x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).AndNot(reg.DirectCallArg[*q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Mask8x32_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.Any(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).Any(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.None(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).None(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.Not(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).Not(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.Or(reg.DirectCallArg[q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Mask8x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).Or(reg.DirectCallArg[*q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Mask8x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.String(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).String(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.ToBits(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).ToBits(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_ToInt8x32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.ToInt8x32(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_ToInt8x32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).ToInt8x32(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.TrailingZeros(reg.DirectCallArg[q.Mask8x32](ctx, 0)))
}

func method_ptr_Mask8x32_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).TrailingZeros(reg.DirectCallArg[*q.Mask8x32](ctx, 0)))
}

func method_Mask8x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32.Xor(reg.DirectCallArg[q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Mask8x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x32).Xor(reg.DirectCallArg[*q.Mask8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func func_Mask8x32FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x32FromBits(reg.DirectCallArg[uint32](ctx, 0)))
}

func method_Mask8x64_All(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.All(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).All(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.And(reg.DirectCallArg[q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Mask8x64_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).And(reg.DirectCallArg[*q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Mask8x64_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.AndNot(reg.DirectCallArg[q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Mask8x64_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).AndNot(reg.DirectCallArg[*q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Mask8x64_Any(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.Any(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_Any(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).Any(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_None(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.None(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_None(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).None(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.Not(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).Not(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.Or(reg.DirectCallArg[q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Mask8x64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).Or(reg.DirectCallArg[*q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Mask8x64_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.String(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).String(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.ToBits(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_ToBits(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).ToBits(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_ToInt8x64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.ToInt8x64(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_ToInt8x64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).ToInt8x64(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.TrailingZeros(reg.DirectCallArg[q.Mask8x64](ctx, 0)))
}

func method_ptr_Mask8x64_TrailingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).TrailingZeros(reg.DirectCallArg[*q.Mask8x64](ctx, 0)))
}

func method_Mask8x64_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64.Xor(reg.DirectCallArg[q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Mask8x64_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Mask8x64).Xor(reg.DirectCallArg[*q.Mask8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func func_Mask8x64FromBits(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Mask8x64FromBits(reg.DirectCallArg[uint64](ctx, 0)))
}

func method_Uint16x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Add(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Add(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.AddSaturated(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).AddSaturated(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.And(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).And(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.AndNot(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).AndNot(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Average(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Average(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.BitsToInt16(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).BitsToInt16(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Compress(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Compress(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Uint16x16_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ConcatAddPairsGrouped(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ConcatAddPairsGrouped(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ConcatEven(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ConcatEven(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ConcatLookupMod(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1), reg.DirectCallArg[q.Uint16x16](ctx, 2)))
}

func method_ptr_Uint16x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ConcatLookupMod(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1), reg.DirectCallArg[q.Uint16x16](ctx, 2)))
}

func method_Uint16x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ConcatOdd(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ConcatOdd(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ConcatSubPairsGrouped(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ConcatSubPairsGrouped(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ConvertToInt16(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ConvertToInt16(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Enlarge(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Enlarge(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Equal(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Equal(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Expand(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Expand(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Uint16x16_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ExtendToUint32(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ExtendToUint32(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ExtendToUint64(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ExtendToUint64(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Greater(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Greater(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.GreaterEqual(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).GreaterEqual(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Hi(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Hi(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.HiToLo(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).HiToLo(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.IfElse(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1), reg.DirectCallArg[q.Uint16x16](ctx, 2)))
}

func method_ptr_Uint16x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).IfElse(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1), reg.DirectCallArg[q.Uint16x16](ctx, 2)))
}

func method_Uint16x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.InterleaveHi(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).InterleaveHi(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.InterleaveLo(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).InterleaveLo(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.IsZero(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).IsZero(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Len(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Len(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Less(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Less(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.LessEqual(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).LessEqual(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Lo(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Lo(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.LookupMod(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).LookupMod(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Masked(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Masked(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Mask16x16](ctx, 1)))
}

func method_Uint16x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Max(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Max(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Min(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Min(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Mul(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Mul(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Not(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Not(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.NotEqual(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).NotEqual(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.OnesCount(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).OnesCount(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Or(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Or(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ReduceMax(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ReduceMax(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ReduceMin(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ReduceMin(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ReduceSum(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ReduceSum(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ReshapeToUint32s(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ReshapeToUint32s(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ReshapeToUint64s(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ReshapeToUint64s(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ReshapeToUint8s(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ReshapeToUint8s(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.RotateAllLeft(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x16_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).RotateAllLeft(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x16_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.RotateAllRight(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x16_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).RotateAllRight(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.SaturateToUint8(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).SaturateToUint8(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.SetHi(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).SetHi(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.SetLo(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).SetLo(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ShiftAllLeft(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ShiftAllLeft(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ShiftAllRight(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ShiftAllRight(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ShiftLeft(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ShiftLeft(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.ShiftRight(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).ShiftRight(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_Store(ctx reg.DirectCallContext) {
	q.Uint16x16.Store(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_ptr_Uint16x16_Store(ctx reg.DirectCallContext) {
	(*q.Uint16x16).Store(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_Uint16x16_StoreArray(ctx reg.DirectCallContext) {
	q.Uint16x16.StoreArray(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[*[16]uint16](ctx, 1))
}

func method_ptr_Uint16x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint16x16).StoreArray(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[*[16]uint16](ctx, 1))
}

func method_Uint16x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.StorePart(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_ptr_Uint16x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).StorePart(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_Uint16x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.String(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).String(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Sub(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Sub(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.SubSaturated(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).SubSaturated(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x16_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.TruncToUint8(reg.DirectCallArg[q.Uint16x16](ctx, 0)))
}

func method_ptr_Uint16x16_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).TruncToUint8(reg.DirectCallArg[*q.Uint16x16](ctx, 0)))
}

func method_Uint16x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x16.Xor(reg.DirectCallArg[q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x16).Xor(reg.DirectCallArg[*q.Uint16x16](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Add(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Add(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.AddSaturated(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).AddSaturated(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.And(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).And(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.AndNot(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).AndNot(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Average(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Average(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.BitsToInt16(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_BitsToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).BitsToInt16(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Compress(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Compress(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Uint16x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ConcatEven(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ConcatEven(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ConcatLookupMod(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1), reg.DirectCallArg[q.Uint16x32](ctx, 2)))
}

func method_ptr_Uint16x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ConcatLookupMod(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1), reg.DirectCallArg[q.Uint16x32](ctx, 2)))
}

func method_Uint16x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ConcatOdd(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ConcatOdd(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ConvertToInt16(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ConvertToInt16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ConvertToInt16(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Equal(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Equal(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Expand(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Expand(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Uint16x32_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ExtendToUint32(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ExtendToUint32(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ExtendToUint64(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ExtendToUint64(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Greater(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Greater(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.GreaterEqual(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).GreaterEqual(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Hi(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Hi(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.HiToLo(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).HiToLo(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.IfElse(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1), reg.DirectCallArg[q.Uint16x32](ctx, 2)))
}

func method_ptr_Uint16x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).IfElse(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1), reg.DirectCallArg[q.Uint16x32](ctx, 2)))
}

func method_Uint16x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.InterleaveHi(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).InterleaveHi(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.InterleaveLo(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).InterleaveLo(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Len(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Len(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Less(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Less(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.LessEqual(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).LessEqual(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Lo(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Lo(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.LookupMod(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).LookupMod(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Masked(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Masked(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Mask16x32](ctx, 1)))
}

func method_Uint16x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Max(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Max(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Min(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Min(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Mul(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Mul(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Not(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Not(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.NotEqual(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).NotEqual(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.OnesCount(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).OnesCount(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Or(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Or(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ReduceMax(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ReduceMax(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ReduceMin(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ReduceMin(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ReduceSum(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ReduceSum(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ReshapeToUint32s(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ReshapeToUint32s(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ReshapeToUint64s(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ReshapeToUint64s(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ReshapeToUint8s(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ReshapeToUint8s(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.RotateAllLeft(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x32_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).RotateAllLeft(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x32_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.RotateAllRight(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x32_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).RotateAllRight(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x32_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.SaturateToUint8(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).SaturateToUint8(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.SetHi(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).SetHi(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.SetLo(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_ptr_Uint16x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).SetLo(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x16](ctx, 1)))
}

func method_Uint16x32_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ShiftAllLeft(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x32_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ShiftAllLeft(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x32_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ShiftAllRight(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint16x32_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ShiftAllRight(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint16x32_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ShiftLeft(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ShiftLeft(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.ShiftRight(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).ShiftRight(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_Store(ctx reg.DirectCallContext) {
	q.Uint16x32.Store(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_ptr_Uint16x32_Store(ctx reg.DirectCallContext) {
	(*q.Uint16x32).Store(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1))
}

func method_Uint16x32_StoreArray(ctx reg.DirectCallContext) {
	q.Uint16x32.StoreArray(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[*[32]uint16](ctx, 1))
}

func method_ptr_Uint16x32_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint16x32).StoreArray(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[*[32]uint16](ctx, 1))
}

func method_Uint16x32_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint16x32.StoreArrayMasked(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[*[32]uint16](ctx, 1), reg.DirectCallArg[q.Mask16x32](ctx, 2))
}

func method_ptr_Uint16x32_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint16x32).StoreArrayMasked(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[*[32]uint16](ctx, 1), reg.DirectCallArg[q.Mask16x32](ctx, 2))
}

func method_Uint16x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.StorePart(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_ptr_Uint16x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).StorePart(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[[]uint16](ctx, 1)))
}

func method_Uint16x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.String(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).String(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Sub(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Sub(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.SubSaturated(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).SubSaturated(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_Uint16x32_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.TruncToUint8(reg.DirectCallArg[q.Uint16x32](ctx, 0)))
}

func method_ptr_Uint16x32_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).TruncToUint8(reg.DirectCallArg[*q.Uint16x32](ctx, 0)))
}

func method_Uint16x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x32.Xor(reg.DirectCallArg[q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
}

func method_ptr_Uint16x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x32).Xor(reg.DirectCallArg[*q.Uint16x32](ctx, 0), reg.DirectCallArg[q.Uint16x32](ctx, 1)))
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

func method_Uint16x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Compress(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Compress(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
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

func method_Uint16x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatLookupMod(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_ptr_Uint16x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatLookupMod(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1), reg.DirectCallArg[q.Uint16x8](ctx, 2)))
}

func method_Uint16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatOdd(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatOdd(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ConcatSubPairs(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ConcatSubPairs(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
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

func method_Uint16x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Enlarge(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Enlarge(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Equal(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Equal(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.Expand(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_ptr_Uint16x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).Expand(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Mask16x8](ctx, 1)))
}

func method_Uint16x8_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ExtendToUint32(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ExtendToUint32(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
}

func method_Uint16x8_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ExtendToUint64(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ExtendToUint64(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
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

func method_Uint16x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.IsZero(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).IsZero(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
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

func method_Uint16x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.LookupMod(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).LookupMod(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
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

func method_Uint16x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.OnesCount(reg.DirectCallArg[q.Uint16x8](ctx, 0)))
}

func method_ptr_Uint16x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).OnesCount(reg.DirectCallArg[*q.Uint16x8](ctx, 0)))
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

func method_Uint16x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ShiftLeft(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ShiftLeft(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_Uint16x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint16x8.ShiftRight(reg.DirectCallArg[q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
}

func method_ptr_Uint16x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint16x8).ShiftRight(reg.DirectCallArg[*q.Uint16x8](ctx, 0), reg.DirectCallArg[q.Uint16x8](ctx, 1)))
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

func method_Uint32x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Add(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Add(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.And(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).And(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.AndNot(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).AndNot(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.BitsToFloat32(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).BitsToFloat32(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.BitsToInt32(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).BitsToInt32(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Compress(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Compress(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Uint32x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ConcatEven(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ConcatEven(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ConcatLookupMod(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_ptr_Uint32x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ConcatLookupMod(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_Uint32x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ConcatOdd(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ConcatOdd(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ConvertToFloat32(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ConvertToFloat32(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ConvertToFloat64(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ConvertToFloat64(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ConvertToInt32(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ConvertToInt32(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Equal(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Equal(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Expand(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Expand(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Uint32x16_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ExtendToUint64(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ExtendToUint64(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Greater(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Greater(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.GreaterEqual(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).GreaterEqual(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Hi(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Hi(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.HiToLo(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).HiToLo(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.IfElse(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_ptr_Uint32x16_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).IfElse(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1), reg.DirectCallArg[q.Uint32x16](ctx, 2)))
}

func method_Uint32x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.InterleaveHi(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).InterleaveHi(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.InterleaveLo(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).InterleaveLo(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.LeadingZeros(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).LeadingZeros(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Len(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Len(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Less(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Less(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.LessEqual(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).LessEqual(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Lo(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Lo(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.LookupMod(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).LookupMod(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Masked(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Masked(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Mask32x16](ctx, 1)))
}

func method_Uint32x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Max(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Max(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Min(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Min(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Mul(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Mul(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Not(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Not(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.NotEqual(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).NotEqual(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.OnesCount(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).OnesCount(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Or(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Or(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ReduceMax(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ReduceMax(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ReduceMin(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ReduceMin(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ReduceSum(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ReduceSum(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ReshapeToUint16s(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ReshapeToUint16s(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ReshapeToUint64s(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ReshapeToUint64s(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ReshapeToUint8s(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ReshapeToUint8s(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.RotateAllLeft(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x16_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).RotateAllLeft(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x16_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.RotateAllRight(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x16_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).RotateAllRight(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x16_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.RotateLeft(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).RotateLeft(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.RotateRight(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).RotateRight(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.SaturateToUint16(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).SaturateToUint16(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.SaturateToUint8(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).SaturateToUint8(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.SetHi(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x16_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).SetHi(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.SetLo(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x16_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).SetLo(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ShiftAllLeft(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x16_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ShiftAllLeft(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ShiftAllRight(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x16_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ShiftAllRight(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ShiftLeft(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ShiftLeft(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.ShiftRight(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).ShiftRight(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_Store(ctx reg.DirectCallContext) {
	q.Uint32x16.Store(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_ptr_Uint32x16_Store(ctx reg.DirectCallContext) {
	(*q.Uint32x16).Store(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_Uint32x16_StoreArray(ctx reg.DirectCallContext) {
	q.Uint32x16.StoreArray(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[*[16]uint32](ctx, 1))
}

func method_ptr_Uint32x16_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint32x16).StoreArray(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[*[16]uint32](ctx, 1))
}

func method_Uint32x16_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint32x16.StoreArrayMasked(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[*[16]uint32](ctx, 1), reg.DirectCallArg[q.Mask32x16](ctx, 2))
}

func method_ptr_Uint32x16_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint32x16).StoreArrayMasked(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[*[16]uint32](ctx, 1), reg.DirectCallArg[q.Mask32x16](ctx, 2))
}

func method_Uint32x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.StorePart(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_ptr_Uint32x16_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).StorePart(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_Uint32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.String(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).String(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Sub(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Sub(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x16_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.TruncToUint16(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).TruncToUint16(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.TruncToUint8(reg.DirectCallArg[q.Uint32x16](ctx, 0)))
}

func method_ptr_Uint32x16_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).TruncToUint8(reg.DirectCallArg[*q.Uint32x16](ctx, 0)))
}

func method_Uint32x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x16.Xor(reg.DirectCallArg[q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_ptr_Uint32x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x16).Xor(reg.DirectCallArg[*q.Uint32x16](ctx, 0), reg.DirectCallArg[q.Uint32x16](ctx, 1)))
}

func method_Uint32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Add(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Add(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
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

func method_Uint32x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Compress(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Compress(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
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

func method_Uint32x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatLookupMod(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_ptr_Uint32x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatLookupMod(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1), reg.DirectCallArg[q.Uint32x4](ctx, 2)))
}

func method_Uint32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatOdd(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatOdd(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConcatSubPairs(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ConcatSubPairs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConcatSubPairs(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConvertToFloat32(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConvertToFloat32(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ConvertToFloat64(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ConvertToFloat64(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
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

func method_Uint32x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Enlarge(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Enlarge(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Equal(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Equal(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Expand(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Expand(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Mask32x4](ctx, 1)))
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

func method_Uint32x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.IsZero(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).IsZero(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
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

func method_Uint32x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.OnesCount(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).OnesCount(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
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

func method_Uint32x4_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.RotateLeft(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).RotateLeft(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.RotateRight(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).RotateRight(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.SaturateToUint16(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).SaturateToUint16(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.SaturateToUint8(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).SaturateToUint8(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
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

func method_Uint32x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ShiftLeft(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ShiftLeft(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.ShiftRight(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).ShiftRight(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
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

func method_Uint32x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint32x4.StoreArrayMasked(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[*[4]uint32](ctx, 1), reg.DirectCallArg[q.Mask32x4](ctx, 2))
}

func method_ptr_Uint32x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint32x4).StoreArrayMasked(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[*[4]uint32](ctx, 1), reg.DirectCallArg[q.Mask32x4](ctx, 2))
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

func method_Uint32x4_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.TruncToUint16(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).TruncToUint16(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.TruncToUint8(reg.DirectCallArg[q.Uint32x4](ctx, 0)))
}

func method_ptr_Uint32x4_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).TruncToUint8(reg.DirectCallArg[*q.Uint32x4](ctx, 0)))
}

func method_Uint32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x4.Xor(reg.DirectCallArg[q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x4).Xor(reg.DirectCallArg[*q.Uint32x4](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Add(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Add(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.And(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).And(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.AndNot(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).AndNot(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.BitsToFloat32(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_BitsToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).BitsToFloat32(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.BitsToInt32(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_BitsToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).BitsToInt32(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Compress(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Compress(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Uint32x8_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConcatAddPairsGrouped(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_ConcatAddPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConcatAddPairsGrouped(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConcatEven(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConcatEven(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConcatLookupMod(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_ptr_Uint32x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConcatLookupMod(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_Uint32x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConcatOdd(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConcatOdd(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConcatSubPairsGrouped(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_ConcatSubPairsGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConcatSubPairsGrouped(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConvertToFloat32(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConvertToFloat32(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConvertToFloat64(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConvertToFloat64(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ConvertToInt32(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ConvertToInt32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ConvertToInt32(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Enlarge(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Enlarge(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Equal(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Equal(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Expand(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Expand(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Uint32x8_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ExtendToUint64(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ExtendToUint64(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Greater(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Greater(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.GreaterEqual(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).GreaterEqual(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Hi(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Hi(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.HiToLo(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).HiToLo(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.IfElse(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_ptr_Uint32x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).IfElse(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1), reg.DirectCallArg[q.Uint32x8](ctx, 2)))
}

func method_Uint32x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.InterleaveHi(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).InterleaveHi(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.InterleaveLo(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).InterleaveLo(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.IsZero(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).IsZero(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.LeadingZeros(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).LeadingZeros(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Len(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Len(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Less(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Less(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.LessEqual(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).LessEqual(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Lo(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Lo(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.LookupMod(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).LookupMod(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Masked(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Masked(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Mask32x8](ctx, 1)))
}

func method_Uint32x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Max(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Max(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Min(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Min(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Mul(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Mul(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Not(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Not(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.NotEqual(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).NotEqual(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.OnesCount(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).OnesCount(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Or(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Or(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ReduceMax(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ReduceMax(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ReduceMin(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ReduceMin(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ReduceSum(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ReduceSum(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ReshapeToUint16s(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ReshapeToUint16s(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ReshapeToUint64s(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ReshapeToUint64s(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ReshapeToUint8s(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ReshapeToUint8s(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.RotateAllLeft(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x8_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).RotateAllLeft(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x8_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.RotateAllRight(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x8_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).RotateAllRight(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x8_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.RotateLeft(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).RotateLeft(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.RotateRight(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).RotateRight(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.SaturateToUint16(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).SaturateToUint16(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.SaturateToUint8(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).SaturateToUint8(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.SetHi(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).SetHi(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.SetLo(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_ptr_Uint32x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).SetLo(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x4](ctx, 1)))
}

func method_Uint32x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ShiftAllLeft(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ShiftAllLeft(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ShiftAllRight(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint32x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ShiftAllRight(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint32x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ShiftLeft(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ShiftLeft(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.ShiftRight(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).ShiftRight(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_Store(ctx reg.DirectCallContext) {
	q.Uint32x8.Store(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_ptr_Uint32x8_Store(ctx reg.DirectCallContext) {
	(*q.Uint32x8).Store(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1))
}

func method_Uint32x8_StoreArray(ctx reg.DirectCallContext) {
	q.Uint32x8.StoreArray(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[*[8]uint32](ctx, 1))
}

func method_ptr_Uint32x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint32x8).StoreArray(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[*[8]uint32](ctx, 1))
}

func method_Uint32x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint32x8.StoreArrayMasked(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[*[8]uint32](ctx, 1), reg.DirectCallArg[q.Mask32x8](ctx, 2))
}

func method_ptr_Uint32x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint32x8).StoreArrayMasked(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[*[8]uint32](ctx, 1), reg.DirectCallArg[q.Mask32x8](ctx, 2))
}

func method_Uint32x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.StorePart(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_ptr_Uint32x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).StorePart(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[[]uint32](ctx, 1)))
}

func method_Uint32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.String(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).String(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Sub(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Sub(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint32x8_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.TruncToUint16(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).TruncToUint16(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.TruncToUint8(reg.DirectCallArg[q.Uint32x8](ctx, 0)))
}

func method_ptr_Uint32x8_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).TruncToUint8(reg.DirectCallArg[*q.Uint32x8](ctx, 0)))
}

func method_Uint32x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint32x8.Xor(reg.DirectCallArg[q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_ptr_Uint32x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint32x8).Xor(reg.DirectCallArg[*q.Uint32x8](ctx, 0), reg.DirectCallArg[q.Uint32x8](ctx, 1)))
}

func method_Uint64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Add(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Add(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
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

func method_Uint64x2_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Compress(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Compress(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_Uint64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConcatEven(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConcatEven(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConcatLookupMod(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_ptr_Uint64x2_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConcatLookupMod(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1), reg.DirectCallArg[q.Uint64x2](ctx, 2)))
}

func method_Uint64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConcatOdd(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConcatOdd(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ConvertToFloat32(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ConvertToFloat32(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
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

func method_Uint64x2_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Enlarge(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Enlarge(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Equal(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Equal(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Expand(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Expand(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Mask64x2](ctx, 1)))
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

func method_Uint64x2_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.IsZero(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).IsZero(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.LeadingZeros(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).LeadingZeros(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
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

func method_Uint64x2_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Max(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Max(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Min(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Min(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Mul(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Mul(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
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

func method_Uint64x2_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.OnesCount(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).OnesCount(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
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

func method_Uint64x2_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.RotateLeft(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).RotateLeft(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.RotateRight(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).RotateRight(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.SaturateToUint16(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).SaturateToUint16(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.SaturateToUint32(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).SaturateToUint32(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.SaturateToUint8(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).SaturateToUint8(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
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

func method_Uint64x2_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ShiftLeft(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ShiftLeft(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x2_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.ShiftRight(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).ShiftRight(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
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

func method_Uint64x2_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint64x2.StoreArrayMasked(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[*[2]uint64](ctx, 1), reg.DirectCallArg[q.Mask64x2](ctx, 2))
}

func method_ptr_Uint64x2_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint64x2).StoreArrayMasked(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[*[2]uint64](ctx, 1), reg.DirectCallArg[q.Mask64x2](ctx, 2))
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

func method_Uint64x2_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.TruncToUint16(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).TruncToUint16(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.TruncToUint32(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).TruncToUint32(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.TruncToUint8(reg.DirectCallArg[q.Uint64x2](ctx, 0)))
}

func method_ptr_Uint64x2_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).TruncToUint8(reg.DirectCallArg[*q.Uint64x2](ctx, 0)))
}

func method_Uint64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x2.Xor(reg.DirectCallArg[q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x2_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x2).Xor(reg.DirectCallArg[*q.Uint64x2](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Add(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Add(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.And(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).And(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.AndNot(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).AndNot(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.BitsToFloat64(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).BitsToFloat64(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.BitsToInt64(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).BitsToInt64(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.CarrylessMulEven(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).CarrylessMulEven(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.CarrylessMulEvenOdd(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).CarrylessMulEvenOdd(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.CarrylessMulOdd(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).CarrylessMulOdd(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.CarrylessMulOddEven(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).CarrylessMulOddEven(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Compress(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Compress(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Uint64x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ConcatEven(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ConcatEven(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ConcatLookupMod(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_ptr_Uint64x4_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ConcatLookupMod(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_Uint64x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ConcatOdd(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ConcatOdd(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ConvertToFloat32(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ConvertToFloat32(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ConvertToFloat64(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ConvertToFloat64(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ConvertToInt64(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ConvertToInt64(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Enlarge(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Enlarge(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Equal(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Equal(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Expand(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Expand(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Uint64x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Greater(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Greater(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.GreaterEqual(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).GreaterEqual(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Hi(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Hi(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.HiToLo(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).HiToLo(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.IfElse(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_ptr_Uint64x4_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).IfElse(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1), reg.DirectCallArg[q.Uint64x4](ctx, 2)))
}

func method_Uint64x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.InterleaveHi(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).InterleaveHi(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.InterleaveLo(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).InterleaveLo(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.IsZero(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).IsZero(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.LeadingZeros(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).LeadingZeros(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Len(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Len(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Less(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Less(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.LessEqual(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).LessEqual(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Lo(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Lo(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.LookupMod(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).LookupMod(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Masked(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Masked(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Mask64x4](ctx, 1)))
}

func method_Uint64x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Max(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Max(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Min(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Min(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Mul(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Mul(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Not(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Not(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.NotEqual(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).NotEqual(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.OnesCount(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).OnesCount(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Or(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Or(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ReduceMax(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ReduceMax(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ReduceMin(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ReduceMin(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ReshapeToUint16s(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ReshapeToUint16s(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ReshapeToUint32s(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ReshapeToUint32s(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ReshapeToUint8s(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ReshapeToUint8s(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.RotateAllLeft(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x4_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).RotateAllLeft(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x4_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.RotateAllRight(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x4_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).RotateAllRight(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x4_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.RotateLeft(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).RotateLeft(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.RotateRight(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).RotateRight(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.SaturateToUint16(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).SaturateToUint16(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.SaturateToUint32(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).SaturateToUint32(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.SaturateToUint8(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).SaturateToUint8(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.SetHi(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x4_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).SetHi(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x4_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.SetLo(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_ptr_Uint64x4_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).SetLo(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x2](ctx, 1)))
}

func method_Uint64x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ShiftAllLeft(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x4_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ShiftAllLeft(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ShiftAllRight(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x4_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ShiftAllRight(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ShiftLeft(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ShiftLeft(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.ShiftRight(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).ShiftRight(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_Store(ctx reg.DirectCallContext) {
	q.Uint64x4.Store(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_ptr_Uint64x4_Store(ctx reg.DirectCallContext) {
	(*q.Uint64x4).Store(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_Uint64x4_StoreArray(ctx reg.DirectCallContext) {
	q.Uint64x4.StoreArray(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[*[4]uint64](ctx, 1))
}

func method_ptr_Uint64x4_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint64x4).StoreArray(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[*[4]uint64](ctx, 1))
}

func method_Uint64x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint64x4.StoreArrayMasked(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[*[4]uint64](ctx, 1), reg.DirectCallArg[q.Mask64x4](ctx, 2))
}

func method_ptr_Uint64x4_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint64x4).StoreArrayMasked(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[*[4]uint64](ctx, 1), reg.DirectCallArg[q.Mask64x4](ctx, 2))
}

func method_Uint64x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.StorePart(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_ptr_Uint64x4_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).StorePart(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_Uint64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.String(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).String(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Sub(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Sub(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x4_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.TruncToUint16(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).TruncToUint16(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.TruncToUint32(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).TruncToUint32(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.TruncToUint8(reg.DirectCallArg[q.Uint64x4](ctx, 0)))
}

func method_ptr_Uint64x4_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).TruncToUint8(reg.DirectCallArg[*q.Uint64x4](ctx, 0)))
}

func method_Uint64x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x4.Xor(reg.DirectCallArg[q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x4_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x4).Xor(reg.DirectCallArg[*q.Uint64x4](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Add(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Add(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.And(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).And(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.AndNot(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).AndNot(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.BitsToFloat64(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_BitsToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).BitsToFloat64(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.BitsToInt64(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_BitsToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).BitsToInt64(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.CarrylessMulEven(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_CarrylessMulEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).CarrylessMulEven(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.CarrylessMulEvenOdd(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_CarrylessMulEvenOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).CarrylessMulEvenOdd(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.CarrylessMulOdd(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_CarrylessMulOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).CarrylessMulOdd(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.CarrylessMulOddEven(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_CarrylessMulOddEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).CarrylessMulOddEven(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Compress(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Compress(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Uint64x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ConcatEven(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ConcatEven(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ConcatLookupMod(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_ptr_Uint64x8_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ConcatLookupMod(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_Uint64x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ConcatOdd(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ConcatOdd(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ConvertToFloat32(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ConvertToFloat32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ConvertToFloat32(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ConvertToFloat64(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ConvertToFloat64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ConvertToFloat64(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ConvertToInt64(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ConvertToInt64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ConvertToInt64(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Equal(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Equal(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Expand(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Expand(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Uint64x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Greater(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Greater(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.GreaterEqual(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).GreaterEqual(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Hi(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Hi(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.HiToLo(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).HiToLo(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.IfElse(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_ptr_Uint64x8_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).IfElse(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1), reg.DirectCallArg[q.Uint64x8](ctx, 2)))
}

func method_Uint64x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.InterleaveHi(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).InterleaveHi(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.InterleaveLo(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).InterleaveLo(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.LeadingZeros(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_LeadingZeros(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).LeadingZeros(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Len(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Len(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Less(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Less(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.LessEqual(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).LessEqual(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Lo(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Lo(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.LookupMod(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).LookupMod(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Masked(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Masked(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Mask64x8](ctx, 1)))
}

func method_Uint64x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Max(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Max(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Min(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Min(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Mul(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Mul(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Not(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Not(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.NotEqual(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).NotEqual(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.OnesCount(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).OnesCount(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Or(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Or(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ReduceMax(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ReduceMax(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ReduceMin(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ReduceMin(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ReshapeToUint16s(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ReshapeToUint16s(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ReshapeToUint32s(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ReshapeToUint32s(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ReshapeToUint8s(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_ReshapeToUint8s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ReshapeToUint8s(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.RotateAllLeft(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x8_RotateAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).RotateAllLeft(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x8_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.RotateAllRight(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x8_RotateAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).RotateAllRight(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x8_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.RotateLeft(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_RotateLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).RotateLeft(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.RotateRight(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_RotateRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).RotateRight(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.SaturateToUint16(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_SaturateToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).SaturateToUint16(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.SaturateToUint32(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_SaturateToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).SaturateToUint32(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.SaturateToUint8(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_SaturateToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).SaturateToUint8(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.SetHi(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x8_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).SetHi(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.SetLo(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_ptr_Uint64x8_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).SetLo(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x4](ctx, 1)))
}

func method_Uint64x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ShiftAllLeft(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x8_ShiftAllLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ShiftAllLeft(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ShiftAllRight(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Uint64x8_ShiftAllRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ShiftAllRight(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Uint64x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ShiftLeft(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_ShiftLeft(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ShiftLeft(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.ShiftRight(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_ShiftRight(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).ShiftRight(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_Store(ctx reg.DirectCallContext) {
	q.Uint64x8.Store(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_ptr_Uint64x8_Store(ctx reg.DirectCallContext) {
	(*q.Uint64x8).Store(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1))
}

func method_Uint64x8_StoreArray(ctx reg.DirectCallContext) {
	q.Uint64x8.StoreArray(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[*[8]uint64](ctx, 1))
}

func method_ptr_Uint64x8_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint64x8).StoreArray(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[*[8]uint64](ctx, 1))
}

func method_Uint64x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint64x8.StoreArrayMasked(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[*[8]uint64](ctx, 1), reg.DirectCallArg[q.Mask64x8](ctx, 2))
}

func method_ptr_Uint64x8_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint64x8).StoreArrayMasked(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[*[8]uint64](ctx, 1), reg.DirectCallArg[q.Mask64x8](ctx, 2))
}

func method_Uint64x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.StorePart(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_ptr_Uint64x8_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).StorePart(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[[]uint64](ctx, 1)))
}

func method_Uint64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.String(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).String(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Sub(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Sub(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_Uint64x8_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.TruncToUint16(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_TruncToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).TruncToUint16(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.TruncToUint32(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_TruncToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).TruncToUint32(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.TruncToUint8(reg.DirectCallArg[q.Uint64x8](ctx, 0)))
}

func method_ptr_Uint64x8_TruncToUint8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).TruncToUint8(reg.DirectCallArg[*q.Uint64x8](ctx, 0)))
}

func method_Uint64x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint64x8.Xor(reg.DirectCallArg[q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
}

func method_ptr_Uint64x8_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint64x8).Xor(reg.DirectCallArg[*q.Uint64x8](ctx, 0), reg.DirectCallArg[q.Uint64x8](ctx, 1)))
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

func method_Uint8x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Compress(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Compress(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Uint8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatEven(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatEven(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ConcatLookupMod(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
}

func method_ptr_Uint8x16_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ConcatLookupMod(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1), reg.DirectCallArg[q.Uint8x16](ctx, 2)))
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

func method_Uint8x16_DotProductPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.DotProductPairsSaturated(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Uint8x16_DotProductPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).DotProductPairsSaturated(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_Uint8x16_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Elem(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_ptr_Uint8x16_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Elem(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1)))
}

func method_Uint8x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Enlarge(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Enlarge(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Equal(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Equal(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Expand(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Expand(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Mask8x16](ctx, 1)))
}

func method_Uint8x16_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ExtendToUint16(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ExtendToUint16(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ExtendToUint32(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ExtendToUint32(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
}

func method_Uint8x16_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.ExtendToUint64(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).ExtendToUint64(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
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

func method_Uint8x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.IsZero(reg.DirectCallArg[q.Uint8x16](ctx, 0)))
}

func method_ptr_Uint8x16_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).IsZero(reg.DirectCallArg[*q.Uint8x16](ctx, 0)))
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

func method_Uint8x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.LookupMod(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).LookupMod(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_LookupModOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.LookupModOrZero(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
}

func method_ptr_Uint8x16_LookupModOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).LookupModOrZero(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Int8x16](ctx, 1)))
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

func method_Uint8x16_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.SetElem(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_ptr_Uint8x16_SetElem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).SetElem(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[uint8](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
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

func method_Uint8x16_SumOf8AbsDiff(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.SumOf8AbsDiff(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_SumOf8AbsDiff(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).SumOf8AbsDiff(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x16.Xor(reg.DirectCallArg[q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x16_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x16).Xor(reg.DirectCallArg[*q.Uint8x16](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Add(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Add(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.AddSaturated(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).AddSaturated(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.And(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).And(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.AndNot(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).AndNot(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Average(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Average(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.BitsToInt8(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).BitsToInt8(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Compress(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Compress(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Uint8x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ConcatEven(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ConcatEven(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ConcatLookupMod(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1), reg.DirectCallArg[q.Uint8x32](ctx, 2)))
}

func method_ptr_Uint8x32_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ConcatLookupMod(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1), reg.DirectCallArg[q.Uint8x32](ctx, 2)))
}

func method_Uint8x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ConcatOdd(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ConcatOdd(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_ConcatWindowGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ConcatWindowGrouped(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_ptr_Uint8x32_ConcatWindowGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ConcatWindowGrouped(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_Uint8x32_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ConvertToInt8(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ConvertToInt8(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_DotProductPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.DotProductPairsSaturated(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Uint8x32_DotProductPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).DotProductPairsSaturated(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Uint8x32_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Enlarge(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_Enlarge(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Enlarge(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Equal(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Equal(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Expand(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Expand(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Uint8x32_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ExtendToUint16(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ExtendToUint16(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ExtendToUint32(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ExtendToUint32(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ExtendToUint64(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ExtendToUint64(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Greater(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Greater(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.GreaterEqual(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).GreaterEqual(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Hi(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Hi(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.HiToLo(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).HiToLo(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.IfElse(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1), reg.DirectCallArg[q.Uint8x32](ctx, 2)))
}

func method_ptr_Uint8x32_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).IfElse(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1), reg.DirectCallArg[q.Uint8x32](ctx, 2)))
}

func method_Uint8x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.InterleaveHi(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).InterleaveHi(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.InterleaveLo(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).InterleaveLo(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.IsZero(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).IsZero(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Len(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Len(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Less(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Less(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.LessEqual(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).LessEqual(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Lo(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Lo(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.LookupMod(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).LookupMod(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.LookupModOrZeroGrouped(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_ptr_Uint8x32_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).LookupModOrZeroGrouped(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Int8x32](ctx, 1)))
}

func method_Uint8x32_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.LookupOrZero(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).LookupOrZero(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Masked(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Masked(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Mask8x32](ctx, 1)))
}

func method_Uint8x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Max(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Max(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Min(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Min(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Mul(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Mul(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Not(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Not(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.NotEqual(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).NotEqual(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.OnesCount(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).OnesCount(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Or(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Or(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ReduceMax(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ReduceMax(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ReduceMin(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ReduceMin(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ReduceSum(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ReduceSum(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ReshapeToUint16s(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ReshapeToUint16s(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ReshapeToUint32s(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ReshapeToUint32s(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.ReshapeToUint64s(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).ReshapeToUint64s(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.SetHi(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x32_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).SetHi(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.SetLo(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_ptr_Uint8x32_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).SetLo(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x16](ctx, 1)))
}

func method_Uint8x32_Store(ctx reg.DirectCallContext) {
	q.Uint8x32.Store(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_ptr_Uint8x32_Store(ctx reg.DirectCallContext) {
	(*q.Uint8x32).Store(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_Uint8x32_StoreArray(ctx reg.DirectCallContext) {
	q.Uint8x32.StoreArray(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[*[32]uint8](ctx, 1))
}

func method_ptr_Uint8x32_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint8x32).StoreArray(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[*[32]uint8](ctx, 1))
}

func method_Uint8x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.StorePart(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_ptr_Uint8x32_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).StorePart(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_Uint8x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.String(reg.DirectCallArg[q.Uint8x32](ctx, 0)))
}

func method_ptr_Uint8x32_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).String(reg.DirectCallArg[*q.Uint8x32](ctx, 0)))
}

func method_Uint8x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Sub(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Sub(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.SubSaturated(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).SubSaturated(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_SumOf8AbsDiff(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.SumOf8AbsDiff(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_SumOf8AbsDiff(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).SumOf8AbsDiff(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x32.Xor(reg.DirectCallArg[q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x32_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x32).Xor(reg.DirectCallArg[*q.Uint8x32](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x64_Add(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Add(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Add(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Add(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.AddSaturated(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_AddSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).AddSaturated(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_And(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.And(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_And(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).And(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.AndNot(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_AndNot(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).AndNot(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Average(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Average(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Average(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Average(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.BitsToInt8(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_BitsToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).BitsToInt8(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Compress(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Compress(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Compress(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Uint8x64_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ConcatEven(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_ConcatEven(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ConcatEven(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ConcatLookupMod(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1), reg.DirectCallArg[q.Uint8x64](ctx, 2)))
}

func method_ptr_Uint8x64_ConcatLookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ConcatLookupMod(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1), reg.DirectCallArg[q.Uint8x64](ctx, 2)))
}

func method_Uint8x64_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ConcatOdd(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_ConcatOdd(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ConcatOdd(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_ConcatWindowGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ConcatWindowGrouped(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_ptr_Uint8x64_ConcatWindowGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ConcatWindowGrouped(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1), reg.DirectCallArg[uint8](ctx, 2)))
}

func method_Uint8x64_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ConvertToInt8(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ConvertToInt8(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ConvertToInt8(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_DotProductPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.DotProductPairsSaturated(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Uint8x64_DotProductPairsSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).DotProductPairsSaturated(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Uint8x64_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Equal(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Equal(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Expand(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Expand(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Uint8x64_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ExtendToUint16(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ExtendToUint16(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ExtendToUint16(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ExtendToUint32(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ExtendToUint32(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ExtendToUint32(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ExtendToUint64(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ExtendToUint64(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ExtendToUint64(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Greater(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Greater(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Greater(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.GreaterEqual(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_GreaterEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).GreaterEqual(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Hi(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_Hi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Hi(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.HiToLo(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_HiToLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).HiToLo(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.IfElse(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1), reg.DirectCallArg[q.Uint8x64](ctx, 2)))
}

func method_ptr_Uint8x64_IfElse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).IfElse(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1), reg.DirectCallArg[q.Uint8x64](ctx, 2)))
}

func method_Uint8x64_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.InterleaveHi(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_InterleaveHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).InterleaveHi(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.InterleaveLo(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_InterleaveLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).InterleaveLo(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Len(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Len(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_Less(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Less(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Less(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Less(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.LessEqual(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_LessEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).LessEqual(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Lo(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_Lo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Lo(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.LookupMod(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_LookupMod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).LookupMod(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.LookupModOrZeroGrouped(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_ptr_Uint8x64_LookupModOrZeroGrouped(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).LookupModOrZeroGrouped(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Int8x64](ctx, 1)))
}

func method_Uint8x64_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.LookupOrZero(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_LookupOrZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).LookupOrZero(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Masked(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Masked(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Masked(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Mask8x64](ctx, 1)))
}

func method_Uint8x64_Max(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Max(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Max(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Max(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Min(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Min(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Min(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Min(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Mul(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Mul(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Mul(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Not(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Not(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_Not(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Not(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.NotEqual(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_NotEqual(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).NotEqual(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.OnesCount(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_OnesCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).OnesCount(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Or(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Or(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Or(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ReduceMax(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ReduceMax(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ReduceMax(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ReduceMin(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ReduceMin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ReduceMin(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ReduceSum(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ReduceSum(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ReduceSum(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ReshapeToUint16s(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ReshapeToUint16s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ReshapeToUint16s(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ReshapeToUint32s(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ReshapeToUint32s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ReshapeToUint32s(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.ReshapeToUint64s(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_ReshapeToUint64s(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).ReshapeToUint64s(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.SetHi(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x64_SetHi(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).SetHi(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x64_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.SetLo(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_ptr_Uint8x64_SetLo(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).SetLo(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x32](ctx, 1)))
}

func method_Uint8x64_Store(ctx reg.DirectCallContext) {
	q.Uint8x64.Store(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_ptr_Uint8x64_Store(ctx reg.DirectCallContext) {
	(*q.Uint8x64).Store(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1))
}

func method_Uint8x64_StoreArray(ctx reg.DirectCallContext) {
	q.Uint8x64.StoreArray(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[*[64]uint8](ctx, 1))
}

func method_ptr_Uint8x64_StoreArray(ctx reg.DirectCallContext) {
	(*q.Uint8x64).StoreArray(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[*[64]uint8](ctx, 1))
}

func method_Uint8x64_StoreArrayMasked(ctx reg.DirectCallContext) {
	q.Uint8x64.StoreArrayMasked(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[*[64]uint8](ctx, 1), reg.DirectCallArg[q.Mask8x64](ctx, 2))
}

func method_ptr_Uint8x64_StoreArrayMasked(ctx reg.DirectCallContext) {
	(*q.Uint8x64).StoreArrayMasked(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[*[64]uint8](ctx, 1), reg.DirectCallArg[q.Mask8x64](ctx, 2))
}

func method_Uint8x64_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.StorePart(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_ptr_Uint8x64_StorePart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).StorePart(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[[]uint8](ctx, 1)))
}

func method_Uint8x64_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.String(reg.DirectCallArg[q.Uint8x64](ctx, 0)))
}

func method_ptr_Uint8x64_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).String(reg.DirectCallArg[*q.Uint8x64](ctx, 0)))
}

func method_Uint8x64_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Sub(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Sub(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Sub(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.SubSaturated(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_SubSaturated(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).SubSaturated(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_SumOf8AbsDiff(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.SumOf8AbsDiff(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_SumOf8AbsDiff(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).SumOf8AbsDiff(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_Uint8x64_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Uint8x64.Xor(reg.DirectCallArg[q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
}

func method_ptr_Uint8x64_Xor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Uint8x64).Xor(reg.DirectCallArg[*q.Uint8x64](ctx, 0), reg.DirectCallArg[q.Uint8x64](ctx, 1)))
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
