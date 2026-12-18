// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package cookiejar

import (
	q "net/http/cookiejar"

	"github.com/goplus/ixgo/reg"
	http "net/http"
	url "net/url"
)

func init() {
	reg.RegisterDirectCalls("net/http/cookiejar", map[string]reg.DirectCallAdapter{
		"(*Jar).Cookies":    method_ptr_Jar_Cookies,
		"(*Jar).SetCookies": method_ptr_Jar_SetCookies,
	})
}

func method_ptr_Jar_Cookies(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Jar).Cookies(reg.DirectCallArg[*q.Jar](ctx, 0), reg.DirectCallArg[*url.URL](ctx, 1)))
}

func method_ptr_Jar_SetCookies(ctx reg.DirectCallContext) {
	(*q.Jar).SetCookies(reg.DirectCallArg[*q.Jar](ctx, 0), reg.DirectCallArg[*url.URL](ctx, 1), reg.DirectCallArg[[]*http.Cookie](ctx, 2))
}
