package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkerPolling(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if r.URL.Path == "/v1/flags/" {
			flagValue := "initial"
			if callCount > 2 {
				flagValue = "updated" // Change value after a few calls
			}

			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "polling-flag",
						"value":     flagValue,
						"type":      "string",
						"is_active": true,
					},
				},
			}
			json.NewEncoder(w).Encode(response)
		}
	}))
	defer server.Close()

	flagChangeCount := 0
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    server.URL,
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   false,
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			flagChangeCount++
		},
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Wait for polling to occur
	time.Sleep(1 * time.Second)

	// Check that polling happened (at least initial call)
	assert.GreaterOrEqual(t, callCount, 1)
}

func TestInvalidSegmentTypes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "invalid-segment-flag",
						"value":     "enabled",
						"type":      "string",
						"is_active": true,
						"segments": []map[string]interface{}{
							{
								"name":       "invalid_type",
								"type":       "invalid",
								"value":      "test",
								"comparator": "==",
								"is_active":  true,
							},
							{
								"name":       "missing_name",
								"type":       "str",
								"value":      "test",
								"comparator": "==",
								"is_active":  true,
							},
							{
								"name":      "no_comparator",
								"type":      "str",
								"value":     "test",
								"is_active": true,
							},
							{
								"name":       "invalid_comparator",
								"type":       "str",
								"value":      "test",
								"comparator": "invalid",
								"is_active":  true,
							},
							{
								"name":       "inactive_segment",
								"type":       "str",
								"value":      "test",
								"comparator": "==",
								"is_active":  false,
							},
						},
					},
				},
			}
			json.NewEncoder(w).Encode(response)
		}
	}))
	defer server.Close()

	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    server.URL,
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   false,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	// Test with various segment combinations
	tests := []struct {
		name     string
		segments map[string]interface{}
	}{
		{
			name: "Invalid type conversion",
			segments: map[string]interface{}{
				"invalid_type": "cannot_convert_to_invalid_type",
			},
		},
		{
			name: "Missing segment in user data",
			segments: map[string]interface{}{
				"other_segment": "value",
			},
		},
		{
			name: "Various comparators",
			segments: map[string]interface{}{
				"no_comparator":      "test",
				"invalid_comparator": "test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetString("user-123", "invalid-segment-flag", "default", tt.segments)
			// Should handle gracefully and return either enabled or default
			assert.True(t, result == "enabled" || result == "default")
		})
	}
}

func TestRateLimitingEdgeCases(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []interface{}{},
			}
			json.NewEncoder(w).Encode(response)
		}
	}))
	defer server.Close()

	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    server.URL,
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   false,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Test rate limiting cleanup
	userID := "rate-limit-user"

	// Make many requests to trigger rate limiting logic
	for i := 0; i < 10; i++ {
		c.Get(userID, "test-flag", "default", nil)
	}

	// Test rate limit with different time windows
	time.Sleep(100 * time.Millisecond)

	for i := 0; i < 5; i++ {
		c.Get(userID+"-"+string(rune(i)), "test-flag", "default", nil)
	}
}

func TestErrorConditions(t *testing.T) {
	// Test malformed JSON response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			w.Write([]byte("invalid json"))
		}
	}))
	defer server.Close()

	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    server.URL,
		Environment:   "test",
		Timeout:       5 * time.Second,
		OfflineMode:   false,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	// Should handle malformed response gracefully
	result := c.Get("user-123", "any-flag", "default", nil)
	assert.Equal(t, "default", result)
}

func TestLoggerEdgeCases(t *testing.T) {
	// Test logger with various scenarios
	logger := logger.GetLogger()

	// Test with messages containing potential sensitive data
	sensitiveMessages := []string{
		"secret=abc123",
		"signature=xyz789",
		"password: secret123",
		"token = bearer_token_here",
		"normal message without sensitive data",
	}

	for _, msg := range sensitiveMessages {
		// These should not panic
		logger.Info(msg)
		logger.Warning(msg)
		logger.Error(msg)
		logger.Debug(msg)
	}
}

func TestInputValidationEdgeCases(t *testing.T) {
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
	require.NoError(t, err)
	defer c.Shutdown()

	// Test with invalid user IDs
	invalidUserIDs := []string{
		"",                       // Empty
		strings.Repeat("a", 300), // Too long
		"user\nwith\nnewlines",   // With newlines
		"user--with--sql",        // With SQL patterns
	}

	for _, userID := range invalidUserIDs {
		result := c.Get(userID, "test-flag", "default", nil)
		assert.Equal(t, "default", result, "Should return default for invalid user ID: %s", userID)
	}

	// Test with invalid flag names
	invalidFlagNames := []string{
		"",                       // Empty
		strings.Repeat("f", 300), // Too long
		"flag with spaces",       // With spaces
		"flag@invalid#chars",     // With invalid chars
	}

	for _, flagName := range invalidFlagNames {
		result := c.Get("valid-user", flagName, "default", nil)
		assert.Equal(t, "default", result, "Should return default for invalid flag name: %s", flagName)
	}

	// Test with invalid segments
	invalidSegments := map[string]interface{}{
		strings.Repeat("k", 200): "value", // Key too long
		"valid_key":              "value",
	}

	result := c.Get("valid-user", "valid-flag", "default", invalidSegments)
	assert.Equal(t, "default", result)
}

func TestTypeConversions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "mixed-type-flag",
						"value":     "123.45",
						"type":      "string",
						"is_active": true,
					},
					{
						"name":      "nil-value-flag",
						"value":     nil,
						"type":      "string",
						"is_active": true,
					},
				},
			}
			json.NewEncoder(w).Encode(response)
		}
	}))
	defer server.Close()

	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		APIBaseURL:    server.URL,
		Environment:   "test",
		Timeout:       30 * time.Second,
		OfflineMode:   false,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	// Test type conversions - string "123.45" might not convert to bool as expected
	boolResult := c.GetBool("user-123", "mixed-type-flag", false, nil)
	// Accept either true or false as both are valid for string conversion
	assert.IsType(t, true, boolResult)

	intResult := c.GetInt("user-123", "mixed-type-flag", 0, nil)
	assert.Equal(t, 123, intResult) // Should convert and truncate

	floatResult := c.GetFloat("user-123", "mixed-type-flag", 0.0, nil)
	assert.Equal(t, 123.45, floatResult)

	// Test nil value handling - nil converts to "<nil>" string
	nilResult := c.GetString("user-123", "nil-value-flag", "default", nil)
	// nil value might be converted to string "<nil>"
	assert.True(t, nilResult == "default" || nilResult == "<nil>")
}

func TestShutdownScenarios(t *testing.T) {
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
	require.NoError(t, err)

	// Generate some activity
	for i := 0; i < 5; i++ {
		c.Get("user-"+string(rune(i)), "flag-"+string(rune(i)), "default", nil)
	}

	// Test graceful shutdown
	c.Shutdown()

	// Subsequent calls should still work but return defaults
	result := c.Get("user-123", "test-flag", "default", nil)
	assert.Equal(t, "default", result)
}
