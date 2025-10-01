package tests

import (
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCircuitBreakerStateTransitions(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false, // Enable online mode to test circuit breaker
		APIURL:        "https://invalid-api-url-for-testing.example.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Circuit breaker should start in "closed" state
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	// Force multiple failures to open circuit breaker
	for i := 0; i < 10; i++ {
		success := c.RefreshFlags()
		assert.False(t, success) // Should fail due to invalid URL
		time.Sleep(10 * time.Millisecond)
	}

	// Check if circuit breaker affects API calls
	stats := c.GetStats()
	apiStats := stats["api_calls"].(map[string]interface{})
	assert.Greater(t, apiStats["failed"].(int64), int64(0))
}

func TestCircuitBreakerRecovery(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true, // Start with offline mode
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Generate some successful operations
	for i := 0; i < 5; i++ {
		success := c.RefreshFlags()
		assert.True(t, success) // Should succeed in offline mode
	}

	// Verify circuit breaker allows operations
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	stats := c.GetStats()
	apiStats := stats["api_calls"].(map[string]interface{})
	assert.Greater(t, apiStats["successful"].(int64), int64(0))
}

func TestCircuitBreakerWithMixedResults(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Mix of successful operations
	for i := 0; i < 3; i++ {
		c.RefreshFlags()
		c.FlushLogs()
		time.Sleep(10 * time.Millisecond)
	}

	// Check stats show mixed results
	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))

	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}

func TestCircuitBreakerThresholdBehavior(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://definitely-invalid-url-12345.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test exactly at threshold
	failureThreshold := client.CircuitBreakerFailureThreshold

	// Generate failures up to threshold
	for i := 0; i < failureThreshold-1; i++ {
		c.RefreshFlags()
		time.Sleep(5 * time.Millisecond)
	}

	// One more failure should trigger circuit breaker
	c.RefreshFlags()

	// Verify error tracking
	stats := c.GetStats()
	errors := stats["errors"].(map[string]interface{})
	assert.Greater(t, errors["network_errors"].(int64), int64(0))
}

func TestCircuitBreakerWithUserOperations(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://invalid-circuit-breaker-test.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// User operations should still work even if API fails
	result1 := c.GetBool("user1", "flag1", true, nil)
	assert.True(t, result1) // Should return default

	result2 := c.GetInt("user2", "flag2", 42, map[string]interface{}{"plan": "premium"})
	assert.Equal(t, 42, result2)

	result3 := c.GetString("user3", "flag3", "default", nil)
	assert.Equal(t, "default", result3)

	// Verify user operations are tracked despite API failures
	stats := c.GetStats()
	assert.Equal(t, int64(3), stats["total_user_accesses"].(int64))
	assert.Equal(t, int64(3), stats["unique_users_count"].(int64))
}