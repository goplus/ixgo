// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.28
// +build go1.28

package url

import (
	q "net/url"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("net/url", map[string]reg.DirectCallAdapter{
		"(*Error).Error":            method_ptr_Error_Error,
		"(*Error).Temporary":        method_ptr_Error_Temporary,
		"(*Error).Timeout":          method_ptr_Error_Timeout,
		"(*Error).Unwrap":           method_ptr_Error_Unwrap,
		"(*EscapeError).Error":      method_ptr_EscapeError_Error,
		"(*InvalidHostError).Error": method_ptr_InvalidHostError_Error,
		"(*URL).Clone":              method_ptr_URL_Clone,
		"(*URL).EscapedFragment":    method_ptr_URL_EscapedFragment,
		"(*URL).EscapedPath":        method_ptr_URL_EscapedPath,
		"(*URL).Hostname":           method_ptr_URL_Hostname,
		"(*URL).IsAbs":              method_ptr_URL_IsAbs,
		"(*URL).JoinPath":           method_ptr_URL_JoinPath,
		"(*URL).Port":               method_ptr_URL_Port,
		"(*URL).Query":              method_ptr_URL_Query,
		"(*URL).Redacted":           method_ptr_URL_Redacted,
		"(*URL).RequestURI":         method_ptr_URL_RequestURI,
		"(*URL).ResolveReference":   method_ptr_URL_ResolveReference,
		"(*URL).String":             method_ptr_URL_String,
		"(*URL).UnmarshalBinary":    method_ptr_URL_UnmarshalBinary,
		"(*Userinfo).String":        method_ptr_Userinfo_String,
		"(*Userinfo).Username":      method_ptr_Userinfo_Username,
		"(*Values).Add":             method_ptr_Values_Add,
		"(*Values).Clone":           method_ptr_Values_Clone,
		"(*Values).Del":             method_ptr_Values_Del,
		"(*Values).Encode":          method_ptr_Values_Encode,
		"(*Values).Get":             method_ptr_Values_Get,
		"(*Values).Has":             method_ptr_Values_Has,
		"(*Values).Set":             method_ptr_Values_Set,
		"(EscapeError).Error":       method_EscapeError_Error,
		"(InvalidHostError).Error":  method_InvalidHostError_Error,
		"(Values).Add":              method_Values_Add,
		"(Values).Clone":            method_Values_Clone,
		"(Values).Del":              method_Values_Del,
		"(Values).Encode":           method_Values_Encode,
		"(Values).Get":              method_Values_Get,
		"(Values).Has":              method_Values_Has,
		"(Values).Set":              method_Values_Set,
		"MustParse":                 func_MustParse,
		"PathEscape":                func_PathEscape,
		"QueryEscape":               func_QueryEscape,
		"User":                      func_User,
		"UserPassword":              func_UserPassword,
	})
}

func method_ptr_Error_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Error(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ptr_Error_Temporary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Temporary(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ptr_Error_Timeout(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Timeout(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_ptr_Error_Unwrap(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Error).Unwrap(reg.DirectCallArg[*q.Error](ctx, 0)))
}

func method_EscapeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.EscapeError.Error(reg.DirectCallArg[q.EscapeError](ctx, 0)))
}

func method_ptr_EscapeError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.EscapeError).Error(reg.DirectCallArg[*q.EscapeError](ctx, 0)))
}

func method_InvalidHostError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult(q.InvalidHostError.Error(reg.DirectCallArg[q.InvalidHostError](ctx, 0)))
}

func method_ptr_InvalidHostError_Error(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.InvalidHostError).Error(reg.DirectCallArg[*q.InvalidHostError](ctx, 0)))
}

func func_MustParse(ctx reg.DirectCallContext) {
	ctx.SetResult(q.MustParse(reg.DirectCallArg[string](ctx, 0)))
}

func func_PathEscape(ctx reg.DirectCallContext) {
	ctx.SetResult(q.PathEscape(reg.DirectCallArg[string](ctx, 0)))
}

func func_QueryEscape(ctx reg.DirectCallContext) {
	ctx.SetResult(q.QueryEscape(reg.DirectCallArg[string](ctx, 0)))
}

func method_ptr_URL_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).Clone(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_EscapedFragment(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).EscapedFragment(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_EscapedPath(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).EscapedPath(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_Hostname(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).Hostname(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_IsAbs(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).IsAbs(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_JoinPath(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).JoinPath(reg.DirectCallArg[*q.URL](ctx, 0), reg.DirectCallArg[[]string](ctx, 1)...))
}

func method_ptr_URL_Port(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).Port(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_Query(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).Query(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_Redacted(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).Redacted(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_RequestURI(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).RequestURI(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_ResolveReference(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).ResolveReference(reg.DirectCallArg[*q.URL](ctx, 0), reg.DirectCallArg[*q.URL](ctx, 1)))
}

func method_ptr_URL_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).String(reg.DirectCallArg[*q.URL](ctx, 0)))
}

func method_ptr_URL_UnmarshalBinary(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.URL).UnmarshalBinary(reg.DirectCallArg[*q.URL](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1)))
}

func func_User(ctx reg.DirectCallContext) {
	ctx.SetResult(q.User(reg.DirectCallArg[string](ctx, 0)))
}

func func_UserPassword(ctx reg.DirectCallContext) {
	ctx.SetResult(q.UserPassword(reg.DirectCallArg[string](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Userinfo_String(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Userinfo).String(reg.DirectCallArg[*q.Userinfo](ctx, 0)))
}

func method_ptr_Userinfo_Username(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Userinfo).Username(reg.DirectCallArg[*q.Userinfo](ctx, 0)))
}

func method_Values_Add(ctx reg.DirectCallContext) {
	q.Values.Add(reg.DirectCallArg[q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Values_Add(ctx reg.DirectCallContext) {
	(*q.Values).Add(reg.DirectCallArg[*q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_Values_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Values.Clone(reg.DirectCallArg[q.Values](ctx, 0)))
}

func method_ptr_Values_Clone(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Values).Clone(reg.DirectCallArg[*q.Values](ctx, 0)))
}

func method_Values_Del(ctx reg.DirectCallContext) {
	q.Values.Del(reg.DirectCallArg[q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_ptr_Values_Del(ctx reg.DirectCallContext) {
	(*q.Values).Del(reg.DirectCallArg[*q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1))
}

func method_Values_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Values.Encode(reg.DirectCallArg[q.Values](ctx, 0)))
}

func method_ptr_Values_Encode(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Values).Encode(reg.DirectCallArg[*q.Values](ctx, 0)))
}

func method_Values_Get(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Values.Get(reg.DirectCallArg[q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Values_Get(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Values).Get(reg.DirectCallArg[*q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Values_Has(ctx reg.DirectCallContext) {
	ctx.SetResult(q.Values.Has(reg.DirectCallArg[q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Values_Has(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Values).Has(reg.DirectCallArg[*q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_Values_Set(ctx reg.DirectCallContext) {
	q.Values.Set(reg.DirectCallArg[q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}

func method_ptr_Values_Set(ctx reg.DirectCallContext) {
	(*q.Values).Set(reg.DirectCallArg[*q.Values](ctx, 0), reg.DirectCallArg[string](ctx, 1), reg.DirectCallArg[string](ctx, 2))
}
