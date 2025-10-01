// Package featureflagshq provides a Go SDK for FeatureFlagsHQ
package featureflagshq

import (
	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
)

// Client represents the main FeatureFlagsHQ client
type Client = client.Client

// Config represents the configuration for the SDK
type Config = client.Config

// NewClient creates a new FeatureFlagsHQ client
func NewClient(config Config) (*Client, error) {
	return client.NewClient(config)
}

// CreateProductionClient creates a production-ready client with best practices
func CreateProductionClient(clientID, clientSecret, environment string, options map[string]interface{}) (*Client, error) {
	return client.CreateProductionClient(clientID, clientSecret, environment, options)
}
