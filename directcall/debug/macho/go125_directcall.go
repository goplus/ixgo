// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package macho

import (
	q "debug/macho"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("debug/macho", map[string]reg.DirectCallAdapter{
		"(*Cpu).GoString":              method_ptr_Cpu_GoString,
		"(*Cpu).String":                method_ptr_Cpu_String,
		"(*FatFile).Close":             method_ptr_FatFile_Close,
		"(*File).Close":                method_ptr_File_Close,
		"(*File).Section":              method_ptr_File_Section,
		"(*File).Segment":              method_ptr_File_Segment,
		"(*FormatError).Error":         method_ptr_FormatError_Error,
		"(*LoadBytes).Raw":             method_ptr_LoadBytes_Raw,
		"(*LoadCmd).GoString":          method_ptr_LoadCmd_GoString,
		"(*LoadCmd).String":            method_ptr_LoadCmd_String,
		"(*RelocTypeARM).GoString":     method_ptr_RelocTypeARM_GoString,
		"(*RelocTypeARM).String":       method_ptr_RelocTypeARM_String,
		"(*RelocTypeARM64).GoString":   method_ptr_RelocTypeARM64_GoString,
		"(*RelocTypeARM64).String":     method_ptr_RelocTypeARM64_String,
		"(*RelocTypeGeneric).GoString": method_ptr_RelocTypeGeneric_GoString,
		"(*RelocTypeGeneric).String":   method_ptr_RelocTypeGeneric_String,
		"(*RelocTypeX86_64).GoString":  method_ptr_RelocTypeX86_64_GoString,
		"(*RelocTypeX86_64).String":    method_ptr_RelocTypeX86_64_String,
		"(*Section).Open":              method_ptr_Section_Open,
		"(*Segment).Open":              method_ptr_Segment_Open,
		"(*Type).GoString":             method_ptr_Type_GoString,
		"(*Type).String":               method_ptr_Type_String,
		"(Cpu).GoString":               method_Cpu_GoString,
		"(Cpu).String":                 method_Cpu_String,
		"(LoadBytes).Raw":              method_LoadBytes_Raw,
		"(LoadCmd).GoString":           method_LoadCmd_GoString,
		"(LoadCmd).String":             method_LoadCmd_String,
		"(RelocTypeARM).GoString":      method_RelocTypeARM_GoString,
		"(RelocTypeARM).String":        method_RelocTypeARM_String,
		"(RelocTypeARM64).GoString":    method_RelocTypeARM64_GoString,
		"(RelocTypeARM64).String":      method_RelocTypeARM64_String,
		"(RelocTypeGeneric).GoString":  method_RelocTypeGeneric_GoString,
		"(RelocTypeGeneric).String":    method_RelocTypeGeneric_String,
		"(RelocTypeX86_64).GoString":   method_RelocTypeX86_64_GoString,
		"(RelocTypeX86_64).String":     method_RelocTypeX86_64_String,
		"(Type).GoString":              method_Type_GoString,
		"(Type).String":                method_Type_String,
	})
}

func method_Cpu_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cpu.GoString(reg.DirectCallArg[q.Cpu](ctx, 0)))
}

func method_ptr_Cpu_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cpu).GoString(reg.DirectCallArg[*q.Cpu](ctx, 0)))
}

func method_Cpu_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Cpu.String(reg.DirectCallArg[q.Cpu](ctx, 0)))
}

func method_ptr_Cpu_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Cpu).String(reg.DirectCallArg[*q.Cpu](ctx, 0)))
}

func method_ptr_FatFile_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FatFile).Close(reg.DirectCallArg[*q.FatFile](ctx, 0)))
}

func method_ptr_File_Close(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Close(reg.DirectCallArg[*q.File](ctx, 0)))
}

func method_ptr_File_Section(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Section(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_File_Segment(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.File).Segment(reg.DirectCallArg[*q.File](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_FormatError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.FormatError).Error(reg.DirectCallArg[*q.FormatError](ctx, 0)))
}

func method_LoadBytes_Raw(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadBytes.Raw(reg.DirectCallArg[q.LoadBytes](ctx, 0)))
}

func method_ptr_LoadBytes_Raw(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LoadBytes).Raw(reg.DirectCallArg[*q.LoadBytes](ctx, 0)))
}

func method_LoadCmd_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadCmd.GoString(reg.DirectCallArg[q.LoadCmd](ctx, 0)))
}

func method_ptr_LoadCmd_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LoadCmd).GoString(reg.DirectCallArg[*q.LoadCmd](ctx, 0)))
}

func method_LoadCmd_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LoadCmd.String(reg.DirectCallArg[q.LoadCmd](ctx, 0)))
}

func method_ptr_LoadCmd_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.LoadCmd).String(reg.DirectCallArg[*q.LoadCmd](ctx, 0)))
}

func method_RelocTypeARM_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeARM.GoString(reg.DirectCallArg[q.RelocTypeARM](ctx, 0)))
}

func method_ptr_RelocTypeARM_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeARM).GoString(reg.DirectCallArg[*q.RelocTypeARM](ctx, 0)))
}

func method_RelocTypeARM_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeARM.String(reg.DirectCallArg[q.RelocTypeARM](ctx, 0)))
}

func method_ptr_RelocTypeARM_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeARM).String(reg.DirectCallArg[*q.RelocTypeARM](ctx, 0)))
}

func method_RelocTypeARM64_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeARM64.GoString(reg.DirectCallArg[q.RelocTypeARM64](ctx, 0)))
}

func method_ptr_RelocTypeARM64_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeARM64).GoString(reg.DirectCallArg[*q.RelocTypeARM64](ctx, 0)))
}

func method_RelocTypeARM64_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeARM64.String(reg.DirectCallArg[q.RelocTypeARM64](ctx, 0)))
}

func method_ptr_RelocTypeARM64_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeARM64).String(reg.DirectCallArg[*q.RelocTypeARM64](ctx, 0)))
}

func method_RelocTypeGeneric_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeGeneric.GoString(reg.DirectCallArg[q.RelocTypeGeneric](ctx, 0)))
}

func method_ptr_RelocTypeGeneric_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeGeneric).GoString(reg.DirectCallArg[*q.RelocTypeGeneric](ctx, 0)))
}

func method_RelocTypeGeneric_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeGeneric.String(reg.DirectCallArg[q.RelocTypeGeneric](ctx, 0)))
}

func method_ptr_RelocTypeGeneric_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeGeneric).String(reg.DirectCallArg[*q.RelocTypeGeneric](ctx, 0)))
}

func method_RelocTypeX86_64_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeX86_64.GoString(reg.DirectCallArg[q.RelocTypeX86_64](ctx, 0)))
}

func method_ptr_RelocTypeX86_64_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeX86_64).GoString(reg.DirectCallArg[*q.RelocTypeX86_64](ctx, 0)))
}

func method_RelocTypeX86_64_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.RelocTypeX86_64.String(reg.DirectCallArg[q.RelocTypeX86_64](ctx, 0)))
}

func method_ptr_RelocTypeX86_64_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.RelocTypeX86_64).String(reg.DirectCallArg[*q.RelocTypeX86_64](ctx, 0)))
}

func method_ptr_Section_Open(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Section).Open(reg.DirectCallArg[*q.Section](ctx, 0)))
}

func method_ptr_Segment_Open(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Segment).Open(reg.DirectCallArg[*q.Segment](ctx, 0)))
}

func method_Type_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Type.GoString(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_ptr_Type_GoString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Type).GoString(reg.DirectCallArg[*q.Type](ctx, 0)))
}

func method_Type_String(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Type.String(reg.DirectCallArg[q.Type](ctx, 0)))
}

func method_ptr_Type_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Type).String(reg.DirectCallArg[*q.Type](ctx, 0)))
}
