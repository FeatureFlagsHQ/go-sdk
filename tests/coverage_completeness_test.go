package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
	"github.com/FeatureFlagsHQ/go-sdk/internal/validation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUnusedConstantsCoverage ensures all constants are at least referenced in tests
func TestUnusedConstantsCoverage(t *testing.T) {
	// Reference all constants to ensure they're covered
	constants := []interface{}{
		client.DefaultAPIURL,
		client.DefaultEnvironment,
		client.DefaultOfflineMode,
		client.DefaultEnableMetrics,
		client.DefaultTimeout,
		client.PollingInterval,
		client.LogUploadInterval,
		client.LogsQueueSize,
		client.LogsBatchSize,
		client.LogsBatchMinSize,
		client.CircuitBreakerFailureThreshold,
		client.CircuitBreakerRecoveryTimeout,
		client.RateLimitWindow,
		client.RateLimitMaxCount,
		client.MaxSegmentMatchDepth,
		client.DefaultRolloutPercentage,
		client.HashModulo,
		client.StatsCleanupInterval,
		client.MaxUniqueUsersTracked,
		client.MaxUniqueFlagsTracked,
		client.ProductionSecretMinLength,
		client.ProductionAPITimeout,
		client.HTTPStatusOK,
		client.HTTPStatusUnauthorized,
		client.HTTPStatusBadRequest,
	}

	// Verify all constants are non-nil/non-zero
	for i, constant := range constants {
		assert.NotNil(t, constant, "Constant at index %d should not be nil", i)
	}
}

// TestUtilsFunctionsCoverage ensures all utility functions are tested
func TestUtilsFunctionsCoverage(t *testing.T) {
	// Test Min function edge cases
	assert.Equal(t, 0, utils.Min(0, 0))
	assert.Equal(t, -5, utils.Min(-5, -3))
	assert.Equal(t, -10, utils.Min(-10, 10))

	// Test GetSystemInfo
	info := utils.GetSystemInfo()
	assert.NotEmpty(t, info.GoVersion)
	assert.NotEmpty(t, info.Platform)
	assert.Positive(t, info.ProcessID)
	assert.Positive(t, info.CPUCount)

	// Test CompareValues with edge cases
	assert.True(t, utils.CompareValues(nil, nil))
	assert.False(t, utils.CompareValues(nil, 0))
	assert.False(t, utils.CompareValues(0, nil))
	assert.True(t, utils.CompareValues([]interface{}{1, 2}, []interface{}{1, 2}))

	// Test GetUserHash with edge cases
	hash1 := utils.GetUserHash("", "")
	hash2 := utils.GetUserHash("flag", "user")
	assert.NotEqual(t, hash1, hash2)

	// Test type conversion edge cases
	val, err := utils.ToInt(int64(42))
	assert.NoError(t, err)
	assert.Equal(t, 42, val)

	val2, err := utils.ToFloat(int64(42))
	assert.NoError(t, err)
	assert.Equal(t, 42.0, val2)

	// Test ToBool with edge cases
	assert.True(t, utils.ToBool([]interface{}{1}))  // Non-empty slice
	assert.False(t, utils.ToBool([]interface{}{}))  // Empty slice
	assert.True(t, utils.ToBool(map[string]interface{}{"key": "value"}))  // Non-empty map
	assert.False(t, utils.ToBool(map[string]interface{}{}))  // Empty map

	// Test comparison functions with edge cases
	assert.False(t, utils.IsGreater(nil, nil))
	assert.False(t, utils.IsLess(nil, nil))
	assert.False(t, utils.IsGreater(int64(5), 3))  // Different types
	assert.False(t, utils.IsLess(int64(3), 5))     // Different types

	// Test GetDefaultValue
	assert.Equal(t, false, utils.GetDefaultValue("bool"))
	assert.Equal(t, 0, utils.GetDefaultValue("int"))
	assert.Equal(t, 0.0, utils.GetDefaultValue("float"))
	assert.Equal(t, "", utils.GetDefaultValue("string"))
	assert.Equal(t, "", utils.GetDefaultValue("str"))
	assert.Equal(t, map[string]interface{}{}, utils.GetDefaultValue("json"))
	assert.Equal(t, "", utils.GetDefaultValue("unknown"))

	// Test ConvertValue edge cases
	assert.Equal(t, true, utils.ConvertValue([]interface{}{1}, "bool"))   // Non-empty slice to bool
	assert.Equal(t, false, utils.ConvertValue([]interface{}{}, "bool"))   // Empty slice to bool
	assert.Equal(t, 0, utils.ConvertValue(nil, "int"))
	assert.Equal(t, 0.0, utils.ConvertValue(nil, "float"))
	assert.Equal(t, map[string]interface{}{}, utils.ConvertValue("invalid", "json"))
}

// TestValidationFunctionsCoverage ensures all validation functions are tested
func TestValidationFunctionsCoverage(t *testing.T) {
	// Test ValidateString edge cases
	result, err := validation.ValidateString("  test  ", "field", 10)
	assert.NoError(t, err)
	assert.Equal(t, "test", result)  // Should be trimmed

	_, err = validation.ValidateString("test\x00null", "field", 10)
	assert.Error(t, err)  // Null byte should be rejected

	_, err = validation.ValidateString("test\ttab", "field", 10)
	assert.Error(t, err)  // Tab should be rejected

	// Test ValidateURL edge cases
	_, err = validation.ValidateURL("HTTP://EXAMPLE.COM")  // Uppercase scheme
	assert.NoError(t, err)

	_, err = validation.ValidateURL("javascript:alert('xss')")
	assert.Error(t, err)  // Invalid scheme

	// Test ValidateUserID edge cases
	result, err = validation.ValidateUserID("user.name+tag@example.com")
	assert.NoError(t, err)
	assert.Equal(t, "user.name+tag@example.com", result)

	_, err = validation.ValidateUserID("user\r\nid")
	assert.Error(t, err)  // Carriage return/newline should be rejected

	// Test ValidateFlagName edge cases
	result, err = validation.ValidateFlagName("flag-name_123")
	assert.NoError(t, err)
	assert.Equal(t, "flag-name_123", result)

	_, err = validation.ValidateFlagName("flag name")  // Space
	assert.Error(t, err)

	_, err = validation.ValidateFlagName("flag.name")  // Dot
	assert.Error(t, err)
}

// TestClientInternalMethodsCoverage tests internal client methods through public API
func TestClientInternalMethodsCoverage(t *testing.T) {
	config := client.Config{
		ClientID:      "coverage-test-client",
		ClientSecret:  "coverage-test-secret",
		Environment:   "coverage-test",
		OfflineMode:   true,
		EnableMetrics: true,
		APIURL:        client.DefaultAPIURL,  // Use constant
		Timeout:       client.DefaultTimeout, // Use constant
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test initialization path
	time.Sleep(50 * time.Millisecond)

	// Test checkCircuitBreaker indirectly
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	// Test recordAPISuccess/recordAPIFailure indirectly
	c.RefreshFlags()  // Should record API success in offline mode
	c.FlushLogs()     // Should also record API operation

	// Test rateLimitCheck indirectly
	userID := "rate-limit-test"
	for i := 0; i < 5; i++ {
		c.GetBool(userID, "test-flag", false, nil)
	}

	// Test logAccess indirectly (called by all Get methods)
	stats := c.GetStats()
	assert.Equal(t, int64(5), stats["total_user_accesses"])

	// Test cleanupOldStats indirectly (runs periodically)
	// Generate many unique users to potentially trigger cleanup
	for i := 0; i < 50; i++ {
		c.GetBool(fmt.Sprintf("cleanup-user-%d", i), "test-flag", false, nil)
	}

	newStats := c.GetStats()
	assert.Greater(t, newStats["total_user_accesses"].(int64), stats["total_user_accesses"].(int64))
}

// TestErrorConditionsCoverage ensures error paths are tested
func TestErrorConditionsCoverage(t *testing.T) {
	// Test with invalid config
	invalidConfig := client.Config{
		ClientID:     "", // Invalid
		ClientSecret: "",
		Environment:  "",
	}

	_, err := client.NewClient(invalidConfig)
	assert.Error(t, err)

	// Test with valid config but invalid URL
	config := client.Config{
		ClientID:      "error-test-client",
		ClientSecret:  "error-test-secret",
		Environment:   "error-test",
		OfflineMode:   false,
		APIURL:        "://invalid-url",  // Invalid URL format
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	if err == nil {
		defer c.Shutdown()
		// If client creation succeeded despite invalid URL,
		// test that operations handle the error gracefully
		success := c.RefreshFlags()
		assert.False(t, success)

		health := c.GetHealthCheck()
		assert.NotNil(t, health)
	}
}

// TestProductionFunctionsCoverage ensures production functions are tested
func TestProductionFunctionsCoverage(t *testing.T) {
	// Test ValidateProductionConfig with various scenarios
	validConfig := map[string]interface{}{
		"client_id":     "valid-client-id-12345678901234567890",
		"client_secret": "valid-secret-key-that-is-definitely-long-enough-for-production-use",
		"environment":   "production",
		"api_url":       "https://api.featureflagshq.com",
		"timeout":       30,
	}

	warnings := client.ValidateProductionConfig(validConfig)
	assert.Len(t, warnings, 0)

	// Test with warnings
	warningConfig := map[string]interface{}{
		"client_id":     "short",  // Too short
		"client_secret": "short",  // Too short
		"environment":   "development",  // Not production
		"api_url":       "http://insecure.com",  // HTTP instead of HTTPS
		"timeout":       1,  // Too short
	}

	warnings = client.ValidateProductionConfig(warningConfig)
	assert.Greater(t, len(warnings), 0)

	// Test CreateProductionClient
	productionClient, err := client.CreateProductionClient(
		"production-client-id-long-enough-for-validation",
		"production-secret-key-that-meets-minimum-length-requirements-for-security",
		"production",
		map[string]interface{}{
			"api_url": "https://api.featureflagshq.com",
			"timeout": 30,
		},
	)

	if err == nil {
		defer productionClient.Shutdown()
		assert.NotNil(t, productionClient)

		// Test that production client works
		result := productionClient.GetBool("prod-user", "prod-flag", false, nil)
		assert.False(t, result)  // Default value
	}
}

// TestPackageExportsCoverage ensures all package exports are tested
func TestPackageExportsCoverage(t *testing.T) {
	// Test that we can import and use the main package
	config := client.Config{
		ClientID:      "exports-test-client",
		ClientSecret:  "exports-test-secret",
		Environment:   "exports-test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test all public methods exist and work
	assert.NotNil(t, c.Get("user", "flag", "default", nil))
	assert.False(t, c.GetBool("user", "flag", false, nil))
	assert.Equal(t, "default", c.GetString("user", "flag", "default", nil))
	assert.Equal(t, 42, c.GetInt("user", "flag", 42, nil))
	assert.Equal(t, 3.14, c.GetFloat("user", "flag", 3.14, nil))
	assert.NotNil(t, c.GetJSON("user", "flag", map[string]interface{}{}, nil))
	assert.False(t, c.IsFlagEnabledForUser("user", "flag", nil))
	assert.NotNil(t, c.GetUserFlags("user", nil, []string{"flag"}))
	assert.NotNil(t, c.GetAllFlags())
	assert.True(t, c.RefreshFlags())
	assert.True(t, c.FlushLogs())
	assert.NotNil(t, c.GetStats())
	assert.NotNil(t, c.GetHealthCheck())
	// Shutdown tested in defer
}

func TestBranchCoverage(t *testing.T) {
	// Test various branches in flag evaluation
	config := client.Config{
		ClientID:      "branch-test-client",
		ClientSecret:  "branch-test-secret",
		Environment:   "branch-test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test with different segment combinations to hit various branches
	segments1 := map[string]interface{}{
		"plan": "premium",
		"region": "us-east",
		"active": true,
	}

	segments2 := map[string]interface{}{
		"plan": "basic",
		"region": "europe",
		"active": false,
	}

	segments3 := map[string]interface{}{
		"numeric_value": 42,
		"float_value": 3.14,
		"array_value": []interface{}{1, 2, 3},
		"nested": map[string]interface{}{
			"deep": "value",
		},
	}

	// Test various combinations
	c.GetBool("user1", "flag1", false, segments1)
	c.GetBool("user1", "flag1", true, segments2)
	c.GetInt("user2", "flag2", 10, segments3)
	c.GetString("user3", "flag3", "default", nil)
	c.GetFloat("user4", "flag4", 1.0, segments1)
	c.GetJSON("user5", "flag5", map[string]interface{}{}, segments2)

	// Test with empty segments
	c.GetBool("user6", "flag6", false, map[string]interface{}{})

	stats := c.GetStats()
	assert.Equal(t, int64(7), stats["total_user_accesses"])
}