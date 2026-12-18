// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package bytes

import (
	q "bytes"

	"github.com/goplus/ixgo/reg"
	unicode "unicode"
)

func init() {
	reg.RegisterDirectCalls("bytes", map[string]reg.DirectCallAdapter{
		"(*Buffer).Available":       method_ptr_Buffer_Available,
		"(*Buffer).AvailableBuffer": method_ptr_Buffer_AvailableBuffer,
		"(*Buffer).Bytes":           method_ptr_Buffer_Bytes,
		"(*Buffer).Cap":             method_ptr_Buffer_Cap,
		"(*Buffer).Grow":            method_ptr_Buffer_Grow,
		"(*Buffer).Len":             method_ptr_Buffer_Len,
		"(*Buffer).Next":            method_ptr_Buffer_Next,
		"(*Buffer).Reset":           method_ptr_Buffer_Reset,
		"(*Buffer).String":          method_ptr_Buffer_String,
		"(*Buffer).Truncate":        method_ptr_Buffer_Truncate,
		"(*Buffer).UnreadByte":      method_ptr_Buffer_UnreadByte,
		"(*Buffer).UnreadRune":      method_ptr_Buffer_UnreadRune,
		"(*Buffer).WriteByte":       method_ptr_Buffer_WriteByte,
		"(*Reader).Len":             method_ptr_Reader_Len,
		"(*Reader).Reset":           method_ptr_Reader_Reset,
		"(*Reader).Size":            method_ptr_Reader_Size,
		"(*Reader).UnreadByte":      method_ptr_Reader_UnreadByte,
		"(*Reader).UnreadRune":      method_ptr_Reader_UnreadRune,
		"Clone":                     func_Clone,
		"Compare":                   func_Compare,
		"Contains":                  func_Contains,
		"ContainsAny":               func_ContainsAny,
		"ContainsFunc":              func_ContainsFunc,
		"ContainsRune":              func_ContainsRune,
		"Count":                     func_Count,
		"Equal":                     func_Equal,
		"EqualFold":                 func_EqualFold,
		"Fields":                    func_Fields,
		"FieldsFunc":                func_FieldsFunc,
		"FieldsFuncSeq":             func_FieldsFuncSeq,
		"FieldsSeq":                 func_FieldsSeq,
		"HasPrefix":                 func_HasPrefix,
		"HasSuffix":                 func_HasSuffix,
		"Index":                     func_Index,
		"IndexAny":                  func_IndexAny,
		"IndexByte":                 func_IndexByte,
		"IndexFunc":                 func_IndexFunc,
		"IndexRune":                 func_IndexRune,
		"Join":                      func_Join,
		"LastIndex":                 func_LastIndex,
		"LastIndexAny":              func_LastIndexAny,
		"LastIndexByte":             func_LastIndexByte,
		"LastIndexFunc":             func_LastIndexFunc,
		"Lines":                     func_Lines,
		"Map":                       func_Map,
		"NewBuffer":                 func_NewBuffer,
		"NewBufferString":           func_NewBufferString,
		"NewReader":                 func_NewReader,
		"Repeat":                    func_Repeat,
		"Replace":                   func_Replace,
		"ReplaceAll":                func_ReplaceAll,
		"Runes":                     func_Runes,
		"Split":                     func_Split,
		"SplitAfter":                func_SplitAfter,
		"SplitAfterN":               func_SplitAfterN,
		"SplitAfterSeq":             func_SplitAfterSeq,
		"SplitN":                    func_SplitN,
		"SplitSeq":                  func_SplitSeq,
		"Title":                     func_Title,
		"ToLower":                   func_ToLower,
		"ToLowerSpecial":            func_ToLowerSpecial,
		"ToTitle":                   func_ToTitle,
		"ToTitleSpecial":            func_ToTitleSpecial,
		"ToUpper":                   func_ToUpper,
		"ToUpperSpecial":            func_ToUpperSpecial,
		"ToValidUTF8":               func_ToValidUTF8,
		"Trim":                      func_Trim,
		"TrimFunc":                  func_TrimFunc,
		"TrimLeft":                  func_TrimLeft,
		"TrimLeftFunc":              func_TrimLeftFunc,
		"TrimPrefix":                func_TrimPrefix,
		"TrimRight":                 func_TrimRight,
		"TrimRightFunc":             func_TrimRightFunc,
		"TrimSpace":                 func_TrimSpace,
		"TrimSuffix":                func_TrimSuffix,
	})
}

func method_ptr_Buffer_Available(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).Available(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_AvailableBuffer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).AvailableBuffer(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).Bytes(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_Cap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).Cap(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_Grow(ctx reg.DirectCallContext) {
	(*q.Buffer).Grow(reg.DirectCallArg[*q.Buffer](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Buffer_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).Len(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).Next(reg.DirectCallArg[*q.Buffer](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Buffer_Reset(ctx reg.DirectCallContext) {
	(*q.Buffer).Reset(reg.DirectCallArg[*q.Buffer](ctx, 0))
}

func method_ptr_Buffer_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).String(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_Truncate(ctx reg.DirectCallContext) {
	(*q.Buffer).Truncate(reg.DirectCallArg[*q.Buffer](ctx, 0), reg.DirectCallArg[int](ctx, 1))
}

func method_ptr_Buffer_UnreadByte(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).UnreadByte(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_UnreadRune(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).UnreadRune(reg.DirectCallArg[*q.Buffer](ctx, 0)))
}

func method_ptr_Buffer_WriteByte(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Buffer).WriteByte(reg.DirectCallArg[*q.Buffer](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Clone(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Compare(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Compare(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Contains(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Contains(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_ContainsAny(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContainsAny(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_ContainsFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContainsFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_ContainsRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ContainsRune(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Count(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Count(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Equal(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Equal(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_EqualFold(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EqualFold(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Fields(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Fields(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_FieldsFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FieldsFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_FieldsFuncSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FieldsFuncSeq(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(rune) bool](ctx, 1)))
}

func func_FieldsSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.FieldsSeq(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_HasPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HasPrefix(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_HasSuffix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.HasSuffix(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Index(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Index(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_IndexAny(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexAny(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_IndexByte(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexByte(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_IndexFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(r rune) bool](ctx, 1)))
}

func func_IndexRune(ctx reg.DirectCallContext) {
	ctx.SetResult(q.IndexRune(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[rune](ctx, 1)))
}

func func_Join(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Join(reg.DirectCallArg[[][]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_LastIndex(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndex(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_LastIndexAny(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndexAny(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_LastIndexByte(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndexByte(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}

func func_LastIndexFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.LastIndexFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(r rune) bool](ctx, 1)))
}

func func_Lines(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Lines(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Map(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Map(reg.DirectCallArg[func(r rune) rune](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_NewBuffer(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewBuffer(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_NewBufferString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewBufferString(reg.DirectCallArg[string](ctx, 0)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[[]byte](ctx, 0)))
}

func method_ptr_Reader_Len(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Len(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_Reset(ctx reg.DirectCallContext) {
	(*q.Reader).Reset(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1))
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
	ctx.SetResult(q.Repeat(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_Replace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Replace(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[int](ctx, 3)))
}

func func_ReplaceAll(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ReplaceAll(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func func_Runes(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Runes(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_Split(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Split(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_SplitAfter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitAfter(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_SplitAfterN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitAfterN(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_SplitAfterSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitAfterSeq(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_SplitN(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitN(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func func_SplitSeq(ctx reg.DirectCallContext) {
	ctx.SetResult(q.SplitSeq(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Title(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Title(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_ToLower(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToLower(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_ToLowerSpecial(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToLowerSpecial(reg.DirectCallArg[unicode.SpecialCase](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_ToTitle(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToTitle(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_ToTitleSpecial(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToTitleSpecial(reg.DirectCallArg[unicode.SpecialCase](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_ToUpper(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToUpper(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_ToUpperSpecial(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToUpperSpecial(reg.DirectCallArg[unicode.SpecialCase](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_ToValidUTF8(ctx reg.DirectCallContext) {
	ctx.SetResult(q.ToValidUTF8(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_Trim(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Trim(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(r rune) bool](ctx, 1)))
}

func func_TrimLeft(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimLeft(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimLeftFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimLeftFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(r rune) bool](ctx, 1)))
}

func func_TrimPrefix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimPrefix(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_TrimRight(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimRight(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func func_TrimRightFunc(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimRightFunc(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[func(r rune) bool](ctx, 1)))
}

func func_TrimSpace(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimSpace(reg.DirectCallArg[[]byte](ctx, 0)))
}

func func_TrimSuffix(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TrimSuffix(reg.DirectCallArg[[]byte](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}
