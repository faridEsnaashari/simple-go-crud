package logx

import (
	"log/slog"
	"os"
)

func InitLogger() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
}

func Info(evt string, args ...any) {
	slog.Info(evt, args...)
}

func InfoString(evt string, msg string) {
	slog.Info(evt, "message", msg)
}

func Error(evt string, args ...any) {
	slog.Error(evt, args...)
}

func ErrorString(evt string, msg string) {
	slog.Error(evt, "message", msg)
}
