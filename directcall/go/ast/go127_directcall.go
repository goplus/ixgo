// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package ast

import (
	q "go/ast"

	"github.com/goplus/ixgo/reg"
	token "go/token"
	io "io"
	reflect "reflect"
)

func init() {
	reg.RegisterDirectCalls("go/ast", map[string]reg.DirectCallAdapter{
		"(*ArrayType).End":       method_ptr_ArrayType_End,
		"(*ArrayType).Pos":       method_ptr_ArrayType_Pos,
		"(*AssignStmt).End":      method_ptr_AssignStmt_End,
		"(*AssignStmt).Pos":      method_ptr_AssignStmt_Pos,
		"(*BadDecl).End":         method_ptr_BadDecl_End,
		"(*BadDecl).Pos":         method_ptr_BadDecl_Pos,
		"(*BadExpr).End":         method_ptr_BadExpr_End,
		"(*BadExpr).Pos":         method_ptr_BadExpr_Pos,
		"(*BadStmt).End":         method_ptr_BadStmt_End,
		"(*BadStmt).Pos":         method_ptr_BadStmt_Pos,
		"(*BasicLit).End":        method_ptr_BasicLit_End,
		"(*BasicLit).Pos":        method_ptr_BasicLit_Pos,
		"(*BinaryExpr).End":      method_ptr_BinaryExpr_End,
		"(*BinaryExpr).Pos":      method_ptr_BinaryExpr_Pos,
		"(*BlockStmt).End":       method_ptr_BlockStmt_End,
		"(*BlockStmt).Pos":       method_ptr_BlockStmt_Pos,
		"(*BranchStmt).End":      method_ptr_BranchStmt_End,
		"(*BranchStmt).Pos":      method_ptr_BranchStmt_Pos,
		"(*CallExpr).End":        method_ptr_CallExpr_End,
		"(*CallExpr).Pos":        method_ptr_CallExpr_Pos,
		"(*CaseClause).End":      method_ptr_CaseClause_End,
		"(*CaseClause).Pos":      method_ptr_CaseClause_Pos,
		"(*ChanType).End":        method_ptr_ChanType_End,
		"(*ChanType).Pos":        method_ptr_ChanType_Pos,
		"(*CommClause).End":      method_ptr_CommClause_End,
		"(*CommClause).Pos":      method_ptr_CommClause_Pos,
		"(*Comment).End":         method_ptr_Comment_End,
		"(*Comment).Pos":         method_ptr_Comment_Pos,
		"(*CommentGroup).End":    method_ptr_CommentGroup_End,
		"(*CommentGroup).Pos":    method_ptr_CommentGroup_Pos,
		"(*CommentGroup).Text":   method_ptr_CommentGroup_Text,
		"(*CommentMap).Comments": method_ptr_CommentMap_Comments,
		"(*CommentMap).Filter":   method_ptr_CommentMap_Filter,
		"(*CommentMap).String":   method_ptr_CommentMap_String,
		"(*CommentMap).Update":   method_ptr_CommentMap_Update,
		"(*CompositeLit).End":    method_ptr_CompositeLit_End,
		"(*CompositeLit).Pos":    method_ptr_CompositeLit_Pos,
		"(*DeclStmt).End":        method_ptr_DeclStmt_End,
		"(*DeclStmt).Pos":        method_ptr_DeclStmt_Pos,
		"(*DeferStmt).End":       method_ptr_DeferStmt_End,
		"(*DeferStmt).Pos":       method_ptr_DeferStmt_Pos,
		"(*Directive).End":       method_ptr_Directive_End,
		"(*Directive).Pos":       method_ptr_Directive_Pos,
		"(*Ellipsis).End":        method_ptr_Ellipsis_End,
		"(*Ellipsis).Pos":        method_ptr_Ellipsis_Pos,
		"(*EmptyStmt).End":       method_ptr_EmptyStmt_End,
		"(*EmptyStmt).Pos":       method_ptr_EmptyStmt_Pos,
		"(*ExprStmt).End":        method_ptr_ExprStmt_End,
		"(*ExprStmt).Pos":        method_ptr_ExprStmt_Pos,
		"(*Field).End":           method_ptr_Field_End,
		"(*Field).Pos":           method_ptr_Field_Pos,
		"(*FieldList).End":       method_ptr_FieldList_End,
		"(*FieldList).NumFields": method_ptr_FieldList_NumFields,
		"(*FieldList).Pos":       method_ptr_FieldList_Pos,
		"(*File).End":            method_ptr_File_End,
		"(*File).Pos":            method_ptr_File_Pos,
		"(*ForStmt).End":         method_ptr_ForStmt_End,
		"(*ForStmt).Pos":         method_ptr_ForStmt_Pos,
		"(*FuncDecl).End":        method_ptr_FuncDecl_End,
		"(*FuncDecl).Pos":        method_ptr_FuncDecl_Pos,
		"(*FuncLit).End":         method_ptr_FuncLit_End,
		"(*FuncLit).Pos":         method_ptr_FuncLit_Pos,
		"(*FuncType).End":        method_ptr_FuncType_End,
		"(*FuncType).Pos":        method_ptr_FuncType_Pos,
		"(*GenDecl).End":         method_ptr_GenDecl_End,
		"(*GenDecl).Pos":         method_ptr_GenDecl_Pos,
		"(*GoStmt).End":          method_ptr_GoStmt_End,
		"(*GoStmt).Pos":          method_ptr_GoStmt_Pos,
		"(*Ident).End":           method_ptr_Ident_End,
		"(*Ident).IsExported":    method_ptr_Ident_IsExported,
		"(*Ident).Pos":           method_ptr_Ident_Pos,
		"(*Ident).String":        method_ptr_Ident_String,
		"(*IfStmt).End":          method_ptr_IfStmt_End,
		"(*IfStmt).Pos":          method_ptr_IfStmt_Pos,
		"(*ImportSpec).End":      method_ptr_ImportSpec_End,
		"(*ImportSpec).Pos":      method_ptr_ImportSpec_Pos,
		"(*IncDecStmt).End":      method_ptr_IncDecStmt_End,
		"(*IncDecStmt).Pos":      method_ptr_IncDecStmt_Pos,
		"(*IndexExpr).End":       method_ptr_IndexExpr_End,
		"(*IndexExpr).Pos":       method_ptr_IndexExpr_Pos,
		"(*IndexListExpr).End":   method_ptr_IndexListExpr_End,
		"(*IndexListExpr).Pos":   method_ptr_IndexListExpr_Pos,
		"(*InterfaceType).End":   method_ptr_InterfaceType_End,
		"(*InterfaceType).Pos":   method_ptr_InterfaceType_Pos,
		"(*KeyValueExpr).End":    method_ptr_KeyValueExpr_End,
		"(*KeyValueExpr).Pos":    method_ptr_KeyValueExpr_Pos,
		"(*LabeledStmt).End":     method_ptr_LabeledStmt_End,
		"(*LabeledStmt).Pos":     method_ptr_LabeledStmt_Pos,
		"(*MapType).End":         method_ptr_MapType_End,
		"(*MapType).Pos":         method_ptr_MapType_Pos,
		"(*ObjKind).String":      method_ptr_ObjKind_String,
		"(*Object).Pos":          method_ptr_Object_Pos,
		"(*Package).End":         method_ptr_Package_End,
		"(*Package).Pos":         method_ptr_Package_Pos,
		"(*ParenExpr).End":       method_ptr_ParenExpr_End,
		"(*ParenExpr).Pos":       method_ptr_ParenExpr_Pos,
		"(*RangeStmt).End":       method_ptr_RangeStmt_End,
		"(*RangeStmt).Pos":       method_ptr_RangeStmt_Pos,
		"(*ReturnStmt).End":      method_ptr_ReturnStmt_End,
		"(*ReturnStmt).Pos":      method_ptr_ReturnStmt_Pos,
		"(*Scope).Insert":        method_ptr_Scope_Insert,
		"(*Scope).Lookup":        method_ptr_Scope_Lookup,
		"(*Scope).String":        method_ptr_Scope_String,
		"(*SelectStmt).End":      method_ptr_SelectStmt_End,
		"(*SelectStmt).Pos":      method_ptr_SelectStmt_Pos,
		"(*SelectorExpr).End":    method_ptr_SelectorExpr_End,
		"(*SelectorExpr).Pos":    method_ptr_SelectorExpr_Pos,
		"(*SendStmt).End":        method_ptr_SendStmt_End,
		"(*SendStmt).Pos":        method_ptr_SendStmt_Pos,
		"(*SliceExpr).End":       method_ptr_SliceExpr_End,
		"(*SliceExpr).Pos":       method_ptr_SliceExpr_Pos,
		"(*StarExpr).End":        method_ptr_StarExpr_End,
		"(*StarExpr).Pos":        method_ptr_StarExpr_Pos,
		"(*StructType).End":      method_ptr_StructType_End,
		"(*StructType).Pos":      method_ptr_StructType_Pos,
		"(*SwitchStmt).End":      method_ptr_SwitchStmt_End,
		"(*SwitchStmt).Pos":      method_ptr_SwitchStmt_Pos,
		"(*TypeAssertExpr).End":  method_ptr_TypeAssertExpr_End,
		"(*TypeAssertExpr).Pos":  method_ptr_TypeAssertExpr_Pos,
		"(*TypeSpec).End":        method_ptr_TypeSpec_End,
		"(*TypeSpec).Pos":        method_ptr_TypeSpec_Pos,
		"(*TypeSwitchStmt).End":  method_ptr_TypeSwitchStmt_End,
		"(*TypeSwitchStmt).Pos":  method_ptr_TypeSwitchStmt_Pos,
		"(*UnaryExpr).End":       method_ptr_UnaryExpr_End,
		"(*UnaryExpr).Pos":       method_ptr_UnaryExpr_Pos,
		"(*ValueSpec).End":       method_ptr_ValueSpec_End,
		"(*ValueSpec).Pos":       method_ptr_ValueSpec_Pos,
		"(CommentMap).Comments":  method_CommentMap_Comments,
		"(CommentMap).Filter":    method_CommentMap_Filter,
		"(CommentMap).String":    method_CommentMap_String,
		"(CommentMap).Update":    method_CommentMap_Update,
		"(ObjKind).String":       method_ObjKind_String,
		"FileExports":            func_FileExports,
		"FilterDecl":             func_FilterDecl,
		"FilterFile":             func_FilterFile,
		"FilterPackage":          func_FilterPackage,
		"Fprint":                 func_Fprint,
		"Inspect":                func_Inspect,
		"IsExported":             func_IsExported,
		"IsGenerated":            func_IsGenerated,
		"MergePackageFiles":      func_MergePackageFiles,
		"NewCommentMap":          func_NewCommentMap,
		"NewIdent":               func_NewIdent,
		"NewObj":                 func_NewObj,
		"NewScope":               func_NewScope,
		"NotNilFilter":           func_NotNilFilter,
		"PackageExports":         func_PackageExports,
		"Preorder":               func_Preorder,
		"PreorderStack":          func_PreorderStack,
		"Print":                  func_Print,
		"SortImports":            func_SortImports,
		"Unparen":                func_Unparen,
		"Walk":                   func_Walk,
	})
}

func method_ptr_ArrayType_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ArrayType).End(reg.DirectCallArg[*q.ArrayType](ctx, 0)))
}

func method_ptr_ArrayType_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ArrayType).Pos(reg.DirectCallArg[*q.ArrayType](ctx, 0)))
}

func method_ptr_AssignStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AssignStmt).End(reg.DirectCallArg[*q.AssignStmt](ctx, 0)))
}

func method_ptr_AssignStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.AssignStmt).Pos(reg.DirectCallArg[*q.AssignStmt](ctx, 0)))
}

func method_ptr_BadDecl_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BadDecl).End(reg.DirectCallArg[*q.BadDecl](ctx, 0)))
}

func method_ptr_BadDecl_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BadDecl).Pos(reg.DirectCallArg[*q.BadDecl](ctx, 0)))
}

func method_ptr_BadExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BadExpr).End(reg.DirectCallArg[*q.BadExpr](ctx, 0)))
}

func method_ptr_BadExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BadExpr).Pos(reg.DirectCallArg[*q.BadExpr](ctx, 0)))
}

func method_ptr_BadStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BadStmt).End(reg.DirectCallArg[*q.BadStmt](ctx, 0)))
}

func method_ptr_BadStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BadStmt).Pos(reg.DirectCallArg[*q.BadStmt](ctx, 0)))
}

func method_ptr_BasicLit_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BasicLit).End(reg.DirectCallArg[*q.BasicLit](ctx, 0)))
}

func method_ptr_BasicLit_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BasicLit).Pos(reg.DirectCallArg[*q.BasicLit](ctx, 0)))
}

func method_ptr_BinaryExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BinaryExpr).End(reg.DirectCallArg[*q.BinaryExpr](ctx, 0)))
}

func method_ptr_BinaryExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BinaryExpr).Pos(reg.DirectCallArg[*q.BinaryExpr](ctx, 0)))
}

func method_ptr_BlockStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BlockStmt).End(reg.DirectCallArg[*q.BlockStmt](ctx, 0)))
}

func method_ptr_BlockStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BlockStmt).Pos(reg.DirectCallArg[*q.BlockStmt](ctx, 0)))
}

func method_ptr_BranchStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BranchStmt).End(reg.DirectCallArg[*q.BranchStmt](ctx, 0)))
}

func method_ptr_BranchStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BranchStmt).Pos(reg.DirectCallArg[*q.BranchStmt](ctx, 0)))
}

func method_ptr_CallExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CallExpr).End(reg.DirectCallArg[*q.CallExpr](ctx, 0)))
}

func method_ptr_CallExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CallExpr).Pos(reg.DirectCallArg[*q.CallExpr](ctx, 0)))
}

func method_ptr_CaseClause_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CaseClause).End(reg.DirectCallArg[*q.CaseClause](ctx, 0)))
}

func method_ptr_CaseClause_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CaseClause).Pos(reg.DirectCallArg[*q.CaseClause](ctx, 0)))
}

func method_ptr_ChanType_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChanType).End(reg.DirectCallArg[*q.ChanType](ctx, 0)))
}

func method_ptr_ChanType_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ChanType).Pos(reg.DirectCallArg[*q.ChanType](ctx, 0)))
}

func method_ptr_CommClause_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommClause).End(reg.DirectCallArg[*q.CommClause](ctx, 0)))
}

func method_ptr_CommClause_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommClause).Pos(reg.DirectCallArg[*q.CommClause](ctx, 0)))
}

func method_ptr_Comment_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Comment).End(reg.DirectCallArg[*q.Comment](ctx, 0)))
}

func method_ptr_Comment_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Comment).Pos(reg.DirectCallArg[*q.Comment](ctx, 0)))
}

func method_ptr_CommentGroup_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentGroup).End(reg.DirectCallArg[*q.CommentGroup](ctx, 0)))
}

func method_ptr_CommentGroup_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentGroup).Pos(reg.DirectCallArg[*q.CommentGroup](ctx, 0)))
}

func method_ptr_CommentGroup_Text(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentGroup).Text(reg.DirectCallArg[*q.CommentGroup](ctx, 0)))
}

func method_CommentMap_Comments(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CommentMap.Comments(reg.DirectCallArg[q.CommentMap](ctx, 0)))
}

func method_ptr_CommentMap_Comments(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentMap).Comments(reg.DirectCallArg[*q.CommentMap](ctx, 0)))
}

func method_CommentMap_Filter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CommentMap.Filter(reg.DirectCallArg[q.CommentMap](ctx, 0), reg.DirectCallArg[q.Node](ctx, 1)))
}

func method_ptr_CommentMap_Filter(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentMap).Filter(reg.DirectCallArg[*q.CommentMap](ctx, 0), reg.DirectCallArg[q.Node](ctx, 1)))
}

func method_CommentMap_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CommentMap.String(reg.DirectCallArg[q.CommentMap](ctx, 0)))
}

func method_ptr_CommentMap_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentMap).String(reg.DirectCallArg[*q.CommentMap](ctx, 0)))
}

func method_CommentMap_Update(ctx reg.DirectCallContext) {
	ctx.SetResult(q.CommentMap.Update(reg.DirectCallArg[q.CommentMap](ctx, 0), reg.DirectCallArg[q.Node](ctx, 1), reg.DirectCallArg[q.Node](ctx, 2)))
}

func method_ptr_CommentMap_Update(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommentMap).Update(reg.DirectCallArg[*q.CommentMap](ctx, 0), reg.DirectCallArg[q.Node](ctx, 1), reg.DirectCallArg[q.Node](ctx, 2)))
}

func method_ptr_CompositeLit_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CompositeLit).End(reg.DirectCallArg[*q.CompositeLit](ctx, 0)))
}

func method_ptr_CompositeLit_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CompositeLit).Pos(reg.DirectCallArg[*q.CompositeLit](ctx, 0)))
}

func method_ptr_DeclStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DeclStmt).End(reg.DirectCallArg[*q.DeclStmt](ctx, 0)))
}

func method_ptr_DeclStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DeclStmt).Pos(reg.DirectCallArg[*q.DeclStmt](ctx, 0)))
}

func method_ptr_DeferStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DeferStmt).End(reg.DirectCallArg[*q.DeferStmt](ctx, 0)))
}

func method_ptr_DeferStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DeferStmt).Pos(reg.DirectCallArg[*q.DeferStmt](ctx, 0)))
}

func method_ptr_Directive_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Directive).End(reg.DirectCallArg[*q.Directive](ctx, 0)))
}

func method_ptr_Directive_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Directive).Pos(reg.DirectCallArg[*q.Directive](ctx, 0)))
}

func method_ptr_Ellipsis_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ellipsis).End(reg.DirectCallArg[*q.Ellipsis](ctx, 0)))
}

func method_ptr_Ellipsis_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ellipsis).Pos(reg.DirectCallArg[*q.Ellipsis](ctx, 0)))
}

func method_ptr_EmptyStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.EmptyStmt).End(reg.DirectCallArg[*q.EmptyStmt](ctx, 0)))
}

func method_ptr_EmptyStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.EmptyStmt).Pos(reg.DirectCallArg[*q.EmptyStmt](ctx, 0)))
}

func method_ptr_ExprStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExprStmt).End(reg.DirectCallArg[*q.ExprStmt](ctx, 0)))
}

func method_ptr_ExprStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ExprStmt).Pos(reg.DirectCallArg[*q.ExprStmt](ctx, 0)))
}

func method_ptr_Field_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Field).End(reg.DirectCallArg[*q.Field](ctx, 0)))
}

func method_ptr_Field_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Field).Pos(reg.DirectCallArg[*q.Field](ctx, 0)))
}

func method_ptr_FieldList_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FieldList).End(reg.DirectCallArg[*q.FieldList](ctx, 0)))
}

func method_ptr_FieldList_NumFields(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FieldList).NumFields(reg.DirectCallArg[*q.FieldList](ctx, 0)))
}

func method_ptr_FieldList_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FieldList).Pos(reg.DirectCallArg[*q.FieldList](ctx, 0)))
}

func method_ptr_File_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).End(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Pos(reg.DirectCallArg[*q.File](ctx, 0)))
}

func func_FileExports(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FileExports(reg.DirectCallArg[*q.File](ctx, 0)))
}

func func_FilterDecl(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FilterDecl(reg.DirectCallArg[q.Decl](ctx, 0), reg.DirectCallArg[q.Filter](ctx, 1)))
}

func func_FilterFile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FilterFile(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[q.Filter](ctx, 1)))
}

func func_FilterPackage(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FilterPackage(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[q.Filter](ctx, 1)))
}

func method_ptr_ForStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ForStmt).End(reg.DirectCallArg[*q.ForStmt](ctx, 0)))
}

func method_ptr_ForStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ForStmt).Pos(reg.DirectCallArg[*q.ForStmt](ctx, 0)))
}

func func_Fprint(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Fprint(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[*token.FileSet](ctx, 1), reg.DirectCallArg[interface{}](ctx, 2), reg.DirectCallArg[q.FieldFilter](ctx, 3)))
}

func method_ptr_FuncDecl_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncDecl).End(reg.DirectCallArg[*q.FuncDecl](ctx, 0)))
}

func method_ptr_FuncDecl_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncDecl).Pos(reg.DirectCallArg[*q.FuncDecl](ctx, 0)))
}

func method_ptr_FuncLit_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncLit).End(reg.DirectCallArg[*q.FuncLit](ctx, 0)))
}

func method_ptr_FuncLit_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncLit).Pos(reg.DirectCallArg[*q.FuncLit](ctx, 0)))
}

func method_ptr_FuncType_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncType).End(reg.DirectCallArg[*q.FuncType](ctx, 0)))
}

func method_ptr_FuncType_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncType).Pos(reg.DirectCallArg[*q.FuncType](ctx, 0)))
}

func method_ptr_GenDecl_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.GenDecl).End(reg.DirectCallArg[*q.GenDecl](ctx, 0)))
}

func method_ptr_GenDecl_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.GenDecl).Pos(reg.DirectCallArg[*q.GenDecl](ctx, 0)))
}

func method_ptr_GoStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.GoStmt).End(reg.DirectCallArg[*q.GoStmt](ctx, 0)))
}

func method_ptr_GoStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.GoStmt).Pos(reg.DirectCallArg[*q.GoStmt](ctx, 0)))
}

func method_ptr_Ident_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ident).End(reg.DirectCallArg[*q.Ident](ctx, 0)))
}

func method_ptr_Ident_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ident).IsExported(reg.DirectCallArg[*q.Ident](ctx, 0)))
}

func method_ptr_Ident_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ident).Pos(reg.DirectCallArg[*q.Ident](ctx, 0)))
}

func method_ptr_Ident_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Ident).String(reg.DirectCallArg[*q.Ident](ctx, 0)))
}

func method_ptr_IfStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IfStmt).End(reg.DirectCallArg[*q.IfStmt](ctx, 0)))
}

func method_ptr_IfStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IfStmt).Pos(reg.DirectCallArg[*q.IfStmt](ctx, 0)))
}

func method_ptr_ImportSpec_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ImportSpec).End(reg.DirectCallArg[*q.ImportSpec](ctx, 0)))
}

func method_ptr_ImportSpec_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ImportSpec).Pos(reg.DirectCallArg[*q.ImportSpec](ctx, 0)))
}

func method_ptr_IncDecStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IncDecStmt).End(reg.DirectCallArg[*q.IncDecStmt](ctx, 0)))
}

func method_ptr_IncDecStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IncDecStmt).Pos(reg.DirectCallArg[*q.IncDecStmt](ctx, 0)))
}

func method_ptr_IndexExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IndexExpr).End(reg.DirectCallArg[*q.IndexExpr](ctx, 0)))
}

func method_ptr_IndexExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IndexExpr).Pos(reg.DirectCallArg[*q.IndexExpr](ctx, 0)))
}

func method_ptr_IndexListExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IndexListExpr).End(reg.DirectCallArg[*q.IndexListExpr](ctx, 0)))
}

func method_ptr_IndexListExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.IndexListExpr).Pos(reg.DirectCallArg[*q.IndexListExpr](ctx, 0)))
}

func func_Inspect(ctx reg.DirectCallContext) {
	q.Inspect(reg.DirectCallArg[q.Node](ctx, 0), reg.DirectCallArg[func(q.Node) bool](ctx, 1))
}

func method_ptr_InterfaceType_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InterfaceType).End(reg.DirectCallArg[*q.InterfaceType](ctx, 0)))
}

func method_ptr_InterfaceType_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InterfaceType).Pos(reg.DirectCallArg[*q.InterfaceType](ctx, 0)))
}

func func_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsExported(reg.DirectCallArg[string](ctx, 0)))
}

func func_IsGenerated(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsGenerated(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_KeyValueExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.KeyValueExpr).End(reg.DirectCallArg[*q.KeyValueExpr](ctx, 0)))
}

func method_ptr_KeyValueExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.KeyValueExpr).Pos(reg.DirectCallArg[*q.KeyValueExpr](ctx, 0)))
}

func method_ptr_LabeledStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LabeledStmt).End(reg.DirectCallArg[*q.LabeledStmt](ctx, 0)))
}

func method_ptr_LabeledStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LabeledStmt).Pos(reg.DirectCallArg[*q.LabeledStmt](ctx, 0)))
}

func method_ptr_MapType_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MapType).End(reg.DirectCallArg[*q.MapType](ctx, 0)))
}

func method_ptr_MapType_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.MapType).Pos(reg.DirectCallArg[*q.MapType](ctx, 0)))
}

func func_MergePackageFiles(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MergePackageFiles(reg.DirectCallArg[*q.Package](ctx, 0), reg.DirectCallArg[q.MergeMode](ctx, 1)))
}

func func_NewCommentMap(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewCommentMap(reg.DirectCallArg[*token.FileSet](ctx, 0), reg.DirectCallArg[q.Node](ctx, 1), reg.DirectCallArg[[]*q.CommentGroup](ctx, 2)))
}

func func_NewIdent(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewIdent(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewObj(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewObj(reg.DirectCallArg[q.ObjKind](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_NewScope(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewScope(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func func_NotNilFilter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NotNilFilter(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[reflect.Value](ctx, 1)))
}

func method_ObjKind_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ObjKind.String(reg.DirectCallArg[q.ObjKind](ctx, 0)))
}

func method_ptr_ObjKind_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ObjKind).String(reg.DirectCallArg[*q.ObjKind](ctx, 0)))
}

func method_ptr_Object_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Object).Pos(reg.DirectCallArg[*q.Object](ctx, 0)))
}

func method_ptr_Package_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).End(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_Package_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Package).Pos(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func func_PackageExports(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PackageExports(reg.DirectCallArg[*q.Package](ctx, 0)))
}

func method_ptr_ParenExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParenExpr).End(reg.DirectCallArg[*q.ParenExpr](ctx, 0)))
}

func method_ptr_ParenExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ParenExpr).Pos(reg.DirectCallArg[*q.ParenExpr](ctx, 0)))
}

func func_Preorder(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Preorder(reg.DirectCallArg[q.Node](ctx, 0)))
}

func func_PreorderStack(ctx reg.DirectCallContext) {
	q.PreorderStack(reg.DirectCallArg[q.Node](ctx, 0), reg.DirectCallArg[[]q.Node](ctx, 1), reg.DirectCallArg[func(n q.Node, stack []q.Node) bool](ctx, 2))
}

func func_Print(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Print(reg.DirectCallArg[*token.FileSet](ctx, 0), reg.DirectCallArg[interface{}](ctx, 1)))
}

func method_ptr_RangeStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RangeStmt).End(reg.DirectCallArg[*q.RangeStmt](ctx, 0)))
}

func method_ptr_RangeStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RangeStmt).Pos(reg.DirectCallArg[*q.RangeStmt](ctx, 0)))
}

func method_ptr_ReturnStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ReturnStmt).End(reg.DirectCallArg[*q.ReturnStmt](ctx, 0)))
}

func method_ptr_ReturnStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ReturnStmt).Pos(reg.DirectCallArg[*q.ReturnStmt](ctx, 0)))
}

func method_ptr_Scope_Insert(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Insert(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[*q.Object](ctx, 1)))
}

func method_ptr_Scope_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).Lookup(reg.DirectCallArg[*q.Scope](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Scope_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scope).String(reg.DirectCallArg[*q.Scope](ctx, 0)))
}

func method_ptr_SelectStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SelectStmt).End(reg.DirectCallArg[*q.SelectStmt](ctx, 0)))
}

func method_ptr_SelectStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SelectStmt).Pos(reg.DirectCallArg[*q.SelectStmt](ctx, 0)))
}

func method_ptr_SelectorExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SelectorExpr).End(reg.DirectCallArg[*q.SelectorExpr](ctx, 0)))
}

func method_ptr_SelectorExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SelectorExpr).Pos(reg.DirectCallArg[*q.SelectorExpr](ctx, 0)))
}

func method_ptr_SendStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SendStmt).End(reg.DirectCallArg[*q.SendStmt](ctx, 0)))
}

func method_ptr_SendStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SendStmt).Pos(reg.DirectCallArg[*q.SendStmt](ctx, 0)))
}

func method_ptr_SliceExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SliceExpr).End(reg.DirectCallArg[*q.SliceExpr](ctx, 0)))
}

func method_ptr_SliceExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SliceExpr).Pos(reg.DirectCallArg[*q.SliceExpr](ctx, 0)))
}

func func_SortImports(ctx reg.DirectCallContext) {
	q.SortImports(reg.DirectCallArg[*token.FileSet](ctx, 0), reg.DirectCallArg[*q.File](ctx, 1))
}

func method_ptr_StarExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StarExpr).End(reg.DirectCallArg[*q.StarExpr](ctx, 0)))
}

func method_ptr_StarExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StarExpr).Pos(reg.DirectCallArg[*q.StarExpr](ctx, 0)))
}

func method_ptr_StructType_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructType).End(reg.DirectCallArg[*q.StructType](ctx, 0)))
}

func method_ptr_StructType_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructType).Pos(reg.DirectCallArg[*q.StructType](ctx, 0)))
}

func method_ptr_SwitchStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SwitchStmt).End(reg.DirectCallArg[*q.SwitchStmt](ctx, 0)))
}

func method_ptr_SwitchStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.SwitchStmt).Pos(reg.DirectCallArg[*q.SwitchStmt](ctx, 0)))
}

func method_ptr_TypeAssertExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAssertExpr).End(reg.DirectCallArg[*q.TypeAssertExpr](ctx, 0)))
}

func method_ptr_TypeAssertExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeAssertExpr).Pos(reg.DirectCallArg[*q.TypeAssertExpr](ctx, 0)))
}

func method_ptr_TypeSpec_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeSpec).End(reg.DirectCallArg[*q.TypeSpec](ctx, 0)))
}

func method_ptr_TypeSpec_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeSpec).Pos(reg.DirectCallArg[*q.TypeSpec](ctx, 0)))
}

func method_ptr_TypeSwitchStmt_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeSwitchStmt).End(reg.DirectCallArg[*q.TypeSwitchStmt](ctx, 0)))
}

func method_ptr_TypeSwitchStmt_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypeSwitchStmt).Pos(reg.DirectCallArg[*q.TypeSwitchStmt](ctx, 0)))
}

func method_ptr_UnaryExpr_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnaryExpr).End(reg.DirectCallArg[*q.UnaryExpr](ctx, 0)))
}

func method_ptr_UnaryExpr_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnaryExpr).Pos(reg.DirectCallArg[*q.UnaryExpr](ctx, 0)))
}

func func_Unparen(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Unparen(reg.DirectCallArg[q.Expr](ctx, 0)))
}

func method_ptr_ValueSpec_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ValueSpec).End(reg.DirectCallArg[*q.ValueSpec](ctx, 0)))
}

func method_ptr_ValueSpec_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ValueSpec).Pos(reg.DirectCallArg[*q.ValueSpec](ctx, 0)))
}

func func_Walk(ctx reg.DirectCallContext) {
	q.Walk(reg.DirectCallArg[q.Visitor](ctx, 0), reg.DirectCallArg[q.Node](ctx, 1))
}
