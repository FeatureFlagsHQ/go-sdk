package logger

import (
	"log"
	"os"
	"regexp"
)

const (
	EnableLogging = false
)

var (
	sensitivePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)secret["']?\s*[:=]\s*["']?([^"'\s]+)`),
		regexp.MustCompile(`(?i)signature["']?\s*[:=]\s*["']?([^"'\s]+)`),
	}
	logger *SecurityLogger
)

type SecurityLogger struct {
	enabled bool
	logger  *log.Logger
}

func init() {
	logger = newSecurityLogger()
}

func newSecurityLogger() *SecurityLogger {
	if !EnableLogging {
		return &SecurityLogger{enabled: false}
	}
	return &SecurityLogger{
		enabled: true,
		logger:  log.New(os.Stdout, "[FeatureFlagsHQ] ", log.LstdFlags),
	}
}

func (l *SecurityLogger) filterMessage(msg string) string {
	if !l.enabled {
		return msg
	}
	for _, pattern := range sensitivePatterns {
		msg = pattern.ReplaceAllString(msg, "$1[REDACTED]")
	}
	return msg
}

func (l *SecurityLogger) Info(msg string) {
	if l.enabled {
		l.logger.Println("INFO:", l.filterMessage(msg))
	}
}

func (l *SecurityLogger) Warning(msg string) {
	if l.enabled {
		l.logger.Println("WARNING:", l.filterMessage(msg))
	}
}

func (l *SecurityLogger) Error(msg string) {
	if l.enabled {
		l.logger.Println("ERROR:", l.filterMessage(msg))
	}
}

func (l *SecurityLogger) Debug(msg string) {
	if l.enabled {
		l.logger.Println("DEBUG:", l.filterMessage(msg))
	}
}

// GetLogger returns the global logger instance
func GetLogger() *SecurityLogger {
	return logger
}
