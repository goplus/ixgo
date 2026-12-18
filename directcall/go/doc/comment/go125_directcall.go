// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package comment

import (
	q "go/doc/comment"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterDirectCalls("go/doc/comment", map[string]reg.DirectCallAdapter{
		"(*DocLink).DefaultURL": method_ptr_DocLink_DefaultURL,
		"(*Heading).DefaultID":  method_ptr_Heading_DefaultID,
		"(*List).BlankBefore":   method_ptr_List_BlankBefore,
		"(*List).BlankBetween":  method_ptr_List_BlankBetween,
		"(*Parser).Parse":       method_ptr_Parser_Parse,
		"(*Printer).Comment":    method_ptr_Printer_Comment,
		"(*Printer).HTML":       method_ptr_Printer_HTML,
		"(*Printer).Markdown":   method_ptr_Printer_Markdown,
		"(*Printer).Text":       method_ptr_Printer_Text,
	})
}

func method_ptr_DocLink_DefaultURL(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.DocLink).DefaultURL(reg.DirectCallArg[*q.DocLink](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Heading_DefaultID(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Heading).DefaultID(reg.DirectCallArg[*q.Heading](ctx, 0)))
}

func method_ptr_List_BlankBefore(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).BlankBefore(reg.DirectCallArg[*q.List](ctx, 0)))
}

func method_ptr_List_BlankBetween(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.List).BlankBetween(reg.DirectCallArg[*q.List](ctx, 0)))
}

func method_ptr_Parser_Parse(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Parser).Parse(reg.DirectCallArg[*q.Parser](ctx, 0), reg.DirectCallArg[string](ctx, 1)))
}

func method_ptr_Printer_Comment(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Printer).Comment(reg.DirectCallArg[*q.Printer](ctx, 0), reg.DirectCallArg[*q.Doc](ctx, 1)))
}

func method_ptr_Printer_HTML(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Printer).HTML(reg.DirectCallArg[*q.Printer](ctx, 0), reg.DirectCallArg[*q.Doc](ctx, 1)))
}

func method_ptr_Printer_Markdown(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Printer).Markdown(reg.DirectCallArg[*q.Printer](ctx, 0), reg.DirectCallArg[*q.Doc](ctx, 1)))
}

func method_ptr_Printer_Text(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Printer).Text(reg.DirectCallArg[*q.Printer](ctx, 0), reg.DirectCallArg[*q.Doc](ctx, 1)))
}
