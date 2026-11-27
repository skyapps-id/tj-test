package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type ctxKey string

const traceIDKey ctxKey = "trace_id"

var root *slog.Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

// projectRoot is trimmed from source paths so they read
// internal/usecase/geofence/detect.go:13 on any machine or container.
var projectRoot = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	// file is <root>/internal/pkg/logger/logger.go
	return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(file)))) + string(filepath.Separator)
}()

// Init sets the level. At debug, every log line also carries "source": the
// file and line that called the logger.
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
	root = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:       lvl,
		AddSource:   lvl == slog.LevelDebug,
		ReplaceAttr: shortSource,
	}))
}

// shortSource writes the source as "path/from/root.go:line".
func shortSource(_ []string, a slog.Attr) slog.Attr {
	if a.Key != slog.SourceKey {
		return a
	}
	src, ok := a.Value.Any().(*slog.Source)
	if !ok {
		return a
	}
	file := strings.TrimPrefix(src.File, projectRoot)
	return slog.String(slog.SourceKey, fmt.Sprintf("%s:%d", file, src.Line))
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

// log records the caller of the exported function, not this package: skip
// runtime.Callers, log, and the exported wrapper.
func log(ctx context.Context, level slog.Level, msg string, args []any) {
	if !root.Enabled(ctx, level) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.Add(args...)
	_ = root.Handler().Handle(ctx, r)
}

func Debug(msg string, args ...any) {
	log(context.Background(), slog.LevelDebug, msg, args)
}

func DebugCtx(ctx context.Context, msg string, args ...any) {
	log(ctx, slog.LevelDebug, msg, appendTraceID(ctx, args))
}

func Info(msg string, args ...any) {
	log(context.Background(), slog.LevelInfo, msg, args)
}

func InfoCtx(ctx context.Context, msg string, args ...any) {
	log(ctx, slog.LevelInfo, msg, appendTraceID(ctx, args))
}

func Warn(msg string, args ...any) {
	log(context.Background(), slog.LevelWarn, msg, args)
}

func WarnCtx(ctx context.Context, msg string, args ...any) {
	log(ctx, slog.LevelWarn, msg, appendTraceID(ctx, args))
}

func Error(msg string, args ...any) {
	log(context.Background(), slog.LevelError, msg, args)
}

func ErrorCtx(ctx context.Context, msg string, args ...any) {
	log(ctx, slog.LevelError, msg, appendTraceID(ctx, args))
}
