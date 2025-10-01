package client

import "time"

const (
	SDKVersion            = "1.0.0"
	DefaultAPIBaseURL     = "https://api.featureflagshq.com"
	CompanyName           = "FeatureFlagsHQ"
	UserAgentPrefix       = CompanyName + "-Go-SDK"
	MaxUserIDLength       = 255
	MaxFlagNameLength     = 255
	PollingInterval       = 5 * time.Minute
	LogUploadInterval     = 2 * time.Minute
	MaxUniqueUsersTracked = 10000
	MaxUniqueFlagsTracked = 1000
	EnableLogging         = false
	MaxRetries            = 3
	DefaultTimeout        = 30 * time.Second

	// HTTP and API constants
	HTTPStatusUnauthorized = 401
	HTTPStatusBadRequest   = 400

	// Circuit breaker constants
	CircuitBreakerFailureThreshold = 5
	CircuitBreakerRecoveryTimeout  = 60 * time.Second

	// Connection constants
	MaxIdleConns        = 10
	MaxIdleConnsPerHost = 10
	IdleConnTimeout     = 30 * time.Second

	// Rate limiting constants
	RateLimitWindow   = 60 * time.Second
	RateLimitMaxCount = 1000

	// Log and queue constants
	LogsQueueSize    = 1000
	LogsBatchSize    = 100
	LogsBatchMinSize = 10

	// Timeout constants
	ShutdownTimeout = 5 * time.Second

	// Cleanup constants
	StatsCleanupInterval = 1000

	// Validation constants
	MaxSegmentKeyLength = 128

	// Rollout constants
	DefaultRolloutPercentage = 100.0
	HashModulo               = 100

	// Production validation constants
	MinProductionSecretLength = 32
	MinProductionTimeout      = 5 * time.Second
)
