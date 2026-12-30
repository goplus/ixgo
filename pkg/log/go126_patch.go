//go:build go1.26
// +build go1.26

package log

import (
	"fmt"
	"io"
	"runtime"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
	xlog "github.com/goplus/ixgo/x/log"
)

func init() {
	register("Default", func(fr *interp.Frame) *xlog.Logger { return DefaultLogger(fr.Function.Interp) })
	register("SetOutput", func(fr *interp.Frame, w io.Writer) { DefaultLogger(fr.Function.Interp).SetOutput(w) })
	register("Writer", func(fr *interp.Frame) io.Writer { return DefaultLogger(fr.Function.Interp).Writer() })
	register("SetFlags", func(fr *interp.Frame, flags int) { DefaultLogger(fr.Function.Interp).SetFlags(flags) })
	register("Flags", func(fr *interp.Frame) int { return DefaultLogger(fr.Function.Interp).Flags() })
	register("SetPrefix", func(fr *interp.Frame, prefix string) { DefaultLogger(fr.Function.Interp).SetPrefix(prefix) })
	register("Prefix", func(fr *interp.Frame) string { return DefaultLogger(fr.Function.Interp).Prefix() })
	register("Print", nativePrint)
	register("Printf", nativePrintf)
	register("Println", nativePrintln)
	register("Output", nativeOutput)
	register("Fatal", func(fr *interp.Frame, v ...any) { nativeLoggerFatal(fr, DefaultLogger(fr.Function.Interp), v...) })
	register("Fatalf", func(fr *interp.Frame, f string, v ...any) {
		nativeLoggerFatalf(fr, DefaultLogger(fr.Function.Interp), f, v...)
	})
	register("Fatalln", func(fr *interp.Frame, v ...any) { nativeLoggerFatalln(fr, DefaultLogger(fr.Function.Interp), v...) })
	register("Panic", func(fr *interp.Frame, v ...any) { nativeLoggerPanic(fr, DefaultLogger(fr.Function.Interp), v...) })
	register("Panicf", func(fr *interp.Frame, f string, v ...any) {
		nativeLoggerPanicf(fr, DefaultLogger(fr.Function.Interp), f, v...)
	})
	register("Panicln", func(fr *interp.Frame, v ...any) { nativeLoggerPanicln(fr, DefaultLogger(fr.Function.Interp), v...) })
	method("Output", nativeLoggerOutput)
	method("Print", nativeLoggerPrint)
	method("Printf", nativeLoggerPrintf)
	method("Println", nativeLoggerPrintln)
	method("Fatal", nativeLoggerFatal)
	method("Fatalf", nativeLoggerFatalf)
	method("Fatalln", nativeLoggerFatalln)
	method("Panic", nativeLoggerPanic)
	method("Panicf", nativeLoggerPanicf)
	method("Panicln", nativeLoggerPanicln)
}

// DefaultLogger returns the logger owned by i, initialized from host defaults.
func DefaultLogger(i *interp.Interp) *xlog.Logger {
	return i.LocalState(defaultLoggerKey{}, func() any {
		h := xlog.Default()
		return xlog.New(h.Writer(), h.Prefix(), h.Flags())
	}).(*xlog.Logger)
}

type defaultLoggerKey struct{}

func register(name string, fn any) { reg.RegisterExternal("log."+name, fn) }
func method(name string, fn any) {
	reg.RegisterExternal("(*log.Logger)."+name, fn)
	reg.RegisterExternal("(*github.com/goplus/ixgo/x/log.Logger)."+name, fn)
}

func position(fr *interp.Frame, depth int) runtime.Frame {
	for cur := fr; cur.Valid(); cur = cur.Caller {
		if cur.Function.IsCallerWrapper() {
			continue
		}
		if depth > 0 {
			depth--
			continue
		}
		pos := cur.Function.PositionForPC(cur.PC - 1)
		if pos.IsValid() {
			return runtime.Frame{Function: cur.Function.RuntimeName(), File: pos.Filename, Line: pos.Line}
		}
		break
	}
	return runtime.Frame{File: "???"}
}

func writeAt(fr *interp.Frame, l *xlog.Logger, depth int, s string) error {
	return xlog.OutputAt(l, func() runtime.Frame { return position(fr, depth) }, func(b []byte) []byte { return append(b, s...) })
}
func nativePrint(fr *interp.Frame, v ...any) {
	nativeLoggerPrint(fr, DefaultLogger(fr.Function.Interp), v...)
}
func nativePrintf(fr *interp.Frame, f string, v ...any) {
	nativeLoggerPrintf(fr, DefaultLogger(fr.Function.Interp), f, v...)
}
func nativePrintln(fr *interp.Frame, v ...any) {
	nativeLoggerPrintln(fr, DefaultLogger(fr.Function.Interp), v...)
}
func nativeOutput(fr *interp.Frame, depth int, s string) error {
	l := DefaultLogger(fr.Function.Interp)
	if depth <= 0 {
		return xlog.OutputWithLogger(l, depth, s)
	}
	return writeAt(fr, l, depth-1, s)
}
func nativeLoggerPrint(fr *interp.Frame, l *xlog.Logger, v ...any) {
	xlog.OutputAt(l, func() runtime.Frame { return position(fr, 0) }, func(b []byte) []byte { return fmt.Append(b, v...) })
}
func nativeLoggerPrintf(fr *interp.Frame, l *xlog.Logger, f string, v ...any) {
	xlog.OutputAt(l, func() runtime.Frame { return position(fr, 0) }, func(b []byte) []byte { return fmt.Appendf(b, f, v...) })
}
func nativeLoggerPrintln(fr *interp.Frame, l *xlog.Logger, v ...any) {
	xlog.OutputAt(l, func() runtime.Frame { return position(fr, 0) }, func(b []byte) []byte { return fmt.Appendln(b, v...) })
}
func nativeLoggerOutput(fr *interp.Frame, l *xlog.Logger, depth int, s string) error {
	if depth <= 0 {
		return l.Output(depth, s)
	}
	return writeAt(fr, l, depth-1, s)
}
func nativeLoggerFatal(fr *interp.Frame, l *xlog.Logger, v ...any) {
	nativeLoggerPrint(fr, l, v...)
	fr.Function.Interp.Exit(1)
}
func nativeLoggerFatalf(fr *interp.Frame, l *xlog.Logger, f string, v ...any) {
	nativeLoggerPrintf(fr, l, f, v...)
	fr.Function.Interp.Exit(1)
}
func nativeLoggerFatalln(fr *interp.Frame, l *xlog.Logger, v ...any) {
	nativeLoggerPrintln(fr, l, v...)
	fr.Function.Interp.Exit(1)
}
func nativeLoggerPanic(fr *interp.Frame, l *xlog.Logger, v ...any) {
	s := fmt.Sprint(v...)
	writeAt(fr, l, 0, s)
	panic(s)
}
func nativeLoggerPanicf(fr *interp.Frame, l *xlog.Logger, f string, v ...any) {
	s := fmt.Sprintf(f, v...)
	writeAt(fr, l, 0, s)
	panic(s)
}
func nativeLoggerPanicln(fr *interp.Frame, l *xlog.Logger, v ...any) {
	s := fmt.Sprintln(v...)
	writeAt(fr, l, 0, s)
	panic(s)
}
