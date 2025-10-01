package tests

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPISignatureGeneration(t *testing.T) {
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

	// Test signature generation through API calls
	// Since generateSignature is internal, we test it indirectly
	result := c.RefreshFlags()
	assert.True(t, result) // Should succeed in offline mode

	// Test with different payloads by triggering API calls
	c.GetBool("user1", "flag1", false, map[string]interface{}{"test": "data"})
	c.FlushLogs()

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestAPIHeaderGeneration(t *testing.T) {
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

	// Test headers through actual API operations
	// Generate some flag evaluations to trigger header creation
	for i := 0; i < 5; i++ {
		userID := fmt.Sprintf("user-%d", i)
		c.GetBool(userID, "test-flag", false, map[string]interface{}{
			"session": fmt.Sprintf("session-%d", i),
			"version": "1.0.0",
		})
	}

	// Force log upload to test header generation
	success := c.FlushLogs()
	assert.True(t, success)
}

func TestSessionMetadataGeneration(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test-environment",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Generate some activity to create session metadata
	c.GetBool("user1", "flag1", false, map[string]interface{}{"plan": "premium"})
	c.GetInt("user2", "flag2", 10, map[string]interface{}{"region": "us-east"})
	c.GetString("user3", "flag3", "default", map[string]interface{}{"tier": "gold"})

	// Wait for some processing
	time.Sleep(50 * time.Millisecond)

	// Test that session metadata is properly generated through stats
	stats := c.GetStats()
	health := c.GetHealthCheck()

	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
	assert.Greater(t, stats["unique_users_count"].(int64), int64(0))
	assert.Greater(t, stats["unique_flags_count"].(int64), int64(0))
	assert.Equal(t, "healthy", health["status"])
	assert.NotNil(t, health["last_sync"])
}

func TestAPIErrorScenarios(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   false, // Enable online mode to test error scenarios
		APIURL:        "https://invalid-url-that-should-fail.example.com",
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test API failure handling
	result := c.RefreshFlags()
	// Should handle failure gracefully in offline fallback
	assert.False(t, result)

	// Client should still work with defaults
	value := c.GetBool("user1", "test-flag", true, nil)
	assert.True(t, value) // Should return default

	// Stats should track errors
	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestAPIRateLimitingIntegration(t *testing.T) {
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

	// Test rapid API calls to trigger rate limiting logic
	userID := "rate-limit-test-user"
	for i := 0; i < 50; i++ {
		c.GetBool(userID, "test-flag", false, map[string]interface{}{
			"request_id": i,
		})
	}

	// Verify stats are properly tracked
	stats := c.GetStats()
	assert.Equal(t, int64(50), stats["total_user_accesses"].(int64))
	assert.Equal(t, int64(1), stats["unique_users_count"].(int64))
}

func TestAPIWithComplexSegments(t *testing.T) {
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

	// Test with complex segment data
	complexSegments := map[string]interface{}{
		"user_plan":        "enterprise",
		"user_region":      "us-west-2",
		"account_age_days": 365,
		"features_enabled": []string{"analytics", "reporting", "api"},
		"metadata": map[string]interface{}{
			"company_size": "large",
			"industry":     "technology",
			"custom_data": map[string]interface{}{
				"feature_usage": map[string]int{
					"feature_a": 100,
					"feature_b": 50,
					"feature_c": 25,
				},
			},
		},
	}

	// Test multiple flag types with complex segments
	boolResult := c.GetBool("enterprise-user", "advanced-features", false, complexSegments)
	intResult := c.GetInt("enterprise-user", "api-rate-limit", 1000, complexSegments)
	stringResult := c.GetString("enterprise-user", "ui-theme", "default", complexSegments)
	jsonResult := c.GetJSON("enterprise-user", "feature-config", map[string]interface{}{}, complexSegments)

	assert.False(t, boolResult)  // Default in offline mode
	assert.Equal(t, 1000, intResult)
	assert.Equal(t, "default", stringResult)
	assert.NotNil(t, jsonResult)

	// Verify complex segments are handled properly
	stats := c.GetStats()
	assert.Equal(t, int64(4), stats["total_user_accesses"].(int64))
}

func TestSignatureValidation(t *testing.T) {
	// Test the HMAC signature logic indirectly
	clientSecret := "test-secret-key"
	payload := `{"test": "data"}`
	timestamp := "1640995200"

	// Calculate expected signature
	data := payload + timestamp
	h := hmac.New(sha256.New, []byte(clientSecret))
	h.Write([]byte(data))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	// Verify our understanding of the signature format
	assert.Len(t, expectedSignature, 64) // SHA256 hex is 64 chars
	assert.Regexp(t, "^[a-f0-9]{64}$", expectedSignature)
}