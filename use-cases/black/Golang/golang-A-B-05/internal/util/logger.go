package util

import (
	"fmt"
	"log"
	"time"
)

type LogLevel string

const (
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
)

func logf(level LogLevel, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("[%s] %s %s", level, time.Now().Format("2006-01-02 15:04:05"), msg)
}

func LogInfo(format string, args ...interface{}) {
	logf(LevelInfo, format, args...)
}

func LogWarn(format string, args ...interface{}) {
	logf(LevelWarn, format, args...)
}

func LogError(format string, args ...interface{}) {
	logf(LevelError, format, args...)
}

func LogRequest(method, path, ip string, status int, latencyMs int64) {
	LogInfo("method=%s path=%s ip=%s status=%d latency=%dms", method, path, ip, status, latencyMs)
}
