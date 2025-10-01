package client

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
	"github.com/FeatureFlagsHQ/go-sdk/internal/validation"
	"github.com/google/uuid"
)

type Client struct {
	clientID      string
	clientSecret  string
	apiBaseURL    string
	environment   string
	timeout       time.Duration
	maxRetries    int
	offlineMode   bool
	enableMetrics bool
	onFlagChange  func(flagName string, oldValue, newValue interface{})

	flags          map[string]Flag
	sessionID      string
	logsQueue      chan LogEntry
	stats          Stats
	circuitBreaker CircuitBreaker
	rateLimits     map[string]RateLimit
	systemInfo     SystemInfo

	flagsMutex      sync.RWMutex
	statsMutex      sync.Mutex
	rateLimitsMutex sync.Mutex
	stopChan        chan struct{}
	wg              sync.WaitGroup
	initComplete    chan struct{}

	httpClient *http.Client
}

func NewClient(config Config) (*Client, error) {
	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	clientID, err := validation.ValidateString(config.ClientID, "client_id", MaxUserIDLength)
	if err != nil {
		return nil, err
	}

	clientSecret, err := validation.ValidateString(config.ClientSecret, "client_secret", MaxUserIDLength)
	if err != nil {
		return nil, err
	}

	apiBaseURL, err := validation.ValidateURL(config.APIBaseURL)
	if err != nil {
		return nil, err
	}

	environment, err := validation.ValidateString(config.Environment, "environment", MaxUserIDLength)
	if err != nil {
		return nil, err
	}

	client := &Client{
		clientID:      clientID,
		clientSecret:  clientSecret,
		apiBaseURL:    apiBaseURL,
		environment:   environment,
		timeout:       config.Timeout,
		maxRetries:    config.MaxRetries,
		offlineMode:   config.OfflineMode,
		enableMetrics: config.EnableMetrics,
		onFlagChange:  config.OnFlagChange,
		flags:         make(map[string]Flag),
		sessionID:     uuid.New().String(),
		logsQueue:     make(chan LogEntry, LogsQueueSize),
		rateLimits:    make(map[string]RateLimit),
		stopChan:      make(chan struct{}),
		initComplete:  make(chan struct{}),
		stats: Stats{
			UniqueUsers:         make(map[string]struct{}),
			UniqueFlagsAccessed: make(map[string]struct{}),
			EvaluationTimes: EvaluationTimes{
				MinMs: math.Inf(1),
			},
		},
		circuitBreaker: CircuitBreaker{
			State:            "closed",
			FailureThreshold: CircuitBreakerFailureThreshold,
			RecoveryTimeout:  int(CircuitBreakerRecoveryTimeout.Seconds()),
		},
		systemInfo: utils.GetSystemInfo(),
	}

	client.httpClient = &http.Client{
		Timeout: config.Timeout,
		Transport: &http.Transport{
			MaxIdleConns:        MaxIdleConns,
			MaxIdleConnsPerHost: MaxIdleConnsPerHost,
			IdleConnTimeout:     IdleConnTimeout,
		},
	}

	go client.initialize()

	return client, nil
}

func (c *Client) initialize() {
	defer close(c.initComplete)

	if !c.offlineMode {
		if flags := c.fetchFlags(); flags != nil {
			c.flagsMutex.Lock()
			c.flags = flags
			c.flagsMutex.Unlock()
		}

		c.wg.Add(1)
		go c.pollingWorker()

		if c.enableMetrics {
			c.wg.Add(1)
			go c.logUploadWorker()
		}
	}

	logger.GetLogger().Info("SDK initialized successfully")
}

func (c *Client) checkCircuitBreaker() bool {
	if c.circuitBreaker.State == "open" {
		if !c.circuitBreaker.LastFailureTime.IsZero() &&
			time.Since(c.circuitBreaker.LastFailureTime).Seconds() > float64(c.circuitBreaker.RecoveryTimeout) {
			c.circuitBreaker.State = "half-open"
			logger.GetLogger().Info("Circuit breaker moved to half-open state")
			return true
		}
		return false
	}
	return true
}

func (c *Client) recordAPISuccess() {
	c.statsMutex.Lock()
	c.stats.APICalls.Successful++
	c.stats.APICalls.Total++
	c.statsMutex.Unlock()

	if c.circuitBreaker.State == "half-open" {
		c.circuitBreaker.State = "closed"
		c.circuitBreaker.FailureCount = 0
		logger.GetLogger().Info("Circuit breaker closed after successful call")
	}
}

func (c *Client) recordAPIFailure(errorType string) {
	c.statsMutex.Lock()
	c.stats.APICalls.Failed++
	c.stats.APICalls.Total++
	switch errorType {
	case "network_errors":
		c.stats.Errors.NetworkErrors++
	case "auth_errors":
		c.stats.Errors.AuthErrors++
	default:
		c.stats.Errors.OtherErrors++
	}
	c.statsMutex.Unlock()

	c.circuitBreaker.FailureCount++
	c.circuitBreaker.LastFailureTime = time.Now()

	if c.circuitBreaker.FailureCount >= c.circuitBreaker.FailureThreshold {
		c.circuitBreaker.State = "open"
		logger.GetLogger().Warning("Circuit breaker opened due to repeated failures")
	}
}

func (c *Client) rateLimitCheck(userID string) bool {
	if c.offlineMode {
		return true
	}

	c.rateLimitsMutex.Lock()
	defer c.rateLimitsMutex.Unlock()

	currentTime := time.Now()

	newRateLimits := make(map[string]RateLimit)
	for uid, limit := range c.rateLimits {
		if currentTime.Sub(limit.LastTime) < RateLimitWindow {
			newRateLimits[uid] = limit
		}
	}
	c.rateLimits = newRateLimits

	if limit, exists := c.rateLimits[userID]; exists {
		if currentTime.Sub(limit.LastTime) < RateLimitWindow {
			if limit.Count > RateLimitMaxCount {
				logger.GetLogger().Warning(fmt.Sprintf("Rate limit exceeded for user: %s", userID))
				return false
			}
			c.rateLimits[userID] = RateLimit{Count: limit.Count + 1, LastTime: currentTime}
		} else {
			c.rateLimits[userID] = RateLimit{Count: 1, LastTime: currentTime}
		}
	} else {
		c.rateLimits[userID] = RateLimit{Count: 1, LastTime: currentTime}
	}

	return true
}

func (c *Client) logAccess(userID, flagName string, flagValue interface{}, evaluationContext EvaluationContext, segments map[string]interface{}) {
	if !c.enableMetrics {
		return
	}

	if segments == nil {
		segments = make(map[string]interface{})
	}

	logEntry := LogEntry{
		UserID:            userID,
		FlagName:          flagName,
		FlagValue:         flagValue,
		Timestamp:         time.Now().UTC().Format(time.RFC3339),
		SessionID:         c.sessionID,
		EvaluationTimeMs:  evaluationContext.TotalSDKTimeMs,
		EvaluationContext: evaluationContext,
		Segments:          segments,
		Metadata: map[string]interface{}{
			"sdk_version": SDKVersion,
			"environment": c.environment,
		},
	}

	select {
	case c.logsQueue <- logEntry:
	default:
	}

	c.statsMutex.Lock()
	c.stats.TotalUserAccesses++
	c.stats.UniqueUsers[userID] = struct{}{}
	c.stats.UniqueFlagsAccessed[flagName] = struct{}{}

	if c.stats.TotalUserAccesses%StatsCleanupInterval == 0 {
		go c.cleanupOldStats()
	}
	c.statsMutex.Unlock()
}

func (c *Client) cleanupOldStats() {
	c.statsMutex.Lock()
	defer c.statsMutex.Unlock()

	if len(c.stats.UniqueUsers) > MaxUniqueUsersTracked {
		newUsers := make(map[string]struct{})
		count := 0
		for user := range c.stats.UniqueUsers {
			if count >= MaxUniqueUsersTracked {
				break
			}
			newUsers[user] = struct{}{}
			count++
		}
		c.stats.UniqueUsers = newUsers
		logger.GetLogger().Info(fmt.Sprintf("Cleaned up old user stats, keeping %d most recent", MaxUniqueUsersTracked))
	}

	if len(c.stats.UniqueFlagsAccessed) > MaxUniqueFlagsTracked {
		newFlags := make(map[string]struct{})
		count := 0
		for flag := range c.stats.UniqueFlagsAccessed {
			if count >= MaxUniqueFlagsTracked {
				break
			}
			newFlags[flag] = struct{}{}
			count++
		}
		c.stats.UniqueFlagsAccessed = newFlags
		logger.GetLogger().Info(fmt.Sprintf("Cleaned up old flag stats, keeping %d most recent", MaxUniqueFlagsTracked))
	}
}

func (c *Client) Get(userID, flagName string, defaultValue interface{}, segments map[string]interface{}) interface{} {
	select {
	case <-c.initComplete:
	case <-time.After(ShutdownTimeout):
		logger.GetLogger().Warning("Initialization still in progress, proceeding anyway")
	}

	validatedUserID, err := validation.ValidateUserID(userID)
	if err != nil {
		logger.GetLogger().Error(fmt.Sprintf("Input validation failed: %v", err))
		return defaultValue
	}

	validatedFlagName, err := validation.ValidateFlagName(flagName)
	if err != nil {
		logger.GetLogger().Error(fmt.Sprintf("Input validation failed: %v", err))
		return defaultValue
	}

	if segments != nil {
		cleanSegments := make(map[string]interface{})
		for key, value := range segments {
			if len(key) <= MaxSegmentKeyLength {
				if cleanKey, err := validation.ValidateString(key, "segment_key", MaxSegmentKeyLength); err == nil {
					cleanSegments[cleanKey] = value
				}
			}
		}
		segments = cleanSegments
	}

	if !c.offlineMode && !c.rateLimitCheck(validatedUserID) {
		logger.GetLogger().Warning(fmt.Sprintf("Request blocked due to rate limiting: %s", validatedUserID))
		return defaultValue
	}

	c.flagsMutex.RLock()
	flag, exists := c.flags[validatedFlagName]
	c.flagsMutex.RUnlock()

	var result interface{}
	var evaluationContext EvaluationContext

	if !exists {
		result = defaultValue
		evaluationContext = EvaluationContext{
			FlagFound:        false,
			DefaultValueUsed: true,
			Reason:           "flag_not_found",
		}
	} else {
		result, evaluationContext = c.evaluateFlag(flag, validatedUserID, segments)

		if evaluationContext.DefaultValueUsed && defaultValue != nil {
			result = defaultValue
		}
	}

	c.logAccess(validatedUserID, validatedFlagName, result, evaluationContext, segments)

	return result
}

func (c *Client) GetBool(userID, flagName string, defaultValue bool, segments map[string]interface{}) bool {
	value := c.Get(userID, flagName, defaultValue, segments)
	if b, ok := value.(bool); ok {
		return b
	}
	if str, ok := value.(string); ok {
		return utils.ToBool(str)
	}
	if value != nil {
		return utils.ToBool(value)
	}
	return defaultValue
}

func (c *Client) GetString(userID, flagName string, defaultValue string, segments map[string]interface{}) string {
	value := c.Get(userID, flagName, defaultValue, segments)
	if value != nil {
		return fmt.Sprintf("%v", value)
	}
	return defaultValue
}

func (c *Client) GetInt(userID, flagName string, defaultValue int, segments map[string]interface{}) int {
	value := c.Get(userID, flagName, defaultValue, segments)
	if value != nil {
		if v, err := utils.ToInt(value); err == nil {
			return v
		}
	}
	return defaultValue
}

func (c *Client) GetFloat(userID, flagName string, defaultValue float64, segments map[string]interface{}) float64 {
	value := c.Get(userID, flagName, defaultValue, segments)
	if value != nil {
		if v, err := utils.ToFloat(value); err == nil {
			return v
		}
	}
	return defaultValue
}

func (c *Client) GetJSON(userID, flagName string, defaultValue interface{}, segments map[string]interface{}) interface{} {
	if defaultValue == nil {
		defaultValue = map[string]interface{}{}
	}

	value := c.Get(userID, flagName, defaultValue, segments)

	if v, ok := value.(map[string]interface{}); ok {
		return v
	}
	if v, ok := value.([]interface{}); ok {
		return v
	}
	if str, ok := value.(string); ok {
		var result interface{}
		if err := json.Unmarshal([]byte(str), &result); err == nil {
			return result
		}
	}

	return defaultValue
}

func (c *Client) IsFlagEnabledForUser(userID, flagName string, segments map[string]interface{}) bool {
	return c.GetBool(userID, flagName, false, segments)
}

func (c *Client) GetUserFlags(userID string, segments map[string]interface{}, flagKeys []string) map[string]interface{} {
	validatedUserID, err := validation.ValidateUserID(userID)
	if err != nil {
		logger.GetLogger().Error(fmt.Sprintf("Invalid user_id: %v", err))
		return map[string]interface{}{}
	}

	userFlags := make(map[string]interface{})

	c.flagsMutex.RLock()
	flagsToEvaluate := make(map[string]Flag)
	if flagKeys != nil && len(flagKeys) > 0 {
		for _, key := range flagKeys {
			if validatedKey, err := validation.ValidateFlagName(key); err == nil {
				if flag, exists := c.flags[validatedKey]; exists {
					flagsToEvaluate[validatedKey] = flag
				}
			}
		}
	} else {
		for k, v := range c.flags {
			flagsToEvaluate[k] = v
		}
	}
	c.flagsMutex.RUnlock()

	for flagKey, flagData := range flagsToEvaluate {
		flagValue, evaluationContext := c.evaluateFlag(flagData, validatedUserID, segments)
		userFlags[flagKey] = flagValue
		c.logAccess(validatedUserID, flagKey, flagValue, evaluationContext, segments)
	}

	return userFlags
}

func (c *Client) GetAllFlags() map[string]Flag {
	c.flagsMutex.RLock()
	defer c.flagsMutex.RUnlock()

	result := make(map[string]Flag, len(c.flags))
	for name, data := range c.flags {
		result[name] = data
	}
	return result
}

func (c *Client) RefreshFlags() bool {
	if c.offlineMode {
		logger.GetLogger().Warning("Cannot refresh flags in offline mode")
		return false
	}

	if newFlags := c.fetchFlags(); newFlags != nil {
		c.flagsMutex.Lock()
		for k, v := range newFlags {
			c.flags[k] = v
		}
		c.flagsMutex.Unlock()

		now := time.Now()
		c.statsMutex.Lock()
		c.stats.LastSync = &now
		c.statsMutex.Unlock()

		logger.GetLogger().Info("Flags manually refreshed")
		return true
	}

	logger.GetLogger().Error("Manual refresh failed")
	return false
}

func (c *Client) FlushLogs() bool {
	if c.offlineMode || !c.enableMetrics {
		logger.GetLogger().Warning("Cannot flush logs in offline mode or with metrics disabled")
		return false
	}

	c.uploadLogs()
	logger.GetLogger().Info("Logs manually flushed")
	return true
}

func (c *Client) GetStats() map[string]interface{} {
	c.statsMutex.Lock()
	defer c.statsMutex.Unlock()

	avgMs := float64(0)
	if c.stats.EvaluationTimes.Count > 0 {
		avgMs = c.stats.EvaluationTimes.TotalMs / float64(c.stats.EvaluationTimes.Count)
	}

	minMs := c.stats.EvaluationTimes.MinMs
	if math.IsInf(minMs, 1) {
		minMs = 0
	}

	c.flagsMutex.RLock()
	cachedFlagsCount := len(c.flags)
	c.flagsMutex.RUnlock()

	return map[string]interface{}{
		"total_user_accesses": c.stats.TotalUserAccesses,
		"unique_users_count":  len(c.stats.UniqueUsers),
		"unique_flags_count":  len(c.stats.UniqueFlagsAccessed),
		"segment_matches":     c.stats.SegmentMatches,
		"rollout_evaluations": c.stats.RolloutEvaluations,
		"last_sync":           c.stats.LastSync,
		"last_log_upload":     c.stats.LastLogUpload,
		"api_calls":           c.stats.APICalls,
		"errors":              c.stats.Errors,
		"session_id":          c.sessionID,
		"cached_flags_count":  cachedFlagsCount,
		"pending_user_logs":   len(c.logsQueue),
		"circuit_breaker": map[string]interface{}{
			"state":         c.circuitBreaker.State,
			"failure_count": c.circuitBreaker.FailureCount,
		},
		"evaluation_times": map[string]interface{}{
			"avg_ms":   avgMs,
			"min_ms":   minMs,
			"max_ms":   c.stats.EvaluationTimes.MaxMs,
			"total_ms": c.stats.EvaluationTimes.TotalMs,
			"count":    c.stats.EvaluationTimes.Count,
		},
		"configuration": map[string]interface{}{
			"polling_interval":    PollingInterval.String(),
			"log_upload_interval": LogUploadInterval.String(),
			"offline_mode":        c.offlineMode,
			"enable_metrics":      c.enableMetrics,
			"environment":         c.environment,
		},
	}
}

func (c *Client) GetHealthCheck() map[string]interface{} {
	c.flagsMutex.RLock()
	cachedFlagsCount := len(c.flags)
	c.flagsMutex.RUnlock()

	status := "healthy"
	if c.circuitBreaker.State == "open" {
		status = "degraded"
	}

	initComplete := false
	select {
	case <-c.initComplete:
		initComplete = true
	default:
		status = "initializing"
	}

	return map[string]interface{}{
		"status":             status,
		"sdk_version":        SDKVersion,
		"api_base_url":       c.apiBaseURL,
		"cached_flags_count": cachedFlagsCount,
		"session_id":         c.sessionID,
		"environment":        c.environment,
		"offline_mode":       c.offlineMode,
		"last_sync":          c.stats.LastSync,
		"circuit_breaker": map[string]interface{}{
			"state":         c.circuitBreaker.State,
			"failure_count": c.circuitBreaker.FailureCount,
		},
		"system_info":             c.systemInfo,
		"initialization_complete": initComplete,
	}
}

func (c *Client) Shutdown() {
	logger.GetLogger().Info("Shutting down SDK...")

	close(c.stopChan)

	if c.enableMetrics && !c.offlineMode {
		c.uploadLogs()
	}

	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		logger.GetLogger().Debug("All workers stopped gracefully")
	case <-time.After(ShutdownTimeout):
		logger.GetLogger().Warning("Shutdown timeout - some workers may still be running")
	}

	if c.httpClient != nil {
		if transport, ok := c.httpClient.Transport.(*http.Transport); ok {
			transport.CloseIdleConnections()
		}
	}

	logger.GetLogger().Info("SDK shutdown complete")
}
