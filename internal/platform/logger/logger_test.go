package logger

import (
	"context"
	"log/slog"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		level   string
		enabled slog.Level
		ignored slog.Level
	}{
		{"DEBUG", slog.LevelDebug, slog.LevelDebug - 1},
		{"info", slog.LevelInfo, slog.LevelDebug},
		{"WARN", slog.LevelWarn, slog.LevelInfo},
		{"ERROR", slog.LevelError, slog.LevelWarn},
		{"invalid", slog.LevelInfo, slog.LevelDebug},
		{"", slog.LevelInfo, slog.LevelDebug},
	}

	for _, tt := range tests {
		log := New(tt.level)
		if !log.Enabled(context.Background(), tt.enabled) {
			t.Errorf("%q: expected %s to be enabled", tt.level, tt.enabled)
		}
		if log.Enabled(context.Background(), tt.ignored) {
			t.Errorf("%q: expected %s to be ignored", tt.level, tt.ignored)
		}
	}
}
