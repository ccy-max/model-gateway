package gateway

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"
)

// TestLogLevelWarnSuppressesInfo LOG_LEVEL=warn 时 info 不应输出。
func TestLogLevelWarnSuppressesInfo(t *testing.T) {
	var buf bytes.Buffer
	orig := logger
	defer func() { logger = orig }()

	logger = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn}))
	logInfo("这条不该出现", "k", "v")
	logWarn("这条应该出现", "k", "v")

	out := buf.String()
	if strings.Contains(out, "这条不该出现") {
		t.Fatalf("warn 级别下 info 不应输出，实际:\n%s", out)
	}
	if !strings.Contains(out, "这条应该出现") {
		t.Fatalf("warn 应输出，实际:\n%s", out)
	}
	if !strings.Contains(out, "level=WARN") {
		t.Fatalf("应带 level=WARN，实际:\n%s", out)
	}
}

// TestLogLevelErrorOnly error 级别只留 error。
func TestLogLevelErrorOnly(t *testing.T) {
	var buf bytes.Buffer
	orig := logger
	defer func() { logger = orig }()
	logger = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError}))

	logInfo("i")
	logWarn("w")
	logError("e")
	out := buf.String()
	if strings.Contains(out, "level=INFO") || strings.Contains(out, "level=WARN") {
		t.Fatalf("error 级别不应输出 info/warn，实际:\n%s", out)
	}
	if !strings.Contains(out, "level=ERROR") {
		t.Fatalf("应输出 error，实际:\n%s", out)
	}
}

// TestInitLoggerFromEnv 环境变量应被正确解析。
func TestInitLoggerFromEnv(t *testing.T) {
	orig := logger
	defer func() { logger = orig }()
	for _, tc := range []struct{ env string }{{"debug"}, {"DEBUG"}, {"warn"}, {"error"}, {""}} {
		os.Setenv("LOG_LEVEL", tc.env)
		InitLogger() // 不应 panic
		if logger == nil {
			t.Fatalf("LOG_LEVEL=%q 时 logger 不应为 nil", tc.env)
		}
	}
	os.Unsetenv("LOG_LEVEL")
}

// TestStructuredFieldsRendered 结构化字段应以 key=value 形式出现。
func TestStructuredFieldsRendered(t *testing.T) {
	var buf bytes.Buffer
	orig := logger
	defer func() { logger = orig }()
	logger = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	logInfo("[chat] 完成", "req_id", "r123", "model", "m1", "duration_ms", int64(42), "attempts", 2)
	out := buf.String()
	for _, want := range []string{"req_id=r123", "model=m1", "duration_ms=42", "attempts=2"} {
		if !strings.Contains(out, want) {
			t.Fatalf("应含 %s，实际:\n%s", want, out)
		}
	}
}
