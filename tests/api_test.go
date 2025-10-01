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

func TestAPIAuthentication(t *testing.T) {
	// Test server that validates authentication headers
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check required headers
		headers := []string{"X-Client-ID", "X-Timestamp", "X-Signature", "X-Session-ID", "X-SDK-Version", "X-Environment"}
		for _, header := range headers {
			if r.Header.Get(header) == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}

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
		} else if r.URL.Path == "/v1/logs/batch/" {
			w.WriteHeader(http.StatusOK)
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

	// Wait for initialization and flag fetch
	time.Sleep(200 * time.Millisecond)

	// Test flag retrieval (which tests API authentication)
	result := c.GetBool("user-123", "test-flag", false, nil)
	assert.True(t, result)
}

func TestAPIErrorHandling(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expectFlag bool
	}{
		{
			name:       "401 Unauthorized",
			statusCode: 401,
			expectFlag: false,
		},
		{
			name:       "500 Server Error",
			statusCode: 500,
			expectFlag: false,
		},
		{
			name:       "404 Not Found",
			statusCode: 404,
			expectFlag: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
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

			// Wait for initialization attempt
			time.Sleep(100 * time.Millisecond)

			// Should return default value due to API error
			result := c.GetBool("user-123", "any-flag", false, nil)
			assert.Equal(t, tt.expectFlag, result)
		})
	}
}

func TestLogUpload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			// Return empty flags response
			response := map[string]interface{}{
				"data": []interface{}{},
			}
			json.NewEncoder(w).Encode(response)
		} else if r.URL.Path == "/v1/logs/batch/" {
			w.WriteHeader(http.StatusOK)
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

	// Generate some flag accesses to create logs
	for i := 0; i < 5; i++ {
		c.GetBool("user-123", "test-flag", false, nil)
	}

	// Manually flush logs
	success := c.FlushLogs()
	assert.True(t, success)

	// Give some time for the upload to complete
	time.Sleep(100 * time.Millisecond)

	// The important thing is that FlushLogs returns true when not in offline mode
}

func TestCircuitBreaker(t *testing.T) {
	failureCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		failureCount++
		// Fail first few requests to trigger circuit breaker
		if failureCount <= 6 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// Then succeed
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

	// Wait for initial failures to trigger circuit breaker
	time.Sleep(200 * time.Millisecond)

	// Try manual refresh multiple times
	for i := 0; i < 3; i++ {
		c.RefreshFlags()
		time.Sleep(50 * time.Millisecond)
	}

	// Check health - circuit breaker might be open
	health := c.GetHealthCheck()
	assert.Contains(t, health, "status")
}
