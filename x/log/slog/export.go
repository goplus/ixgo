package slog

import (
	"sync/atomic"

	"github.com/goplus/ixgo/x/log"
	"github.com/goplus/ixgo/x/log/slog/internal/buffer"
)

// Defaults owns the default slog logger and its standard log bridge.
type Defaults struct {
	logger   atomic.Pointer[Logger]
	legacy   *log.Logger
	level    LevelVar
	ignorePC func() bool
}

func NewDefaults(legacy *log.Logger, ignorePC func() bool) *Defaults {
	d := &Defaults{legacy: legacy, ignorePC: ignorePC}
	d.logger.Store(New(&defaultHandler{ch: &commonHandler{}, logger: legacy, level: &d.level}))
	return d
}

func (d *Defaults) Default() *Logger { return d.logger.Load() }

func (d *Defaults) SetDefault(l *Logger) {
	d.logger.Store(l)
	setLogBridge(d.legacy, l, &d.level, d.ignorePC)
}

func (d *Defaults) SetLogLoggerLevel(level Level) Level {
	old := d.level.Level()
	d.level.Set(level)
	return old
}

// NewLogLogger creates a bridge that uses the same source switch as d.
func (d *Defaults) NewLogLogger(h Handler, level Level) *log.Logger {
	return log.New(&handlerWriter{h: h, level: level, capturePC: true, ignorePC: d.ignorePC}, "", 0)
}

// Buffer is the slog internal buffer type used by the host registration.
type Buffer = buffer.Buffer

// NewBuffer creates a slog internal buffer.
func NewBuffer() *Buffer { return buffer.New() }
