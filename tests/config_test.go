package tests

import (
	"os"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      client.Config
		expectError bool
	}{
		{
			name: "Complete valid config",
			config: client.Config{
				ClientID:      "test-client-id",
				ClientSecret:  "test-client-secret",
				APIBaseURL:    "https://api.test.com",
				Environment:   "test",
				Timeout:       30 * time.Second,
				MaxRetries:    3,
				OfflineMode:   false,
				EnableMetrics: true,
			},
			expectError: false,
		},
		{
			name: "Minimal config with defaults",
			config: client.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
			},
			expectError: false,
		},
		{
			name: "Empty client ID and secret",
			config: client.Config{
				APIBaseURL:  "https://api.test.com",
				Environment: "test",
			},
			expectError: true,
		},
		{
			name: "With callback function",
			config: client.Config{
				ClientID:     "test-client-id",
				ClientSecret: "test-client-secret",
				OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
					// Test callback
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := client.NewClient(tt.config)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, c)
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

func TestEnvironmentVariableConfig(t *testing.T) {
	// Save original env vars
	originalClientID := os.Getenv("FEATUREFLAGSHQ_CLIENT_ID")
	originalClientSecret := os.Getenv("FEATUREFLAGSHQ_CLIENT_SECRET")
	originalEnvironment := os.Getenv("FEATUREFLAGSHQ_ENVIRONMENT")

	// Set test env vars
	os.Setenv("FEATUREFLAGSHQ_CLIENT_ID", "env-client-id")
	os.Setenv("FEATUREFLAGSHQ_CLIENT_SECRET", "env-client-secret")
	os.Setenv("FEATUREFLAGSHQ_ENVIRONMENT", "env-test")

	defer func() {
		// Restore original env vars
		if originalClientID == "" {
			os.Unsetenv("FEATUREFLAGSHQ_CLIENT_ID")
		} else {
			os.Setenv("FEATUREFLAGSHQ_CLIENT_ID", originalClientID)
		}
		if originalClientSecret == "" {
			os.Unsetenv("FEATUREFLAGSHQ_CLIENT_SECRET")
		} else {
			os.Setenv("FEATUREFLAGSHQ_CLIENT_SECRET", originalClientSecret)
		}
		if originalEnvironment == "" {
			os.Unsetenv("FEATUREFLAGSHQ_ENVIRONMENT")
		} else {
			os.Setenv("FEATUREFLAGSHQ_ENVIRONMENT", originalEnvironment)
		}
	}()

	// Test config that should pick up env vars
	config := client.Config{
		// Don't set ClientID, ClientSecret, Environment - should come from env
		OfflineMode: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	assert.NotNil(t, c)

	if c != nil {
		health := c.GetHealthCheck()
		// Environment should be from env var
		assert.Equal(t, "env-test", health["environment"])
		c.Shutdown()
	}
}

func TestConfigDefaults(t *testing.T) {
	config := client.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		OfflineMode:  true, // Offline to avoid network calls
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	assert.NotNil(t, c)
	defer c.Shutdown()

	health := c.GetHealthCheck()

	// Check that defaults were applied
	assert.Equal(t, "production", health["environment"])             // Default environment
	assert.Contains(t, health["api_base_url"], "featureflagshq.com") // Default API URL
	assert.Equal(t, true, health["offline_mode"])
}

func TestAlternativeClientIDEnvVar(t *testing.T) {
	// Test the alternative FEATUREFLAGSHQ_CLIENT_KEY env var
	originalClientKey := os.Getenv("FEATUREFLAGSHQ_CLIENT_KEY")
	originalClientSecret := os.Getenv("FEATUREFLAGSHQ_CLIENT_SECRET")

	os.Setenv("FEATUREFLAGSHQ_CLIENT_KEY", "alt-client-id")
	os.Setenv("FEATUREFLAGSHQ_CLIENT_SECRET", "test-secret")

	defer func() {
		if originalClientKey == "" {
			os.Unsetenv("FEATUREFLAGSHQ_CLIENT_KEY")
		} else {
			os.Setenv("FEATUREFLAGSHQ_CLIENT_KEY", originalClientKey)
		}
		if originalClientSecret == "" {
			os.Unsetenv("FEATUREFLAGSHQ_CLIENT_SECRET")
		} else {
			os.Setenv("FEATUREFLAGSHQ_CLIENT_SECRET", originalClientSecret)
		}
	}()

	config := client.Config{
		OfflineMode: true,
	}

	c, err := client.NewClient(config)
	assert.NoError(t, err)
	assert.NotNil(t, c)

	if c != nil {
		c.Shutdown()
	}
}
