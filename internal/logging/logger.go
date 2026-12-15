// Package logging configures the default slog logger of the service.
package logging

import (
	"log/slog"
	"os"
	"strings"
)

// Setup configures the default logger: JSON lines on stdout, durations in seconds.
// DEBUG=true enables the debug level. Call it after the environment files are loaded.
func Setup() {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo, ReplaceAttr: durationAsSeconds}
	if strings.EqualFold(os.Getenv("DEBUG"), "true") {
		opts.Level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, opts)))
}

// durationAsSeconds writes durations as seconds in JSON instead of nanoseconds.
func durationAsSeconds(_ []string, a slog.Attr) slog.Attr {
	if a.Value.Kind() == slog.KindDuration {
		return slog.Float64(a.Key, a.Value.Duration().Seconds())
	}
	return a
}

// Fatal logs msg at error level and exits with status 1.
func Fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}
