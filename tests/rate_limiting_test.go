package tests

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimitingBasic(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	userID := "rate-test-user"

	// Make many requests within rate limit window
	for i := 0; i < 100; i++ {
		result := c.GetBool(userID, "test-flag", false, map[string]interface{}{
			"request_id": i,
		})
		assert.False(t, result) // Default value in offline mode
	}

	stats := c.GetStats()
	assert.Equal(t, int64(100), stats["total_user_accesses"].(int64))
}

func TestRateLimitingConcurrent(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	var wg sync.WaitGroup
	userID := "concurrent-user"
	numGoroutines := 10
	requestsPerGoroutine := 50

	// Launch concurrent requests
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			for j := 0; j < requestsPerGoroutine; j++ {
				c.GetBool(userID, "test-flag", false, map[string]interface{}{
					"goroutine": goroutineID,
					"request":   j,
				})
			}
		}(i)
	}

	wg.Wait()

	// Verify all requests were processed
	stats := c.GetStats()
	expectedRequests := int64(numGoroutines * requestsPerGoroutine)
	assert.Equal(t, expectedRequests, stats["total_user_accesses"].(int64))
}

func TestRateLimitingMultipleUsers(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	numUsers := 20
	requestsPerUser := 25

	// Generate requests from multiple users
	for userID := 0; userID < numUsers; userID++ {
		for req := 0; req < requestsPerUser; req++ {
			c.GetBool(
				fmt.Sprintf("user-%d", userID),
				"test-flag",
				false,
				map[string]interface{}{
					"user_type": "test",
					"request":   req,
				},
			)
		}
	}

	stats := c.GetStats()
	expectedRequests := int64(numUsers * requestsPerUser)
	assert.Equal(t, expectedRequests, stats["total_user_accesses"].(int64))
	assert.Equal(t, int64(numUsers), stats["unique_users_count"].(int64))
}

func TestRateLimitingWindow(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	userID := "window-test-user"

	// Make initial requests
	for i := 0; i < 10; i++ {
		c.GetBool(userID, "test-flag", false, nil)
	}

	// Wait a short time (less than rate limit window)
	time.Sleep(100 * time.Millisecond)

	// Make more requests
	for i := 0; i < 10; i++ {
		c.GetBool(userID, "test-flag", false, nil)
	}

	stats := c.GetStats()
	assert.Equal(t, int64(20), stats["total_user_accesses"].(int64))
}

func TestRateLimitingWithDifferentOperations(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	userID := "operations-test-user"

	// Mix different types of flag operations
	for i := 0; i < 20; i++ {
		switch i % 5 {
		case 0:
			c.GetBool(userID, "bool-flag", false, nil)
		case 1:
			c.GetInt(userID, "int-flag", 42, nil)
		case 2:
			c.GetString(userID, "string-flag", "default", nil)
		case 3:
			c.GetFloat(userID, "float-flag", 3.14, nil)
		case 4:
			c.GetJSON(userID, "json-flag", map[string]interface{}{}, nil)
		}
	}

	stats := c.GetStats()
	assert.Equal(t, int64(20), stats["total_user_accesses"].(int64))
	assert.Equal(t, int64(1), stats["unique_users_count"].(int64))
	assert.Equal(t, int64(5), stats["unique_flags_count"].(int64))
}

func TestRateLimitingStressTest(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client-id",
		ClientSecret:  "test-client-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	var wg sync.WaitGroup
	numGoroutines := 50
	requestsPerGoroutine := 20

	start := time.Now()

	// High-load concurrent test
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			userID := fmt.Sprintf("stress-user-%d", goroutineID)
			for j := 0; j < requestsPerGoroutine; j++ {
				c.GetBool(userID, "stress-flag", false, map[string]interface{}{
					"load_test": true,
					"iteration": j,
				})
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	// Verify performance and correctness
	stats := c.GetStats()
	expectedRequests := int64(numGoroutines * requestsPerGoroutine)
	assert.Equal(t, expectedRequests, stats["total_user_accesses"].(int64))
	assert.Equal(t, int64(numGoroutines), stats["unique_users_count"].(int64))

	// Should handle load reasonably fast
	assert.Less(t, duration, 10*time.Second)

	// Client should remain healthy
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}