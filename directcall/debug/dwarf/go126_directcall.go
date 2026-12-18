// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package dwarf

import (
	q "debug/dwarf"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("debug/dwarf", map[string]reg.DirectCallAdapter{
		"(*ArrayType).Size":         method_ptr_ArrayType_Size,
		"(*ArrayType).String":       method_ptr_ArrayType_String,
		"(*Attr).GoString":          method_ptr_Attr_GoString,
		"(*Attr).String":            method_ptr_Attr_String,
		"(*BasicType).Basic":        method_ptr_BasicType_Basic,
		"(*BasicType).String":       method_ptr_BasicType_String,
		"(*Class).GoString":         method_ptr_Class_GoString,
		"(*Class).String":           method_ptr_Class_String,
		"(*CommonType).Common":      method_ptr_CommonType_Common,
		"(*CommonType).Size":        method_ptr_CommonType_Size,
		"(*Data).AddSection":        method_ptr_Data_AddSection,
		"(*Data).AddTypes":          method_ptr_Data_AddTypes,
		"(*Data).Reader":            method_ptr_Data_Reader,
		"(*DecodeError).Error":      method_ptr_DecodeError_Error,
		"(*DotDotDotType).String":   method_ptr_DotDotDotType_String,
		"(*Entry).AttrField":        method_ptr_Entry_AttrField,
		"(*Entry).Val":              method_ptr_Entry_Val,
		"(*EnumType).String":        method_ptr_EnumType_String,
		"(*FuncType).String":        method_ptr_FuncType_String,
		"(*LineReader).Files":       method_ptr_LineReader_Files,
		"(*LineReader).Next":        method_ptr_LineReader_Next,
		"(*LineReader).Reset":       method_ptr_LineReader_Reset,
		"(*LineReader).Seek":        method_ptr_LineReader_Seek,
		"(*LineReader).SeekPC":      method_ptr_LineReader_SeekPC,
		"(*LineReader).Tell":        method_ptr_LineReader_Tell,
		"(*PtrType).String":         method_ptr_PtrType_String,
		"(*QualType).Size":          method_ptr_QualType_Size,
		"(*QualType).String":        method_ptr_QualType_String,
		"(*Reader).AddressSize":     method_ptr_Reader_AddressSize,
		"(*Reader).ByteOrder":       method_ptr_Reader_ByteOrder,
		"(*Reader).Seek":            method_ptr_Reader_Seek,
		"(*Reader).SkipChildren":    method_ptr_Reader_SkipChildren,
		"(*StructType).Defn":        method_ptr_StructType_Defn,
		"(*StructType).String":      method_ptr_StructType_String,
		"(*Tag).GoString":           method_ptr_Tag_GoString,
		"(*Tag).String":             method_ptr_Tag_String,
		"(*TypedefType).Size":       method_ptr_TypedefType_Size,
		"(*TypedefType).String":     method_ptr_TypedefType_String,
		"(*UnsupportedType).String": method_ptr_UnsupportedType_String,
		"(*VoidType).String":        method_ptr_VoidType_String,
		"(Attr).GoString":           method_Attr_GoString,
		"(Attr).String":             method_Attr_String,
		"(Class).GoString":          method_Class_GoString,
		"(Class).String":            method_Class_String,
		"(DecodeError).Error":       method_DecodeError_Error,
		"(Tag).GoString":            method_Tag_GoString,
		"(Tag).String":              method_Tag_String,
	})
}

func method_ptr_ArrayType_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ArrayType).Size(reg.DirectCallArg[*q.ArrayType](ctx, 0)))
}

func method_ptr_ArrayType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.ArrayType).String(reg.DirectCallArg[*q.ArrayType](ctx, 0)))
}

func method_Attr_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Attr.GoString(reg.DirectCallArg[q.Attr](ctx, 0)))
}

func method_ptr_Attr_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Attr).GoString(reg.DirectCallArg[*q.Attr](ctx, 0)))
}

func method_Attr_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Attr.String(reg.DirectCallArg[q.Attr](ctx, 0)))
}

func method_ptr_Attr_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Attr).String(reg.DirectCallArg[*q.Attr](ctx, 0)))
}

func method_ptr_BasicType_Basic(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BasicType).Basic(reg.DirectCallArg[*q.BasicType](ctx, 0)))
}

func method_ptr_BasicType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.BasicType).String(reg.DirectCallArg[*q.BasicType](ctx, 0)))
}

func method_Class_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Class.GoString(reg.DirectCallArg[q.Class](ctx, 0)))
}

func method_ptr_Class_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Class).GoString(reg.DirectCallArg[*q.Class](ctx, 0)))
}

func method_Class_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Class.String(reg.DirectCallArg[q.Class](ctx, 0)))
}

func method_ptr_Class_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Class).String(reg.DirectCallArg[*q.Class](ctx, 0)))
}

func method_ptr_CommonType_Common(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommonType).Common(reg.DirectCallArg[*q.CommonType](ctx, 0)))
}

func method_ptr_CommonType_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.CommonType).Size(reg.DirectCallArg[*q.CommonType](ctx, 0)))
}

func method_ptr_Data_AddSection(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Data).AddSection(reg.DirectCallArg[*q.Data](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func method_ptr_Data_AddTypes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Data).AddTypes(reg.DirectCallArg[*q.Data](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func method_ptr_Data_Reader(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Data).Reader(reg.DirectCallArg[*q.Data](ctx, 0)))
}

func method_DecodeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.DecodeError.Error(reg.DirectCallArg[q.DecodeError](ctx, 0)))
}

func method_ptr_DecodeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DecodeError).Error(reg.DirectCallArg[*q.DecodeError](ctx, 0)))
}

func method_ptr_DotDotDotType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DotDotDotType).String(reg.DirectCallArg[*q.DotDotDotType](ctx, 0)))
}

func method_ptr_Entry_AttrField(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Entry).AttrField(reg.DirectCallArg[*q.Entry](ctx, 0), reg.DirectCallArg[q.Attr](ctx, 1)))
}

func method_ptr_Entry_Val(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Entry).Val(reg.DirectCallArg[*q.Entry](ctx, 0), reg.DirectCallArg[q.Attr](ctx, 1)))
}

func method_ptr_EnumType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.EnumType).String(reg.DirectCallArg[*q.EnumType](ctx, 0)))
}

func method_ptr_FuncType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FuncType).String(reg.DirectCallArg[*q.FuncType](ctx, 0)))
}

func method_ptr_LineReader_Files(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LineReader).Files(reg.DirectCallArg[*q.LineReader](ctx, 0)))
}

func method_ptr_LineReader_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LineReader).Next(reg.DirectCallArg[*q.LineReader](ctx, 0), reg.DirectCallArg[*q.LineEntry](ctx, 1)))
}

func method_ptr_LineReader_Reset(ctx reg.DirectCallContext) {
	(*q.LineReader).Reset(reg.DirectCallArg[*q.LineReader](ctx, 0))
}

func method_ptr_LineReader_Seek(ctx reg.DirectCallContext) {
	(*q.LineReader).Seek(reg.DirectCallArg[*q.LineReader](ctx, 0), reg.DirectCallArg[q.LineReaderPos](ctx, 1))
}

func method_ptr_LineReader_SeekPC(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LineReader).SeekPC(reg.DirectCallArg[*q.LineReader](ctx, 0), reg.DirectCallArg[uint64](ctx, 1), reg.DirectCallArg[*q.LineEntry](ctx, 2)))
}

func method_ptr_LineReader_Tell(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LineReader).Tell(reg.DirectCallArg[*q.LineReader](ctx, 0)))
}

func method_ptr_PtrType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.PtrType).String(reg.DirectCallArg[*q.PtrType](ctx, 0)))
}

func method_ptr_QualType_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QualType).Size(reg.DirectCallArg[*q.QualType](ctx, 0)))
}

func method_ptr_QualType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.QualType).String(reg.DirectCallArg[*q.QualType](ctx, 0)))
}

func method_ptr_Reader_AddressSize(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).AddressSize(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_ByteOrder(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).ByteOrder(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_Seek(ctx reg.DirectCallContext) {
	(*q.Reader).Seek(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[q.Offset](ctx, 1))
}

func method_ptr_Reader_SkipChildren(ctx reg.DirectCallContext) {
	(*q.Reader).SkipChildren(reg.DirectCallArg[*q.Reader](ctx, 0))
}

func method_ptr_StructType_Defn(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructType).Defn(reg.DirectCallArg[*q.StructType](ctx, 0)))
}

func method_ptr_StructType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.StructType).String(reg.DirectCallArg[*q.StructType](ctx, 0)))
}

func method_Tag_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tag.GoString(reg.DirectCallArg[q.Tag](ctx, 0)))
}

func method_ptr_Tag_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tag).GoString(reg.DirectCallArg[*q.Tag](ctx, 0)))
}

func method_Tag_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Tag.String(reg.DirectCallArg[q.Tag](ctx, 0)))
}

func method_ptr_Tag_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Tag).String(reg.DirectCallArg[*q.Tag](ctx, 0)))
}

func method_ptr_TypedefType_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypedefType).Size(reg.DirectCallArg[*q.TypedefType](ctx, 0)))
}

func method_ptr_TypedefType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.TypedefType).String(reg.DirectCallArg[*q.TypedefType](ctx, 0)))
}

func method_ptr_UnsupportedType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.UnsupportedType).String(reg.DirectCallArg[*q.UnsupportedType](ctx, 0)))
}

func method_ptr_VoidType_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.VoidType).String(reg.DirectCallArg[*q.VoidType](ctx, 0)))
}
