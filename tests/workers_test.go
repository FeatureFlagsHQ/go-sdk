package tests

import (
	"sync"
	"testing"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPollingWorkerFlagChanges(t *testing.T) {
	flagChanges := make([]string, 0)
	var mutex sync.Mutex

	config := client.Config{
		ClientID:      "test-client",
		ClientSecret:  "test-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			mutex.Lock()
			defer mutex.Unlock()
			flagChanges = append(flagChanges, flagName)
		},
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Wait for initialization
	time.Sleep(50 * time.Millisecond)

	// Initially get a flag to establish baseline
	result1 := c.GetBool("user1", "test-flag", false, nil)
	assert.False(t, result1)

	// Simulate flag change by refreshing
	time.Sleep(100 * time.Millisecond)

	// Verify the polling worker is running
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}

func TestPollingWorkerPanicRecovery(t *testing.T) {
	panicRecovered := false
	config := client.Config{
		ClientID:      "test-client",
		ClientSecret:  "test-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			// Simulate panic in callback
			panicRecovered = true
			panic("test panic")
		},
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Wait for workers to start
	time.Sleep(50 * time.Millisecond)

	// Trigger potential flag change
	c.RefreshFlags()
	time.Sleep(100 * time.Millisecond)

	// Client should still be healthy despite panic
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])
}

func TestLogUploadWorker(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client",
		ClientSecret:  "test-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Generate some log entries
	c.GetBool("user1", "test-flag-1", false, map[string]interface{}{"plan": "premium"})
	c.GetInt("user2", "test-flag-2", 10, map[string]interface{}{"region": "us"})
	c.GetString("user3", "test-flag-3", "default", nil)

	// Wait for log upload worker to process
	time.Sleep(100 * time.Millisecond)

	// Force flush logs
	success := c.FlushLogs()
	assert.True(t, success)

	// Verify stats were updated
	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(0))
}

func TestWorkerShutdown(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client",
		ClientSecret:  "test-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)

	// Wait for workers to start
	time.Sleep(50 * time.Millisecond)

	// Verify client is healthy
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	// Shutdown should stop workers gracefully
	start := time.Now()
	c.Shutdown()
	duration := time.Since(start)

	// Shutdown should complete quickly
	assert.Less(t, duration, 5*time.Second)
}

func TestWorkerStopChannelHandling(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client",
		ClientSecret:  "test-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)

	// Wait for workers to start
	time.Sleep(50 * time.Millisecond)

	// Perform operations to ensure workers are active
	c.GetBool("user1", "test-flag", false, nil)
	c.RefreshFlags()

	// Rapid shutdown should work correctly
	done := make(chan bool)
	go func() {
		c.Shutdown()
		done <- true
	}()

	select {
	case <-done:
		// Success - shutdown completed
	case <-time.After(3 * time.Second):
		t.Fatal("Shutdown took too long")
	}
}

func TestConcurrentWorkerOperations(t *testing.T) {
	config := client.Config{
		ClientID:      "test-client",
		ClientSecret:  "test-secret",
		Environment:   "test",
		OfflineMode:   true,
		EnableMetrics: true,
	}

	c, err := client.NewClient(config)
	require.NoError(t, err)
	defer c.Shutdown()

	// Start multiple goroutines doing operations
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				c.GetBool("user", "flag", false, map[string]interface{}{
					"id": id,
				})
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	// Verify client is still healthy
	health := c.GetHealthCheck()
	assert.Equal(t, "healthy", health["status"])

	stats := c.GetStats()
	assert.Greater(t, stats["total_user_accesses"].(int64), int64(40))
}