package gateway

import (
	"context"
	"log"
	"log/slog"
	"os"
	"strings"
)

// 结构化日志封装：基于标准库 log/slog，零外部依赖。
//
// 级别由环境变量 LOG_LEVEL 控制（debug/info/warn/error，默认 info）。
// 输出走 slog 默认 handler（文本格式，带 time= level= 前缀），
// 便于 grep 与后续接入日志采集；不改变任何业务行为。

var (
	// logger 全局结构化日志器。
	logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
)

// InitLogger 按 LOG_LEVEL 初始化日志级别。应在进程启动时调用一次。
func InitLogger() {
	lvl := slog.LevelInfo
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL"))) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	case "", "info":
		lvl = slog.LevelInfo
	}
	logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl}))
	// 旧包 log 也接到同一输出，避免历史代码日志丢失
	log.SetOutput(os.Stderr)
}

// SetLogLevel 运行时改级别（测试用）。
func SetLogLevel(lvl slog.Level) {
	logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl}))
}

// logDebug / logInfo / logWarn / logError 保持旧 log.Printf 的调用习惯（msg + 可变参数），
// 同时允许追加结构化键值对。
func logDebug(msg string, args ...any) { logger.Debug(msg, args...) }
func logInfo(msg string, args ...any)  { logger.Info(msg, args...) }
func logWarn(msg string, args ...any)  { logger.Warn(msg, args...) }
func logError(msg string, args ...any) { logger.Error(msg, args...) }

// logAt 带 context 的日志（预留请求级字段注入）。
func logAt(ctx context.Context, msg string, args ...any) {
	logger.Log(ctx, slog.LevelInfo, msg, args...)
}
