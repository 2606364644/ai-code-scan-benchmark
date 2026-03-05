package util

import (
	"fmt"
	"log"
	"time"
)

const (
	levelInfo  = "INFO"
	levelWarn  = "WARN"
	levelError = "ERROR"
	levelAudit = "AUDIT"
)

func logf(level, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("[%s] %s %s", level, time.Now().Format("2006-01-02 15:04:05"), msg)
}

func LogInfo(format string, args ...interface{}) {
	logf(levelInfo, format, args...)
}

func LogWarn(format string, args ...interface{}) {
	logf(levelWarn, format, args...)
}

func LogError(format string, args ...interface{}) {
	logf(levelError, format, args...)
}

func LogAudit(userID int64, action, resource string, statusCode int) {
	log.Printf("[%s] %s userID=%d action=%s resource=%s status=%d",
		levelAudit, time.Now().Format("2006-01-02 15:04:05"), userID, action, resource, statusCode)
}
