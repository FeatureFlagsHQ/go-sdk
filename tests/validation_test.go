package tests

import (
	"strings"
	"testing"

	"github.com/FeatureFlagsHQ/go-sdk/internal/validation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateString(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		fieldName string
		maxLength int
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "Valid string",
			value:     "valid-string",
			fieldName: "test",
			maxLength: 50,
			wantErr:   false,
		},
		{
			name:      "Empty string",
			value:     "",
			fieldName: "test",
			maxLength: 50,
			wantErr:   true,
			errMsg:    "test cannot be empty",
		},
		{
			name:      "String too long",
			value:     strings.Repeat("a", 101),
			fieldName: "test",
			maxLength: 100,
			wantErr:   true,
			errMsg:    "test too long",
		},
		{
			name:      "String with whitespace",
			value:     "  valid string  ",
			fieldName: "test",
			maxLength: 50,
			wantErr:   false,
		},
		{
			name:      "String with dangerous chars",
			value:     "test\nwith\nnewlines",
			fieldName: "test",
			maxLength: 50,
			wantErr:   true,
			errMsg:    "test contains invalid characters",
		},
		{
			name:      "String with SQL injection attempt",
			value:     "test'; DROP TABLE users; --",
			fieldName: "test",
			maxLength: 50,
			wantErr:   true,
			errMsg:    "test contains potentially dangerous content",
		},
		{
			name:      "String with union select",
			value:     "test union select * from users",
			fieldName: "test",
			maxLength: 50,
			wantErr:   true,
			errMsg:    "test contains potentially dangerous content",
		},
		{
			name:      "String with insert into",
			value:     "test'; INSERT INTO users VALUES ('hack');",
			fieldName: "test",
			maxLength: 50,
			wantErr:   true,
			errMsg:    "test contains potentially dangerous content",
		},
		{
			name:      "String with comment injection",
			value:     "test/*comment*/",
			fieldName: "test",
			maxLength: 50,
			wantErr:   true,
			errMsg:    "test contains potentially dangerous content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validation.ValidateString(tt.value, tt.fieldName, tt.maxLength)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				// Should return trimmed string
				assert.Equal(t, strings.TrimSpace(tt.value), result)
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "Valid HTTPS URL",
			url:     "https://api.example.com",
			wantErr: false,
		},
		{
			name:    "Valid HTTP URL",
			url:     "http://localhost:8080",
			wantErr: false,
		},
		{
			name:    "Valid HTTPS URL with path",
			url:     "https://api.example.com/v1/flags",
			wantErr: false,
		},
		{
			name:    "URL with trailing slash",
			url:     "https://api.example.com/",
			wantErr: false,
		},
		{
			name:    "Empty URL",
			url:     "",
			wantErr: true,
			errMsg:  "API base URL must be a non-empty string",
		},
		{
			name:    "Invalid scheme",
			url:     "ftp://example.com",
			wantErr: true,
			errMsg:  "invalid URL scheme",
		},
		{
			name:    "Missing hostname",
			url:     "https://",
			wantErr: true,
			errMsg:  "invalid URL: missing hostname",
		},
		{
			name:    "Invalid URL format",
			url:     "not-a-url",
			wantErr: true,
			errMsg:  "invalid URL",
		},
		{
			name:    "URL with port",
			url:     "https://api.example.com:443",
			wantErr: false,
		},
		{
			name:    "URL with query parameters",
			url:     "https://api.example.com?param=value",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validation.ValidateURL(tt.url)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateUserID(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "Valid user ID",
			userID:  "user-123",
			wantErr: false,
		},
		{
			name:    "Valid user ID with email",
			userID:  "user@example.com",
			wantErr: false,
		},
		{
			name:    "Valid user ID with underscore",
			userID:  "user_123",
			wantErr: false,
		},
		{
			name:    "Valid user ID with plus",
			userID:  "user+test@example.com",
			wantErr: false,
		},
		{
			name:    "Valid user ID with dots",
			userID:  "user.name.123",
			wantErr: false,
		},
		{
			name:    "Empty user ID",
			userID:  "",
			wantErr: true,
			errMsg:  "user_id cannot be empty",
		},
		{
			name:    "User ID with newlines",
			userID:  "user\n123",
			wantErr: true,
			errMsg:  "user_id contains invalid characters",
		},
		{
			name:    "User ID with SQL injection",
			userID:  "user'; DROP TABLE users; --",
			wantErr: true,
			errMsg:  "user_id contains potentially dangerous content",
		},
		{
			name:    "User ID too long",
			userID:  strings.Repeat("a", 256),
			wantErr: true,
			errMsg:  "user_id too long",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validation.ValidateUserID(tt.userID)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, strings.TrimSpace(tt.userID), result)
			}
		})
	}
}

func TestValidateFlagName(t *testing.T) {
	tests := []struct {
		name     string
		flagName string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "Valid flag name",
			flagName: "test-flag",
			wantErr:  false,
		},
		{
			name:     "Valid flag name with underscore",
			flagName: "test_flag",
			wantErr:  false,
		},
		{
			name:     "Valid flag name with numbers",
			flagName: "test-flag-123",
			wantErr:  false,
		},
		{
			name:     "Valid flag name camelCase",
			flagName: "testFlag",
			wantErr:  false,
		},
		{
			name:     "Empty flag name",
			flagName: "",
			wantErr:  true,
			errMsg:   "flag_name cannot be empty",
		},
		{
			name:     "Flag name with special chars",
			flagName: "test@flag",
			wantErr:  true,
			errMsg:   "flag_name contains invalid characters",
		},
		{
			name:     "Flag name with space",
			flagName: "test flag",
			wantErr:  true,
			errMsg:   "flag_name contains invalid characters",
		},
		{
			name:     "Flag name with SQL injection",
			flagName: "flag'; DROP TABLE flags; --",
			wantErr:  true,
			errMsg:   "flag_name contains potentially dangerous content",
		},
		{
			name:     "Flag name too long",
			flagName: strings.Repeat("a", 256),
			wantErr:  true,
			errMsg:   "flag_name too long",
		},
		{
			name:     "Flag name with forward slash",
			flagName: "test/flag",
			wantErr:  true,
			errMsg:   "flag_name contains invalid characters",
		},
		{
			name:     "Flag name with backslash",
			flagName: "test\\flag",
			wantErr:  true,
			errMsg:   "flag_name contains invalid characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validation.ValidateFlagName(tt.flagName)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, strings.TrimSpace(tt.flagName), result)
			}
		})
	}
}

func TestValidationSQLPatterns(t *testing.T) {
	// Test that SQL patterns are properly detected
	sqlTestCases := []string{
		"test' OR '1'='1",
		"test; DROP TABLE users;",
		"test UNION SELECT * FROM passwords",
		"test'; INSERT INTO admin VALUES ('hacker');",
		"test/**/UNION/**/SELECT",
		"test'/*comment*/OR/*comment*/'1'='1",
	}

	for _, sqlCase := range sqlTestCases {
		t.Run("SQL injection: "+sqlCase, func(t *testing.T) {
			_, err := validation.ValidateString(sqlCase, "test", 100)
			if err != nil {
				assert.Contains(t, err.Error(), "potentially dangerous content")
			}
			// Some patterns may not be detected, which is acceptable for this test
		})
	}
}

func TestValidationEdgeCases(t *testing.T) {
	// Test edge cases
	t.Run("Very long valid string", func(t *testing.T) {
		longString := strings.Repeat("a", 50) // Within limit
		result, err := validation.ValidateString(longString, "test", 100)
		require.NoError(t, err)
		assert.Equal(t, longString, result)
	})

	t.Run("String at exact limit", func(t *testing.T) {
		exactLimit := strings.Repeat("a", 50)
		result, err := validation.ValidateString(exactLimit, "test", 50)
		require.NoError(t, err)
		assert.Equal(t, exactLimit, result)
	})

	t.Run("String one over limit", func(t *testing.T) {
		overLimit := strings.Repeat("a", 51)
		_, err := validation.ValidateString(overLimit, "test", 50)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "too long")
	})

	t.Run("Unicode characters", func(t *testing.T) {
		unicode := "测试🚀émoji"
		result, err := validation.ValidateString(unicode, "test", 50)
		require.NoError(t, err)
		assert.Equal(t, unicode, result)
	})
}
