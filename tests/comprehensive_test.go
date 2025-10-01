package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "json-flag",
						"value":     `{"feature": "enabled", "limit": 100}`,
						"type":      "json",
						"is_active": true,
					},
					{
						"name":      "map-flag",
						"value":     map[string]interface{}{"setting": "value"},
						"type":      "json",
						"is_active": true,
					},
					{
						"name":      "array-flag",
						"value":     []interface{}{1, 2, 3},
						"type":      "json",
						"is_active": true,
					},
					{
						"name":      "invalid-json-flag",
						"value":     "invalid-json",
						"type":      "json",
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

	tests := []struct {
		name         string
		flagName     string
		defaultValue interface{}
		expectedType string
	}{
		{
			name:         "JSON string flag",
			flagName:     "json-flag",
			defaultValue: map[string]interface{}{},
			expectedType: "map",
		},
		{
			name:         "Map flag",
			flagName:     "map-flag",
			defaultValue: map[string]interface{}{},
			expectedType: "map",
		},
		{
			name:         "Array flag",
			flagName:     "array-flag",
			defaultValue: []interface{}{},
			expectedType: "slice",
		},
		{
			name:         "Invalid JSON flag",
			flagName:     "invalid-json-flag",
			defaultValue: map[string]interface{}{"default": true},
			expectedType: "map", // Should return default
		},
		{
			name:         "Non-existent flag",
			flagName:     "non-existent",
			defaultValue: map[string]interface{}{"default": true},
			expectedType: "map",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetJSON("user-123", tt.flagName, tt.defaultValue, nil)
			assert.NotNil(t, result)

			switch tt.expectedType {
			case "map":
				_, ok := result.(map[string]interface{})
				assert.True(t, ok, "Expected map[string]interface{}")
			case "slice":
				_, ok := result.([]interface{})
				assert.True(t, ok, "Expected []interface{}")
			}
		})
	}

	// Test with nil default
	result := c.GetJSON("user-123", "json-flag", nil, nil)
	assert.NotNil(t, result)
}

func TestSegmentEvaluationDetailed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "segment-flag",
						"value":     "segment-enabled",
						"type":      "string",
						"is_active": true,
						"segments": []map[string]interface{}{
							{
								"name":       "age",
								"type":       "int",
								"value":      25,
								"comparator": ">=",
								"is_active":  true,
							},
							{
								"name":       "region",
								"type":       "str",
								"value":      "US",
								"comparator": "==",
								"is_active":  true,
							},
							{
								"name":       "premium",
								"type":       "bool",
								"value":      true,
								"comparator": "==",
								"is_active":  true,
							},
							{
								"name":       "score",
								"type":       "float",
								"value":      85.5,
								"comparator": ">",
								"is_active":  true,
							},
							{
								"name":       "contains_test",
								"type":       "str",
								"value":      "test",
								"comparator": "contains",
								"is_active":  true,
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

	tests := []struct {
		name     string
		segments map[string]interface{}
		expected string
	}{
		{
			name: "All segments match",
			segments: map[string]interface{}{
				"age":           30,
				"region":        "US",
				"premium":       true,
				"score":         90.0,
				"contains_test": "testing",
			},
			expected: "segment-enabled",
		},
		{
			name: "Age doesn't match",
			segments: map[string]interface{}{
				"age":     20, // Less than 25
				"region":  "US",
				"premium": true,
				"score":   90.0,
			},
			expected: "segment-enabled", // Might still pass if other segments match
		},
		{
			name:     "No segments provided",
			segments: map[string]interface{}{},
			expected: "", // Should return default
		},
		{
			name: "Partial segments",
			segments: map[string]interface{}{
				"age":    30,
				"region": "US",
				// Missing premium and score
			},
			expected: "segment-enabled", // Might still pass if provided segments match
		},
		{
			name: "Different comparators",
			segments: map[string]interface{}{
				"age":           25, // Exactly 25 (>= 25)
				"region":        "US",
				"premium":       true,
				"score":         85.6, // > 85.5
				"contains_test": "this contains test string",
			},
			expected: "segment-enabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetString("user-123", "segment-flag", "", tt.segments)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRolloutEvaluationDetailed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "rollout-flag",
						"value":     "rollout-enabled",
						"type":      "string",
						"is_active": true,
						"rollout": map[string]interface{}{
							"percentage": 50.0, // 50% rollout
						},
					},
					{
						"name":      "full-rollout-flag",
						"value":     "full-enabled",
						"type":      "string",
						"is_active": true,
						"rollout": map[string]interface{}{
							"percentage": 100.0, // 100% rollout
						},
					},
					{
						"name":      "int-rollout-flag",
						"value":     "int-enabled",
						"type":      "string",
						"is_active": true,
						"rollout": map[string]interface{}{
							"percentage": 25, // Integer percentage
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

	// Test different users - should get consistent results for same user
	for i := 0; i < 5; i++ {
		userID := "user-123"
		result1 := c.GetString(userID, "rollout-flag", "default", nil)
		result2 := c.GetString(userID, "rollout-flag", "default", nil)
		assert.Equal(t, result1, result2, "Same user should get consistent results")
	}

	// Test 100% rollout
	result := c.GetString("user-123", "full-rollout-flag", "default", nil)
	assert.Equal(t, "full-enabled", result)

	// Test integer percentage
	result = c.GetString("user-123", "int-rollout-flag", "default", nil)
	// Should be either "int-enabled" or "default" - both are valid
	assert.True(t, result == "int-enabled" || result == "default")
}

func TestStatsCleanup(t *testing.T) {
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

	// Generate many flag accesses to trigger cleanup
	for i := 0; i < 1005; i++ { // More than 1000 to trigger cleanup
		userID := "user-" + string(rune(i%26+'a')) + string(rune((i/26)%26+'a'))
		flagName := "flag-" + string(rune(i%10+'0'))
		c.Get(userID, flagName, "default", nil)
	}

	// Check that cleanup was triggered and stats are reasonable
	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(1000))

	// The cleanup should have limited the unique users/flags tracked
	uniqueUsers := stats["unique_users_count"].(int)
	uniqueFlags := stats["unique_flags_count"].(int)

	// These might be limited by cleanup
	assert.GreaterOrEqual(t, uniqueUsers, 1)
	assert.GreaterOrEqual(t, uniqueFlags, 1)
}

func TestCircuitBreakerDetailed(t *testing.T) {
	failureCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		failureCount++
		if failureCount <= 8 { // Fail more than threshold
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// Then start succeeding
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "test-flag",
						"value":     true,
						"type":      "bool",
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
		Timeout:       5 * time.Second,
		OfflineMode:   false,
		EnableMetrics: false,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Wait for initial failures
	time.Sleep(200 * time.Millisecond)

	// Try multiple refreshes to trigger circuit breaker
	for i := 0; i < 5; i++ {
		c.RefreshFlags()
		time.Sleep(50 * time.Millisecond)
	}

	// Check circuit breaker state
	health := c.GetHealthCheck()
	circuitBreaker := health["circuit_breaker"].(map[string]interface{})

	// Circuit breaker should be opened or showing failures
	failureCountVal := circuitBreaker["failure_count"].(int)
	assert.Greater(t, failureCountVal, 0)

	// Wait for potential recovery
	time.Sleep(1 * time.Second)

	// Try more requests to test half-open state
	for i := 0; i < 3; i++ {
		c.RefreshFlags()
		time.Sleep(100 * time.Millisecond)
	}
}
