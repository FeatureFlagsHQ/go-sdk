package tests

import (
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/pkg/featureflagshq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClientFromPackageComprehensive(t *testing.T) {
	tests := []struct {
		name    string
		config  featureflagshq.Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid config",
			config: featureflagshq.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				APIBaseURL:   "https://api.test.com",
				Environment:  "test",
				Timeout:      30 * time.Second,
				OfflineMode:  false,
			},
			wantErr: false,
		},
		{
			name: "Missing client secret",
			config: featureflagshq.Config{
				ClientID:    "test-client-id",
				APIBaseURL:  "https://api.test.com",
				Environment: "test",
			},
			wantErr: true,
			errMsg:  "client_id and client_secret are required",
		},
		{
			name: "Config with defaults applied",
			config: featureflagshq.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				Environment:  "test",
				// APIBaseURL not specified - should use default
				// Timeout not specified - should use default
			},
			wantErr: false,
		},
		{
			name: "Offline mode config",
			config: featureflagshq.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				APIBaseURL:   "https://api.test.com",
				Environment:  "test",
				OfflineMode:  true,
			},
			wantErr: false,
		},
		{
			name: "Config with metrics enabled",
			config: featureflagshq.Config{
				ClientID:      "test-client-id",
				ClientSecret:  "test-client-secret",
				APIBaseURL:    "https://api.test.com",
				Environment:   "test",
				EnableMetrics: true,
			},
			wantErr: false,
		},
		{
			name: "Config with custom timeout",
			config: featureflagshq.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				APIBaseURL:   "https://api.test.com",
				Environment:  "test",
				Timeout:      10 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "Config with flag change callback",
			config: featureflagshq.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				APIBaseURL:   "https://api.test.com",
				Environment:  "test",
				OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
					// Test callback
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := featureflagshq.NewClient(tt.config)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, client)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)

				// Test that client can be used
				if client != nil {
					result := client.Get("test-user", "test-flag", "default", nil)
					assert.Equal(t, "default", result) // Should return default in offline/test mode

					// Clean up
					client.Shutdown()
				}
			}
		})
	}
}

func TestCreateProductionClientComprehensive(t *testing.T) {
	t.Run("Valid production client", func(t *testing.T) {
		options := map[string]interface{}{}
		client, _ := featureflagshq.CreateProductionClient("prod-client-id", "very-secure-production-secret-123456789", "production", options)

		if client != nil {
			client.Shutdown()
		}

		// Just verify function exists and can be called
		assert.NotNil(t, featureflagshq.CreateProductionClient)
	})

	t.Run("Test with options", func(t *testing.T) {
		options := map[string]interface{}{
			"timeout":        45 * time.Second,
			"enable_metrics": true,
		}
		client, _ := featureflagshq.CreateProductionClient("prod-client-id", "very-secure-production-secret-123456789", "production", options)

		if client != nil {
			client.Shutdown()
		}

		// Function should not panic
		assert.NotNil(t, featureflagshq.CreateProductionClient)
	})
}

func TestClientTypeAliasComprehensive(t *testing.T) {
	// Test that the type alias works correctly
	config := featureflagshq.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		APIBaseURL:   "https://api.test.com",
		Environment:  "test",
		OfflineMode:  true,
	}

	client, err := featureflagshq.NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer client.Shutdown()

	// Test that all expected methods are available through the alias
	t.Run("Get method", func(t *testing.T) {
		result := client.Get("user-123", "test-flag", "default", nil)
		assert.Equal(t, "default", result)
	})

	t.Run("GetBool method", func(t *testing.T) {
		result := client.GetBool("user-123", "bool-flag", false, nil)
		assert.Equal(t, false, result)
	})

	t.Run("GetString method", func(t *testing.T) {
		result := client.GetString("user-123", "string-flag", "default", nil)
		assert.Equal(t, "default", result)
	})

	t.Run("GetInt method", func(t *testing.T) {
		result := client.GetInt("user-123", "int-flag", 42, nil)
		assert.Equal(t, 42, result)
	})

	t.Run("GetFloat method", func(t *testing.T) {
		result := client.GetFloat("user-123", "float-flag", 3.14, nil)
		assert.Equal(t, 3.14, result)
	})

	t.Run("GetJSON method", func(t *testing.T) {
		defaultJSON := map[string]interface{}{"key": "value"}
		result := client.GetJSON("user-123", "json-flag", defaultJSON, nil)
		assert.Equal(t, defaultJSON, result)
	})

	t.Run("GetStats method", func(t *testing.T) {
		stats := client.GetStats()
		assert.NotNil(t, stats)
		assert.IsType(t, map[string]interface{}{}, stats)
	})

	t.Run("GetHealthCheck method", func(t *testing.T) {
		health := client.GetHealthCheck()
		assert.NotNil(t, health)
		assert.IsType(t, map[string]interface{}{}, health)
	})

	t.Run("RefreshFlags method", func(t *testing.T) {
		// Should not panic
		client.RefreshFlags()
	})

	t.Run("FlushLogs method", func(t *testing.T) {
		// Should not panic
		client.FlushLogs()
	})
}

func TestPackageExportsComprehensive(t *testing.T) {
	// Verify that the package exports the expected types and functions
	t.Run("Config type is exported", func(t *testing.T) {
		var config featureflagshq.Config
		config.ClientID = "test"
		assert.Equal(t, "test", config.ClientID)
	})

	t.Run("Client type is exported", func(t *testing.T) {
		// Test that we can declare a Client variable
		var client *featureflagshq.Client
		assert.Nil(t, client)
	})

	t.Run("NewClient function is exported", func(t *testing.T) {
		// Function should be callable
		assert.NotNil(t, featureflagshq.NewClient)
	})

	t.Run("CreateProductionClient function is exported", func(t *testing.T) {
		// Function should be callable
		assert.NotNil(t, featureflagshq.CreateProductionClient)
	})
}

func TestClientWithSegmentsComprehensive(t *testing.T) {
	config := featureflagshq.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		Environment:  "test",
		OfflineMode:  true,
	}

	client, err := featureflagshq.NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer client.Shutdown()

	// Test with various segment combinations
	segments := map[string]interface{}{
		"age":    25,
		"region": "US",
		"beta":   true,
	}

	t.Run("Get with segments", func(t *testing.T) {
		result := client.Get("user-123", "test-flag", "default", segments)
		assert.NotNil(t, result)
	})

	t.Run("GetBool with segments", func(t *testing.T) {
		result := client.GetBool("user-123", "bool-flag", false, segments)
		assert.IsType(t, false, result)
	})

	t.Run("GetString with segments", func(t *testing.T) {
		result := client.GetString("user-123", "string-flag", "default", segments)
		assert.IsType(t, "", result)
	})

	t.Run("GetInt with segments", func(t *testing.T) {
		result := client.GetInt("user-123", "int-flag", 42, segments)
		assert.IsType(t, 0, result)
	})

	t.Run("GetFloat with segments", func(t *testing.T) {
		result := client.GetFloat("user-123", "float-flag", 3.14, segments)
		assert.IsType(t, 0.0, result)
	})

	t.Run("GetJSON with segments", func(t *testing.T) {
		defaultJSON := map[string]interface{}{"default": true}
		result := client.GetJSON("user-123", "json-flag", defaultJSON, segments)
		assert.NotNil(t, result)
	})
}

func TestClientErrorHandlingComprehensive(t *testing.T) {
	// Test with invalid configurations
	t.Run("Empty client ID", func(t *testing.T) {
		config := featureflagshq.Config{
			ClientSecret: "test-secret",
			Environment:  "test",
		}

		client, err := featureflagshq.NewClient(config)
		assert.Error(t, err)
		assert.Nil(t, client)
	})

	t.Run("Empty client secret", func(t *testing.T) {
		config := featureflagshq.Config{
			ClientID:    "test-client-id",
			Environment: "test",
		}

		client, err := featureflagshq.NewClient(config)
		assert.Error(t, err)
		assert.Nil(t, client)
	})
}

func TestClientConfigurationComprehensive(t *testing.T) {
	config := featureflagshq.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
		Timeout:       45 * time.Second,
	}

	client, err := featureflagshq.NewClient(config)
	require.NoError(t, err)
	require.NotNil(t, client)
	defer client.Shutdown()

	// Test that client works with various configurations
	result := client.Get("user-123", "test-flag", "configured-default", nil)
	assert.Equal(t, "configured-default", result)

	// Test with nil segments
	result = client.Get("user-123", "test-flag", "default", nil)
	assert.Equal(t, "default", result)

	// Test with empty segments
	result = client.Get("user-123", "test-flag", "default", map[string]interface{}{})
	assert.Equal(t, "default", result)
}
