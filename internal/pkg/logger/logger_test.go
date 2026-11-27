package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

// capture swaps the root logger for one writing to a buffer, set up as Init
// would for level.
func capture(t *testing.T, level string) *bytes.Buffer {
	t.Helper()
	old := root
	t.Cleanup(func() { root = old })

	Init(level)
	var buf bytes.Buffer
	lvl := slog.LevelInfo
	if level == "debug" {
		lvl = slog.LevelDebug
	}
	root = slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level:       lvl,
		AddSource:   lvl == slog.LevelDebug,
		ReplaceAttr: shortSource,
	}))
	return &buf
}

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not json: %q", l)
		}
		out = append(out, m)
	}
	return out
}

func TestSourceIsTheCallerAtDebug(t *testing.T) {
	buf := capture(t, "debug")

	ctx := WithTraceID(context.Background(), "t-1")
	DebugCtx(ctx, "a")
	Info("b")
	WarnCtx(ctx, "c")
	Error("d")

	for _, l := range lines(t, buf) {
		src, _ := l["source"].(string)
		// The caller is this test file, never logger.go.
		if !strings.HasPrefix(src, "internal/pkg/logger/logger_test.go:") {
			t.Fatalf("%s: source = %q, want this test file relative to the project root", l["msg"], src)
		}
	}
}

func TestNoSourceAboveDebug(t *testing.T) {
	buf := capture(t, "info")

	Info("a")
	DebugCtx(context.Background(), "hidden")

	got := lines(t, buf)
	if len(got) != 1 {
		t.Fatalf("got %d lines, want 1: debug must be filtered at info", len(got))
	}
	if _, ok := got[0]["source"]; ok {
		t.Fatalf("source present at info: %v", got[0])
	}
}

func TestTraceIDStillLogged(t *testing.T) {
	buf := capture(t, "debug")

	InfoCtx(WithTraceID(context.Background(), "abc"), "x", "k", "v")

	l := lines(t, buf)[0]
	if l["trace_id"] != "abc" || l["k"] != "v" || l["msg"] != "x" {
		t.Fatalf("line = %v", l)
	}
}
