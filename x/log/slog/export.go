package slog

import (
	"github.com/goplus/ixgo/x/log/slog/internal"
	"github.com/goplus/ixgo/x/log/slog/internal/buffer"
)

// InternalIgnorePC exposes the slog internal source-location switch to ixgo's package registration.
var InternalIgnorePC = &internal.IgnorePC

// Buffer is the slog internal buffer type used by the host registration.
type Buffer = buffer.Buffer

// NewBuffer creates a slog internal buffer.
func NewBuffer() *Buffer { return buffer.New() }
