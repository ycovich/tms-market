package logger

import (
	"io"
	"log/slog"
)

func New(writer io.Writer, service string) *slog.Logger {
	return slog.New(slog.NewJSONHandler(writer, nil)).With("service", service)
}
