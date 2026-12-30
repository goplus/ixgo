//go:build go1.26

package bench_test

import (
	"testing"

	"github.com/goplus/ixgo"
	_ "github.com/goplus/ixgo/pkg/bytes"
	_ "github.com/goplus/ixgo/pkg/log"
	_ "github.com/goplus/ixgo/pkg/log/slog"
)

func BenchmarkLogging(b *testing.B) {
	const logProgram = `package main
import ("bytes"; "io"; "log")
var buf bytes.Buffer
var logger = log.New(&buf, "", log.Lshortfile)
var discard = log.New(io.Discard, "", 0)
func Source(){ buf.Reset(); logger.Printf("n=%d", 42) }
func Discard(){ discard.Printf("n=%d", 42) }`
	const slogProgram = `package main
import ("bytes"; "log/slog")
var buf bytes.Buffer
var logger = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{AddSource:true}))
func Source(){ buf.Reset(); logger.Info("message", "n", 42) }
func Filtered(){ logger.Debug("message", "n", 42) }`
	for _, backend := range perfBackends {
		for _, tc := range []struct{ pkg, source, fn string }{
			{"log", logProgram, "Source"}, {"log", logProgram, "Discard"},
			{"slog", slogProgram, "Source"}, {"slog", slogProgram, "Filtered"},
		} {
			b.Run(tc.pkg+"/"+backend+"/"+tc.fn, func(b *testing.B) {
				ctx := ixgo.NewContext(0)
				ctx.Backend = backend
				i, err := ctx.LoadInterp("logging.go", tc.source)
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(i.UnsafeRelease)
				if err := i.RunInit(); err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				for b.Loop() {
					if _, err := i.RunFunc(tc.fn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
