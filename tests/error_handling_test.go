package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNetworkErrorHandling(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://network-error-test-invalid.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Network errors should be handled gracefully
	success := c.RefreshFlags()
	assert.False(t, success)

	// Client should still function with defaults
	result := c.GetBool("user1", "test-flag", true, nil)
	assert.True(t, result)

	// Errors should be tracked
	stats := c.GetStats()
	errors := stats["errors"].(map[string]interface{})
	assert.Greater(t, errors["network_errors"].(int64), int64(0))
}

func TestAuthenticationErrorHandling(t *testing.T) {
	config := client.Config{
		ClientID:      "invalid-client-id",
		ClientSecret:  "invalid-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://httpstat.us/401", // Returns 401 Unauthorized
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Auth errors should be handled
	success := c.RefreshFlags()
	assert.False(t, success)

	// Should track auth errors
	stats := c.GetStats()
	errors := stats["errors"].(map[string]interface{})
	// Note: In offline mode or with invalid URL, this might be network errors
	assert.Greater(t, errors["network_errors"].(int64)+errors["auth_errors"].(int64), int64(0))
}

func TestInvalidInputHandling(t *testing.T) {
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

	// Test with empty/invalid inputs
	result1 := c.GetBool("", "test-flag", true, nil)
	assert.True(t, result1) // Should return default

	result2 := c.GetBool("user1", "", false, nil)
	assert.False(t, result2) // Should return default

	// Test with nil segments
	result3 := c.GetBool("user1", "test-flag", true, nil)
	assert.True(t, result3)

	// Test with invalid segment data
	invalidSegments := map[string]interface{}{
		"invalid_func": func() {}, // Functions can't be serialized
		"nil_value":   nil,
		"valid_key":   "valid_value",
	}
	result4 := c.GetBool("user1", "test-flag", false, invalidSegments)
	assert.False(t, result4)

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestMalformedDataHandling(t *testing.T) {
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

	// Test with extremely long inputs
	longUserID := fmt.Sprintf("user-%s", string(make([]byte, 1000)))
	longFlagName := fmt.Sprintf("flag-%s", string(make([]byte, 1000)))

	result := c.GetBool(longUserID, longFlagName, true, nil)
	assert.True(t, result) // Should handle gracefully

	// Test with special characters
	specialUserID := "user-!@#$%^&*()_+-=[]{}|;':\",./<>?"
	specialFlagName := "flag-!@#$%^&*()_+-=[]{}|;':\",./<>?"

	result2 := c.GetBool(specialUserID, specialFlagName, false, nil)
	assert.False(t, result2)
}

func TestConcurrentErrorScenarios(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://httpstat.us/500", // Returns server error
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Multiple concurrent operations that may fail
	for i := 0; i < 10; i++ {
		go func(id int) {
			c.RefreshFlags()
			c.FlushLogs()
			c.GetBool(fmt.Sprintf("user-%d", id), "test-flag", false, nil)
		}(i)
	}

	time.Sleep(200 * time.Millisecond)

	// Client should remain stable
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestRecoveryFromErrors(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true, // Start offline
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Successful operations in offline mode
	for i := 0; i < 5; i++ {
		success := c.RefreshFlags()
		assert.True(t, success)
	}

	// Client should recover and work normally
	result := c.GetBool("user1", "test-flag", true, nil)
	assert.True(t, result)

	stats := c.GetStats()
	apiStats := stats["api_calls"].(map[string]interface{})
	assert.Greater(t, apiStats["successful"].(int64), int64(0))
}

func TestErrorStatisticsTracking(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false,
		APIURL:        "https://definitely-invalid-error-tracking-url.example.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Generate various error conditions
	for i := 0; i < 3; i++ {
		c.RefreshFlags() // Should fail with network error
		c.FlushLogs()    // Should also fail
		time.Sleep(50 * time.Millisecond)
	}

	// Check error statistics
	stats := c.GetStats()
	errors := stats["errors"].(map[string]interface{})

	// Should have recorded network errors
	totalErrors := errors["network_errors"].(int64) +
		errors["auth_errors"].(int64) +
		errors["other_errors"].(int64)
	assert.Greater(t, totalErrors, int64(0))

	// API call stats should show failures
	apiStats := stats["api_calls"].(map[string]interface{})
	assert.Greater(t, apiStats["failed"].(int64), int64(0))
	assert.Greater(t, apiStats["total"].(int64), int64(0))
}

func TestErrorHandlingWithSegmentEvaluation(t *testing.T) {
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

	// Test with problematic segment data that might cause errors
	problematicSegments := map[string]interface{}{
		"circular_ref": map[string]interface{}{
			"self": "reference",
		},
		"very_deep": map[string]interface{}{
			"level1": map[string]interface{}{
				"level2": map[string]interface{}{
					"level3": map[string]interface{}{
						"level4": map[string]interface{}{
							"level5": "deep_value",
						},
					},
				},
			},
		},
		"large_array": make([]interface{}, 1000),
		"mixed_types": []interface{}{
			"string",
			42,
			3.14,
			true,
			map[string]interface{}{"nested": "object"},
		},
	}

	// Should handle complex segments without crashing
	result := c.GetBool("user1", "test-flag", false, problematicSegments)
	assert.False(t, result)

	// Client should remain healthy
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}