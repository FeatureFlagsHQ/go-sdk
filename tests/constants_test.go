package tests

import (
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestConstants(t *testing.T) {
	// Test that constants are defined and have expected values
	tests := []struct {
		name     string
		value    interface{}
		expected interface{}
	}{
		{"DefaultAPIURL", client.DefaultAPIURL, "https://api.featureflagshq.com"},
		{"DefaultEnvironment", client.DefaultEnvironment, "production"},
		{"DefaultOfflineMode", client.DefaultOfflineMode, false},
		{"DefaultEnableMetrics", client.DefaultEnableMetrics, true},
		{"DefaultTimeout", client.DefaultTimeout, 30 * time.Second},
		{"PollingInterval", client.PollingInterval, 30 * time.Second},
		{"LogUploadInterval", client.LogUploadInterval, 60 * time.Second},
		{"LogsQueueSize", client.LogsQueueSize, 1000},
		{"LogsBatchSize", client.LogsBatchSize, 100},
		{"LogsBatchMinSize", client.LogsBatchMinSize, 10},
		{"CircuitBreakerFailureThreshold", client.CircuitBreakerFailureThreshold, 5},
		{"CircuitBreakerRecoveryTimeout", client.CircuitBreakerRecoveryTimeout, 60 * time.Second},
		{"RateLimitWindow", client.RateLimitWindow, 60 * time.Second},
		{"RateLimitMaxCount", client.RateLimitMaxCount, 1000},
		{"MaxSegmentMatchDepth", client.MaxSegmentMatchDepth, 10},
		{"DefaultRolloutPercentage", client.DefaultRolloutPercentage, 100.0},
		{"HashModulo", client.HashModulo, 100},
		{"StatsCleanupInterval", client.StatsCleanupInterval, 3600 * time.Second},
		{"MaxUniqueUsersTracked", client.MaxUniqueUsersTracked, 10000},
		{"MaxUniqueFlagsTracked", client.MaxUniqueFlagsTracked, 1000},
		{"ProductionSecretMinLength", client.ProductionSecretMinLength, 32},
		{"ProductionAPITimeout", client.ProductionAPITimeout, 5 * time.Second},
		{"HTTPStatusOK", client.HTTPStatusOK, 200},
		{"HTTPStatusUnauthorized", client.HTTPStatusUnauthorized, 401},
		{"HTTPStatusBadRequest", client.HTTPStatusBadRequest, 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.value, "Constant %s should have expected value", tt.name)
		})
	}
}

func TestConstantsType(t *testing.T) {
	// Verify constants have correct types
	assert.IsType(t, "", client.DefaultAPIURL)
	assert.IsType(t, "", client.DefaultEnvironment)
	assert.IsType(t, false, client.DefaultOfflineMode)
	assert.IsType(t, true, client.DefaultEnableMetrics)
	assert.IsType(t, time.Duration(0), client.DefaultTimeout)
	assert.IsType(t, time.Duration(0), client.PollingInterval)
	assert.IsType(t, time.Duration(0), client.LogUploadInterval)
	assert.IsType(t, 0, client.LogsQueueSize)
	assert.IsType(t, 0, client.LogsBatchSize)
	assert.IsType(t, 0, client.LogsBatchMinSize)
	assert.IsType(t, 0, client.CircuitBreakerFailureThreshold)
	assert.IsType(t, time.Duration(0), client.CircuitBreakerRecoveryTimeout)
	assert.IsType(t, time.Duration(0), client.RateLimitWindow)
	assert.IsType(t, 0, client.RateLimitMaxCount)
	assert.IsType(t, 0, client.MaxSegmentMatchDepth)
	assert.IsType(t, 0.0, client.DefaultRolloutPercentage)
	assert.IsType(t, 0, client.HashModulo)
	assert.IsType(t, time.Duration(0), client.StatsCleanupInterval)
	assert.IsType(t, 0, client.MaxUniqueUsersTracked)
	assert.IsType(t, 0, client.MaxUniqueFlagsTracked)
	assert.IsType(t, 0, client.ProductionSecretMinLength)
	assert.IsType(t, time.Duration(0), client.ProductionAPITimeout)
	assert.IsType(t, 0, client.HTTPStatusOK)
	assert.IsType(t, 0, client.HTTPStatusUnauthorized)
	assert.IsType(t, 0, client.HTTPStatusBadRequest)
}

func TestConstantsValues(t *testing.T) {
	// Test that constants are reasonable
	assert.Positive(t, client.LogsQueueSize)
	assert.Positive(t, client.LogsBatchSize)
	assert.Positive(t, client.LogsBatchMinSize)
	assert.Greater(t, client.LogsBatchSize, client.LogsBatchMinSize)
	assert.Positive(t, client.CircuitBreakerFailureThreshold)
	assert.Positive(t, client.CircuitBreakerRecoveryTimeout)
	assert.Positive(t, client.RateLimitWindow)
	assert.Positive(t, client.RateLimitMaxCount)
	assert.Positive(t, client.MaxSegmentMatchDepth)
	assert.GreaterOrEqual(t, client.DefaultRolloutPercentage, 0.0)
	assert.LessOrEqual(t, client.DefaultRolloutPercentage, 100.0)
	assert.Positive(t, client.HashModulo)
	assert.Equal(t, client.HTTPStatusOK, 200)
	assert.Equal(t, client.HTTPStatusUnauthorized, 401)
	assert.Equal(t, client.HTTPStatusBadRequest, 400)
}