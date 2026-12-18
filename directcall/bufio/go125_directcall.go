// export by github.com/goplus/ixgo/cmd/qexp

//go:build go1.25 && !go1.26
// +build go1.25,!go1.26

package bufio

import (
	q "bufio"

	"github.com/goplus/ixgo/reg"
	io "io"
)

func init() {
	reg.RegisterDirectCalls("bufio", map[string]reg.DirectCallAdapter{
		"(*Reader).Buffered":        method_ptr_Reader_Buffered,
		"(*Reader).Reset":           method_ptr_Reader_Reset,
		"(*Reader).Size":            method_ptr_Reader_Size,
		"(*Reader).UnreadByte":      method_ptr_Reader_UnreadByte,
		"(*Reader).UnreadRune":      method_ptr_Reader_UnreadRune,
		"(*Scanner).Buffer":         method_ptr_Scanner_Buffer,
		"(*Scanner).Bytes":          method_ptr_Scanner_Bytes,
		"(*Scanner).Err":            method_ptr_Scanner_Err,
		"(*Scanner).Scan":           method_ptr_Scanner_Scan,
		"(*Scanner).Split":          method_ptr_Scanner_Split,
		"(*Scanner).Text":           method_ptr_Scanner_Text,
		"(*Writer).Available":       method_ptr_Writer_Available,
		"(*Writer).AvailableBuffer": method_ptr_Writer_AvailableBuffer,
		"(*Writer).Buffered":        method_ptr_Writer_Buffered,
		"(*Writer).Flush":           method_ptr_Writer_Flush,
		"(*Writer).Reset":           method_ptr_Writer_Reset,
		"(*Writer).Size":            method_ptr_Writer_Size,
		"(*Writer).WriteByte":       method_ptr_Writer_WriteByte,
		"NewReadWriter":             func_NewReadWriter,
		"NewReader":                 func_NewReader,
		"NewReaderSize":             func_NewReaderSize,
		"NewScanner":                func_NewScanner,
		"NewWriter":                 func_NewWriter,
		"NewWriterSize":             func_NewWriterSize,
	})
}

func func_NewReadWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReadWriter(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[*q.Writer](ctx, 1)))
}

func func_NewReader(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReader(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewReaderSize(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewReaderSize(reg.DirectCallArg[io.Reader](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func func_NewScanner(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewScanner(reg.DirectCallArg[io.Reader](ctx, 0)))
}

func func_NewWriter(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriter(reg.DirectCallArg[io.Writer](ctx, 0)))
}

func func_NewWriterSize(ctx reg.DirectCallContext) {
	ctx.SetResult(q.NewWriterSize(reg.DirectCallArg[io.Writer](ctx, 0), reg.DirectCallArg[int](ctx, 1)))
}

func method_ptr_Reader_Buffered(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Reader).Buffered(reg.DirectCallArg[*q.Reader](ctx, 0)))
}

func method_ptr_Reader_Reset(ctx reg.DirectCallContext) {
	(*q.Reader).Reset(reg.DirectCallArg[*q.Reader](ctx, 0), reg.DirectCallArg[io.Reader](ctx, 1))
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

func method_ptr_Scanner_Buffer(ctx reg.DirectCallContext) {
	(*q.Scanner).Buffer(reg.DirectCallArg[*q.Scanner](ctx, 0), reg.DirectCallArg[[]byte](ctx, 1), reg.DirectCallArg[int](ctx, 2))
}

func method_ptr_Scanner_Bytes(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Bytes(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Err(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Err(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Scan(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Scan(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Scanner_Split(ctx reg.DirectCallContext) {
	(*q.Scanner).Split(reg.DirectCallArg[*q.Scanner](ctx, 0), reg.DirectCallArg[q.SplitFunc](ctx, 1))
}

func method_ptr_Scanner_Text(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Scanner).Text(reg.DirectCallArg[*q.Scanner](ctx, 0)))
}

func method_ptr_Writer_Available(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Available(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_AvailableBuffer(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).AvailableBuffer(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Buffered(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Buffered(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Flush(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Flush(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_Reset(ctx reg.DirectCallContext) {
	(*q.Writer).Reset(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[io.Writer](ctx, 1))
}

func method_ptr_Writer_Size(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).Size(reg.DirectCallArg[*q.Writer](ctx, 0)))
}

func method_ptr_Writer_WriteByte(ctx reg.DirectCallContext) {
	ctx.SetResult((*q.Writer).WriteByte(reg.DirectCallArg[*q.Writer](ctx, 0), reg.DirectCallArg[byte](ctx, 1)))
}
