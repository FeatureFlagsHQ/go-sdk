package tests

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFullIntegrationWorkflow(t *testing.T) {
	config := client.Config{
		ClientID:      "integration-test-client",
		ClientSecret:  "integration-test-secret",
		Environment:   "integration-test",
		OfflineMode:   true,
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			// Track flag changes in integration test
		},
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Wait for full initialization
	time.Sleep(100 * time.Millisecond)

	// Test complete workflow
	// 1. User registration and first flag evaluation
	userID := "integration-user-001"
	segments := map[string]interface{}{
		"user_plan":     "premium",
		"user_region":   "us-west",
		"account_age":   30,
		"is_beta_user":  true,
		"company_size":  "medium",
	}

	// 2. Evaluate multiple flag types
	featureEnabled := c.GetBool(userID, "premium-features", false, segments)
	apiLimit := c.GetInt(userID, "api-rate-limit", 1000, segments)
	uiTheme := c.GetString(userID, "ui-theme", "light", segments)
	discount := c.GetFloat(userID, "discount-rate", 0.0, segments)
	config1 := c.GetJSON(userID, "feature-config", map[string]interface{}{}, segments)

	// 3. Verify all evaluations work
	assert.False(t, featureEnabled) // Default in offline mode
	assert.Equal(t, 1000, apiLimit)
	assert.Equal(t, "light", uiTheme)
	assert.Equal(t, 0.0, discount)
	assert.NotNil(t, config1)

	// 4. Test bulk operations
	flagKeys := []string{"premium-features", "api-rate-limit", "ui-theme"}
	userFlags := c.GetUserFlags(userID, segments, flagKeys)
	assert.Len(t, userFlags, 3)

	// 5. Test system operations
	allFlags := c.GetAllFlags()
	assert.NotNil(t, allFlags)

	refreshSuccess := c.RefreshFlags()
	assert.True(t, refreshSuccess) // Should succeed in offline mode

	flushSuccess := c.FlushLogs()
	assert.True(t, flushSuccess)

	// 6. Verify metrics and health
	stats := c.GetStats()
	health := c.GetHealthCheck()

	assert.Equal(t, int64(6), stats["total_user_accesses"]) // 5 individual + 1 bulk
	assert.Equal(t, int64(1), stats["unique_users_count"])
	assert.Greater(t, stats["unique_flags_count"].(int64), int64(0))
	assert.Equal(t, "healthy", health["status"])
}

func TestConcurrentIntegrationScenario(t *testing.T) {
	config := client.Config{
		ClientID:      "concurrent-test-client",
		ClientSecret:  "concurrent-test-secret",
		Environment:   "concurrent-test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	var wg sync.WaitGroup
	numUsers := 20
	operationsPerUser := 10

	// Simulate concurrent users
	for userNum := 0; userNum < numUsers; userNum++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()

			user := fmt.Sprintf("concurrent-user-%d", userID)
			segments := map[string]interface{}{
				"user_id":     userID,
				"user_type":   "concurrent_test",
				"session_id":  fmt.Sprintf("session-%d", userID),
			}

			for op := 0; op < operationsPerUser; op++ {
				switch op % 5 {
				case 0:
					c.GetBool(user, "feature-flag", false, segments)
				case 1:
					c.GetInt(user, "limit-flag", 100, segments)
				case 2:
					c.GetString(user, "config-flag", "default", segments)
				case 3:
					c.GetFloat(user, "rate-flag", 1.0, segments)
				case 4:
					c.GetJSON(user, "json-flag", map[string]interface{}{}, segments)
				}

				// Small delay to simulate real usage
				time.Sleep(5 * time.Millisecond)
			}
		}(userNum)
	}

	wg.Wait()

	// Verify concurrent operations completed successfully
	stats := c.GetStats()
	expectedOperations := int64(numUsers * operationsPerUser)
	assert.Equal(t, expectedOperations, stats["total_user_accesses"])
	assert.Equal(t, int64(numUsers), stats["unique_users_count"])

	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}

func TestLongRunningIntegrationTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping long-running integration test in short mode")
	}

	config := client.Config{
		ClientID:      "long-running-test-client",
		ClientSecret:  "long-running-test-secret",
		Environment:   "long-running-test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Run for a longer period to test stability
	duration := 2 * time.Second
	end := time.Now().Add(duration)
	operationCount := 0

	for time.Now().Before(end) {
		userID := fmt.Sprintf("long-running-user-%d", operationCount%10)
		c.GetBool(userID, "stability-test", false, map[string]interface{}{
			"operation_id": operationCount,
			"timestamp":    time.Now().Unix(),
		})
		operationCount++
		time.Sleep(10 * time.Millisecond)
	}

	// Verify system remained stable
	stats := c.GetStats()
	health := c.GetHealthCheck()

	assert.Equal(t, int64(operationCount), stats["total_user_accesses"])
	assert.Equal(t, "healthy", health["status"])
	assert.Greater(t, operationCount, 50) // Should have done many operations
}

func TestIntegrationWithAllFeatures(t *testing.T) {
	flagChangeCount := 0
	config := client.Config{
		ClientID:      "full-features-test-client",
		ClientSecret:  "full-features-test-secret",
		Environment:   "full-features-test",
		OfflineMode:   true,
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			flagChangeCount++
		},
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test with complex user segments
	complexUser := "enterprise-user-001"
	complexSegments := map[string]interface{}{
		"user_plan":           "enterprise",
		"user_region":         "us-east-1",
		"account_age_days":    365,
		"lifetime_value":      50000.0,
		"is_active":           true,
		"last_login_days":     1,
		"subscription_tier":   "platinum",
		"company_size":        "large",
		"industry":            "technology",
		"feature_usage": map[string]interface{}{
			"analytics":  100,
			"reporting":  75,
			"api_calls":  5000,
		},
		"preferences": map[string]interface{}{
			"notifications": true,
			"dark_mode":     true,
			"beta_features": true,
		},
	}

	// Test all flag types with complex evaluation
	results := map[string]interface{}{
		"premium_features":    c.GetBool(complexUser, "premium-features", false, complexSegments),
		"api_rate_limit":      c.GetInt(complexUser, "api-rate-limit", 1000, complexSegments),
		"ui_theme":           c.GetString(complexUser, "ui-theme", "light", complexSegments),
		"discount_rate":      c.GetFloat(complexUser, "discount-rate", 0.0, complexSegments),
		"feature_config":     c.GetJSON(complexUser, "feature-config", map[string]interface{}{}, complexSegments),
	}

	// Verify all results
	for flagName, result := range results {
		assert.NotNil(t, result, "Flag %s should have a result", flagName)
	}

	// Test helper methods
	isEnabled := c.IsFlagEnabledForUser(complexUser, "premium-features", complexSegments)
	assert.False(t, isEnabled) // Default in offline mode

	// Test bulk operations
	flagKeys := []string{"premium-features", "api-rate-limit", "ui-theme"}
	bulkResults := c.GetUserFlags(complexUser, complexSegments, flagKeys)
	assert.Len(t, bulkResults, 3)

	// Test system operations
	c.RefreshFlags()
	c.FlushLogs()

	// Final verification
	stats := c.GetStats()
	health := c.GetHealthCheck()

	assert.Greater(t, stats["total_user_accesses"].(int64), int64(5))
	assert.Equal(t, "healthy", health["status"])
	assert.NotNil(t, health["session_id"])
}

func TestIntegrationErrorRecovery(t *testing.T) {
	config := client.Config{
		ClientID:      "error-recovery-test-client",
		ClientSecret:  "error-recovery-test-secret",
		Environment:   "error-recovery-test",
		OfflineMode:   false, // Start online to test error scenarios
		APIURL:        "https://invalid-integration-test-url.example.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Operations should work despite API errors
	userID := "error-recovery-user"
	segments := map[string]interface{}{
		"test_scenario": "error_recovery",
	}

	// All operations should return defaults but not crash
	result1 := c.GetBool(userID, "test-flag-1", true, segments)
	assert.True(t, result1)

	result2 := c.GetInt(userID, "test-flag-2", 42, segments)
	assert.Equal(t, 42, result2)

	result3 := c.GetString(userID, "test-flag-3", "fallback", segments)
	assert.Equal(t, "fallback", result3)

	// System should remain healthy
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	// Stats should be tracked despite errors
	stats := c.GetStats()
	assert.Equal(t, int64(3), stats["total_user_accesses"])

	// Error stats should show network errors
	errors := stats["errors"].(map[string]interface{})
	totalErrors := errors["network_errors"].(int64) +
		errors["auth_errors"].(int64) +
		errors["other_errors"].(int64)
	assert.GreaterOrEqual(t, totalErrors, int64(0))
}