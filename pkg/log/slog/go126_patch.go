//go:build go1.26
// +build go1.26

package slog

import (
	"context"

	"github.com/goplus/ixgo/internal/interp"
	logintegration "github.com/goplus/ixgo/pkg/log"
	sloginternal "github.com/goplus/ixgo/pkg/log/slog/internal"
	_ "github.com/goplus/ixgo/pkg/log/slog/internal/goexperiment"
	"github.com/goplus/ixgo/reg"
	xlog "github.com/goplus/ixgo/x/log"
	q "github.com/goplus/ixgo/x/log/slog"
)

func init() {
	registerLoggingCalls()
}

// registerLoggingCalls keeps the reflected API signatures and supplies caller
// information through ixgo's external call bindings.
func registerLoggingCalls() {
	reg.RegisterExternal("log/slog.Default", func(fr *interp.Frame) *q.Logger { return defaults(fr).Default() })
	reg.RegisterExternal("log/slog.SetDefault", func(fr *interp.Frame, l *q.Logger) { defaults(fr).SetDefault(l) })
	reg.RegisterExternal("log/slog.SetLogLoggerLevel", func(fr *interp.Frame, l q.Level) q.Level { return defaults(fr).SetLogLoggerLevel(l) })
	reg.RegisterExternal("log/slog.With", func(fr *interp.Frame, args ...any) *q.Logger { return defaults(fr).Default().With(args...) })
	reg.RegisterExternal("log/slog.NewLogLogger", func(fr *interp.Frame, h q.Handler, level q.Level) *xlog.Logger {
		return defaults(fr).NewLogLogger(h, level)
	})
	reg.RegisterExternal("log/slog.Debug", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), nil, q.LevelDebug, msg, args...)
	})
	registerLoggerMethod("Debug", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelDebug, msg, args...)
	})
	reg.RegisterExternal("log/slog.DebugContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), ctx, q.LevelDebug, msg, args...)
	})
	registerLoggerMethod("DebugContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelDebug, msg, args...)
	})
	reg.RegisterExternal("log/slog.Info", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), nil, q.LevelInfo, msg, args...)
	})
	registerLoggerMethod("Info", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelInfo, msg, args...)
	})
	reg.RegisterExternal("log/slog.InfoContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), ctx, q.LevelInfo, msg, args...)
	})
	registerLoggerMethod("InfoContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelInfo, msg, args...)
	})
	reg.RegisterExternal("log/slog.Warn", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), nil, q.LevelWarn, msg, args...)
	})
	registerLoggerMethod("Warn", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelWarn, msg, args...)
	})
	reg.RegisterExternal("log/slog.WarnContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), ctx, q.LevelWarn, msg, args...)
	})
	registerLoggerMethod("WarnContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelWarn, msg, args...)
	})
	reg.RegisterExternal("log/slog.Error", func(fr *interp.Frame, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), nil, q.LevelError, msg, args...)
	})
	registerLoggerMethod("Error", func(fr *interp.Frame, l *q.Logger, msg string, args ...any) {
		logAt(fr, l, nil, q.LevelError, msg, args...)
	})
	reg.RegisterExternal("log/slog.ErrorContext", func(fr *interp.Frame, ctx context.Context, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), ctx, q.LevelError, msg, args...)
	})
	registerLoggerMethod("ErrorContext", func(fr *interp.Frame, l *q.Logger, ctx context.Context, msg string, args ...any) {
		logAt(fr, l, ctx, q.LevelError, msg, args...)
	})
	reg.RegisterExternal("log/slog.Log", func(fr *interp.Frame, ctx context.Context, level q.Level, msg string, args ...any) {
		logAt(fr, defaults(fr).Default(), ctx, level, msg, args...)
	})
	registerLoggerMethod("Log", func(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, args ...any) {
		logAt(fr, l, ctx, level, msg, args...)
	})
	reg.RegisterExternal("log/slog.LogAttrs", func(fr *interp.Frame, ctx context.Context, level q.Level, msg string, attrs ...q.Attr) {
		logAttrsAt(fr, defaults(fr).Default(), ctx, level, msg, attrs...)
	})
	registerLoggerMethod("LogAttrs", func(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, attrs ...q.Attr) {
		logAttrsAt(fr, l, ctx, level, msg, attrs...)
	})
}

func registerLoggerMethod(name string, fn any) {
	reg.RegisterExternal("(*log/slog.Logger)."+name, fn)
	reg.RegisterExternal("(*github.com/goplus/ixgo/x/log/slog.Logger)."+name, fn)
}

func logAt(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, args ...any) {
	q.LogAt(l, ctx, level, msg, func() (uintptr, q.Source) { return caller(fr) }, args...)
}

func logAttrsAt(fr *interp.Frame, l *q.Logger, ctx context.Context, level q.Level, msg string, attrs ...q.Attr) {
	q.LogAttrsAt(l, ctx, level, msg, func() (uintptr, q.Source) { return caller(fr) }, attrs...)
}

type defaultsKey struct{}

func defaults(fr *interp.Frame) *q.Defaults {
	i := fr.Function.Interp
	return i.LocalState(defaultsKey{}, func() any {
		ignorePC := sloginternal.IgnorePCAddr(i)
		return q.NewDefaults(logintegration.DefaultLogger(i), func() bool { return *ignorePC })
	}).(*q.Defaults)
}

func caller(fr *interp.Frame) (uintptr, q.Source) {
	if !fr.Valid() || *sloginternal.IgnorePCAddr(fr.Function.Interp) {
		return 0, q.Source{}
	}
	for ; fr.Valid(); fr = fr.Caller {
		if fr.Function.IsCallerWrapper() {
			continue
		}
		pos := fr.Function.PositionForPC(fr.PC - 1)
		if pos.IsValid() {
			return fr.RuntimePC(), q.Source{Function: fr.Function.RuntimeName(), File: pos.Filename, Line: pos.Line}
		}
	}
	return 0, q.Source{}
}
