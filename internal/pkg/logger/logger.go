package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

type ctxKey string

const traceIDKey ctxKey = "trace_id"

var root *slog.Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

func Init(level string) {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	root = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	if traceID == "" {
		return ctx
	}
	return context.WithValue(ctx, traceIDKey, traceID)
}

func TraceID(ctx context.Context) string {
	if v, ok := ctx.Value(traceIDKey).(string); ok {
		return v
	}
	return ""
}

func appendTraceID(ctx context.Context, args []any) []any {
	if id := TraceID(ctx); id != "" {
		return append(args, "trace_id", id)
	}
	return args
}

func Debug(msg string, args ...any) {
	root.Debug(msg, args...)
}

func DebugCtx(ctx context.Context, msg string, args ...any) {
	root.Debug(msg, appendTraceID(ctx, args)...)
}

func Info(msg string, args ...any) {
	root.Info(msg, args...)
}

func InfoCtx(ctx context.Context, msg string, args ...any) {
	root.Info(msg, appendTraceID(ctx, args)...)
}

func Warn(msg string, args ...any) {
	root.Warn(msg, args...)
}

func WarnCtx(ctx context.Context, msg string, args ...any) {
	root.Warn(msg, appendTraceID(ctx, args)...)
}

func Error(msg string, args ...any) {
	root.Error(msg, args...)
}

func ErrorCtx(ctx context.Context, msg string, args ...any) {
	root.Error(msg, appendTraceID(ctx, args)...)
}
