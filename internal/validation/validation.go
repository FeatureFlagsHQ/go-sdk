package validation

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
)

var (
	sqlPatterns    = []string{"--", ";", "/*", "*/", "union", "select", "insert", "delete", "update", "drop"}
	dangerousChars = []string{"\n", "\r", "\x00", "\t", "\x1b"}
)

func ValidateString(value, fieldName string, maxLength int) (string, error) {
	if value == "" {
		return "", fmt.Errorf("%s cannot be empty", fieldName)
	}

	value = strings.TrimSpace(value)
	if len(value) > maxLength {
		return "", fmt.Errorf("%s too long (max %d characters)", fieldName, maxLength)
	}

	for _, char := range dangerousChars {
		if strings.Contains(value, char) {
			return "", fmt.Errorf("%s contains invalid characters", fieldName)
		}
	}

	valueLower := strings.ToLower(value)
	for _, pattern := range sqlPatterns {
		if strings.Contains(valueLower, pattern) {
			return "", fmt.Errorf("%s contains potentially dangerous content", fieldName)
		}
	}

	return value, nil
}

func ValidateURL(urlStr string) (string, error) {
	if urlStr == "" {
		return "", fmt.Errorf("API base URL must be a non-empty string")
	}

	parsed, err := url.Parse(urlStr)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %v", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("invalid URL scheme. Only http and https are allowed")
	}

	if parsed.Host == "" {
		return "", fmt.Errorf("invalid URL: missing hostname")
	}

	return strings.TrimSuffix(urlStr, "/"), nil
}

func ValidateUserID(userID string) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("user_id cannot be empty")
	}

	validated, err := ValidateString(userID, "user_id", 255)
	if err != nil {
		return "", err
	}

	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_@\.\-\+]+$`, validated); !matched {
		logger.GetLogger().Warning(fmt.Sprintf("Potentially unsafe user_id pattern: %s...", validated[:utils.Min(50, len(validated))]))
	}

	return validated, nil
}

func ValidateFlagName(flagName string) (string, error) {
	if flagName == "" {
		return "", fmt.Errorf("flag_name cannot be empty")
	}

	validated, err := ValidateString(flagName, "flag_name", 255)
	if err != nil {
		return "", err
	}

	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9_\-]+$`, validated); !matched {
		return "", fmt.Errorf("flag_name contains invalid characters")
	}

	return validated, nil
}
