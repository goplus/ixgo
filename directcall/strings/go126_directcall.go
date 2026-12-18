// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package strings

import (
	q "strings"

	"github.com/goplus/ixgo/reg"
	unicode "unicode"
)

func init() {
	reg.RegisterDirectCalls("strings", map[string]reg.DirectCallAdapter{
		"(*Builder).Cap":       method_ptr_Builder_Cap,
		"(*Builder).Grow":      method_ptr_Builder_Grow,
		"(*Builder).Len":       method_ptr_Builder_Len,
		"(*Builder).Reset":     method_ptr_Builder_Reset,
		"(*Builder).String":    method_ptr_Builder_String,
		"(*Builder).WriteByte": method_ptr_Builder_WriteByte,
		"(*Reader).Len":        method_ptr_Reader_Len,
		"(*Reader).Reset":      method_ptr_Reader_Reset,
		"(*Reader).Size":       method_ptr_Reader_Size,
		"(*Reader).UnreadByte": method_ptr_Reader_UnreadByte,
		"(*Reader).UnreadRune": method_ptr_Reader_UnreadRune,
		"(*Replacer).Replace":  method_ptr_Replacer_Replace,
		"Clone":                func_Clone,
		"Compare":              func_Compare,
		"Contains":             func_Contains,
		"ContainsAny":          func_ContainsAny,
		"ContainsFunc":         func_ContainsFunc,
		"ContainsRune":         func_ContainsRune,
		"Count":                func_Count,
		"EqualFold":            func_EqualFold,
		"Fields":               func_Fields,
		"FieldsFunc":           func_FieldsFunc,
		"FieldsFuncSeq":        func_FieldsFuncSeq,
		"FieldsSeq":            func_FieldsSeq,
		"HasPrefix":            func_HasPrefix,
		"HasSuffix":            func_HasSuffix,
		"Index":                func_Index,
		"IndexAny":             func_IndexAny,
		"IndexByte":            func_IndexByte,
		"IndexFunc":            func_IndexFunc,
		"IndexRune":            func_IndexRune,
		"Join":                 func_Join,
		"LastIndex":            func_LastIndex,
		"LastIndexAny":         func_LastIndexAny,
		"LastIndexByte":        func_LastIndexByte,
		"LastIndexFunc":        func_LastIndexFunc,
		"Lines":                func_Lines,
		"Map":                  func_Map,
		"NewReader":            func_NewReader,
		"NewReplacer":          func_NewReplacer,
		"Repeat":               func_Repeat,
		"Replace":              func_Replace,
		"ReplaceAll":           func_ReplaceAll,
		"Split":                func_Split,
		"SplitAfter":           func_SplitAfter,
		"SplitAfterN":          func_SplitAfterN,
		"SplitAfterSeq":        func_SplitAfterSeq,
		"SplitN":               func_SplitN,
		"SplitSeq":             func_SplitSeq,
		"Title":                func_Title,
		"ToLower":              func_ToLower,
		"ToLowerSpecial":       func_ToLowerSpecial,
		"ToTitle":              func_ToTitle,
		"ToTitleSpecial":       func_ToTitleSpecial,
		"ToUpper":              func_ToUpper,
		"ToUpperSpecial":       func_ToUpperSpecial,
		"ToValidUTF8":          func_ToValidUTF8,
		"Trim":                 func_Trim,
		"TrimFunc":             func_TrimFunc,
		"TrimLeft":             func_TrimLeft,
		"TrimLeftFunc":         func_TrimLeftFunc,
		"TrimPrefix":           func_TrimPrefix,
		"TrimRight":            func_TrimRight,
		"TrimRightFunc":        func_TrimRightFunc,
		"TrimSpace":            func_TrimSpace,
		"TrimSuffix":           func_TrimSuffix,
	})
}

func method_ptr_Builder_Cap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Builder).Cap(reg.DirectCallArg[*q.Builder](ctx, 0)))
}

func method_ptr_Builder_Grow(ctx reg.DirectCallContext) {
	(*q.Builder).Grow(reg.DirectCallArg[*q.Builder](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Builder_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Builder).Len(reg.DirectCallArg[*q.Builder](ctx, 0)))
}

func method_ptr_Builder_Reset(ctx reg.DirectCallContext) {
	(*q.Builder).Reset(reg.DirectCallArg[*q.Builder](ctx, 0))
}

func method_ptr_Builder_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Builder).String(reg.DirectCallArg[*q.Builder](ctx, 0)))
}

func method_ptr_Builder_WriteByte(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Builder).WriteByte(reg.DirectCallArg[*q.Builder](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Clone(reg.DirectCallArg[string](ctx, 0)))
}

func func_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Compare(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Contains(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_ContainsAny(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContainsAny(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_ContainsFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContainsFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_ContainsRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContainsRune(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Count(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Count(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_EqualFold(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EqualFold(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Fields(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Fields(reg.DirectCallArg[string](ctx, 0)))
}

func func_FieldsFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FieldsFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_FieldsFuncSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FieldsFuncSeq(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_FieldsSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FieldsSeq(reg.DirectCallArg[string](ctx, 0)))
}

func func_HasPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HasPrefix(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_HasSuffix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HasSuffix(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Index(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Index(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_IndexAny(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexAny(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_IndexByte(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexByte(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_IndexFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_IndexRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexRune(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Join(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Join(reg.DirectCallArg[[]string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_LastIndex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndex(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_LastIndexAny(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndexAny(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_LastIndexByte(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndexByte(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_LastIndexFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndexFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_Lines(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lines(reg.DirectCallArg[string](ctx, 0)))
}

func func_Map(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Map(reg.DirectCallArg[func(rune) rune](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewReplacer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReplacer(reg.DirectCallArg[[]string](ctx, 0)...))
}

func method_ptr_Reader_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Len(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_Reset(ctx reg.DirectCallContext) {
	(*q.Reader).Reset(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_Reader_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Size(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_UnreadByte(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).UnreadByte(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_UnreadRune(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).UnreadRune(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func func_Repeat(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Repeat(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_Replace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Replace(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func func_ReplaceAll(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ReplaceAll(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Replacer_Replace(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Replacer).Replace(reg.DirectCallArg[*q.Replacer](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Split(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Split(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_SplitAfter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitAfter(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_SplitAfterN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitAfterN(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_SplitAfterSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitAfterSeq(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_SplitN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitN(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_SplitSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitSeq(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Title(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Title(reg.DirectCallArg[string](ctx, 0)))
}

func func_ToLower(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToLower(reg.DirectCallArg[string](ctx, 0)))
}

func func_ToLowerSpecial(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToLowerSpecial(reg.DirectCallArg[unicode.SpecialCase](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_ToTitle(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToTitle(reg.DirectCallArg[string](ctx, 0)))
}

func func_ToTitleSpecial(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToTitleSpecial(reg.DirectCallArg[unicode.SpecialCase](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_ToUpper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToUpper(reg.DirectCallArg[string](ctx, 0)))
}

func func_ToUpperSpecial(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToUpperSpecial(reg.DirectCallArg[unicode.SpecialCase](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_ToValidUTF8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToValidUTF8(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_Trim(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Trim(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_TrimLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimLeft(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimLeftFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimLeftFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_TrimPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimPrefix(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimRight(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimRightFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimRightFunc(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_TrimSpace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimSpace(reg.DirectCallArg[string](ctx, 0)))
}

func func_TrimSuffix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimSuffix(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}
