package client

import (
	"fmt"
	"strings"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
)

func ValidateProductionConfig(config map[string]interface{}) []string {
	var warnings []string

	if apiURL, ok := config["api_base_url"].(string); ok && strings.HasPrefix(apiURL, "http://") {
		warnings = append(warnings, "Using HTTP instead of HTTPS - security risk")
	}

	if timeout, ok := config["timeout"].(time.Duration); ok && timeout < MinProductionTimeout {
		warnings = append(warnings, "Timeout too low - may cause instability")
	}

	if clientSecret, ok := config["client_secret"].(string); ok {
		if clientSecret == "" {
			warnings = append(warnings, "Missing client secret")
		} else if len(clientSecret) < MinProductionSecretLength {
			warnings = append(warnings, "Client secret appears to be weak")
		}
	} else {
		warnings = append(warnings, "Missing client secret")
	}

	return warnings
}

func CreateProductionClient(clientID, clientSecret, environment string, options map[string]interface{}) (*Client, error) {
	config := Config{
		ClientID:      clientID,
		ClientSecret:  clientSecret,
		Environment:   environment,
		Timeout:       DefaultTimeout,
		MaxRetries:    MaxRetries,
		OfflineMode:   false,
		EnableMetrics: true,
	}

	if timeout, ok := options["timeout"].(time.Duration); ok {
		config.Timeout = timeout
	}
	if maxRetries, ok := options["max_retries"].(int); ok {
		config.MaxRetries = maxRetries
	}
	if offlineMode, ok := options["offline_mode"].(bool); ok {
		config.OfflineMode = offlineMode
	}
	if enableMetrics, ok := options["enable_metrics"].(bool); ok {
		config.EnableMetrics = enableMetrics
	}
	if apiBaseURL, ok := options["api_base_url"].(string); ok {
		config.APIBaseURL = apiBaseURL
	}
	if onFlagChange, ok := options["on_flag_change"].(func(string, interface{}, interface{})); ok {
		config.OnFlagChange = onFlagChange
	}

	configMap := map[string]interface{}{
		"api_base_url":  config.APIBaseURL,
		"timeout":       config.Timeout,
		"client_secret": config.ClientSecret,
	}
	warnings := ValidateProductionConfig(configMap)
	for _, warning := range warnings {
		logger.GetLogger().Warning(fmt.Sprintf("Configuration warning: %s", warning))
	}

	sdk, err := NewClient(config)
	if err != nil {
		return nil, err
	}

	logger.GetLogger().Info(fmt.Sprintf("Secure %s SDK initialized with production configuration", CompanyName))
	return sdk, nil
}
