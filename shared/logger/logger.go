package logger

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
)

const (
	KeyAddress    = "address"
	KeyDurationMS = "duration_ms"
	KeyError      = "error"
	KeyFile       = "file"
	KeyFunction   = "function"
	KeyLine       = "line"
	KeyOperation  = "operation"
	KeyResult     = "result"
	KeyService    = "service"
	KeySource     = "source"
	KeySpanID     = "span_id"
	KeyTraceID    = "trace_id"
)

type frameHandler struct {
	next slog.Handler
}

func (handler frameHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return handler.next.Enabled(ctx, level)
}

func (handler frameHandler) Handle(ctx context.Context, record slog.Record) error {
	if record.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		record = record.Clone()
		record.AddAttrs(slog.Group(
			KeySource,
			slog.String(KeyFunction, frame.Function),
			slog.String(KeyFile, filepath.Base(frame.File)),
			slog.Int(KeyLine, frame.Line),
		))
	}
	return handler.next.Handle(ctx, record)
}

func (handler frameHandler) WithAttrs(attributes []slog.Attr) slog.Handler {
	return frameHandler{next: handler.next.WithAttrs(attributes)}
}

func (handler frameHandler) WithGroup(name string) slog.Handler {
	return frameHandler{next: handler.next.WithGroup(name)}
}

func New(writer io.Writer, service string) *slog.Logger {
	handler := frameHandler{next: slog.NewJSONHandler(writer, nil)}
	return slog.New(handler).With(slog.String(KeyService, service))
}
