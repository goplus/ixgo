//go:build go1.26
// +build go1.26

package log

//go:generate go run ../../cmd/qexp -outdir .. -pkgpath log -addtags "//go:build go1.26" -filename go126_export -skip OutputAt github.com/goplus/ixgo/x/log

import (
	"fmt"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
	xlog "github.com/goplus/ixgo/x/log"
)

func init() {
	register("Print", nativePrint)
	register("Printf", nativePrintf)
	register("Println", nativePrintln)
	register("Output", nativeOutput)
	register("Fatal", func(fr *interp.Frame, v ...any) { nativeLoggerFatal(fr, xlog.Default(), v...) })
	register("Fatalf", func(fr *interp.Frame, f string, v ...any) { nativeLoggerFatalf(fr, xlog.Default(), f, v...) })
	register("Fatalln", func(fr *interp.Frame, v ...any) { nativeLoggerFatalln(fr, xlog.Default(), v...) })
	register("Panic", func(fr *interp.Frame, v ...any) { nativeLoggerPanic(fr, xlog.Default(), v...) })
	register("Panicf", func(fr *interp.Frame, f string, v ...any) { nativeLoggerPanicf(fr, xlog.Default(), f, v...) })
	register("Panicln", func(fr *interp.Frame, v ...any) { nativeLoggerPanicln(fr, xlog.Default(), v...) })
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

func register(name string, fn any) { reg.RegisterExternal("log."+name, fn) }
func method(name string, fn any) {
	reg.RegisterExternal("(*log.Logger)."+name, fn)
	reg.RegisterExternal("(*github.com/goplus/ixgo/x/log.Logger)."+name, fn)
}

func position(fr *interp.Frame, depth int) (string, int) {
	for n, cur := 0, fr; cur != nil && cur.Valid(); n, cur = n+1, cur.Caller {
		if n < depth {
			continue
		}
		pos := cur.Function.PositionForPC(interp.PC(cur.PC - 1))
		if pos.Filename != "" {
			return pos.Filename, pos.Line
		}
	}
	return "???", 0
}
func writeAt(fr *interp.Frame, l *xlog.Logger, depth int, s string) error {
	file, line := position(fr, depth)
	return xlog.OutputAt(l, file, line, s)
}
func nativePrint(fr *interp.Frame, v ...any) { writeAt(fr, xlog.Default(), 0, fmt.Sprint(v...)) }
func nativePrintf(fr *interp.Frame, f string, v ...any) {
	writeAt(fr, xlog.Default(), 0, fmt.Sprintf(f, v...))
}
func nativePrintln(fr *interp.Frame, v ...any) { writeAt(fr, xlog.Default(), 0, fmt.Sprintln(v...)) }
func nativeOutput(fr *interp.Frame, depth int, s string) error {
	return nativeLoggerOutput(fr, xlog.Default(), depth, s)
}
func nativeLoggerPrint(fr *interp.Frame, l *xlog.Logger, v ...any) {
	writeAt(fr, l, 0, fmt.Sprint(v...))
}
func nativeLoggerPrintf(fr *interp.Frame, l *xlog.Logger, f string, v ...any) {
	writeAt(fr, l, 0, fmt.Sprintf(f, v...))
}
func nativeLoggerPrintln(fr *interp.Frame, l *xlog.Logger, v ...any) {
	writeAt(fr, l, 0, fmt.Sprintln(v...))
}
func nativeLoggerOutput(fr *interp.Frame, l *xlog.Logger, depth int, s string) error {
	if depth > 0 {
		depth--
	}
	return writeAt(fr, l, depth, s)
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
