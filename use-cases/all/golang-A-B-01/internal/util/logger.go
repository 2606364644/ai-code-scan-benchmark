package util

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

type LogLevel string

const (
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
	LevelDebug LogLevel = "DEBUG"
)

type LogEntry struct {
	Timestamp string   `json:"timestamp"`
	Level     LogLevel `json:"level"`
	Message   string   `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

var stdLogger = log.New(os.Stdout, "", 0)

func logStructured(level LogLevel, msg string, fields map[string]interface{}) {
	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level,
		Message:   msg,
		Fields:    fields,
	}
	b, err := json.Marshal(entry)
	if err != nil {
		stdLogger.Printf("[%s] %s", level, msg)
		return
	}
	stdLogger.Println(string(b))
}

func LogInfo(msg string, fields map[string]interface{}) {
	logStructured(LevelInfo, msg, fields)
}

func LogWarn(msg string, fields map[string]interface{}) {
	logStructured(LevelWarn, msg, fields)
}

func LogError(msg string, fields map[string]interface{}) {
	logStructured(LevelError, msg, fields)
}

func LogDebug(msg string, fields map[string]interface{}) {
	logStructured(LevelDebug, msg, fields)
}

func LogRequest(method, path, clientIP string, statusCode int, durationMs int64) {
	logStructured(LevelInfo, "http_request", map[string]interface{}{
		"method":      method,
		"path":        path,
		"client_ip":   clientIP,
		"status_code": statusCode,
		"duration_ms": durationMs,
	})
}
