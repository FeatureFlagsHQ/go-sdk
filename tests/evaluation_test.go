package tests

import (
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestEvaluateFlag_InactiveFlag(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Test inactive flag behavior through public API
	result := c.Get("user-123", "non-existent-flag", "default", nil)
	assert.Equal(t, "default", result)
}

func TestSegmentEvaluation(t *testing.T) {
	// Test segment evaluation through the public API
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Test with segments
	segments := map[string]interface{}{
		"age":    25,
		"region": "US",
		"tier":   "premium",
	}

	// Since we're in offline mode, this will return the default value
	result := c.Get("user-123", "segment-flag", "default", segments)
	assert.Equal(t, "default", result)
}

func TestRolloutEvaluation(t *testing.T) {
	// Test rollout evaluation behavior
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Test consistent hashing for rollouts
	user1Result1 := c.Get("user-123", "rollout-flag", "default", nil)
	user1Result2 := c.Get("user-123", "rollout-flag", "default", nil)
	assert.Equal(t, user1Result1, user1Result2, "Same user should get consistent results")

	// Different users should potentially get different results (but in offline mode, all get default)
	user2Result := c.Get("user-456", "rollout-flag", "default", nil)
	assert.Equal(t, "default", user2Result)
}

func TestFlagValueTypes(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Test different value type methods
	tests := []struct {
		name     string
		method   string
		userID   string
		flagName string
		expected interface{}
	}{
		{"bool method", "GetBool", "user-123", "bool-flag", false},
		{"string method", "GetString", "user-123", "string-flag", ""},
		{"int method", "GetInt", "user-123", "int-flag", 0},
		{"float method", "GetFloat", "user-123", "float-flag", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result interface{}
			switch tt.method {
			case "GetBool":
				result = c.GetBool(tt.userID, tt.flagName, false, nil)
			case "GetString":
				result = c.GetString(tt.userID, tt.flagName, "", nil)
			case "GetInt":
				result = c.GetInt(tt.userID, tt.flagName, 0, nil)
			case "GetFloat":
				result = c.GetFloat(tt.userID, tt.flagName, 0.0, nil)
			}
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsFlagEnabledForUser(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// In offline mode, should return false (default)
	result := c.IsFlagEnabledForUser("user-123", "feature-flag", nil)
	assert.False(t, result)

	// With segments
	segments := map[string]interface{}{
		"beta_user": true,
	}
	result = c.IsFlagEnabledForUser("user-123", "feature-flag", segments)
	assert.False(t, result)
}

func TestGetUserFlags(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// Test getting all flags for a user
	allFlags := c.GetUserFlags("user-123", nil, nil)
	assert.NotNil(t, allFlags)
	assert.IsType(t, map[string]interface{}{}, allFlags)

	// Test getting specific flags
	specificFlags := c.GetUserFlags("user-123", nil, []string{"flag1", "flag2"})
	assert.NotNil(t, specificFlags)
	assert.IsType(t, map[string]interface{}{}, specificFlags)

	// Test with segments
	segments := map[string]interface{}{
		"premium": true,
	}
	flagsWithSegments := c.GetUserFlags("user-123", segments, nil)
	assert.NotNil(t, flagsWithSegments)
}

func TestGetAllFlags(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	flags := c.GetAllFlags()
	assert.NotNil(t, flags)
	assert.IsType(t, map[string]client.Flag{}, flags)
}

func TestRefreshFlags(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// In offline mode, refresh should fail
	result := c.RefreshFlags()
	assert.False(t, result)
}

func TestFlushLogs(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    "https://api.test.com",
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	defer c.Shutdown()

	// In offline mode, flush should fail
	result := c.FlushLogs()
	assert.False(t, result)
}
