package logger

import (
	"io"
	"log/slog"
)

// New returns the application's logger. In production it writes JSON at info
// level, which CloudWatch can search and count by field. Elsewhere it writes
// text at debug level, which is easier to read in a terminal.
func New(w io.Writer, production bool) *slog.Logger {
	if production {
		return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelDebug}))
}
