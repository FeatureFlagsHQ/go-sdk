package client

import (
	"fmt"
	"strings"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
)

func (c *Client) evaluateFlag(flag Flag, userID string, segments map[string]interface{}) (interface{}, EvaluationContext) {
	startTime := time.Now()

	context := EvaluationContext{
		FlagActive:       flag.IsActive,
		FlagFound:        true,
		DefaultValueUsed: false,
		Reason:           "active_flag",
	}

	if !flag.IsActive {
		context.DefaultValueUsed = true
		context.Reason = "flag_inactive"
		value := utils.GetDefaultValue(flag.Type)
		context.TotalSDKTimeMs = float64(time.Since(startTime).Nanoseconds()) / 1e6
		return value, context
	}

	if len(flag.Segments) > 0 {
		activeSegments := make([]map[string]interface{}, 0)
		for _, segment := range flag.Segments {
			if isActive, ok := segment["is_active"].(bool); !ok || isActive {
				activeSegments = append(activeSegments, segment)
			}
		}

		if len(activeSegments) > 0 {
			segmentsMatched := make([]string, 0)
			segmentsEvaluated := make([]string, 0)

			for _, segment := range activeSegments {
				if segmentName, ok := segment["name"].(string); ok {
					segmentsEvaluated = append(segmentsEvaluated, segmentName)
					if c.checkSegmentMatch(segment, segments) {
						segmentsMatched = append(segmentsMatched, segmentName)
					}
				}
			}

			context.SegmentsMatched = segmentsMatched
			context.SegmentsEvaluated = segmentsEvaluated

			c.statsMutex.Lock()
			c.stats.SegmentMatches += int64(len(segmentsMatched))
			c.statsMutex.Unlock()

			if len(segmentsMatched) == 0 {
				context.DefaultValueUsed = true
				context.Reason = "segment_not_matched"
				value := utils.GetDefaultValue(flag.Type)
				context.TotalSDKTimeMs = float64(time.Since(startTime).Nanoseconds()) / 1e6
				return value, context
			}
		}
	}

	rolloutPercentage := DefaultRolloutPercentage
	if rollout, ok := flag.Rollout["percentage"]; ok {
		switch v := rollout.(type) {
		case float64:
			rolloutPercentage = v
		case int:
			rolloutPercentage = float64(v)
		}
	}

	if rolloutPercentage < DefaultRolloutPercentage {
		c.statsMutex.Lock()
		c.stats.RolloutEvaluations++
		c.statsMutex.Unlock()

		userHash := utils.GetUserHash(flag.Name, userID)
		userPercentage := float64(userHash % HashModulo)

		if userPercentage < rolloutPercentage {
			context.RolloutQualified = true
			context.Reason = "rollout_qualified"
		} else {
			context.DefaultValueUsed = true
			context.Reason = "rollout_not_qualified"
			value := utils.GetDefaultValue(flag.Type)
			context.TotalSDKTimeMs = float64(time.Since(startTime).Nanoseconds()) / 1e6
			return value, context
		}
	}

	value := utils.ConvertValue(flag.Value, flag.Type)
	evaluationTime := float64(time.Since(startTime).Nanoseconds()) / 1e6
	context.TotalSDKTimeMs = evaluationTime

	c.statsMutex.Lock()
	c.stats.EvaluationTimes.TotalMs += evaluationTime
	c.stats.EvaluationTimes.Count++
	if evaluationTime < c.stats.EvaluationTimes.MinMs {
		c.stats.EvaluationTimes.MinMs = evaluationTime
	}
	if evaluationTime > c.stats.EvaluationTimes.MaxMs {
		c.stats.EvaluationTimes.MaxMs = evaluationTime
	}
	c.statsMutex.Unlock()

	return value, context
}

func (c *Client) checkSegmentMatch(segment map[string]interface{}, userSegments map[string]interface{}) bool {
	segmentName, ok := segment["name"].(string)
	if !ok || segmentName == "" {
		return false
	}

	userValue, exists := userSegments[segmentName]
	if !exists {
		return false
	}

	comparator, ok := segment["comparator"].(string)
	if !ok {
		comparator = "=="
	}

	segmentValue := segment["value"]
	segmentType, ok := segment["type"].(string)
	if !ok {
		segmentType = "str"
	}

	switch segmentType {
	case "int", "integer":
		userVal, err1 := utils.ToInt(userValue)
		segVal, err2 := utils.ToInt(segmentValue)
		if err1 != nil || err2 != nil {
			return false
		}
		return c.compareTyped(userVal, segVal, comparator)

	case "float":
		userVal, err1 := utils.ToFloat(userValue)
		segVal, err2 := utils.ToFloat(segmentValue)
		if err1 != nil || err2 != nil {
			return false
		}
		return c.compareTyped(userVal, segVal, comparator)

	case "bool", "boolean":
		userVal := utils.ToBool(userValue)
		segVal := utils.ToBool(segmentValue)
		return c.compareTyped(userVal, segVal, comparator)

	default:
		userVal := fmt.Sprintf("%v", userValue)
		segVal := fmt.Sprintf("%v", segmentValue)
		return c.compareTyped(userVal, segVal, comparator)
	}
}

func (c *Client) compareTyped(userVal, segVal interface{}, comparator string) bool {
	switch comparator {
	case "==":
		return userVal == segVal
	case "!=":
		return userVal != segVal
	case ">":
		return utils.IsGreater(userVal, segVal)
	case "<":
		return utils.IsLess(userVal, segVal)
	case ">=":
		return utils.IsGreater(userVal, segVal) || userVal == segVal
	case "<=":
		return utils.IsLess(userVal, segVal) || userVal == segVal
	case "contains":
		userStr := fmt.Sprintf("%v", userVal)
		segStr := fmt.Sprintf("%v", segVal)
		return strings.Contains(userStr, segStr)
	default:
		return false
	}
}
