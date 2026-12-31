// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package regexp

import (
	q "regexp"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("regexp", map[string]reg.DirectCallAdapter{
		"(*Regexp).All":                        method_ptr_Regexp_All,
		"(*Regexp).AllIndex":                   method_ptr_Regexp_AllIndex,
		"(*Regexp).AllString":                  method_ptr_Regexp_AllString,
		"(*Regexp).AllStringIndex":             method_ptr_Regexp_AllStringIndex,
		"(*Regexp).AllStringSubmatch":          method_ptr_Regexp_AllStringSubmatch,
		"(*Regexp).AllStringSubmatchIndex":     method_ptr_Regexp_AllStringSubmatchIndex,
		"(*Regexp).AllSubmatch":                method_ptr_Regexp_AllSubmatch,
		"(*Regexp).AllSubmatchIndex":           method_ptr_Regexp_AllSubmatchIndex,
		"(*Regexp).Copy":                       method_ptr_Regexp_Copy,
		"(*Regexp).Expand":                     method_ptr_Regexp_Expand,
		"(*Regexp).ExpandString":               method_ptr_Regexp_ExpandString,
		"(*Regexp).Find":                       method_ptr_Regexp_Find,
		"(*Regexp).FindAll":                    method_ptr_Regexp_FindAll,
		"(*Regexp).FindAllIndex":               method_ptr_Regexp_FindAllIndex,
		"(*Regexp).FindAllString":              method_ptr_Regexp_FindAllString,
		"(*Regexp).FindAllStringIndex":         method_ptr_Regexp_FindAllStringIndex,
		"(*Regexp).FindAllStringSubmatch":      method_ptr_Regexp_FindAllStringSubmatch,
		"(*Regexp).FindAllStringSubmatchIndex": method_ptr_Regexp_FindAllStringSubmatchIndex,
		"(*Regexp).FindAllSubmatch":            method_ptr_Regexp_FindAllSubmatch,
		"(*Regexp).FindAllSubmatchIndex":       method_ptr_Regexp_FindAllSubmatchIndex,
		"(*Regexp).FindIndex":                  method_ptr_Regexp_FindIndex,
		"(*Regexp).FindReaderIndex":            method_ptr_Regexp_FindReaderIndex,
		"(*Regexp).FindReaderSubmatchIndex":    method_ptr_Regexp_FindReaderSubmatchIndex,
		"(*Regexp).FindString":                 method_ptr_Regexp_FindString,
		"(*Regexp).FindStringIndex":            method_ptr_Regexp_FindStringIndex,
		"(*Regexp).FindStringSubmatch":         method_ptr_Regexp_FindStringSubmatch,
		"(*Regexp).FindStringSubmatchIndex":    method_ptr_Regexp_FindStringSubmatchIndex,
		"(*Regexp).FindSubmatch":               method_ptr_Regexp_FindSubmatch,
		"(*Regexp).FindSubmatchIndex":          method_ptr_Regexp_FindSubmatchIndex,
		"(*Regexp).Longest":                    method_ptr_Regexp_Longest,
		"(*Regexp).Match":                      method_ptr_Regexp_Match,
		"(*Regexp).MatchReader":                method_ptr_Regexp_MatchReader,
		"(*Regexp).MatchString":                method_ptr_Regexp_MatchString,
		"(*Regexp).NumSubexp":                  method_ptr_Regexp_NumSubexp,
		"(*Regexp).ReplaceAll":                 method_ptr_Regexp_ReplaceAll,
		"(*Regexp).ReplaceAllFunc":             method_ptr_Regexp_ReplaceAllFunc,
		"(*Regexp).ReplaceAllLiteral":          method_ptr_Regexp_ReplaceAllLiteral,
		"(*Regexp).ReplaceAllLiteralString":    method_ptr_Regexp_ReplaceAllLiteralString,
		"(*Regexp).ReplaceAllString":           method_ptr_Regexp_ReplaceAllString,
		"(*Regexp).ReplaceAllStringFunc":       method_ptr_Regexp_ReplaceAllStringFunc,
		"(*Regexp).Split":                      method_ptr_Regexp_Split,
		"(*Regexp).SplitSeq":                   method_ptr_Regexp_SplitSeq,
		"(*Regexp).String":                     method_ptr_Regexp_String,
		"(*Regexp).SubexpIndex":                method_ptr_Regexp_SubexpIndex,
		"(*Regexp).SubexpNames":                method_ptr_Regexp_SubexpNames,
		"(*Regexp).UnmarshalText":              method_ptr_Regexp_UnmarshalText,
		"MustCompile":                          func_MustCompile,
		"MustCompilePOSIX":                     func_MustCompilePOSIX,
		"QuoteMeta":                            func_QuoteMeta,
	})
}

func func_MustCompile(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustCompile(reg.DirectCallArg[string](ctx, 0)))
}

func func_MustCompilePOSIX(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustCompilePOSIX(reg.DirectCallArg[string](ctx, 0)))
}

func func_QuoteMeta(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QuoteMeta(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_Regexp_All(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).All(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_AllIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_AllString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_AllStringIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllStringIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_AllStringSubmatch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllStringSubmatch(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_AllStringSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllStringSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_AllSubmatch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllSubmatch(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_AllSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).AllSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_Copy(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Copy(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_Expand(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Expand(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2), reg.DirectCallArg[[]byte](ctx, 3), reg.DirectCallArg[[]int](ctx, 4)))
}

func method_ptr_Regexp_ExpandString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ExpandString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[string](ctx, 2), reg.DirectCallArg[string](ctx, 3), reg.DirectCallArg[[]int](ctx, 4)))
}

func method_ptr_Regexp_Find(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Find(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_FindAll(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAll(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllStringIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllStringIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllStringSubmatch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllStringSubmatch(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllStringSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllStringSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllSubmatch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllSubmatch(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindAllSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindAllSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_FindIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_FindReaderIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindReaderIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[io.RuneReader](ctx, 1)))
}

func method_ptr_Regexp_FindReaderSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindReaderSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[io.RuneReader](ctx, 1)))
}

func method_ptr_Regexp_FindString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_FindStringIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindStringIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_FindStringSubmatch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindStringSubmatch(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_FindStringSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindStringSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_FindSubmatch(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindSubmatch(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_FindSubmatchIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).FindSubmatchIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_Longest(ctx reg.DirectCallContext) {
	(*q.Regexp).Longest(reg.DirectCallArg[*q.Regexp](ctx, 0))
}

func method_ptr_Regexp_Match(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Match(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func method_ptr_Regexp_MatchReader(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).MatchReader(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[io.RuneReader](ctx, 1)))
}

func method_ptr_Regexp_MatchString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).MatchString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_NumSubexp(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).NumSubexp(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_ReplaceAll(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ReplaceAll(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func method_ptr_Regexp_ReplaceAllFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ReplaceAllFunc(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[func([]byte) []byte](ctx, 2)))
}

func method_ptr_Regexp_ReplaceAllLiteral(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ReplaceAllLiteral(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[[]byte](ctx, 2)))
}

func method_ptr_Regexp_ReplaceAllLiteralString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ReplaceAllLiteralString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Regexp_ReplaceAllString(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ReplaceAllString(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2)))
}

func method_ptr_Regexp_ReplaceAllStringFunc(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).ReplaceAllStringFunc(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[func(string) string](ctx, 2)))
}

func method_ptr_Regexp_Split(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).Split(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[int](ctx, 2)))
}

func method_ptr_Regexp_SplitSeq(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).SplitSeq(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).String(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_SubexpIndex(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).SubexpIndex(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Regexp_SubexpNames(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).SubexpNames(reg.DirectCallArg[*q.Regexp](ctx, 0)))
}

func method_ptr_Regexp_UnmarshalText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Regexp).UnmarshalText(reg.DirectCallArg[*q.Regexp](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}
