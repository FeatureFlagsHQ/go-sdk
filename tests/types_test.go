package tests

import (
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestSystemInfoType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// SystemInfo should be accessible through client operations
	stats := c.GetStats()
	assert.NotNil(t, stats)

	health := c.GetHealthCheck()
	assert.NotNil(t, health)
}

func TestEvaluationTimesType(t *testing.T) {
	// Test EvaluationTimes structure through client operations
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Generate some evaluations to populate timing data
	for i := 0; i < 10; i++ {
		c.GetBool("user1", "test-flag", false, nil)
		c.GetInt("user2", "test-flag-int", 42, nil)
		c.GetString("user3", "test-flag-string", "default", nil)
	}

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))

	// Evaluation times should be tracked
	evaluationTimes := stats["evaluation_times"].(map[string]interface{})
	assert.NotNil(t, evaluationTimes)
	assert.IsType(t, float64(0), evaluationTimes["total_ms"])
	assert.IsType(t, int64(0), evaluationTimes["count"])
}

func TestStatsType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Generate activity to populate stats
	c.GetBool("user1", "flag1", false, nil)
	c.GetBool("user2", "flag2", false, nil)
	c.GetBool("user1", "flag1", false, nil) // Repeat user and flag

	stats := c.GetStats()

	// Verify Stats type fields
	assert.IsType(t, int64(0), stats["total_user_accesses"])
	assert.IsType(t, int64(0), stats["unique_users_count"])
	assert.IsType(t, int64(0), stats["unique_flags_count"])
	assert.IsType(t, int64(0), stats["segment_matches"])
	assert.IsType(t, int64(0), stats["rollout_evaluations"])

	// API call stats
	apiStats := stats["api_calls"].(map[string]interface{})
	assert.IsType(t, int64(0), apiStats["successful"])
	assert.IsType(t, int64(0), apiStats["failed"])
	assert.IsType(t, int64(0), apiStats["total"])

	// Error stats
	errors := stats["errors"].(map[string]interface{})
	assert.IsType(t, int64(0), errors["network_errors"])
	assert.IsType(t, int64(0), errors["auth_errors"])
	assert.IsType(t, int64(0), errors["other_errors"])

	// Evaluation times
	evalTimes := stats["evaluation_times"].(map[string]interface{})
	assert.IsType(t, float64(0), evalTimes["total_ms"])
	assert.IsType(t, int64(0), evalTimes["count"])
	assert.IsType(t, float64(0), evalTimes["min_ms"])
	assert.IsType(t, float64(0), evalTimes["max_ms"])
}

func TestAPICallStatsType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Generate API calls
	c.RefreshFlags()
	c.FlushLogs()

	stats := c.GetStats()
	apiStats := stats["api_calls"].(map[string]interface{})

	// APICallStats fields
	assert.Contains(t, apiStats, "successful")
	assert.Contains(t, apiStats, "failed")
	assert.Contains(t, apiStats, "total")

	assert.IsType(t, int64(0), apiStats["successful"])
	assert.IsType(t, int64(0), apiStats["failed"])
	assert.IsType(t, int64(0), apiStats["total"])
}

func TestErrorStatsType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://invalid-url-for-error-stats.example.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Generate errors
	c.RefreshFlags() // Should fail with network error

	stats := c.GetStats()
	errors := stats["errors"].(map[string]interface{})

	// ErrorStats fields
	assert.Contains(t, errors, "network_errors")
	assert.Contains(t, errors, "auth_errors")
	assert.Contains(t, errors, "other_errors")

	assert.IsType(t, int64(0), errors["network_errors"])
	assert.IsType(t, int64(0), errors["auth_errors"])
	assert.IsType(t, int64(0), errors["other_errors"])
}

func TestCircuitBreakerType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Circuit breaker is internal, test through health check
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}

func TestRateLimitType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Rate limiting is internal, test through multiple requests
	userID := "rate-limit-test"
	for i := 0; i < 5; i++ {
		c.GetBool(userID, "test-flag", false, nil)
	}

	stats := c.GetStats()
	assert.Equal(t, int64(5), stats["total_user_accesses"])
}

func TestEvaluationContextType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// EvaluationContext is used internally during flag evaluation
	// Test through flag operations with segments
	segments := map[string]interface{}{
		"plan":   "premium",
		"region": "us-east",
		"active": true,
	}

	result := c.GetBool("user1", "test-flag", false, segments)
	assert.False(t, result) // Default in offline mode

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestLogEntryType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// LogEntry is created internally for each evaluation
	c.GetBool("user1", "test-flag", false, map[string]interface{}{
		"metadata": "test",
	})

	// Force log flush to process log entries
	success := c.FlushLogs()
	assert.True(t, success)

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestSessionMetadataType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test-environment",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// SessionMetadata is generated during log upload
	c.GetBool("user1", "test-flag", false, nil)
	c.FlushLogs()

	// Verify through health check
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
	assert.NotNil(t, health["session_id"])
}

func TestFlagType(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Flag type is used internally
	flags := c.GetAllFlags()
	assert.NotNil(t, flags)
	assert.IsType(t, map[string]client.Flag{}, flags)

	// In offline mode, should have empty flags
	assert.Len(t, flags, 0)
}

func TestTypeCompatibility(t *testing.T) {
	// Test that all types are compatible and work together
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Test all types working together
	c.GetBool("user1", "flag1", false, map[string]interface{}{"type": "bool"})
	c.GetInt("user2", "flag2", 42, map[string]interface{}{"type": "int"})
	c.GetString("user3", "flag3", "test", map[string]interface{}{"type": "string"})
	c.GetFloat("user4", "flag4", 3.14, map[string]interface{}{"type": "float"})
	c.GetJSON("user5", "flag5", map[string]interface{}{}, map[string]interface{}{"type": "json"})

	time.Sleep(50 * time.Millisecond)

	stats := c.GetStats()
	health := c.GetHealthCheck()
	flags := c.GetAllFlags()

	assert.NotNil(t, stats)
	assert.NotNil(t, health)
	assert.NotNil(t, flags)

	assert.Equal(t, int64(5), stats["total_user_accesses"])
	assert.Equal(t, int64(5), stats["unique_users_count"])
	assert.Equal(t, int64(5), stats["unique_flags_count"])
}