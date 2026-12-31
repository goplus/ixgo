// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package types

import (
	q "go/types"

	bytes "bytes"
	"github.com/goplus/ixgo/reg"
	ast "go/ast"
	constant "go/constant"
	token "go/token"
	maphash "hash/maphash"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("go/types", map[string]reg.DirectCallAdapter{
		"(*Alias).Obj":                    method_ptr_Alias_Obj,
		"(*Alias).Origin":                 method_ptr_Alias_Origin,
		"(*Alias).Rhs":                    method_ptr_Alias_Rhs,
		"(*Alias).SetTypeParams":          method_ptr_Alias_SetTypeParams,
		"(*Alias).String":                 method_ptr_Alias_String,
		"(*Alias).TypeArgs":               method_ptr_Alias_TypeArgs,
		"(*Alias).TypeParams":             method_ptr_Alias_TypeParams,
		"(*Alias).Underlying":             method_ptr_Alias_Underlying,
		"(*ArgumentError).Error":          method_ptr_ArgumentError_Error,
		"(*ArgumentError).Unwrap":         method_ptr_ArgumentError_Unwrap,
		"(*Array).Elem":                   method_ptr_Array_Elem,
		"(*Array).Len":                    method_ptr_Array_Len,
		"(*Array).String":                 method_ptr_Array_String,
		"(*Array).Underlying":             method_ptr_Array_Underlying,
		"(*Basic).Info":                   method_ptr_Basic_Info,
		"(*Basic).Kind":                   method_ptr_Basic_Kind,
		"(*Basic).Name":                   method_ptr_Basic_Name,
		"(*Basic).String":                 method_ptr_Basic_String,
		"(*Basic).Underlying":             method_ptr_Basic_Underlying,
		"(*Builtin).String":               method_ptr_Builtin_String,
		"(*Chan).Dir":                     method_ptr_Chan_Dir,
		"(*Chan).Elem":                    method_ptr_Chan_Elem,
		"(*Chan).String":                  method_ptr_Chan_String,
		"(*Chan).Underlying":              method_ptr_Chan_Underlying,
		"(*Checker).Files":                method_ptr_Checker_Files,
		"(*Const).String":                 method_ptr_Const_String,
		"(*Const).Val":                    method_ptr_Const_Val,
		"(*Error).Error":                  method_ptr_Error_Error,
		"(*Func).FullName":                method_ptr_Func_FullName,
		"(*Func).Origin":                  method_ptr_Func_Origin,
		"(*Func).Pkg":                     method_ptr_Func_Pkg,
		"(*Func).Scope":                   method_ptr_Func_Scope,
		"(*Func).Signature":               method_ptr_Func_Signature,
		"(*Func).String":                  method_ptr_Func_String,
		"(*Hasher).Equal":                 method_ptr_Hasher_Equal,
		"(*Hasher).Hash":                  method_ptr_Hasher_Hash,
		"(*HasherIgnoreTags).Equal":       method_ptr_HasherIgnoreTags_Equal,
		"(*HasherIgnoreTags).Hash":        method_ptr_HasherIgnoreTags_Hash,
		"(*Info).ObjectOf":                method_ptr_Info_ObjectOf,
		"(*Info).PkgNameOf":               method_ptr_Info_PkgNameOf,
		"(*Info).TypeOf":                  method_ptr_Info_TypeOf,
		"(*Initializer).String":           method_ptr_Initializer_String,
		"(*Instance).String":              method_ptr_Instance_String,
		"(*Interface).Complete":           method_ptr_Interface_Complete,
		"(*Interface).Embedded":           method_ptr_Interface_Embedded,
		"(*Interface).EmbeddedType":       method_ptr_Interface_EmbeddedType,
		"(*Interface).EmbeddedTypes":      method_ptr_Interface_EmbeddedTypes,
		"(*Interface).Empty":              method_ptr_Interface_Empty,
		"(*Interface).ExplicitMethod":     method_ptr_Interface_ExplicitMethod,
		"(*Interface).ExplicitMethods":    method_ptr_Interface_ExplicitMethods,
		"(*Interface).IsComparable":       method_ptr_Interface_IsComparable,
		"(*Interface).IsImplicit":         method_ptr_Interface_IsImplicit,
		"(*Interface).IsMethodSet":        method_ptr_Interface_IsMethodSet,
		"(*Interface).MarkImplicit":       method_ptr_Interface_MarkImplicit,
		"(*Interface).Method":             method_ptr_Interface_Method,
		"(*Interface).Methods":            method_ptr_Interface_Methods,
		"(*Interface).NumEmbeddeds":       method_ptr_Interface_NumEmbeddeds,
		"(*Interface).NumExplicitMethods": method_ptr_Interface_NumExplicitMethods,
		"(*Interface).NumMethods":         method_ptr_Interface_NumMethods,
		"(*Interface).String":             method_ptr_Interface_String,
		"(*Interface).Underlying":         method_ptr_Interface_Underlying,
		"(*Label).String":                 method_ptr_Label_String,
		"(*Map).Elem":                     method_ptr_Map_Elem,
		"(*Map).Key":                      method_ptr_Map_Key,
		"(*Map).String":                   method_ptr_Map_String,
		"(*Map).Underlying":               method_ptr_Map_Underlying,
		"(*MethodSet).At":                 method_ptr_MethodSet_At,
		"(*MethodSet).Len":                method_ptr_MethodSet_Len,
		"(*MethodSet).Lookup":             method_ptr_MethodSet_Lookup,
		"(*MethodSet).Methods":            method_ptr_MethodSet_Methods,
		"(*MethodSet).String":             method_ptr_MethodSet_String,
		"(*Named).AddMethod":              method_ptr_Named_AddMethod,
		"(*Named).Method":                 method_ptr_Named_Method,
		"(*Named).Methods":                method_ptr_Named_Methods,
		"(*Named).NumMethods":             method_ptr_Named_NumMethods,
		"(*Named).Obj":                    method_ptr_Named_Obj,
		"(*Named).Origin":                 method_ptr_Named_Origin,
		"(*Named).SetTypeParams":          method_ptr_Named_SetTypeParams,
		"(*Named).SetUnderlying":          method_ptr_Named_SetUnderlying,
		"(*Named).String":                 method_ptr_Named_String,
		"(*Named).TypeArgs":               method_ptr_Named_TypeArgs,
		"(*Named).TypeParams":             method_ptr_Named_TypeParams,
		"(*Named).Underlying":             method_ptr_Named_Underlying,
		"(*Nil).String":                   method_ptr_Nil_String,
		"(*Package).Complete":             method_ptr_Package_Complete,
		"(*Package).GoVersion":            method_ptr_Package_GoVersion,
		"(*Package).Imports":              method_ptr_Package_Imports,
		"(*Package).MarkComplete":         method_ptr_Package_MarkComplete,
		"(*Package).Name":                 method_ptr_Package_Name,
		"(*Package).Path":                 method_ptr_Package_Path,
		"(*Package).Scope":                method_ptr_Package_Scope,
		"(*Package).SetImports":           method_ptr_Package_SetImports,
		"(*Package).SetName":              method_ptr_Package_SetName,
		"(*Package).String":               method_ptr_Package_String,
		"(*PkgName).Imported":             method_ptr_PkgName_Imported,
		"(*PkgName).String":               method_ptr_PkgName_String,
		"(*Pointer).Elem":                 method_ptr_Pointer_Elem,
		"(*Pointer).String":               method_ptr_Pointer_String,
		"(*Pointer).Underlying":           method_ptr_Pointer_Underlying,
		"(*Scope).Child":                  method_ptr_Scope_Child,
		"(*Scope).Children":               method_ptr_Scope_Children,
		"(*Scope).Contains":               method_ptr_Scope_Contains,
		"(*Scope).End":                    method_ptr_Scope_End,
		"(*Scope).Innermost":              method_ptr_Scope_Innermost,
		"(*Scope).Insert":                 method_ptr_Scope_Insert,
		"(*Scope).Len":                    method_ptr_Scope_Len,
		"(*Scope).Lookup":                 method_ptr_Scope_Lookup,
		"(*Scope).Names":                  method_ptr_Scope_Names,
		"(*Scope).NumChildren":            method_ptr_Scope_NumChildren,
		"(*Scope).Objects":                method_ptr_Scope_Objects,
		"(*Scope).Parent":                 method_ptr_Scope_Parent,
		"(*Scope).Pos":                    method_ptr_Scope_Pos,
		"(*Scope).String":                 method_ptr_Scope_String,
		"(*Scope).WriteTo":                method_ptr_Scope_WriteTo,
		"(*Selection).Index":              method_ptr_Selection_Index,
		"(*Selection).Indirect":           method_ptr_Selection_Indirect,
		"(*Selection).Kind":               method_ptr_Selection_Kind,
		"(*Selection).Obj":                method_ptr_Selection_Obj,
		"(*Selection).Recv":               method_ptr_Selection_Recv,
		"(*Selection).String":             method_ptr_Selection_String,
		"(*Selection).Type":               method_ptr_Selection_Type,
		"(*Signature).Params":             method_ptr_Signature_Params,
		"(*Signature).Recv":               method_ptr_Signature_Recv,
		"(*Signature).RecvTypeParams":     method_ptr_Signature_RecvTypeParams,
		"(*Signature).Results":            method_ptr_Signature_Results,
		"(*Signature).String":             method_ptr_Signature_String,
		"(*Signature).TypeParams":         method_ptr_Signature_TypeParams,
		"(*Signature).Underlying":         method_ptr_Signature_Underlying,
		"(*Signature).Variadic":           method_ptr_Signature_Variadic,
		"(*Slice).Elem":                   method_ptr_Slice_Elem,
		"(*Slice).String":                 method_ptr_Slice_String,
		"(*Slice).Underlying":             method_ptr_Slice_Underlying,
		"(*StdSizes).Alignof":             method_ptr_StdSizes_Alignof,
		"(*StdSizes).Offsetsof":           method_ptr_StdSizes_Offsetsof,
		"(*StdSizes).Sizeof":              method_ptr_StdSizes_Sizeof,
		"(*Struct).Field":                 method_ptr_Struct_Field,
		"(*Struct).Fields":                method_ptr_Struct_Fields,
		"(*Struct).NumFields":             method_ptr_Struct_NumFields,
		"(*Struct).String":                method_ptr_Struct_String,
		"(*Struct).Tag":                   method_ptr_Struct_Tag,
		"(*Struct).Underlying":            method_ptr_Struct_Underlying,
		"(*Term).String":                  method_ptr_Term_String,
		"(*Term).Tilde":                   method_ptr_Term_Tilde,
		"(*Term).Type":                    method_ptr_Term_Type,
		"(*Tuple).At":                     method_ptr_Tuple_At,
		"(*Tuple).Len":                    method_ptr_Tuple_Len,
		"(*Tuple).String":                 method_ptr_Tuple_String,
		"(*Tuple).Underlying":             method_ptr_Tuple_Underlying,
		"(*Tuple).Variables":              method_ptr_Tuple_Variables,
		"(*TypeAndValue).Addressable":     method_ptr_TypeAndValue_Addressable,
		"(*TypeAndValue).Assignable":      method_ptr_TypeAndValue_Assignable,
		"(*TypeAndValue).HasOk":           method_ptr_TypeAndValue_HasOk,
		"(*TypeAndValue).IsBuiltin":       method_ptr_TypeAndValue_IsBuiltin,
		"(*TypeAndValue).IsNil":           method_ptr_TypeAndValue_IsNil,
		"(*TypeAndValue).IsType":          method_ptr_TypeAndValue_IsType,
		"(*TypeAndValue).IsValue":         method_ptr_TypeAndValue_IsValue,
		"(*TypeAndValue).IsVoid":          method_ptr_TypeAndValue_IsVoid,
		"(*TypeList).At":                  method_ptr_TypeList_At,
		"(*TypeList).Len":                 method_ptr_TypeList_Len,
		"(*TypeList).String":              method_ptr_TypeList_String,
		"(*TypeList).Types":               method_ptr_TypeList_Types,
		"(*TypeName).IsAlias":             method_ptr_TypeName_IsAlias,
		"(*TypeName).String":              method_ptr_TypeName_String,
		"(*TypeParam).Constraint":         method_ptr_TypeParam_Constraint,
		"(*TypeParam).Index":              method_ptr_TypeParam_Index,
		"(*TypeParam).Obj":                method_ptr_TypeParam_Obj,
		"(*TypeParam).SetConstraint":      method_ptr_TypeParam_SetConstraint,
		"(*TypeParam).String":             method_ptr_TypeParam_String,
		"(*TypeParam).Underlying":         method_ptr_TypeParam_Underlying,
		"(*TypeParamList).At":             method_ptr_TypeParamList_At,
		"(*TypeParamList).Len":            method_ptr_TypeParamList_Len,
		"(*TypeParamList).String":         method_ptr_TypeParamList_String,
		"(*TypeParamList).TypeParams":     method_ptr_TypeParamList_TypeParams,
		"(*Union).Len":                    method_ptr_Union_Len,
		"(*Union).String":                 method_ptr_Union_String,
		"(*Union).Term":                   method_ptr_Union_Term,
		"(*Union).Terms":                  method_ptr_Union_Terms,
		"(*Union).Underlying":             method_ptr_Union_Underlying,
		"(*Var).Anonymous":                method_ptr_Var_Anonymous,
		"(*Var).Embedded":                 method_ptr_Var_Embedded,
		"(*Var).IsField":                  method_ptr_Var_IsField,
		"(*Var).Kind":                     method_ptr_Var_Kind,
		"(*Var).Origin":                   method_ptr_Var_Origin,
		"(*Var).SetKind":                  method_ptr_Var_SetKind,
		"(*Var).String":                   method_ptr_Var_String,
		"(*VarKind).String":               method_ptr_VarKind_String,
		"(Error).Error":                   method_Error_Error,
		"(Hasher).Equal":                  method_Hasher_Equal,
		"(Hasher).Hash":                   method_Hasher_Hash,
		"(HasherIgnoreTags).Equal":        method_HasherIgnoreTags_Equal,
		"(HasherIgnoreTags).Hash":         method_HasherIgnoreTags_Hash,
		"(Instance).String":               method_Instance_String,
		"(TypeAndValue).Addressable":      method_TypeAndValue_Addressable,
		"(TypeAndValue).Assignable":       method_TypeAndValue_Assignable,
		"(TypeAndValue).HasOk":            method_TypeAndValue_HasOk,
		"(TypeAndValue).IsBuiltin":        method_TypeAndValue_IsBuiltin,
		"(TypeAndValue).IsNil":            method_TypeAndValue_IsNil,
		"(TypeAndValue).IsType":           method_TypeAndValue_IsType,
		"(TypeAndValue).IsValue":          method_TypeAndValue_IsValue,
		"(TypeAndValue).IsVoid":           method_TypeAndValue_IsVoid,
		"(VarKind).String":                method_VarKind_String,
		"AssertableTo":                    func_AssertableTo,
		"AssignableTo":                    func_AssignableTo,
		"CheckExpr":                       func_CheckExpr,
		"CommonUnderlying":                func_CommonUnderlying,
		"Comparable":                      func_Comparable,
		"ConvertibleTo":                   func_ConvertibleTo,
		"DefPredeclaredTestFuncs":         func_DefPredeclaredTestFuncs,
		"Default":                         func_Default,
		"ExprString":                      func_ExprString,
		"Id":                              func_Id,
		"Identical":                       func_Identical,
		"IdenticalIgnoreTags":             func_IdenticalIgnoreTags,
		"Implements":                      func_Implements,
		"IsInterface":                     func_IsInterface,
		"NewAlias":                        func_NewAlias,
		"NewArray":                        func_NewArray,
		"NewChan":                         func_NewChan,
		"NewChecker":                      func_NewChecker,
		"NewConst":                        func_NewConst,
		"NewContext":                      func_NewContext,
		"NewField":                        func_NewField,
		"NewFunc":                         func_NewFunc,
		"NewInterface":                    func_NewInterface,
		"NewInterfaceType":                func_NewInterfaceType,
		"NewLabel":                        func_NewLabel,
		"NewMap":                          func_NewMap,
		"NewMethodSet":                    func_NewMethodSet,
		"NewNamed":                        func_NewNamed,
		"NewPackage":                      func_NewPackage,
		"NewParam":                        func_NewParam,
		"NewPkgName":                      func_NewPkgName,
		"NewPointer":                      func_NewPointer,
		"NewScope":                        func_NewScope,
		"NewSignature":                    func_NewSignature,
		"NewSignatureType":                func_NewSignatureType,
		"NewSlice":                        func_NewSlice,
		"NewStruct":                       func_NewStruct,
		"NewTerm":                         func_NewTerm,
		"NewTuple":                        func_NewTuple,
		"NewTypeList":                     func_NewTypeList,
		"NewTypeName":                     func_NewTypeName,
		"NewTypeParam":                    func_NewTypeParam,
		"NewTypeParamList":                func_NewTypeParamList,
		"NewUnion":                        func_NewUnion,
		"NewVar":                          func_NewVar,
		"ObjectString":                    func_ObjectString,
		"RelativeTo":                      func_RelativeTo,
		"Satisfies":                       func_Satisfies,
		"SelectionString":                 func_SelectionString,
		"SizesFor":                        func_SizesFor,
		"StrictlyComparable":              func_StrictlyComparable,
		"TypeString":                      func_TypeString,
		"Unalias":                         func_Unalias,
		"WriteExpr":                       func_WriteExpr,
		"WriteSignature":                  func_WriteSignature,
		"WriteType":                       func_WriteType,
	})
}

func method_ptr_Alias_Obj(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).Obj(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_Alias_Origin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).Origin(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_Alias_Rhs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).Rhs(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_Alias_SetTypeParams(ctx reg.DirectCallContext) {
	(*q.Alias).SetTypeParams(reg.DirectCallArg[*q.Alias](ctx, 0), reg.DirectCallArg[[]*q.TypeParam](ctx, 1))
}

func method_ptr_Alias_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).String(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_Alias_TypeArgs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).TypeArgs(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_Alias_TypeParams(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).TypeParams(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_Alias_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Alias).Underlying(reg.DirectCallArg[*q.Alias](ctx, 0)))
}

func method_ptr_ArgumentError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ArgumentError).Error(reg.DirectCallArg[*q.ArgumentError](ctx, 0)))
}

func method_ptr_ArgumentError_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ArgumentError).Unwrap(reg.DirectCallArg[*q.ArgumentError](ctx, 0)))
}

func method_ptr_Array_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Array).Elem(reg.DirectCallArg[*q.Array](ctx, 0)))
}

func method_ptr_Array_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Array).Len(reg.DirectCallArg[*q.Array](ctx, 0)))
}

func method_ptr_Array_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Array).String(reg.DirectCallArg[*q.Array](ctx, 0)))
}

func method_ptr_Array_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Array).Underlying(reg.DirectCallArg[*q.Array](ctx, 0)))
}

func func_AssertableTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AssertableTo(reg.DirectCallArg[*q.Interface](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_AssignableTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.AssignableTo(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_ptr_Basic_Info(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Basic).Info(reg.DirectCallArg[*q.Basic](ctx, 0)))
}

func method_ptr_Basic_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Basic).Kind(reg.DirectCallArg[*q.Basic](ctx, 0)))
}

func method_ptr_Basic_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Basic).Name(reg.DirectCallArg[*q.Basic](ctx, 0)))
}

func method_ptr_Basic_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Basic).String(reg.DirectCallArg[*q.Basic](ctx, 0)))
}

func method_ptr_Basic_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Basic).Underlying(reg.DirectCallArg[*q.Basic](ctx, 0)))
}

func method_ptr_Builtin_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Builtin).String(reg.DirectCallArg[*q.Builtin](ctx, 0)))
}

func method_ptr_Chan_Dir(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Chan).Dir(reg.DirectCallArg[*q.Chan](ctx, 0)))
}

func method_ptr_Chan_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Chan).Elem(reg.DirectCallArg[*q.Chan](ctx, 0)))
}

func method_ptr_Chan_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Chan).String(reg.DirectCallArg[*q.Chan](ctx, 0)))
}

func method_ptr_Chan_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Chan).Underlying(reg.DirectCallArg[*q.Chan](ctx, 0)))
}

func func_CheckExpr(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CheckExpr(reg.DirectCallArg[*token.FileSet](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[token.Pos](ctx, 2), reg.DirectCallArg[ast.Expr](ctx, 3), reg.DirectCallArg[*q.Info](ctx, 4)))
}

func method_ptr_Checker_Files(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Checker).Files(reg.DirectCallArg[*q.Checker](ctx, 0), reg.DirectCallArg[[]*ast.File](ctx, 1)))
}

func func_CommonUnderlying(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CommonUnderlying(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_Comparable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Comparable(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_ptr_Const_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Const).String(reg.DirectCallArg[*q.Const](ctx, 0)))
}

func method_ptr_Const_Val(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Const).Val(reg.DirectCallArg[*q.Const](ctx, 0)))
}

func func_ConvertibleTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ConvertibleTo(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_DefPredeclaredTestFuncs(ctx reg.DirectCallContext) {
	q.DefPredeclaredTestFuncs()
}

func func_Default(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Default(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Error.Error(reg.DirectCallArg[q.Error](ctx, 0)))
}

func method_ptr_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Error(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func func_ExprString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ExprString(reg.DirectCallArg[ast.Expr](ctx, 0)))
}

func method_ptr_Func_FullName(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).FullName(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_ptr_Func_Origin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Origin(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_ptr_Func_Pkg(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Pkg(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_ptr_Func_Scope(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Scope(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_ptr_Func_Signature(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).Signature(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_ptr_Func_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Func).String(reg.DirectCallArg[*q.Func](ctx, 0)))
}

func method_Hasher_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Hasher.Equal(reg.DirectCallArg[q.Hasher](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2)))
}

func method_ptr_Hasher_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Hasher).Equal(reg.DirectCallArg[*q.Hasher](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2)))
}

func method_Hasher_Hash(ctx reg.DirectCallContext) {
	q.Hasher.Hash(reg.DirectCallArg[q.Hasher](ctx, 0), reg.DirectCallArg[*maphash.Hash](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2))
}

func method_ptr_Hasher_Hash(ctx reg.DirectCallContext) {
	(*q.Hasher).Hash(reg.DirectCallArg[*q.Hasher](ctx, 0), reg.DirectCallArg[*maphash.Hash](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2))
}

func method_HasherIgnoreTags_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HasherIgnoreTags.Equal(reg.DirectCallArg[q.HasherIgnoreTags](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2)))
}

func method_ptr_HasherIgnoreTags_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.HasherIgnoreTags).Equal(reg.DirectCallArg[*q.HasherIgnoreTags](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2)))
}

func method_HasherIgnoreTags_Hash(ctx reg.DirectCallContext) {
	q.HasherIgnoreTags.Hash(reg.DirectCallArg[q.HasherIgnoreTags](ctx, 0), reg.DirectCallArg[*maphash.Hash](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2))
}

func method_ptr_HasherIgnoreTags_Hash(ctx reg.DirectCallContext) {
	(*q.HasherIgnoreTags).Hash(reg.DirectCallArg[*q.HasherIgnoreTags](ctx, 0), reg.DirectCallArg[*maphash.Hash](ctx, 1), reg.DirectCallArg[q.Type](ctx, 2))
}

func func_Id(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Id(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Identical(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Identical(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_IdenticalIgnoreTags(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IdenticalIgnoreTags(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_Implements(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Implements(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[*q.Interface](ctx, 1)))
}

func method_ptr_Info_ObjectOf(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Info).ObjectOf(reg.DirectCallArg[*q.Info](ctx, 0), reg.DirectCallArg[*ast.Ident](ctx, 1)))
}

func method_ptr_Info_PkgNameOf(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Info).PkgNameOf(reg.DirectCallArg[*q.Info](ctx, 0), reg.DirectCallArg[*ast.ImportSpec](ctx, 1)))
}

func method_ptr_Info_TypeOf(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Info).TypeOf(reg.DirectCallArg[*q.Info](ctx, 0), reg.DirectCallArg[ast.Expr](ctx, 1)))
}

func method_ptr_Initializer_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Initializer).String(reg.DirectCallArg[*q.Initializer](ctx, 0)))
}

func method_Instance_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Instance.String(reg.DirectCallArg[q.Instance](ctx, 0)))
}

func method_ptr_Instance_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Instance).String(reg.DirectCallArg[*q.Instance](ctx, 0)))
}

func method_ptr_Interface_Complete(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).Complete(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_Embedded(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).Embedded(reg.DirectCallArg[*q.Interface](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Interface_EmbeddedType(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).EmbeddedType(reg.DirectCallArg[*q.Interface](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Interface_EmbeddedTypes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).EmbeddedTypes(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_Empty(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).Empty(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_ExplicitMethod(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).ExplicitMethod(reg.DirectCallArg[*q.Interface](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Interface_ExplicitMethods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).ExplicitMethods(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_IsComparable(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).IsComparable(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_IsImplicit(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).IsImplicit(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_IsMethodSet(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).IsMethodSet(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_MarkImplicit(ctx reg.DirectCallContext) {
	(*q.Interface).MarkImplicit(reg.DirectCallArg[*q.Interface](ctx, 0))
}

func method_ptr_Interface_Method(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).Method(reg.DirectCallArg[*q.Interface](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Interface_Methods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).Methods(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_NumEmbeddeds(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).NumEmbeddeds(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_NumExplicitMethods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).NumExplicitMethods(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_NumMethods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).NumMethods(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).String(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func method_ptr_Interface_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Interface).Underlying(reg.DirectCallArg[*q.Interface](ctx, 0)))
}

func func_IsInterface(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsInterface(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_ptr_Label_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Label).String(reg.DirectCallArg[*q.Label](ctx, 0)))
}

func method_ptr_Map_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).Elem(reg.DirectCallArg[*q.Map](ctx, 0)))
}

func method_ptr_Map_Key(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).Key(reg.DirectCallArg[*q.Map](ctx, 0)))
}

func method_ptr_Map_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).String(reg.DirectCallArg[*q.Map](ctx, 0)))
}

func method_ptr_Map_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Map).Underlying(reg.DirectCallArg[*q.Map](ctx, 0)))
}

func method_ptr_MethodSet_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MethodSet).At(reg.DirectCallArg[*q.MethodSet](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_MethodSet_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MethodSet).Len(reg.DirectCallArg[*q.MethodSet](ctx, 0)))
}

func method_ptr_MethodSet_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MethodSet).Lookup(reg.DirectCallArg[*q.MethodSet](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_MethodSet_Methods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MethodSet).Methods(reg.DirectCallArg[*q.MethodSet](ctx, 0)))
}

func method_ptr_MethodSet_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MethodSet).String(reg.DirectCallArg[*q.MethodSet](ctx, 0)))
}

func method_ptr_Named_AddMethod(ctx reg.DirectCallContext) {
	(*q.Named).AddMethod(reg.DirectCallArg[*q.Named](ctx, 0), reg.DirectCallArg[*q.Func](ctx, 1))
}

func method_ptr_Named_Method(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).Method(reg.DirectCallArg[*q.Named](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Named_Methods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).Methods(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_NumMethods(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).NumMethods(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_Obj(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).Obj(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_Origin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).Origin(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_SetTypeParams(ctx reg.DirectCallContext) {
	(*q.Named).SetTypeParams(reg.DirectCallArg[*q.Named](ctx, 0), reg.DirectCallArg[[]*q.TypeParam](ctx, 1))
}

func method_ptr_Named_SetUnderlying(ctx reg.DirectCallContext) {
	(*q.Named).SetUnderlying(reg.DirectCallArg[*q.Named](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1))
}

func method_ptr_Named_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).String(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_TypeArgs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).TypeArgs(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_TypeParams(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).TypeParams(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func method_ptr_Named_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Named).Underlying(reg.DirectCallArg[*q.Named](ctx, 0)))
}

func func_NewAlias(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewAlias(reg.DirectCallArg[*q.TypeName](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_NewArray(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewArray(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[int64](ctx, 1)))
}

func func_NewChan(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewChan(reg.DirectCallArg[q.ChanDir](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_NewChecker(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewChecker(reg.DirectCallArg[*q.Config](ctx, 0), reg.DirectCallArg[*token.FileSet](ctx, 1), reg.DirectCallArg[*q.Package](ctx, 2), reg.DirectCallArg[*q.Info](ctx, 3)))
}

func func_NewConst(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewConst(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[q.Type](ctx, 3), reg.DirectCallArg[constant.Value](ctx, 4)))
}

func func_NewContext(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewContext())
}

func func_NewField(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewField(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[q.Type](ctx, 3), reg.DirectCallArg[bool](ctx, 4)))
}

func func_NewFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFunc(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[*q.Signature](ctx, 3)))
}

func func_NewInterface(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewInterface(reg.DirectCallArg[[]*q.Func](ctx, 0), reg.DirectCallArg[[]*q.Named](ctx, 1)))
}

func func_NewInterfaceType(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewInterfaceType(reg.DirectCallArg[[]*q.Func](ctx, 0), reg.DirectCallArg[[]q.Type](ctx, 1)))
}

func func_NewLabel(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewLabel(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func func_NewMap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewMap(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_NewMethodSet(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewMethodSet(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_NewNamed(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewNamed(reg.DirectCallArg[*q.TypeName](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1), reg.DirectCallArg[[]*q.Func](ctx, 2)))
}

func func_NewPackage(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewPackage(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_NewParam(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewParam(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[q.Type](ctx, 3)))
}

func func_NewPkgName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewPkgName(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[*q.Package](ctx, 3)))
}

func func_NewPointer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewPointer(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_NewScope(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewScope(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[token.Pos](ctx, 1), reg.DirectCallArg[token.Pos](ctx, 2), reg.DirectCallArg[string](ctx, 3)))
}

func func_NewSignature(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSignature(reg.DirectCallArg[*q.Var](ctx, 0), reg.DirectCallArg[*q.Tuple](ctx, 1), reg.DirectCallArg[*q.Tuple](ctx, 2), reg.DirectCallArg[bool](ctx, 3)))
}

func func_NewSignatureType(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSignatureType(reg.DirectCallArg[*q.Var](ctx, 0), reg.DirectCallArg[[]*q.TypeParam](ctx, 1), reg.DirectCallArg[[]*q.TypeParam](ctx, 2), reg.DirectCallArg[*q.Tuple](ctx, 3), reg.DirectCallArg[*q.Tuple](ctx, 4), reg.DirectCallArg[bool](ctx, 5)))
}

func func_NewSlice(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewSlice(reg.DirectCallArg[q.Type](ctx, 0)))
}

func func_NewStruct(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewStruct(reg.DirectCallArg[[]*q.Var](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)))
}

func func_NewTerm(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTerm(reg.DirectCallArg[bool](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_NewTuple(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTuple(reg.DirectCallArg[[]*q.Var](ctx, 0)...))
}

func func_NewTypeList(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTypeList(reg.DirectCallArg[[]q.Type](ctx, 0)))
}

func func_NewTypeName(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTypeName(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[q.Type](ctx, 3)))
}

func func_NewTypeParam(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTypeParam(reg.DirectCallArg[*q.TypeName](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_NewTypeParamList(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewTypeParamList(reg.DirectCallArg[[]*q.TypeParam](ctx, 0)))
}

func func_NewUnion(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewUnion(reg.DirectCallArg[[]*q.Term](ctx, 0)))
}

func func_NewVar(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewVar(reg.DirectCallArg[token.Pos](ctx, 0), reg.DirectCallArg[*q.Package](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[q.Type](ctx, 3)))
}

func method_ptr_Nil_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Nil).String(reg.DirectCallArg[*q.Nil](ctx, 0)))
}

func func_ObjectString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ObjectString(reg.DirectCallArg[q.Object](ctx, 0), reg.DirectCallArg[q.Qualifier](ctx, 1)))
}

func method_ptr_Package_Complete(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Complete(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_GoVersion(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).GoVersion(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_Imports(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Imports(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_MarkComplete(ctx reg.DirectCallContext) {
	(*q.Package).MarkComplete(reg.DirectCallArg[*q.Package](ctx, 0))
}

func method_ptr_Package_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Name(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_Path(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Path(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_Scope(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Scope(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_SetImports(ctx reg.DirectCallContext) {
	(*q.Package).SetImports(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[[]*q.Package](ctx, 1))
}

func method_ptr_Package_SetName(ctx reg.DirectCallContext) {
	(*q.Package).SetName(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_Package_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).String(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_PkgName_Imported(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PkgName).Imported(reg.DirectCallArg[*q.PkgName](ctx, 0)))
}

func method_ptr_PkgName_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PkgName).String(reg.DirectCallArg[*q.PkgName](ctx, 0)))
}

func method_ptr_Pointer_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).Elem(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func method_ptr_Pointer_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).String(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func method_ptr_Pointer_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pointer).Underlying(reg.DirectCallArg[*q.Pointer](ctx, 0)))
}

func func_RelativeTo(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelativeTo(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func func_Satisfies(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Satisfies(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[*q.Interface](ctx, 1)))
}

func method_ptr_Scope_Child(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Child(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Scope_Children(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Children(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Contains(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[token.Pos](ctx, 1)))
}

func method_ptr_Scope_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).End(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_Innermost(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Innermost(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[token.Pos](ctx, 1)))
}

func method_ptr_Scope_Insert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Insert(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[q.Object](ctx, 1)))
}

func method_ptr_Scope_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Len(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Lookup(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Scope_Names(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Names(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_NumChildren(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).NumChildren(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_Objects(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Objects(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_Parent(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Parent(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Pos(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).String(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_Scope_WriteTo(ctx reg.DirectCallContext) {
	(*q.Scope).WriteTo(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[bool](ctx, 3))
}

func method_ptr_Selection_Index(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).Index(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func method_ptr_Selection_Indirect(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).Indirect(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func method_ptr_Selection_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).Kind(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func method_ptr_Selection_Obj(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).Obj(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func method_ptr_Selection_Recv(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).Recv(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func method_ptr_Selection_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).String(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func method_ptr_Selection_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Selection).Type(reg.DirectCallArg[*q.Selection](ctx, 0)))
}

func func_SelectionString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SelectionString(reg.DirectCallArg[*q.Selection](ctx, 0), reg.DirectCallArg[q.Qualifier](ctx, 1)))
}

func method_ptr_Signature_Params(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).Params(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_Recv(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).Recv(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_RecvTypeParams(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).RecvTypeParams(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_Results(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).Results(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).String(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_TypeParams(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).TypeParams(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).Underlying(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func method_ptr_Signature_Variadic(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Signature).Variadic(reg.DirectCallArg[*q.Signature](ctx, 0)))
}

func func_SizesFor(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SizesFor(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Slice_Elem(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Slice).Elem(reg.DirectCallArg[*q.Slice](ctx, 0)))
}

func method_ptr_Slice_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Slice).String(reg.DirectCallArg[*q.Slice](ctx, 0)))
}

func method_ptr_Slice_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Slice).Underlying(reg.DirectCallArg[*q.Slice](ctx, 0)))
}

func method_ptr_StdSizes_Alignof(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StdSizes).Alignof(reg.DirectCallArg[*q.StdSizes](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func method_ptr_StdSizes_Offsetsof(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StdSizes).Offsetsof(reg.DirectCallArg[*q.StdSizes](ctx, 0), reg.DirectCallArg[[]*q.Var](ctx, 1)))
}

func method_ptr_StdSizes_Sizeof(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StdSizes).Sizeof(reg.DirectCallArg[*q.StdSizes](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1)))
}

func func_StrictlyComparable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.StrictlyComparable(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_ptr_Struct_Field(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Struct).Field(reg.DirectCallArg[*q.Struct](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Struct_Fields(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Struct).Fields(reg.DirectCallArg[*q.Struct](ctx, 0)))
}

func method_ptr_Struct_NumFields(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Struct).NumFields(reg.DirectCallArg[*q.Struct](ctx, 0)))
}

func method_ptr_Struct_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Struct).String(reg.DirectCallArg[*q.Struct](ctx, 0)))
}

func method_ptr_Struct_Tag(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Struct).Tag(reg.DirectCallArg[*q.Struct](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Struct_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Struct).Underlying(reg.DirectCallArg[*q.Struct](ctx, 0)))
}

func method_ptr_Term_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Term).String(reg.DirectCallArg[*q.Term](ctx, 0)))
}

func method_ptr_Term_Tilde(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Term).Tilde(reg.DirectCallArg[*q.Term](ctx, 0)))
}

func method_ptr_Term_Type(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Term).Type(reg.DirectCallArg[*q.Term](ctx, 0)))
}

func method_ptr_Tuple_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tuple).At(reg.DirectCallArg[*q.Tuple](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Tuple_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tuple).Len(reg.DirectCallArg[*q.Tuple](ctx, 0)))
}

func method_ptr_Tuple_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tuple).String(reg.DirectCallArg[*q.Tuple](ctx, 0)))
}

func method_ptr_Tuple_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tuple).Underlying(reg.DirectCallArg[*q.Tuple](ctx, 0)))
}

func method_ptr_Tuple_Variables(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tuple).Variables(reg.DirectCallArg[*q.Tuple](ctx, 0)))
}

func method_TypeAndValue_Addressable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.Addressable(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_Addressable(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).Addressable(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_Assignable(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.Assignable(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_Assignable(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).Assignable(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_HasOk(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.HasOk(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_HasOk(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).HasOk(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_IsBuiltin(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.IsBuiltin(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_IsBuiltin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).IsBuiltin(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_IsNil(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.IsNil(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_IsNil(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).IsNil(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_IsType(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.IsType(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_IsType(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).IsType(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_IsValue(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.IsValue(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_IsValue(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).IsValue(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_TypeAndValue_IsVoid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeAndValue.IsVoid(reg.DirectCallArg[q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeAndValue_IsVoid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAndValue).IsVoid(reg.DirectCallArg[*q.TypeAndValue](ctx, 0)))
}

func method_ptr_TypeList_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeList).At(reg.DirectCallArg[*q.TypeList](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_TypeList_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeList).Len(reg.DirectCallArg[*q.TypeList](ctx, 0)))
}

func method_ptr_TypeList_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeList).String(reg.DirectCallArg[*q.TypeList](ctx, 0)))
}

func method_ptr_TypeList_Types(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeList).Types(reg.DirectCallArg[*q.TypeList](ctx, 0)))
}

func method_ptr_TypeName_IsAlias(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeName).IsAlias(reg.DirectCallArg[*q.TypeName](ctx, 0)))
}

func method_ptr_TypeName_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeName).String(reg.DirectCallArg[*q.TypeName](ctx, 0)))
}

func method_ptr_TypeParam_Constraint(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParam).Constraint(reg.DirectCallArg[*q.TypeParam](ctx, 0)))
}

func method_ptr_TypeParam_Index(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParam).Index(reg.DirectCallArg[*q.TypeParam](ctx, 0)))
}

func method_ptr_TypeParam_Obj(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParam).Obj(reg.DirectCallArg[*q.TypeParam](ctx, 0)))
}

func method_ptr_TypeParam_SetConstraint(ctx reg.DirectCallContext) {
	(*q.TypeParam).SetConstraint(reg.DirectCallArg[*q.TypeParam](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1))
}

func method_ptr_TypeParam_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParam).String(reg.DirectCallArg[*q.TypeParam](ctx, 0)))
}

func method_ptr_TypeParam_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParam).Underlying(reg.DirectCallArg[*q.TypeParam](ctx, 0)))
}

func method_ptr_TypeParamList_At(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParamList).At(reg.DirectCallArg[*q.TypeParamList](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_TypeParamList_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParamList).Len(reg.DirectCallArg[*q.TypeParamList](ctx, 0)))
}

func method_ptr_TypeParamList_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParamList).String(reg.DirectCallArg[*q.TypeParamList](ctx, 0)))
}

func method_ptr_TypeParamList_TypeParams(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeParamList).TypeParams(reg.DirectCallArg[*q.TypeParamList](ctx, 0)))
}

func func_TypeString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TypeString(reg.DirectCallArg[q.Type](ctx, 0), reg.DirectCallArg[q.Qualifier](ctx, 1)))
}

func func_Unalias(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unalias(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_ptr_Union_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Union).Len(reg.DirectCallArg[*q.Union](ctx, 0)))
}

func method_ptr_Union_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Union).String(reg.DirectCallArg[*q.Union](ctx, 0)))
}

func method_ptr_Union_Term(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Union).Term(reg.DirectCallArg[*q.Union](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Union_Terms(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Union).Terms(reg.DirectCallArg[*q.Union](ctx, 0)))
}

func method_ptr_Union_Underlying(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Union).Underlying(reg.DirectCallArg[*q.Union](ctx, 0)))
}

func method_ptr_Var_Anonymous(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Var).Anonymous(reg.DirectCallArg[*q.Var](ctx, 0)))
}

func method_ptr_Var_Embedded(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Var).Embedded(reg.DirectCallArg[*q.Var](ctx, 0)))
}

func method_ptr_Var_IsField(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Var).IsField(reg.DirectCallArg[*q.Var](ctx, 0)))
}

func method_ptr_Var_Kind(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Var).Kind(reg.DirectCallArg[*q.Var](ctx, 0)))
}

func method_ptr_Var_Origin(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Var).Origin(reg.DirectCallArg[*q.Var](ctx, 0)))
}

func method_ptr_Var_SetKind(ctx reg.DirectCallContext) {
	(*q.Var).SetKind(reg.DirectCallArg[*q.Var](ctx, 0), reg.DirectCallArg[q.VarKind](ctx, 1))
}

func method_ptr_Var_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Var).String(reg.DirectCallArg[*q.Var](ctx, 0)))
}

func method_VarKind_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.VarKind.String(reg.DirectCallArg[q.VarKind](ctx, 0)))
}

func method_ptr_VarKind_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.VarKind).String(reg.DirectCallArg[*q.VarKind](ctx, 0)))
}

func func_WriteExpr(ctx reg.DirectCallContext) {
	q.WriteExpr(reg.DirectCallArg[*bytes.Buffer](ctx, 0), reg.DirectCallArg[ast.Expr](ctx, 1))
}

func func_WriteSignature(ctx reg.DirectCallContext) {
	q.WriteSignature(reg.DirectCallArg[*bytes.Buffer](ctx, 0), reg.DirectCallArg[*q.Signature](ctx, 1), reg.DirectCallArg[q.Qualifier](ctx, 2))
}

func func_WriteType(ctx reg.DirectCallContext) {
	q.WriteType(reg.DirectCallArg[*bytes.Buffer](ctx, 0), reg.DirectCallArg[q.Type](ctx, 1), reg.DirectCallArg[q.Qualifier](ctx, 2))
}
