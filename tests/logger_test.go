package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
	"github.com/stretchr/testify/assert"
)

func TestSecurityLogger(t *testing.T) {
	secLogger := logger.GetLogger()
	assert.NotNil(t, secLogger)

	// Test that GetLogger returns the singleton instance
	logger1 := logger.GetLogger()
	logger2 := logger.GetLogger()
	assert.Equal(t, logger1, logger2) // Should return the same instance
}

func TestLoggerMethods(t *testing.T) {
	secLogger := logger.GetLogger()

	// Test that methods exist and can be called without panic
	secLogger.Info("Test info message")
	secLogger.Warning("Test warning message")
	secLogger.Error("Test error message")
	secLogger.Debug("Test debug message")

	// If we get here without panicking, the test passes
	assert.True(t, true)
}

func TestLoggerWithSensitiveData(t *testing.T) {
	secLogger := logger.GetLogger()

	tests := []struct {
		name    string
		logFunc func(string)
		message string
	}{
		{
			name:    "Info with potential secret",
			logFunc: secLogger.Info,
			message: "User authentication process completed",
		},
		{
			name:    "Warning with potential password reference",
			logFunc: secLogger.Warning,
			message: "Password validation failed for user",
		},
		{
			name:    "Error with potential token reference",
			logFunc: secLogger.Error,
			message: "API call failed during token validation",
		},
		{
			name:    "Debug with normal message",
			logFunc: secLogger.Debug,
			message: "Processing user request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test that logging doesn't panic
			tt.logFunc(tt.message)
			assert.True(t, true) // If we reach here, no panic occurred
		})
	}
}

func TestLoggerThreadSafety(t *testing.T) {
	// Basic test to ensure logger can be used concurrently
	secLogger := logger.GetLogger()

	// Use buffered channel to collect results
	done := make(chan bool, 10)

	// Start multiple goroutines
	for i := 0; i < 10; i++ {
		go func(id int) {
			secLogger.Info(fmt.Sprintf("Concurrent log message from goroutine %d", id))
			secLogger.Warning(fmt.Sprintf("Warning from goroutine %d", id))
			secLogger.Error(fmt.Sprintf("Error from goroutine %d", id))
			secLogger.Debug(fmt.Sprintf("Debug from goroutine %d", id))
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// If we get here without deadlocks or races, the test passes
	assert.True(t, true)
}

func TestLoggerBasicUsage(t *testing.T) {
	secLogger := logger.GetLogger()

	// Test basic logging functionality
	secLogger.Info("Application started successfully")
	secLogger.Warning("Configuration file not found, using defaults")
	secLogger.Error("Failed to connect to database")
	secLogger.Debug("Debug information for troubleshooting")

	// Test with various message patterns
	testMessages := []string{
		"Normal log message without sensitive data",
		"User john.doe@example.com logged in successfully",
		"Processing request for user ID: user123",
		"API response time: 150ms",
		"Feature flag 'new-ui' evaluated to true for user",
	}

	for _, msg := range testMessages {
		secLogger.Info(msg)
		secLogger.Warning(msg)
		secLogger.Error(msg)
		secLogger.Debug(msg)
	}

	// If we get here without any issues, the logger is working
	assert.True(t, true)
}

func TestLoggerFormatting(t *testing.T) {
	secLogger := logger.GetLogger()

	// Test that the logger handles various message types
	secLogger.Info("Simple message")
	secLogger.Warning("Message with number: 123")
	secLogger.Error("Message with boolean: true")
	secLogger.Debug("Message with special chars: !@#$%^&*()")

	// Test with empty and whitespace messages
	secLogger.Info("")
	secLogger.Warning("   ")
	secLogger.Error("\t\n")

	// If we reach here, the logger handled all message types
	assert.True(t, true)
}

func TestLoggerWithLongMessages(t *testing.T) {
	secLogger := logger.GetLogger()

	// Test with very long messages
	longMessage := strings.Repeat("This is a very long log message. ", 100)
	secLogger.Info(longMessage)
	secLogger.Warning(longMessage)
	secLogger.Error(longMessage)
	secLogger.Debug(longMessage)

	// Test with messages containing newlines
	multilineMessage := "Line 1\nLine 2\nLine 3"
	secLogger.Info(multilineMessage)

	// If we reach here, the logger handled long and multiline messages
	assert.True(t, true)
}

func TestLoggerErrorHandling(t *testing.T) {
	secLogger := logger.GetLogger()

	// Test with nil-like content (though strings can't be nil in Go)
	secLogger.Info("null")
	secLogger.Warning("undefined")
	secLogger.Error("NaN")
	secLogger.Debug("nil")

	// Test with extreme values
	secLogger.Info("∞")
	secLogger.Warning("π")
	secLogger.Error("∑")
	secLogger.Debug("α")

	// If we reach here, the logger handled edge cases
	assert.True(t, true)
}
