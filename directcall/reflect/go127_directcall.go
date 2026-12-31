// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package reflect

import (
	q "reflect"

	"github.com/goplus/ixgo/reg"
	unsafe "unsafe"
)

func init() {
	reg.RegisterDirectCalls("reflect", map[string]reg.DirectCallAdapter{
		"(*ChanDir).String":         method_ptr_ChanDir_String,
		"(*Kind).String":            method_ptr_Kind_String,
		"(*MapIter).Key":            method_ptr_MapIter_Key,
		"(*MapIter).Next":           method_ptr_MapIter_Next,
		"(*MapIter).Reset":          method_ptr_MapIter_Reset,
		"(*MapIter).Value":          method_ptr_MapIter_Value,
		"(*Method).IsExported":      method_ptr_Method_IsExported,
		"(*StructField).IsExported": method_ptr_StructField_IsExported,
		"(*StructTag).Get":          method_ptr_StructTag_Get,
		"(*Value).Addr":             method_ptr_Value_Addr,
		"(*Value).Bool":             method_ptr_Value_Bool,
		"(*Value).Bytes":            method_ptr_Value_Bytes,
		"(*Value).Call":             method_ptr_Value_Call,
		"(*Value).CallSlice":        method_ptr_Value_CallSlice,
		"(*Value).CanAddr":          method_ptr_Value_CanAddr,
		"(*Value).CanComplex":       method_ptr_Value_CanComplex,
		"(*Value).CanConvert":       method_ptr_Value_CanConvert,
		"(*Value).CanFloat":         method_ptr_Value_CanFloat,
		"(*Value).CanInt":           method_ptr_Value_CanInt,
		"(*Value).CanInterface":     method_ptr_Value_CanInterface,
		"(*Value).CanSet":           method_ptr_Value_CanSet,
		"(*Value).CanUint":          method_ptr_Value_CanUint,
		"(*Value).Cap":              method_ptr_Value_Cap,
		"(*Value).Clear":            method_ptr_Value_Clear,
		"(*Value).Close":            method_ptr_Value_Close,
		"(*Value).Comparable":       method_ptr_Value_Comparable,
		"(*Value).Complex":          method_ptr_Value_Complex,
		"(*Value).Convert":          method_ptr_Value_Convert,
		"(*Value).Elem":             method_ptr_Value_Elem,
		"(*Value).Equal":            method_ptr_Value_Equal,
		"(*Value).Field":            method_ptr_Value_Field,
		"(*Value).FieldByIndex":     method_ptr_Value_FieldByIndex,
		"(*Value).FieldByName":      method_ptr_Value_FieldByName,
		"(*Value).FieldByNameFunc":  method_ptr_Value_FieldByNameFunc,
		"(*Value).Fields":           method_ptr_Value_Fields,
		"(*Value).Float":            method_ptr_Value_Float,
		"(*Value).Grow":             method_ptr_Value_Grow,
		"(*Value).Index":            method_ptr_Value_Index,
		"(*Value).Int":              method_ptr_Value_Int,
		"(*Value).Interface":        method_ptr_Value_Interface,
		"(*Value).InterfaceData":    method_ptr_Value_InterfaceData,
		"(*Value).IsNil":            method_ptr_Value_IsNil,
		"(*Value).IsValid":          method_ptr_Value_IsValid,
		"(*Value).IsZero":           method_ptr_Value_IsZero,
		"(*Value).Kind":             method_ptr_Value_Kind,
		"(*Value).Len":              method_ptr_Value_Len,
		"(*Value).MapIndex":         method_ptr_Value_MapIndex,
		"(*Value).MapKeys":          method_ptr_Value_MapKeys,
		"(*Value).MapRange":         method_ptr_Value_MapRange,
		"(*Value).Method":           method_ptr_Value_Method,
		"(*Value).MethodByName":     method_ptr_Value_MethodByName,
		"(*Value).Methods":          method_ptr_Value_Methods,
		"(*Value).NumField":         method_ptr_Value_NumField,
		"(*Value).NumMethod":        method_ptr_Value_NumMethod,
		"(*Value).OverflowComplex":  method_ptr_Value_OverflowComplex,
		"(*Value).OverflowFloat":    method_ptr_Value_OverflowFloat,
		"(*Value).OverflowInt":      method_ptr_Value_OverflowInt,
		"(*Value).OverflowUint":     method_ptr_Value_OverflowUint,
		"(*Value).Pointer":          method_ptr_Value_Pointer,
		"(*Value).Send":             method_ptr_Value_Send,
		"(*Value).Seq":              method_ptr_Value_Seq,
		"(*Value).Seq2":             method_ptr_Value_Seq2,
		"(*Value).Set":              method_ptr_Value_Set,
		"(*Value).SetBool":          method_ptr_Value_SetBool,
		"(*Value).SetBytes":         method_ptr_Value_SetBytes,
		"(*Value).SetCap":           method_ptr_Value_SetCap,
		"(*Value).SetComplex":       method_ptr_Value_SetComplex,
		"(*Value).SetFloat":         method_ptr_Value_SetFloat,
		"(*Value).SetInt":           method_ptr_Value_SetInt,
		"(*Value).SetIterKey":       method_ptr_Value_SetIterKey,
		"(*Value).SetIterValue":     method_ptr_Value_SetIterValue,
		"(*Value).SetLen":           method_ptr_Value_SetLen,
		"(*Value).SetMapIndex":      method_ptr_Value_SetMapIndex,
		"(*Value).SetPointer":       method_ptr_Value_SetPointer,
		"(*Value).SetString":        method_ptr_Value_SetString,
		"(*Value).SetUint":          method_ptr_Value_SetUint,
		"(*Value).SetZero":          method_ptr_Value_SetZero,
		"(*Value).Slice":            method_ptr_Value_Slice,
		"(*Value).Slice3":           method_ptr_Value_Slice3,
		"(*Value).String":           method_ptr_Value_String,
		"(*Value).TrySend":          method_ptr_Value_TrySend,
		"(*Value).Type":             method_ptr_Value_Type,
		"(*Value).Uint":             method_ptr_Value_Uint,
		"(*Value).UnsafeAddr":       method_ptr_Value_UnsafeAddr,
		"(*Value).UnsafePointer":    method_ptr_Value_UnsafePointer,
		"(*ValueError).Error":       method_ptr_ValueError_Error,
		"(ChanDir).String":          method_ChanDir_String,
		"(Kind).String":             method_Kind_String,
		"(Method).IsExported":       method_Method_IsExported,
		"(StructField).IsExported":  method_StructField_IsExported,
		"(StructTag).Get":           method_StructTag_Get,
		"(Value).Addr":              method_Value_Addr,
		"(Value).Bool":              method_Value_Bool,
		"(Value).Bytes":             method_Value_Bytes,
		"(Value).Call":              method_Value_Call,
		"(Value).CallSlice":         method_Value_CallSlice,
		"(Value).CanAddr":           method_Value_CanAddr,
		"(Value).CanComplex":        method_Value_CanComplex,
		"(Value).CanConvert":        method_Value_CanConvert,
		"(Value).CanFloat":          method_Value_CanFloat,
		"(Value).CanInt":            method_Value_CanInt,
		"(Value).CanInterface":      method_Value_CanInterface,
		"(Value).CanSet":            method_Value_CanSet,
		"(Value).CanUint":           method_Value_CanUint,
		"(Value).Cap":               method_Value_Cap,
		"(Value).Clear":             method_Value_Clear,
		"(Value).Close":             method_Value_Close,
		"(Value).Comparable":        method_Value_Comparable,
		"(Value).Complex":           method_Value_Complex,
		"(Value).Convert":           method_Value_Convert,
		"(Value).Elem":              method_Value_Elem,
		"(Value).Equal":             method_Value_Equal,
		"(Value).Field":             method_Value_Field,
		"(Value).FieldByIndex":      method_Value_FieldByIndex,
		"(Value).FieldByName":       method_Value_FieldByName,
		"(Value).FieldByNameFunc":   method_Value_FieldByNameFunc,
		"(Value).Fields":            method_Value_Fields,
		"(Value).Float":             method_Value_Float,
		"(Value).Grow":              method_Value_Grow,
		"(Value).Index":             method_Value_Index,
		"(Value).Int":               method_Value_Int,
		"(Value).Interface":         method_Value_Interface,
		"(Value).InterfaceData":     method_Value_InterfaceData,
		"(Value).IsNil":             method_Value_IsNil,
		"(Value).IsValid":           method_Value_IsValid,
		"(Value).IsZero":            method_Value_IsZero,
		"(Value).Kind":              method_Value_Kind,
		"(Value).Len":               method_Value_Len,
		"(Value).MapIndex":          method_Value_MapIndex,
		"(Value).MapKeys":           method_Value_MapKeys,
		"(Value).MapRange":          method_Value_MapRange,
		"(Value).Method":            method_Value_Method,
		"(Value).MethodByName":      method_Value_MethodByName,
		"(Value).Methods":           method_Value_Methods,
		"(Value).NumField":          method_Value_NumField,
		"(Value).NumMethod":         method_Value_NumMethod,
		"(Value).OverflowComplex":   method_Value_OverflowComplex,
		"(Value).OverflowFloat":     method_Value_OverflowFloat,
		"(Value).OverflowInt":       method_Value_OverflowInt,
		"(Value).OverflowUint":      method_Value_OverflowUint,
		"(Value).Pointer":           method_Value_Pointer,
		"(Value).Send":              method_Value_Send,
		"(Value).Seq":               method_Value_Seq,
		"(Value).Seq2":              method_Value_Seq2,
		"(Value).Set":               method_Value_Set,
		"(Value).SetBool":           method_Value_SetBool,
		"(Value).SetBytes":          method_Value_SetBytes,
		"(Value).SetCap":            method_Value_SetCap,
		"(Value).SetComplex":        method_Value_SetComplex,
		"(Value).SetFloat":          method_Value_SetFloat,
		"(Value).SetInt":            method_Value_SetInt,
		"(Value).SetIterKey":        method_Value_SetIterKey,
		"(Value).SetIterValue":      method_Value_SetIterValue,
		"(Value).SetLen":            method_Value_SetLen,
		"(Value).SetMapIndex":       method_Value_SetMapIndex,
		"(Value).SetPointer":        method_Value_SetPointer,
		"(Value).SetString":         method_Value_SetString,
		"(Value).SetUint":           method_Value_SetUint,
		"(Value).SetZero":           method_Value_SetZero,
		"(Value).Slice":             method_Value_Slice,
		"(Value).Slice3":            method_Value_Slice3,
		"(Value).String":            method_Value_String,
		"(Value).TrySend":           method_Value_TrySend,
		"(Value).Type":              method_Value_Type,
		"(Value).Uint":              method_Value_Uint,
		"(Value).UnsafeAddr":        method_Value_UnsafeAddr,
		"(Value).UnsafePointer":     method_Value_UnsafePointer,
		"Append":                    func_Append,
		"AppendSlice":               func_AppendSlice,
		"ArrayOf":                   func_ArrayOf,
		"ChanOf":                    func_ChanOf,
		"Copy":                      func_Copy,
		"DeepEqual":                 func_DeepEqual,
		"FuncOf":                    func_FuncOf,
		"Indirect":                  func_Indirect,
		"MakeChan":                  func_MakeChan,
		"MakeFunc":                  func_MakeFunc,
		"MakeMap":                   func_MakeMap,
		"MakeMapWithSize":           func_MakeMapWithSize,
		"MakeSlice":                 func_MakeSlice,
		"MapOf":                     func_MapOf,
		"New":                       func_New,
		"NewAt":                     func_NewAt,
		"PointerTo":                 func_PointerTo,
		"PtrTo":                     func_PtrTo,
		"SliceAt":                   func_SliceAt,
		"SliceOf":                   func_SliceOf,
		"StructOf":                  func_StructOf,
		"Swapper":                   func_Swapper,
		"TypeOf":                    func_TypeOf,
		"ValueOf":                   func_ValueOf,
		"VisibleFields":             func_VisibleFields,
		"Zero":                      func_Zero,
	})
}

func func_Append(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Append(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[[]q.Value](ctx, 1)...))
}

func func_AppendSlice(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AppendSlice(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func func_ArrayOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ArrayOf(reg.DirectCallArg[int](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_ChanDir_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ChanDir.String(reg.DirectCallArg[q.ChanDir](ctx, 0)))
}

func method_ptr_ChanDir_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChanDir).String(reg.DirectCallArg[*q.ChanDir](ctx, 0)))
}

func func_ChanOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ChanOf(reg.DirectCallArg[q.ChanDir](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Copy(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func func_DeepEqual(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DeepEqual(reg.DirectCallArg[interface{}](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func func_FuncOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FuncOf(reg.DirectCallArg[[]q.Type](ctx, 0), reg.DirectCallArg[[]q.Type](ctx, 1), reg.DirectCallArg[bool](ctx, 2)))
}

func func_Indirect(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Indirect(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_Kind_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Kind.String(reg.DirectCallArg[q.Kind](ctx, 0)))
}

func method_ptr_Kind_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Kind).String(reg.DirectCallArg[*q.Kind](ctx, 0)))
}

func func_MakeChan(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeChan(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_MakeFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeFunc(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[func(args []q.Value) (results []q.Value)](ctx, 1)))
}

func func_MakeMap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeMap(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_MakeMapWithSize(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeMapWithSize(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_MakeSlice(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MakeSlice(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_MapIter_Key(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MapIter).Key(reg.DirectCallArg[*q.MapIter](ctx, 0)))
}

func method_ptr_MapIter_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MapIter).Next(reg.DirectCallArg[*q.MapIter](ctx, 0)))
}

func method_ptr_MapIter_Reset(ctx reg.DirectCallContext) {
	(*q.MapIter).Reset(reg.DirectCallArg[*q.MapIter](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1))
}

func method_ptr_MapIter_Value(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MapIter).Value(reg.DirectCallArg[*q.MapIter](ctx, 0)))
}

func func_MapOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MapOf(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_Method_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Method.IsExported(reg.DirectCallArg[q.Method](ctx, 0)))
}

func method_ptr_Method_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Method).IsExported(reg.DirectCallArg[*q.Method](ctx, 0)))
}

func func_New(ctx reg.DirectCallContext) {
	ctx.SetResult(q.New(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_NewAt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewAt(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1)))
}

func func_PointerTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PointerTo(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_PtrTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PtrTo(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_SliceAt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SliceAt(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_SliceOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SliceOf(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_StructField_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StructField.IsExported(reg.DirectCallArg[q.StructField](ctx, 0)))
}

func method_ptr_StructField_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructField).IsExported(reg.DirectCallArg[*q.StructField](ctx, 0)))
}

func func_StructOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StructOf(reg.DirectCallArg[[]q.StructField](ctx, 0)))
}

func method_StructTag_Get(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StructTag.Get(reg.DirectCallArg[q.StructTag](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_StructTag_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructTag).Get(reg.DirectCallArg[*q.StructTag](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Swapper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Swapper(reg.DirectCallArg[interface{}](ctx, 0)))
}

func func_TypeOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeOf(reg.DirectCallArg[interface{}](ctx, 0)))
}

func method_Value_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Addr(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Addr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Addr(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Bool(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Bool(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Bool(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Bytes(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Bytes(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Call(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Call(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[[]q.Value](ctx, 1)))
}

func method_ptr_Value_Call(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Call(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Value](ctx, 1)))
}

func method_Value_CallSlice(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CallSlice(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[[]q.Value](ctx, 1)))
}

func method_ptr_Value_CallSlice(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CallSlice(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]q.Value](ctx, 1)))
}

func method_Value_CanAddr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanAddr(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanAddr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanAddr(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_CanComplex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanComplex(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanComplex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanComplex(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_CanConvert(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanConvert(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_ptr_Value_CanConvert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanConvert(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_Value_CanFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanFloat(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanFloat(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanFloat(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_CanInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanInt(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanInt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanInt(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_CanInterface(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanInterface(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanInterface(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanInterface(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_CanSet(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanSet(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanSet(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanSet(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_CanUint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.CanUint(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_CanUint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).CanUint(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Cap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Cap(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Cap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Cap(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Clear(ctx reg.DirectCallContext) {
	q.Value.Clear(reg.DirectCallArg[q.Value](ctx, 0))
}

func method_ptr_Value_Clear(ctx reg.DirectCallContext) {
	(*q.Value).Clear(reg.DirectCallArg[*q.Value](ctx, 0))
}

func method_Value_Close(ctx reg.DirectCallContext) {
	q.Value.Close(reg.DirectCallArg[q.Value](ctx, 0))
}

func method_ptr_Value_Close(ctx reg.DirectCallContext) {
	(*q.Value).Close(reg.DirectCallArg[*q.Value](ctx, 0))
}

func method_Value_Comparable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Comparable(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Comparable(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Comparable(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Complex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Complex(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Complex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Complex(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Convert(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Convert(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_ptr_Value_Convert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Convert(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_Value_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Elem(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Elem(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Equal(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func method_ptr_Value_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Equal(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func method_Value_Field(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Field(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Value_Field(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Field(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Value_FieldByIndex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.FieldByIndex(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[[]int](ctx, 1)))
}

func method_ptr_Value_FieldByIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).FieldByIndex(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]int](ctx, 1)))
}

func method_Value_FieldByName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.FieldByName(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Value_FieldByName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).FieldByName(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Value_FieldByNameFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.FieldByNameFunc(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[func(string) bool](ctx, 1)))
}

func method_ptr_Value_FieldByNameFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).FieldByNameFunc(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[func(string) bool](ctx, 1)))
}

func method_Value_Fields(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Fields(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Fields(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Fields(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Float(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Float(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Float(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Float(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Grow(ctx reg.DirectCallContext) {
	q.Value.Grow(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Value_Grow(ctx reg.DirectCallContext) {
	(*q.Value).Grow(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_Value_Index(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Index(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Value_Index(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Index(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Value_Int(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Int(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Int(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Int(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Interface(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Interface(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Interface(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Interface(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_InterfaceData(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.InterfaceData(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_InterfaceData(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).InterfaceData(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_IsNil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.IsNil(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_IsNil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).IsNil(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.IsValid(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).IsValid(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.IsZero(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_IsZero(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).IsZero(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Kind(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Kind(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Len(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Len(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Len(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_MapIndex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.MapIndex(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func method_ptr_Value_MapIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).MapIndex(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func method_Value_MapKeys(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.MapKeys(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_MapKeys(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).MapKeys(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_MapRange(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.MapRange(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_MapRange(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).MapRange(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Method(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Method(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Value_Method(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Method(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_Value_MethodByName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.MethodByName(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Value_MethodByName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).MethodByName(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Value_Methods(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Methods(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Methods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Methods(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_NumField(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.NumField(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_NumField(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).NumField(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_NumMethod(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.NumMethod(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_NumMethod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).NumMethod(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_OverflowComplex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.OverflowComplex(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[complex128](ctx, 1)))
}

func method_ptr_Value_OverflowComplex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).OverflowComplex(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[complex128](ctx, 1)))
}

func method_Value_OverflowFloat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.OverflowFloat(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func method_ptr_Value_OverflowFloat(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).OverflowFloat(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[float64](ctx, 1)))
}

func method_Value_OverflowInt(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.OverflowInt(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_ptr_Value_OverflowInt(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).OverflowInt(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func method_Value_OverflowUint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.OverflowUint(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_ptr_Value_OverflowUint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).OverflowUint(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[uint64](ctx, 1)))
}

func method_Value_Pointer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Pointer(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Pointer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Pointer(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Send(ctx reg.DirectCallContext) {
	q.Value.Send(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1))
}

func method_ptr_Value_Send(ctx reg.DirectCallContext) {
	(*q.Value).Send(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1))
}

func method_Value_Seq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Seq(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Seq(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Seq(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Seq2(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Seq2(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Seq2(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Seq2(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Set(ctx reg.DirectCallContext) {
	q.Value.Set(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1))
}

func method_ptr_Value_Set(ctx reg.DirectCallContext) {
	(*q.Value).Set(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1))
}

func method_Value_SetBool(ctx reg.DirectCallContext) {
	q.Value.SetBool(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_ptr_Value_SetBool(ctx reg.DirectCallContext) {
	(*q.Value).SetBool(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[bool](ctx, 1))
}

func method_Value_SetBytes(ctx reg.DirectCallContext) {
	q.Value.SetBytes(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func method_ptr_Value_SetBytes(ctx reg.DirectCallContext) {
	(*q.Value).SetBytes(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func method_Value_SetCap(ctx reg.DirectCallContext) {
	q.Value.SetCap(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Value_SetCap(ctx reg.DirectCallContext) {
	(*q.Value).SetCap(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_Value_SetComplex(ctx reg.DirectCallContext) {
	q.Value.SetComplex(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[complex128](ctx, 1))
}

func method_ptr_Value_SetComplex(ctx reg.DirectCallContext) {
	(*q.Value).SetComplex(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[complex128](ctx, 1))
}

func method_Value_SetFloat(ctx reg.DirectCallContext) {
	q.Value.SetFloat(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[float64](ctx, 1))
}

func method_ptr_Value_SetFloat(ctx reg.DirectCallContext) {
	(*q.Value).SetFloat(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[float64](ctx, 1))
}

func method_Value_SetInt(ctx reg.DirectCallContext) {
	q.Value.SetInt(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func method_ptr_Value_SetInt(ctx reg.DirectCallContext) {
	(*q.Value).SetInt(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int64](ctx, 1))
}

func method_Value_SetIterKey(ctx reg.DirectCallContext) {
	q.Value.SetIterKey(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[*q.MapIter](ctx, 1))
}

func method_ptr_Value_SetIterKey(ctx reg.DirectCallContext) {
	(*q.Value).SetIterKey(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[*q.MapIter](ctx, 1))
}

func method_Value_SetIterValue(ctx reg.DirectCallContext) {
	q.Value.SetIterValue(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[*q.MapIter](ctx, 1))
}

func method_ptr_Value_SetIterValue(ctx reg.DirectCallContext) {
	(*q.Value).SetIterValue(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[*q.MapIter](ctx, 1))
}

func method_Value_SetLen(ctx reg.DirectCallContext) {
	q.Value.SetLen(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Value_SetLen(ctx reg.DirectCallContext) {
	(*q.Value).SetLen(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_Value_SetMapIndex(ctx reg.DirectCallContext) {
	q.Value.SetMapIndex(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1), reg.DirectCallArg[q.Value](ctx, 2))
}

func method_ptr_Value_SetMapIndex(ctx reg.DirectCallContext) {
	(*q.Value).SetMapIndex(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1), reg.DirectCallArg[q.Value](ctx, 2))
}

func method_Value_SetPointer(ctx reg.DirectCallContext) {
	q.Value.SetPointer(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1))
}

func method_ptr_Value_SetPointer(ctx reg.DirectCallContext) {
	(*q.Value).SetPointer(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[unsafe.Pointer](ctx, 1))
}

func method_Value_SetString(ctx reg.DirectCallContext) {
	q.Value.SetString(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_Value_SetString(ctx reg.DirectCallContext) {
	(*q.Value).SetString(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_Value_SetUint(ctx reg.DirectCallContext) {
	q.Value.SetUint(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[uint64](ctx, 1))
}

func method_ptr_Value_SetUint(ctx reg.DirectCallContext) {
	(*q.Value).SetUint(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[uint64](ctx, 1))
}

func method_Value_SetZero(ctx reg.DirectCallContext) {
	q.Value.SetZero(reg.DirectCallArg[q.Value](ctx, 0))
}

func method_ptr_Value_SetZero(ctx reg.DirectCallContext) {
	(*q.Value).SetZero(reg.DirectCallArg[*q.Value](ctx, 0))
}

func method_Value_Slice(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Slice(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Value_Slice(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Slice(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_Value_Slice3(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Slice3(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_ptr_Value_Slice3(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Slice3(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_Value_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.String(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).String(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_TrySend(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.TrySend(reg.DirectCallArg[q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func method_ptr_Value_TrySend(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).TrySend(reg.DirectCallArg[*q.Value](ctx, 0), reg.DirectCallArg[q.Value](ctx, 1)))
}

func method_Value_Type(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Type(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Type(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.Uint(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_Uint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).Uint(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_UnsafeAddr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.UnsafeAddr(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_UnsafeAddr(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).UnsafeAddr(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_Value_UnsafePointer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Value.UnsafePointer(reg.DirectCallArg[q.Value](ctx, 0)))
}

func method_ptr_Value_UnsafePointer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Value).UnsafePointer(reg.DirectCallArg[*q.Value](ctx, 0)))
}

func method_ptr_ValueError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ValueError).Error(reg.DirectCallArg[*q.ValueError](ctx, 0)))
}

func func_ValueOf(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ValueOf(reg.DirectCallArg[interface{}](ctx, 0)))
}

func func_VisibleFields(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VisibleFields(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_Zero(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Zero(reg.DirectCallArg[q.Type](ctx, 0)))
}
