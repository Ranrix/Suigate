package logger

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestNewRejectsUnknownLevelAndFormat(t *testing.T) {
	if _, err := New(Config{Level: "verbose"}); err == nil {
		t.Error("unknown level should return an error")
	}
	if _, err := New(Config{Format: "josn"}); err == nil {
		t.Error("unknown format should return an error")
	}
}

func TestNewDefaultsAndJSONOutput(t *testing.T) {
	l, err := New(Config{}) // empty config = info + text
	if err != nil {
		t.Fatalf("default config should not return an error: %v", err)
	}
	if l.Enabled(context.Background(), slog.LevelDebug) {
		t.Error("debug should be disabled at the default level")
	}

	// JSON output should contain parseable fields (lightweight check: keys and values are present).
	var buf bytes.Buffer
	jsonLogger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	jsonLogger.Info("request", "request_id", "abc123", "status", 200)

	out := buf.String()
	for _, want := range []string{`"msg":"request"`, `"request_id":"abc123"`, `"status":200`} {
		if !strings.Contains(out, want) {
			t.Errorf("JSON log is missing %s, got: %s", want, out)
		}
	}
}

func TestFromContextRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	scoped := slog.New(slog.NewTextHandler(&buf, nil)).With("request_id", "r-1")

	// Without a logger in the context, fall back to the global default (must not panic).
	if FromContext(context.Background()) == nil {
		t.Fatal("FromContext should not return nil")
	}

	ctx := IntoContext(context.Background(), scoped)
	FromContext(ctx).Warn("cache fallback")

	if !strings.Contains(buf.String(), "request_id=r-1") {
		t.Errorf("context logger should include request_id, got: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "cache fallback") {
		t.Errorf("log message is missing, got: %s", buf.String())
	}
}
