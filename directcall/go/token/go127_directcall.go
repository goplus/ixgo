// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.27 && !go1.28
// +build go1.27,!go1.28

package token

import (
	q "go/token"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("go/token", map[string]reg.DirectCallAdapter{
		"(*File).AddLine":             method_ptr_File_AddLine,
		"(*File).AddLineColumnInfo":   method_ptr_File_AddLineColumnInfo,
		"(*File).AddLineInfo":         method_ptr_File_AddLineInfo,
		"(*File).Base":                method_ptr_File_Base,
		"(*File).End":                 method_ptr_File_End,
		"(*File).Line":                method_ptr_File_Line,
		"(*File).LineCount":           method_ptr_File_LineCount,
		"(*File).LineStart":           method_ptr_File_LineStart,
		"(*File).Lines":               method_ptr_File_Lines,
		"(*File).MergeLine":           method_ptr_File_MergeLine,
		"(*File).Name":                method_ptr_File_Name,
		"(*File).Offset":              method_ptr_File_Offset,
		"(*File).Pos":                 method_ptr_File_Pos,
		"(*File).Position":            method_ptr_File_Position,
		"(*File).PositionFor":         method_ptr_File_PositionFor,
		"(*File).SetLines":            method_ptr_File_SetLines,
		"(*File).SetLinesForContent":  method_ptr_File_SetLinesForContent,
		"(*File).Size":                method_ptr_File_Size,
		"(*File).String":              method_ptr_File_String,
		"(*FileSet).AddExistingFiles": method_ptr_FileSet_AddExistingFiles,
		"(*FileSet).AddFile":          method_ptr_FileSet_AddFile,
		"(*FileSet).Base":             method_ptr_FileSet_Base,
		"(*FileSet).File":             method_ptr_FileSet_File,
		"(*FileSet).Iterate":          method_ptr_FileSet_Iterate,
		"(*FileSet).Position":         method_ptr_FileSet_Position,
		"(*FileSet).PositionFor":      method_ptr_FileSet_PositionFor,
		"(*FileSet).Read":             method_ptr_FileSet_Read,
		"(*FileSet).RemoveFile":       method_ptr_FileSet_RemoveFile,
		"(*FileSet).Write":            method_ptr_FileSet_Write,
		"(*Pos).IsValid":              method_ptr_Pos_IsValid,
		"(*Position).IsValid":         method_ptr_Position_IsValid,
		"(*Position).String":          method_ptr_Position_String,
		"(*Token).IsKeyword":          method_ptr_Token_IsKeyword,
		"(*Token).IsLiteral":          method_ptr_Token_IsLiteral,
		"(*Token).IsOperator":         method_ptr_Token_IsOperator,
		"(*Token).Precedence":         method_ptr_Token_Precedence,
		"(*Token).String":             method_ptr_Token_String,
		"(Pos).IsValid":               method_Pos_IsValid,
		"(Position).String":           method_Position_String,
		"(Token).IsKeyword":           method_Token_IsKeyword,
		"(Token).IsLiteral":           method_Token_IsLiteral,
		"(Token).IsOperator":          method_Token_IsOperator,
		"(Token).Precedence":          method_Token_Precedence,
		"(Token).String":              method_Token_String,
		"IsExported":                  func_IsExported,
		"IsIdentifier":                func_IsIdentifier,
		"IsKeyword":                   func_IsKeyword,
		"Lookup":                      func_Lookup,
		"NewFileSet":                  func_NewFileSet,
	})
}

func method_ptr_File_AddLine(ctx reg.DirectCallContext) {
	(*q.File).AddLine(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_File_AddLineColumnInfo(ctx reg.DirectCallContext) {
	(*q.File).AddLineColumnInfo(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[int](ctx, 3), reg.DirectCallArg[int](ctx, 4))
}

func method_ptr_File_AddLineInfo(ctx reg.DirectCallContext) {
	(*q.File).AddLineInfo(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[int](ctx, 3))
}

func method_ptr_File_Base(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Base(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_End(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).End(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Line(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Line(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1)))
}

func method_ptr_File_LineCount(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).LineCount(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_LineStart(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).LineStart(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_File_Lines(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Lines(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_MergeLine(ctx reg.DirectCallContext) {
	(*q.File).MergeLine(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_File_Name(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Name(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Offset(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Offset(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1)))
}

func method_ptr_File_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Pos(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_File_Position(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Position(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1)))
}

func method_ptr_File_PositionFor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).PositionFor(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1), reg.DirectCallArg[bool](ctx, 2)))
}

func method_ptr_File_SetLines(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).SetLines(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[[]int](ctx, 1)))
}

func method_ptr_File_SetLinesForContent(ctx reg.DirectCallContext) {
	(*q.File).SetLinesForContent(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
}

func method_ptr_File_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Size(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).String(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_FileSet_AddExistingFiles(ctx reg.DirectCallContext) {
	(*q.FileSet).AddExistingFiles(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[[]*q.File](ctx, 1)...)
}

func method_ptr_FileSet_AddFile(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).AddFile(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func method_ptr_FileSet_Base(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).Base(reg.DirectCallArg[*q.FileSet](ctx, 0)))
}

func method_ptr_FileSet_File(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).File(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1)))
}

func method_ptr_FileSet_Iterate(ctx reg.DirectCallContext) {
	(*q.FileSet).Iterate(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[func(*q.File) bool](ctx, 1))
}

func method_ptr_FileSet_Position(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).Position(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1)))
}

func method_ptr_FileSet_PositionFor(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).PositionFor(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[q.Pos](ctx, 1), reg.DirectCallArg[bool](ctx, 2)))
}

func method_ptr_FileSet_Read(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).Read(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[func(any) error](ctx, 1)))
}

func method_ptr_FileSet_RemoveFile(ctx reg.DirectCallContext) {
	(*q.FileSet).RemoveFile(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[*q.File](ctx, 1))
}

func method_ptr_FileSet_Write(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FileSet).Write(reg.DirectCallArg[*q.FileSet](ctx, 0), reg.DirectCallArg[func(any) error](ctx, 1)))
}

func func_IsExported(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsExported(reg.DirectCallArg[string](ctx, 0)))
}

func func_IsIdentifier(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsIdentifier(reg.DirectCallArg[string](ctx, 0)))
}

func func_IsKeyword(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IsKeyword(reg.DirectCallArg[string](ctx, 0)))
}

func func_Lookup(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lookup(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewFileSet(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewFileSet())
}

func method_Pos_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Pos.IsValid(reg.DirectCallArg[q.Pos](ctx, 0)))
}

func method_ptr_Pos_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Pos).IsValid(reg.DirectCallArg[*q.Pos](ctx, 0)))
}

func method_ptr_Position_IsValid(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Position).IsValid(reg.DirectCallArg[*q.Position](ctx, 0)))
}

func method_Position_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Position.String(reg.DirectCallArg[q.Position](ctx, 0)))
}

func method_ptr_Position_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Position).String(reg.DirectCallArg[*q.Position](ctx, 0)))
}

func method_Token_IsKeyword(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.IsKeyword(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_IsKeyword(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).IsKeyword(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_IsLiteral(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.IsLiteral(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_IsLiteral(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).IsLiteral(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_IsOperator(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.IsOperator(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_IsOperator(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).IsOperator(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_Precedence(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.Precedence(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_Precedence(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).Precedence(reg.DirectCallArg[*q.Token](ctx, 0)))
}

func method_Token_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Token.String(reg.DirectCallArg[q.Token](ctx, 0)))
}

func method_ptr_Token_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Token).String(reg.DirectCallArg[*q.Token](ctx, 0)))
}
