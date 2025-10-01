package tests

import (
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestValidateProductionConfig(t *testing.T) {
	tests := []struct {
		name             string
		config           map[string]interface{}
		expectedWarnings int
		expectWarning    string
	}{
		{
			name: "Valid HTTPS config",
			config: map[string]interface{}{
				"api_base_url":  "https://api.example.com",
				"timeout":       30 * time.Second,
				"client_secret": "very-long-client-secret-that-is-secure",
			},
			expectedWarnings: 0,
		},
		{
			name: "HTTP instead of HTTPS",
			config: map[string]interface{}{
				"api_base_url":  "http://api.example.com",
				"timeout":       30 * time.Second,
				"client_secret": "very-long-client-secret-that-is-secure",
			},
			expectedWarnings: 1,
			expectWarning:    "Using HTTP instead of HTTPS",
		},
		{
			name: "Low timeout",
			config: map[string]interface{}{
				"api_base_url":  "https://api.example.com",
				"timeout":       2 * time.Second,
				"client_secret": "very-long-client-secret-that-is-secure",
			},
			expectedWarnings: 1,
			expectWarning:    "Timeout too low",
		},
		{
			name: "Missing client secret",
			config: map[string]interface{}{
				"api_base_url": "https://api.example.com",
				"timeout":      30 * time.Second,
			},
			expectedWarnings: 1,
			expectWarning:    "Missing client secret",
		},
		{
			name: "Empty client secret",
			config: map[string]interface{}{
				"api_base_url":  "https://api.example.com",
				"timeout":       30 * time.Second,
				"client_secret": "",
			},
			expectedWarnings: 1,
			expectWarning:    "Missing client secret",
		},
		{
			name: "Weak client secret",
			config: map[string]interface{}{
				"api_base_url":  "https://api.example.com",
				"timeout":       30 * time.Second,
				"client_secret": "weak",
			},
			expectedWarnings: 1,
			expectWarning:    "Client secret appears to be weak",
		},
		{
			name: "Multiple issues",
			config: map[string]interface{}{
				"api_base_url":  "http://api.example.com",
				"timeout":       2 * time.Second,
				"client_secret": "weak",
			},
			expectedWarnings: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings := client.ValidateProductionConfig(tt.config)
			assert.Len(t, warnings, tt.expectedWarnings)

			if tt.expectWarning != "" {
				found := false
				for _, warning := range warnings {
					if assert.Contains(t, warning, tt.expectWarning) {
						found = true
						break
					}
				}
				assert.True(t, found, "Expected warning not found: %s", tt.expectWarning)
			}
		})
	}
}

func TestCreateProductionClient(t *testing.T) {
	tests := []struct {
		name         string
		clientID     string
		clientSecret string
		environment  string
		options      map[string]interface{}
		expectError  bool
	}{
		{
			name:         "Valid production client",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options:      map[string]interface{}{},
			expectError:  false,
		},
		{
			name:         "Client with custom timeout",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options: map[string]interface{}{
				"timeout": 45 * time.Second,
			},
			expectError: false,
		},
		{
			name:         "Client with custom API base URL",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options: map[string]interface{}{
				"api_base_url": "https://custom.api.com",
			},
			expectError: false,
		},
		{
			name:         "Client with offline mode",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options: map[string]interface{}{
				"offline_mode": true,
			},
			expectError: false,
		},
		{
			name:         "Client with metrics disabled",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options: map[string]interface{}{
				"enable_metrics": false,
			},
			expectError: false,
		},
		{
			name:         "Client with flag change callback",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options: map[string]interface{}{
				"on_flag_change": func(flagName string, oldValue, newValue interface{}) {
					// Test callback
				},
			},
			expectError: false,
		},
		{
			name:         "Invalid client ID",
			clientID:     "",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "production",
			options:      map[string]interface{}{},
			expectError:  true,
		},
		{
			name:         "Invalid client secret",
			clientID:     "test-client-id",
			clientSecret: "",
			environment:  "production",
			options:      map[string]interface{}{},
			expectError:  true,
		},
		{
			name:         "Invalid environment",
			clientID:     "test-client-id",
			clientSecret: "very-long-client-secret-that-is-secure-enough",
			environment:  "",
			options:      map[string]interface{}{},
			expectError:  false, // Empty environment defaults to "production"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := client.CreateProductionClient(tt.clientID, tt.clientSecret, tt.environment, tt.options)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, c)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, c)

				if c != nil {
					// Verify the client is properly configured
					health := c.GetHealthCheck()
					assert.NotNil(t, health)
					assert.Contains(t, health, "status")

					c.Shutdown()
				}
			}
		})
	}
}

func TestProductionClientDefaults(t *testing.T) {
	c, err := client.CreateProductionClient(
		"test-client-id",
		"very-long-client-secret-that-is-secure-enough",
		"production",
		map[string]interface{}{},
	)

	assert.NoError(t, err)
	assert.NotNil(t, c)
	defer c.Shutdown()

	// Verify production defaults
	health := c.GetHealthCheck()
	assert.Equal(t, "production", health["environment"])
	assert.Equal(t, false, health["offline_mode"])

	// Verify stats tracking is enabled by default
	stats := c.GetStats()
	assert.Contains(t, stats, "total_user_accesses")
	assert.Contains(t, stats, "session_id")
}
