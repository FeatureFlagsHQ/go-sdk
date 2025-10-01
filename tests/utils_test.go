package tests

import (
	"testing"

	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestMin(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"a smaller", 1, 2, 1},
		{"b smaller", 5, 3, 3},
		{"equal", 4, 4, 4},
		{"negative numbers", -3, -1, -3},
		{"zero and positive", 0, 5, 0},
		{"negative and positive", -2, 3, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.Min(tt.a, tt.b)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetSystemInfo(t *testing.T) {
	info := utils.GetSystemInfo()

	// Check that we get a struct with the expected fields
	assert.NotEmpty(t, info.GoVersion)
	assert.NotEmpty(t, info.Platform)
	assert.NotZero(t, info.ProcessID)
	assert.Greater(t, info.CPUCount, 0)
}

func TestCompareValues(t *testing.T) {
	tests := []struct {
		name     string
		a, b     interface{}
		expected bool
	}{
		{"equal strings", "hello", "hello", true},
		{"different strings", "hello", "world", false},
		{"equal numbers", 42, 42, true},
		{"different numbers", 42, 43, false},
		{"equal bools", true, true, true},
		{"different bools", true, false, false},
		{"equal floats", 3.14, 3.14, true},
		{"different floats", 3.14, 2.71, false},
		{"nil values", nil, nil, true},
		{"nil vs non-nil", nil, "test", false},
		{"different types", 42, "42", false},
		{"int vs float same value", 42, 42.0, true}, // JSON comparison makes this true
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.CompareValues(tt.a, tt.b)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetUserHash(t *testing.T) {
	// Test that same input produces same hash
	hash1 := utils.GetUserHash("test-flag", "user123")
	hash2 := utils.GetUserHash("test-flag", "user123")
	assert.Equal(t, hash1, hash2)

	// Test that different inputs produce different hashes
	hash3 := utils.GetUserHash("test-flag", "user456")
	assert.NotEqual(t, hash1, hash3)

	// Test with different flag names
	hash4 := utils.GetUserHash("other-flag", "user123")
	assert.NotEqual(t, hash1, hash4)

	// Test with empty strings
	hashEmpty := utils.GetUserHash("", "")
	assert.NotZero(t, hashEmpty)
}

func TestToInt(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected int
		hasError bool
	}{
		{"int value", 42, 42, false},
		{"float64 value", 42.9, 42, false},
		{"string int", "42", 42, false},
		{"string float", "42.7", 42, false},
		{"invalid string", "abc", 0, true},
		{"nil", nil, 0, true},
		{"empty string", "", 0, true},
		{"negative string", "-42", -42, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := utils.ToInt(tt.input)
			assert.Equal(t, tt.expected, result)
			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestToFloat(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected float64
		hasError bool
	}{
		{"int value", 42, 42.0, false},
		{"float64 value", 42.7, 42.7, false},
		{"string float", "42.5", 42.5, false},
		{"string int", "42", 42.0, false},
		{"invalid string", "abc", 0.0, true},
		{"nil", nil, 0.0, true},
		{"empty string", "", 0.0, true},
		{"negative string", "-42.5", -42.5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := utils.ToFloat(tt.input)
			assert.Equal(t, tt.expected, result)
			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestToBool(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected bool
	}{
		{"bool true", true, true},
		{"bool false", false, false},
		{"string true", "true", true},
		{"string True", "True", true},
		{"string TRUE", "TRUE", true},
		{"string 1", "1", true},
		{"string yes", "yes", true},
		{"string YES", "YES", true},
		{"string false", "false", false},
		{"string False", "False", false},
		{"string 0", "0", false},
		{"string no", "no", false},
		{"string other", "maybe", false},
		{"int non-zero", 42, true},
		{"int zero", 0, false},
		{"int negative", -1, true},
		{"float non-zero", 3.14, true},
		{"float zero", 0.0, false},
		{"float negative", -1.5, true},
		{"nil", nil, false},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.ToBool(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsGreater(t *testing.T) {
	tests := []struct {
		name     string
		a, b     interface{}
		expected bool
	}{
		{"int greater", 5, 3, true},
		{"int not greater", 3, 5, false},
		{"int equal", 3, 3, false},
		{"float greater", 5.5, 3.3, true},
		{"float not greater", 3.3, 5.5, false},
		{"float equal", 3.3, 3.3, false},
		{"string greater", "z", "a", true},
		{"string not greater", "a", "z", false},
		{"string equal", "hello", "hello", false},
		{"different types", 5, "3", false},
		{"nil values", nil, nil, false},
		{"mixed types int/float", 5, 3.0, false}, // Different types
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.IsGreater(tt.a, tt.b)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsLess(t *testing.T) {
	tests := []struct {
		name     string
		a, b     interface{}
		expected bool
	}{
		{"int less", 3, 5, true},
		{"int not less", 5, 3, false},
		{"int equal", 3, 3, false},
		{"float less", 3.3, 5.5, true},
		{"float not less", 5.5, 3.3, false},
		{"float equal", 3.3, 3.3, false},
		{"string less", "a", "z", true},
		{"string not less", "z", "a", false},
		{"string equal", "hello", "hello", false},
		{"different types", 3, "5", false},
		{"nil values", nil, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.IsLess(tt.a, tt.b)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetDefaultValue(t *testing.T) {
	tests := []struct {
		name     string
		flagType string
		expected interface{}
	}{
		{"bool type", "bool", false},
		{"int type", "int", 0},
		{"float type", "float", 0.0},
		{"json type", "json", map[string]interface{}{}},
		{"string type", "string", ""},
		{"str type alias", "str", ""},
		{"unknown type", "unknown", ""},
		{"empty type", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.GetDefaultValue(tt.flagType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertValue(t *testing.T) {
	tests := []struct {
		name       string
		value      interface{}
		targetType string
		expected   interface{}
	}{
		{"bool to bool", true, "bool", true},
		{"string true to bool", "true", "bool", true},
		{"string false to bool", "false", "bool", false},
		{"int 1 to bool", 1, "bool", true},
		{"int 0 to bool", 0, "bool", false},
		{"int to int", 42, "int", 42},
		{"string to int", "42", "int", 42},
		{"invalid string to int", "abc", "int", 0},
		{"float to float", 42.5, "float", 42.5},
		{"string to float", "42.5", "float", 42.5},
		{"invalid string to float", "abc", "float", 0.0},
		{"map to json", map[string]interface{}{"key": "value"}, "json", map[string]interface{}{"key": "value"}},
		{"slice to json", []interface{}{1, 2, 3}, "json", []interface{}{1, 2, 3}},
		{"string json to json", `{"key": "value"}`, "json", map[string]interface{}{"key": "value"}},
		{"invalid json string", "invalid", "json", map[string]interface{}{}},
		{"int to string", 42, "string", "42"},
		{"float to string", 42.5, "string", "42.5"},
		{"bool to string", true, "string", "true"},
		{"unknown type", 42, "unknown", "42"},
		{"str type alias", 42, "str", "42"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.ConvertValue(tt.value, tt.targetType)
			assert.Equal(t, tt.expected, result)
		})
	}
}
