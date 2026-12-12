package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

func New(service string) *slog.Logger {
	return NewWithWriter(service, os.Stdout)
}

func NewWithWriter(service string, output io.Writer) *slog.Logger {
	if output == nil {
		output = io.Discard
	}
	service = strings.TrimSpace(service)
	if service == "" {
		service = "unknown"
	}
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})).With("service", service)
}
