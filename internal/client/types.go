package client

import (
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
)

type SystemInfo = utils.SystemInfo

type EvaluationTimes struct {
	TotalMs float64 `json:"total_ms"`
	Count   int64   `json:"count"`
	MinMs   float64 `json:"min_ms"`
	MaxMs   float64 `json:"max_ms"`
}

type Stats struct {
	TotalUserAccesses   int64
	UniqueUsers         map[string]struct{}
	UniqueFlagsAccessed map[string]struct{}
	LastSync            *time.Time
	LastLogUpload       *time.Time
	APICalls            APICallStats
	Errors              ErrorStats
	SegmentMatches      int64
	RolloutEvaluations  int64
	EvaluationTimes     EvaluationTimes
}

type APICallStats struct {
	Successful int64 `json:"successful"`
	Failed     int64 `json:"failed"`
	Total      int64 `json:"total"`
}

type ErrorStats struct {
	NetworkErrors int64 `json:"network_errors"`
	AuthErrors    int64 `json:"auth_errors"`
	OtherErrors   int64 `json:"other_errors"`
}

type CircuitBreaker struct {
	FailureCount     int
	LastFailureTime  time.Time
	State            string // closed, open, half-open
	FailureThreshold int
	RecoveryTimeout  int
}

type RateLimit struct {
	Count    int
	LastTime time.Time
}

type EvaluationContext struct {
	FlagActive        bool     `json:"flag_active"`
	FlagFound         bool     `json:"flag_found"`
	DefaultValueUsed  bool     `json:"default_value_used"`
	SegmentsMatched   []string `json:"segments_matched"`
	SegmentsEvaluated []string `json:"segments_evaluated"`
	RolloutQualified  bool     `json:"rollout_qualified"`
	Reason            string   `json:"reason"`
	TotalSDKTimeMs    float64  `json:"total_sdk_time_ms"`
}

type LogEntry struct {
	UserID            string                 `json:"user_id"`
	FlagName          string                 `json:"flag_name"`
	FlagValue         interface{}            `json:"flag_value"`
	Timestamp         string                 `json:"timestamp"`
	SessionID         string                 `json:"session_id"`
	EvaluationTimeMs  float64                `json:"evaluation_time_ms"`
	EvaluationContext EvaluationContext      `json:"evaluation_context"`
	Segments          map[string]interface{} `json:"segments"`
	Metadata          map[string]interface{} `json:"metadata"`
}

type SessionMetadata struct {
	SessionID   string                 `json:"session_id"`
	Environment map[string]interface{} `json:"environment"`
	SystemInfo  SystemInfo             `json:"system_info"`
	Stats       map[string]interface{} `json:"stats"`
}

type Flag struct {
	Name     string                   `json:"name"`
	Value    interface{}              `json:"value"`
	Type     string                   `json:"type"`
	IsActive bool                     `json:"is_active"`
	Rollout  map[string]interface{}   `json:"rollout,omitempty"`
	Segments []map[string]interface{} `json:"segments,omitempty"`
}
