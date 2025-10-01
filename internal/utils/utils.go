package utils

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type SystemInfo struct {
	Platform    string `json:"platform"`
	GoVersion   string `json:"go_version"`
	Hostname    string `json:"hostname"`
	ProcessID   int    `json:"process_id"`
	CPUCount    int    `json:"cpu_count"`
	MemoryTotal *int64 `json:"memory_total,omitempty"`
}

func GetSystemInfo() SystemInfo {
	hostname, _ := os.Hostname()
	return SystemInfo{
		Platform:  runtime.GOOS,
		GoVersion: runtime.Version(),
		Hostname:  hostname,
		ProcessID: os.Getpid(),
		CPUCount:  runtime.NumCPU(),
	}
}

func CompareValues(a, b interface{}) bool {
	aJSON, errA := json.Marshal(a)
	bJSON, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return a == b
	}
	return string(aJSON) == string(bJSON)
}

func GetUserHash(flagName, userID string) uint32 {
	h := sha256.New()
	h.Write([]byte(fmt.Sprintf("%s:%s", flagName, userID)))
	hashBytes := h.Sum(nil)

	hash := uint32(hashBytes[0])<<24 | uint32(hashBytes[1])<<16 | uint32(hashBytes[2])<<8 | uint32(hashBytes[3])
	return hash
}

func ToInt(value interface{}) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case float64:
		return int(v), nil
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return int(f), nil
		}
		return strconv.Atoi(v)
	default:
		return 0, fmt.Errorf("cannot convert to int")
	}
}

func ToFloat(value interface{}) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case float64:
		return v, nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("cannot convert to float")
	}
}

func ToBool(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		lower := strings.ToLower(v)
		return lower == "true" || lower == "1" || lower == "yes"
	case int:
		return v != 0
	case float64:
		return v != 0
	default:
		return false
	}
}

func IsGreater(a, b interface{}) bool {
	switch va := a.(type) {
	case int:
		if vb, ok := b.(int); ok {
			return va > vb
		}
	case float64:
		if vb, ok := b.(float64); ok {
			return va > vb
		}
	case string:
		if vb, ok := b.(string); ok {
			return va > vb
		}
	}
	return false
}

func IsLess(a, b interface{}) bool {
	switch va := a.(type) {
	case int:
		if vb, ok := b.(int); ok {
			return va < vb
		}
	case float64:
		if vb, ok := b.(float64); ok {
			return va < vb
		}
	case string:
		if vb, ok := b.(string); ok {
			return va < vb
		}
	}
	return false
}

func GetDefaultValue(valueType string) interface{} {
	switch valueType {
	case "bool":
		return false
	case "int":
		return 0
	case "float":
		return 0.0
	case "json":
		return map[string]interface{}{}
	default:
		return ""
	}
}

func ConvertValue(value interface{}, valueType string) interface{} {
	switch valueType {
	case "bool":
		return ToBool(value)
	case "int":
		if v, err := ToInt(value); err == nil {
			return v
		}
		return GetDefaultValue(valueType)
	case "float":
		if v, err := ToFloat(value); err == nil {
			return v
		}
		return GetDefaultValue(valueType)
	case "json":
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
		return GetDefaultValue(valueType)
	default:
		return fmt.Sprintf("%v", value)
	}
}
