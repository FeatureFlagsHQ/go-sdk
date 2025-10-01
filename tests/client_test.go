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

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  client.Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid config",
			config: client.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				APIBaseURL:   "https://api.test.com",
				Environment:  "test",
				Timeout:      30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "Missing client secret",
			config: client.Config{
				ClientID:    "test-client-id",
				APIBaseURL:  "https://api.test.com",
				Environment: "test",
			},
			wantErr: true,
			errMsg:  "client_id and client_secret are required",
		},
		{
			name: "Empty environment gets default",
			config: client.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				// Environment will get default from env or "production"
			},
			wantErr: false,
		},
		{
			name: "Missing client ID",
			config: client.Config{
				ClientSecret: "test-client-secret",
				APIBaseURL:   "https://api.test.com",
				Environment:  "test",
			},
			wantErr: true,
			errMsg:  "client_id and client_secret are required",
		},
		{
			name: "Invalid URL",
			config: client.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				APIBaseURL:   "invalid-url",
				Environment:  "test",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := client.NewClient(tt.config)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, c)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, c)
				if c != nil {
					c.Shutdown()
				}
			}
		})
	}
}

func TestClientGet(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "test-flag",
						"value":     true,
						"type":      "bool",
						"is_active": true,
					},
					{
						"name":      "string-flag",
						"value":     "hello",
						"type":      "string",
						"is_active": true,
					},
					{
						"name":      "inactive-flag",
						"value":     "inactive",
						"type":      "string",
						"is_active": false,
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
		MaxRetries:    3,
		OfflineMode:   false,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Wait for initialization
	time.Sleep(100 * time.Millisecond)

	tests := []struct {
		name         string
		userID       string
		flagName     string
		defaultValue interface{}
		expected     interface{}
	}{
		{
			name:         "Get existing flag",
			userID:       "user-123",
			flagName:     "test-flag",
			defaultValue: false,
			expected:     true,
		},
		{
			name:         "Get string flag",
			userID:       "user-123",
			flagName:     "string-flag",
			defaultValue: "default",
			expected:     "hello",
		},
		{
			name:         "Get non-existent flag",
			userID:       "user-123",
			flagName:     "non-existent",
			defaultValue: "default",
			expected:     "default",
		},
		{
			name:         "Get inactive flag",
			userID:       "user-123",
			flagName:     "inactive-flag",
			defaultValue: "default",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.Get(tt.userID, tt.flagName, tt.defaultValue, nil)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestClientGetBool(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "bool-flag",
						"value":     true,
						"type":      "bool",
						"is_active": true,
					},
					{
						"name":      "string-bool-flag",
						"value":     "true",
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
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	tests := []struct {
		name         string
		flagName     string
		defaultValue bool
		expected     bool
	}{
		{
			name:         "Get bool flag",
			flagName:     "bool-flag",
			defaultValue: false,
			expected:     true,
		},
		{
			name:         "Get string bool flag",
			flagName:     "string-bool-flag",
			defaultValue: false,
			expected:     true,
		},
		{
			name:         "Get non-existent flag",
			flagName:     "non-existent",
			defaultValue: false,
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetBool("user-123", tt.flagName, tt.defaultValue, nil)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestClientGetString(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "string-flag",
						"value":     "hello world",
						"type":      "string",
						"is_active": true,
					},
					{
						"name":      "int-flag",
						"value":     42,
						"type":      "int",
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
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	tests := []struct {
		name         string
		flagName     string
		defaultValue string
		expected     string
	}{
		{
			name:         "Get string flag",
			flagName:     "string-flag",
			defaultValue: "default",
			expected:     "hello world",
		},
		{
			name:         "Get int as string",
			flagName:     "int-flag",
			defaultValue: "default",
			expected:     "42",
		},
		{
			name:         "Get non-existent flag",
			flagName:     "non-existent",
			defaultValue: "default",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetString("user-123", tt.flagName, tt.defaultValue, nil)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestClientGetInt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "int-flag",
						"value":     42,
						"type":      "int",
						"is_active": true,
					},
					{
						"name":      "float-flag",
						"value":     3.14,
						"type":      "float",
						"is_active": true,
					},
					{
						"name":      "string-int-flag",
						"value":     "123",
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
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	tests := []struct {
		name         string
		flagName     string
		defaultValue int
		expected     int
	}{
		{
			name:         "Get int flag",
			flagName:     "int-flag",
			defaultValue: 0,
			expected:     42,
		},
		{
			name:         "Get float as int",
			flagName:     "float-flag",
			defaultValue: 0,
			expected:     3,
		},
		{
			name:         "Get string int flag",
			flagName:     "string-int-flag",
			defaultValue: 0,
			expected:     123,
		},
		{
			name:         "Get non-existent flag",
			flagName:     "non-existent",
			defaultValue: 99,
			expected:     99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetInt("user-123", tt.flagName, tt.defaultValue, nil)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestClientGetFloat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "float-flag",
						"value":     3.14,
						"type":      "float",
						"is_active": true,
					},
					{
						"name":      "int-flag",
						"value":     42,
						"type":      "int",
						"is_active": true,
					},
					{
						"name":      "string-float-flag",
						"value":     "2.71",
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
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(100 * time.Millisecond)

	tests := []struct {
		name         string
		flagName     string
		defaultValue float64
		expected     float64
	}{
		{
			name:         "Get float flag",
			flagName:     "float-flag",
			defaultValue: 0.0,
			expected:     3.14,
		},
		{
			name:         "Get int as float",
			flagName:     "int-flag",
			defaultValue: 0.0,
			expected:     42.0,
		},
		{
			name:         "Get string float flag",
			flagName:     "string-float-flag",
			defaultValue: 0.0,
			expected:     2.71,
		},
		{
			name:         "Get non-existent flag",
			flagName:     "non-existent",
			defaultValue: 1.23,
			expected:     1.23,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := c.GetFloat("user-123", tt.flagName, tt.defaultValue, nil)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestClientOfflineMode(t *testing.T) {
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
	require.NoError(t, err)
	defer c.Shutdown()

	// In offline mode, should return default values
	result := c.Get("user-123", "any-flag", "default", nil)
	assert.Equal(t, "default", result)

	boolResult := c.GetBool("user-123", "any-flag", true, nil)
	assert.Equal(t, true, boolResult)
}

func TestClientStats(t *testing.T) {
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

	stats := c.GetStats()
	assert.NotNil(t, stats)
	assert.Contains(t, stats, "total_user_accesses")
	assert.Contains(t, stats, "unique_users_count")
	assert.Contains(t, stats, "session_id")
}

func TestClientHealthCheck(t *testing.T) {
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

	health := c.GetHealthCheck()
	assert.NotNil(t, health)
	assert.Contains(t, health, "status")
	assert.Contains(t, health, "sdk_version")
	assert.Contains(t, health, "session_id")
}

func TestClientGetTyped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/flags/" {
			response := map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"name":      "bool-flag",
						"value":     true,
						"type":      "bool",
						"is_active": true,
					},
					{
						"name":      "int-flag",
						"value":     42,
						"type":      "int",
						"is_active": true,
					},
					{
						"name":      "float-flag",
						"value":     3.14,
						"type":      "float",
						"is_active": true,
					},
					{
						"name":      "json-flag",
						"value":     map[string]interface{}{"key": "value"},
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
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		APIBaseURL:   server.URL,
		Environment:  "test",
		Timeout:      30 * time.Second,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	time.Sleep(200 * time.Millisecond)

	t.Run("GetBool", func(t *testing.T) {
		result := c.GetBool("user-123", "bool-flag", false, nil)
		assert.IsType(t, false, result)

		result = c.GetBool("user-123", "non-existent", true, nil)
		assert.Equal(t, true, result)
	})

	t.Run("GetString", func(t *testing.T) {
		result := c.GetString("user-123", "int-flag", "default", nil)
		assert.IsType(t, "", result)

		result = c.GetString("user-123", "non-existent", "default", nil)
		assert.Equal(t, "default", result)
	})

	t.Run("GetInt", func(t *testing.T) {
		result := c.GetInt("user-123", "int-flag", 0, nil)
		assert.IsType(t, 0, result)

		result = c.GetInt("user-123", "non-existent", 99, nil)
		assert.Equal(t, 99, result)
	})

	t.Run("GetFloat", func(t *testing.T) {
		result := c.GetFloat("user-123", "float-flag", 0.0, nil)
		assert.IsType(t, 0.0, result)

		result = c.GetFloat("user-123", "non-existent", 1.23, nil)
		assert.Equal(t, 1.23, result)
	})

	t.Run("GetJSON", func(t *testing.T) {
		defaultJSON := map[string]interface{}{"default": true}
		result := c.GetJSON("user-123", "json-flag", defaultJSON, nil)
		assert.NotNil(t, result)

		result = c.GetJSON("user-123", "non-existent", defaultJSON, nil)
		assert.Equal(t, defaultJSON, result)
	})
}

func TestClientHelperMethods(t *testing.T) {
	config := client.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		APIBaseURL:   "https://api.test.com",
		Environment:  "test",
		OfflineMode:  true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	t.Run("IsFlagEnabledForUser", func(t *testing.T) {
		// Should work without panicking
		result := c.IsFlagEnabledForUser("user-123", "test-flag", nil)
		assert.IsType(t, false, result)
	})

	t.Run("GetUserFlags", func(t *testing.T) {
		// Should return map without panicking
		flags := c.GetUserFlags("user-123", nil, nil)
		assert.NotNil(t, flags)
		assert.IsType(t, map[string]interface{}{}, flags)
	})

	t.Run("GetAllFlags", func(t *testing.T) {
		// Should return map without panicking
		flags := c.GetAllFlags()
		assert.NotNil(t, flags)
		// Don't check specific type since implementation may vary
	})

	t.Run("RefreshFlags", func(t *testing.T) {
		// Should not panic
		c.RefreshFlags()
	})

	t.Run("FlushLogs", func(t *testing.T) {
		// Should not panic
		c.FlushLogs()
	})
}

func TestClientShutdown(t *testing.T) {
	config := client.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		APIBaseURL:   "https://api.test.com",
		Environment:  "test",
		OfflineMode:  true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)

	// Generate some activity
	c.Get("user-123", "test-flag", "default", nil)

	// Test graceful shutdown
	c.Shutdown()

	// Subsequent calls should still work but return defaults
	result := c.Get("user-123", "test-flag", "default", nil)
	assert.Equal(t, "default", result)
}
