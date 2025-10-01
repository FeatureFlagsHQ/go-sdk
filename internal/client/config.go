package client

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	ClientID      string
	ClientSecret  string
	APIBaseURL    string
	Environment   string
	Timeout       time.Duration
	MaxRetries    int
	OfflineMode   bool
	EnableMetrics bool
	OnFlagChange  func(flagName string, oldValue, newValue interface{})
}

func getEnvVar(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}

func getEnvVarWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func validateConfig(config *Config) error {
	if config.ClientID == "" {
		config.ClientID = getEnvVar("FEATUREFLAGSHQ_CLIENT_ID", "FEATUREFLAGSHQ_CLIENT_KEY")
	}
	if config.ClientSecret == "" {
		config.ClientSecret = os.Getenv("FEATUREFLAGSHQ_CLIENT_SECRET")
	}
	if config.Environment == "" {
		config.Environment = getEnvVarWithDefault("FEATUREFLAGSHQ_ENVIRONMENT", "production")
	}
	if config.APIBaseURL == "" {
		config.APIBaseURL = DefaultAPIBaseURL
	}
	if config.Timeout == 0 {
		config.Timeout = DefaultTimeout
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = MaxRetries
	}

	if config.ClientID == "" || config.ClientSecret == "" {
		return fmt.Errorf("client_id and client_secret are required")
	}

	return nil
}
