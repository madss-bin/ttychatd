package log

import (
	"log/slog"
	"os"
)

var Default *slog.Logger

func Init(jsonFormat bool) {
	var h slog.Handler
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	if jsonFormat {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	Default = slog.New(h)
	slog.SetDefault(Default)
}

func Info(msg string, args ...any)  { Default.Info(msg, args...) }
func Warn(msg string, args ...any)  { Default.Warn(msg, args...) }
func Error(msg string, args ...any) { Default.Error(msg, args...) }
func Debug(msg string, args ...any) { Default.Debug(msg, args...) }
