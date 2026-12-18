// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.26 && !go1.27
// +build go1.26,!go1.27

package scanner

import (
	q "text/scanner"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("text/scanner", map[string]reg.DirectCallAdapter{
		"(*Position).IsValid":  method_ptr_Position_IsValid,
		"(*Position).String":   method_ptr_Position_String,
		"(*Scanner).Init":      method_ptr_Scanner_Init,
		"(*Scanner).Next":      method_ptr_Scanner_Next,
		"(*Scanner).Peek":      method_ptr_Scanner_Peek,
		"(*Scanner).Pos":       method_ptr_Scanner_Pos,
		"(*Scanner).Scan":      method_ptr_Scanner_Scan,
		"(*Scanner).TokenText": method_ptr_Scanner_TokenText,
		"(Position).String":    method_Position_String,
		"TokenString":          func_TokenString,
	})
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

func method_ptr_Scanner_Init(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Init(reg.DirectCallArg[*q.Scanner](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1)))
}

func method_ptr_Scanner_Next(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Next(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Peek(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Peek(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Pos(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Pos(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Scan(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_TokenText(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).TokenText(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func func_TokenString(ctx reg.DirectCallContext) {
	ctx.SetResult(q.TokenString(reg.DirectCallArg[rune](ctx, 0)))
}
