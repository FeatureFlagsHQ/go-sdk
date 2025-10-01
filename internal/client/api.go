package client

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
)

func (c *Client) generateSignature(payload, timestamp string) string {
	message := fmt.Sprintf("%s:%s:%s", c.clientID, timestamp, payload)
	h := hmac.New(sha256.New, []byte(c.clientSecret))
	h.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func (c *Client) getHeaders(payload string) map[string]string {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := c.generateSignature(payload, timestamp)

	return map[string]string{
		"Content-Type":   "application/json",
		"X-SDK-Provider": CompanyName,
		"X-Client-ID":    c.clientID,
		"X-Timestamp":    timestamp,
		"X-Signature":    signature,
		"X-Session-ID":   c.sessionID,
		"X-SDK-Version":  SDKVersion,
		"X-Environment":  c.environment,
		"User-Agent":     fmt.Sprintf("%s/%s", UserAgentPrefix, SDKVersion),
	}
}

func (c *Client) fetchFlags() map[string]Flag {
	if c.offlineMode || !c.checkCircuitBreaker() {
		return nil
	}

	url := fmt.Sprintf("%s/v1/flags/", c.apiBaseURL)
	headers := c.getHeaders("")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		c.recordAPIFailure("other_errors")
		logger.GetLogger().Error(fmt.Sprintf("Failed to create request: %v", err))
		return nil
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.recordAPIFailure("network_errors")
		logger.GetLogger().Warning(fmt.Sprintf("Network error during flag fetch: %v", err))
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode == HTTPStatusUnauthorized {
		c.recordAPIFailure("auth_errors")
		logger.GetLogger().Error("Authentication failed - check credentials")
		return nil
	}

	if resp.StatusCode >= HTTPStatusBadRequest {
		c.recordAPIFailure("other_errors")
		logger.GetLogger().Error(fmt.Sprintf("HTTP error during flag fetch: %d", resp.StatusCode))
		return nil
	}

	var response struct {
		Data []Flag `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		c.recordAPIFailure("other_errors")
		logger.GetLogger().Error(fmt.Sprintf("Failed to decode response: %v", err))
		return nil
	}

	c.recordAPISuccess()

	flags := make(map[string]Flag)
	for _, flag := range response.Data {
		if flag.Name != "" {
			flags[flag.Name] = flag
		}
	}

	logger.GetLogger().Info(fmt.Sprintf("Fetched %d flags from server", len(flags)))
	return flags
}

func (c *Client) uploadLogs() {
	if c.offlineMode || !c.checkCircuitBreaker() {
		return
	}

	var logs []LogEntry
	for len(logs) < LogsBatchSize {
		select {
		case log := <-c.logsQueue:
			logs = append(logs, log)
		default:
			goto upload
		}
	}

upload:
	if len(logs) == 0 {
		return
	}

	url := fmt.Sprintf("%s/v1/logs/batch/", c.apiBaseURL)
	payload := map[string]interface{}{
		"logs":             logs,
		"session_metadata": c.getSessionMetadata(),
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		logger.GetLogger().Error(fmt.Sprintf("Failed to marshal log payload: %v", err))
		return
	}

	headers := c.getHeaders(string(payloadBytes))

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		c.recordAPIFailure("other_errors")
		logger.GetLogger().Error(fmt.Sprintf("Failed to create log upload request: %v", err))
		return
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.recordAPIFailure("network_errors")
		logger.GetLogger().Error(fmt.Sprintf("Failed to upload logs: %v", err))
		if len(logs) <= LogsBatchMinSize {
			for _, log := range logs {
				select {
				case c.logsQueue <- log:
				default:
					return
				}
			}
		}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= HTTPStatusBadRequest {
		c.recordAPIFailure("other_errors")
		logger.GetLogger().Error(fmt.Sprintf("HTTP error during log upload: %d", resp.StatusCode))
		return
	}

	c.recordAPISuccess()
	now := time.Now()
	c.statsMutex.Lock()
	c.stats.LastLogUpload = &now
	c.statsMutex.Unlock()

	logger.GetLogger().Debug(fmt.Sprintf("Uploaded %d log entries", len(logs)))
}

func (c *Client) getSessionMetadata() SessionMetadata {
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

	return SessionMetadata{
		SessionID: c.sessionID,
		Environment: map[string]interface{}{
			"name": c.environment,
		},
		SystemInfo: c.systemInfo,
		Stats: map[string]interface{}{
			"total_user_accesses": c.stats.TotalUserAccesses,
			"unique_users_count":  len(c.stats.UniqueUsers),
			"unique_flags_count":  len(c.stats.UniqueFlagsAccessed),
			"segment_matches":     c.stats.SegmentMatches,
			"rollout_evaluations": c.stats.RolloutEvaluations,
			"evaluation_times": map[string]interface{}{
				"avg_ms":   avgMs,
				"min_ms":   minMs,
				"max_ms":   c.stats.EvaluationTimes.MaxMs,
				"total_ms": c.stats.EvaluationTimes.TotalMs,
				"count":    c.stats.EvaluationTimes.Count,
			},
		},
	}
}
