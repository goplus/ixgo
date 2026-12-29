//go:build go1.26
// +build go1.26

package slog

//go:generate go run ../../../cmd/qexp -outdir ../.. -pkgpath log/slog -addtags "//go:build go1.26" -filename go126_export -depmap "github.com/goplus/ixgo/x/log=log;github.com/goplus/ixgo/x/log/internal=log/internal;github.com/goplus/ixgo/x/log/slog/internal=log/slog/internal;github.com/goplus/ixgo/x/log/slog/internal/buffer=log/slog/internal/buffer" -skip Buffer,InternalIgnorePC,NewBuffer,LogAt,LogAttrsAt github.com/goplus/ixgo/x/log/slog

import (
	"context"

	"github.com/goplus/ixgo/internal/interp"
	_ "github.com/goplus/ixgo/pkg/log"
	"github.com/goplus/ixgo/reg"
	q "github.com/goplus/ixgo/x/log/slog"
)

const hostPath = "github.com/goplus/ixgo/x/log/slog"

func init() {
	registerLoggingCalls()
}

// registerLoggingCalls keeps the reflected API signatures and supplies caller
// information through ixgo's external call bindings.
func registerLoggingCalls() {
	reg.RegisterExternal("log/slog.Debug", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, q.Default(), nil, q.LevelDebug, msg, args...)
	})
	registerLoggerMethod("Debug", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelDebug, msg, args...)
	})
	reg.RegisterExternal("log/slog.DebugContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, q.Default(), ctx, q.LevelDebug, msg, args...)
	})
	registerLoggerMethod("DebugContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelDebug, msg, args...)
	})
	reg.RegisterExternal("log/slog.Info", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, q.Default(), nil, q.LevelInfo, msg, args...)
	})
	registerLoggerMethod("Info", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelInfo, msg, args...)
	})
	reg.RegisterExternal("log/slog.InfoContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, q.Default(), ctx, q.LevelInfo, msg, args...)
	})
	registerLoggerMethod("InfoContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelInfo, msg, args...)
	})
	reg.RegisterExternal("log/slog.Warn", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, q.Default(), nil, q.LevelWarn, msg, args...)
	})
	registerLoggerMethod("Warn", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelWarn, msg, args...)
	})
	reg.RegisterExternal("log/slog.WarnContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, q.Default(), ctx, q.LevelWarn, msg, args...)
	})
	registerLoggerMethod("WarnContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelWarn, msg, args...)
	})
	reg.RegisterExternal("log/slog.Error", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, q.Default(), nil, q.LevelError, msg, args...)
	})
	registerLoggerMethod("Error", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelError, msg, args...)
	})
	reg.RegisterExternal("log/slog.ErrorContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, q.Default(), ctx, q.LevelError, msg, args...)
	})
	registerLoggerMethod("ErrorContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelError, msg, args...)
	})
	reg.RegisterExternal("log/slog.Log", func(fr *interp.Frame, ctx context.Context, level q.Level, msg string, args ...any) {
		logAt(fr, q.Default(), ctx, level, msg, args...)
	})
	registerLoggerMethod("Log", func(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, args ...any) {
		logAt(fr, l, ctx, level, msg, args...)
	})
	reg.RegisterExternal("log/slog.LogAttrs", func(fr *interp.Frame, ctx context.Context, level q.Level, msg string, attrs ...q.Attr) {
		logAttrsAt(fr, q.Default(), ctx, level, msg, attrs...)
	})
	registerLoggerMethod("LogAttrs", func(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, attrs ...q.Attr) {
		logAttrsAt(fr, l, ctx, level, msg, attrs...)
	})
}

func registerLoggerMethod(name string, fn any) {
	reg.RegisterExternal("(*log/slog.Logger)."+name, fn)
	// Interface dispatch looks up method overrides by the reflected receiver path.
	reg.RegisterExternal("(*"+hostPath+".Logger)."+name, fn)
}

func logAt(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, args ...any) {
	pc, source := caller(fr)
	q.LogAt(l, ctx, level, msg, pc, source, args...)
}

func logAttrsAt(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, attrs ...q.Attr) {
	pc, source := caller(fr)
	q.LogAttrsAt(l, ctx, level, msg, pc, source, attrs...)
}

func caller(fr *interp.Frame) (uintptr, q.Source) {
	for ; fr != nil && fr.Valid(); fr = fr.Caller {
		pos := fr.Function.PositionForPC(fr.PC - 1)
		if pos.IsValid() {
			return fr.RuntimePC(), q.Source{Function: fr.Function.Metadata.RuntimeName, File: pos.Filename, Line: pos.Line}
		}
	}
	return 0, q.Source{}
}
