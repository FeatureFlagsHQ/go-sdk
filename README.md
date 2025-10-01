# FeatureFlagsHQ Go SDK

[![Go Version](https://img.shields.io/badge/go-1.19+-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/FeatureFlagsHQ/go-sdk)](https://goreportcard.com/report/github.com/FeatureFlagsHQ/go-sdk)
[![Test Coverage](https://img.shields.io/badge/coverage-90%2B%25-brightgreen.svg)](https://github.com/FeatureFlagsHQ/go-sdk)

A comprehensive, production-ready Go SDK for FeatureFlagsHQ that provides feature flag management with advanced capabilities including user segmentation, percentage rollouts, circuit breakers, and real-time analytics.

## ✨ Features

- 🚀 **High Performance**: Optimized for low latency with concurrent-safe operations
- 🛡️ **Circuit Breaker**: Automatic fallback to cached flags during service outages
- 📊 **Rich Analytics**: Detailed metrics and evaluation tracking with session metadata
- 🎯 **Advanced Targeting**: Support for user segments with multiple comparison operators
- 🔄 **Percentage Rollouts**: Gradual feature rollouts with consistent user assignment
- 🔒 **Security First**: Input validation, SQL injection protection, and sensitive data filtering
- 📱 **Production Ready**: Comprehensive error handling and graceful degradation
- 🌐 **Offline Support**: Continue serving flags when offline with local caching
- 📈 **Rate Limiting**: Built-in protection against API abuse
- ⚙️ **Flexible Configuration**: Environment variables, callbacks, and custom options
- 🔄 **Real-time Updates**: Background polling with change notifications
- 📝 **Comprehensive Logging**: Security-aware logging with sensitive data filtering

## 📦 Installation

```bash
go get github.com/FeatureFlagsHQ/go-sdk
```

## 🚀 Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/FeatureFlagsHQ/go-sdk/pkg/featureflagshq"
)

func main() {
    // Create and configure the client
    config := featureflagshq.Config{
        ClientID:     "your-client-id",
        ClientSecret: "your-client-secret",
        Environment:  "production",
    }

    client, err := featureflagshq.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Shutdown() // Always call Shutdown for graceful cleanup

    // Evaluate a feature flag
    userID := "user-123"
    enabled := client.GetBool(userID, "new-checkout-flow", false, nil)

    if enabled {
        fmt.Println("✅ New checkout flow is enabled!")
        // Show new checkout UI
    } else {
        fmt.Println("❌ Using legacy checkout flow")
        // Show legacy checkout UI
    }
}
```

## ⚙️ Configuration

### Environment Variables

Set your credentials using environment variables:

```bash
export FEATUREFLAGSHQ_CLIENT_ID="your-client-id"
export FEATUREFLAGSHQ_CLIENT_SECRET="your-client-secret"
export FEATUREFLAGSHQ_ENVIRONMENT="production"
```

### Advanced Configuration

```go
config := featureflagshq.Config{
    ClientID:      "your-client-id",
    ClientSecret:  "your-client-secret",
    Environment:   "production",
    APIBaseURL:    "https://api.featureflagshq.com", // Custom API endpoint
    Timeout:       30 * time.Second,                 // Request timeout
    MaxRetries:    3,                                // Retry attempts
    OfflineMode:   false,                            // Enable offline mode
    EnableMetrics: true,                             // Enable analytics
    OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
        log.Printf("Flag '%s' changed from %v to %v", flagName, oldValue, newValue)
    },
}
```

### Production Configuration

For production environments, use the production client with built-in validations:

```go
client, err := featureflagshq.CreateProductionClient(
    "your-client-id",
    "your-client-secret",
    "production",
    map[string]interface{}{
        "timeout":        45 * time.Second,
        "enable_metrics": true,
    },
)
```

## 🎯 Usage Examples

### Basic Flag Evaluation

```go
// Boolean flags
darkModeEnabled := client.GetBool(userID, "dark-mode", false, nil)

// String flags
welcomeMessage := client.GetString(userID, "welcome-message", "Welcome!", nil)

// Integer flags
maxItems := client.GetInt(userID, "max-items-per-page", 10, nil)

// Float flags
priceMultiplier := client.GetFloat(userID, "price-multiplier", 1.0, nil)

// JSON flags
featureConfig := client.GetJSON(userID, "feature-config", map[string]interface{}{
    "notifications": true,
    "theme": "light",
}, nil)
```

### User Segmentation

Target specific user groups with detailed segmentation:

```go
// Define user segments
segments := map[string]interface{}{
    "subscription_plan": "premium",
    "user_region":       "north-america",
    "account_age_days":  365,
    "is_beta_user":      true,
    "user_score":        87.5,
}

// Evaluate flag with segments
premiumFeature := client.GetBool(userID, "premium-dashboard", false, segments)

if premiumFeature {
    // Show premium dashboard
}
```

### Bulk Flag Evaluation

```go
// Get all flags for a user
allFlags := client.GetUserFlags(userID, segments, nil)
for flagName, flagValue := range allFlags {
    fmt.Printf("Flag: %s = %v\n", flagName, flagValue)
}

// Get specific flags only
specificFlags := client.GetUserFlags(userID, segments, []string{
    "new-ui-enabled",
    "feature-x-rollout",
    "premium-features",
})
```

### Web Framework Integration

#### Gin Integration

```go
func setupFeatureFlags() gin.HandlerFunc {
    client, _ := featureflagshq.NewClient(config)

    return gin.HandlerFunc(func(c *gin.Context) {
        userID := getCurrentUser(c).ID
        segments := getUserSegments(c)

        // Add feature flags to context
        c.Set("ff_new_ui", client.GetBool(userID, "new-ui", false, segments))
        c.Set("ff_premium", client.GetBool(userID, "premium-features", false, segments))

        c.Next()
    })
}

// In your route handler
func dashboardHandler(c *gin.Context) {
    if newUI, _ := c.Get("ff_new_ui"); newUI.(bool) {
        c.HTML(200, "dashboard-v2.html", data)
    } else {
        c.HTML(200, "dashboard-v1.html", data)
    }
}
```

#### HTTP Middleware

```go
func FeatureFlagMiddleware(client *featureflagshq.Client) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            userID := getUserFromRequest(r)
            segments := getSegmentsFromRequest(r)

            // Create context with feature flags
            ctx := context.WithValue(r.Context(), "feature_flags", map[string]interface{}{
                "new_checkout": client.GetBool(userID, "new-checkout", false, segments),
                "beta_features": client.GetBool(userID, "beta-features", false, segments),
            })

            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

## 🔧 Advanced Features

### Flag Change Notifications

```go
config := featureflagshq.Config{
    // ... other config
    OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
        // Log the change
        log.Printf("🚀 Flag updated: %s changed from %v to %v", flagName, oldValue, newValue)

        // Notify your application
        notifyFlagChange(flagName, oldValue, newValue)

        // Update caches, restart processes, etc.
        handleFlagChange(flagName, newValue)
    },
}
```

### Manual Cache Management

```go
// Manually refresh flags from server
success := client.RefreshFlags()
if success {
    fmt.Println("✅ Flags refreshed successfully")
} else {
    fmt.Println("❌ Failed to refresh flags")
}

// Manually upload pending logs
success = client.FlushLogs()
if success {
    fmt.Println("📤 Logs uploaded successfully")
}
```

### Health Monitoring

```go
// Check SDK health status
health := client.GetHealthCheck()
fmt.Printf("SDK Status: %s\n", health["status"])
fmt.Printf("Cached Flags: %d\n", health["cached_flags_count"])
fmt.Printf("Last Sync: %v\n", health["last_sync"])

// Get detailed statistics
stats := client.GetStats()
fmt.Printf("Total Evaluations: %d\n", stats["total_user_accesses"])
fmt.Printf("Unique Users: %d\n", stats["unique_users_count"])
fmt.Printf("Average Evaluation Time: %.2fms\n",
    stats["evaluation_times"].(map[string]interface{})["avg_ms"])
```

### Offline Mode

```go
// Configure for offline operation
config := featureflagshq.Config{
    ClientID:      "your-client-id",
    ClientSecret:  "your-client-secret",
    OfflineMode:   true,  // Will only use default values
    EnableMetrics: false, // Disable metrics in offline mode
}

client, _ := featureflagshq.NewClient(config)

// In offline mode, always returns default values
result := client.GetBool("user-123", "any-flag", false, nil) // Returns: false
```

## 🛡️ Error Handling

The SDK uses graceful degradation and always returns usable values:

```go
// SDK handles errors gracefully - always returns a value
func handleFeatureFlag(userID, flagName string) {
    // Even if there are network issues, invalid config, etc.
    // this will always return either the flag value or the default
    enabled := client.GetBool(userID, flagName, false, nil)

    if enabled {
        // Safe to use - either real flag value or default
        enableNewFeature()
    }
}

// Error scenarios handled automatically:
// ❌ Network failures -> returns cached flags or defaults
// ❌ Invalid user ID -> logs warning, returns default
// ❌ Malformed flag data -> returns default value
// ❌ Rate limiting -> returns cached value
// ❌ Circuit breaker open -> returns cached flags
```

### Custom Error Handling

```go
// Check for specific error conditions
health := client.GetHealthCheck()
status := health["status"].(string)

switch status {
case "healthy":
    // All systems operational
case "degraded":
    // Circuit breaker open, using cached flags
    log.Warn("FeatureFlagsHQ: Using cached flags due to service issues")
case "initializing":
    // SDK still starting up
    log.Info("FeatureFlagsHQ: SDK initialization in progress")
}
```

## 💡 Best Practices

### 1. Always Call Shutdown

```go
func main() {
    client, err := featureflagshq.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Shutdown() // ✅ Always ensure graceful cleanup

    // Your application logic
}
```

### 2. Use Meaningful Default Values

```go
// ✅ Good: Meaningful defaults
maxRetries := client.GetInt(userID, "max-retry-attempts", 3, nil)
timeout := client.GetFloat(userID, "request-timeout-seconds", 30.0, nil)

// ❌ Bad: Generic defaults
maxRetries := client.GetInt(userID, "max-retry-attempts", 0, nil)
```

### 3. Leverage User Segmentation

```go
// ✅ Rich segmentation for precise targeting
segments := map[string]interface{}{
    "subscription_tier":   user.SubscriptionTier,
    "registration_date":   user.CreatedAt.Format("2006-01-02"),
    "lifetime_value":      user.LifetimeValue,
    "geographic_region":   user.Region,
    "device_type":         getDeviceType(request),
    "a_b_test_group":      user.ABTestGroup,
}

enabled := client.GetBool(userID, "premium-feature", false, segments)
```

### 4. Monitor SDK Health

```go
// Set up health monitoring
go func() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()

    for range ticker.C {
        health := client.GetHealthCheck()
        if health["status"] != "healthy" {
            // Alert monitoring system
            alertHealthIssue(health)
        }
    }
}()
```

### 5. Handle High-Traffic Scenarios

```go
// For high-traffic applications, consider caching flags locally
type FlagCache struct {
    client *featureflagshq.Client
    cache  map[string]map[string]interface{} // userID -> flags
    mutex  sync.RWMutex
    ttl    time.Duration
}

func (fc *FlagCache) GetUserFlags(userID string, segments map[string]interface{}) map[string]interface{} {
    fc.mutex.RLock()
    cached, exists := fc.cache[userID]
    fc.mutex.RUnlock()

    if exists {
        return cached
    }

    // Fetch from FeatureFlagsHQ
    flags := fc.client.GetUserFlags(userID, segments, nil)

    fc.mutex.Lock()
    fc.cache[userID] = flags
    fc.mutex.Unlock()

    return flags
}
```

## 📚 API Reference

### Client Creation

| Method | Description |
|--------|-------------|
| `NewClient(config Config) (*Client, error)` | Creates a new client with custom configuration |
| `CreateProductionClient(clientID, clientSecret, environment string, options map[string]interface{}) (*Client, error)` | Creates a production-ready client with validation |

### Flag Evaluation Methods

| Method | Return Type | Description |
|--------|-------------|-------------|
| `GetBool(userID, flagName string, defaultValue bool, segments map[string]interface{}) bool` | `bool` | Evaluates a boolean flag |
| `GetString(userID, flagName string, defaultValue string, segments map[string]interface{}) string` | `string` | Evaluates a string flag |
| `GetInt(userID, flagName string, defaultValue int, segments map[string]interface{}) int` | `int` | Evaluates an integer flag |
| `GetFloat(userID, flagName string, defaultValue float64, segments map[string]interface{}) float64` | `float64` | Evaluates a float flag |
| `GetJSON(userID, flagName string, defaultValue interface{}, segments map[string]interface{}) interface{}` | `interface{}` | Evaluates a JSON flag |
| `Get(userID, flagName string, defaultValue interface{}, segments map[string]interface{}) interface{}` | `interface{}` | Generic flag evaluation |

### Convenience Methods

| Method | Return Type | Description |
|--------|-------------|-------------|
| `IsFlagEnabledForUser(userID, flagName string, segments map[string]interface{}) bool` | `bool` | Quick boolean check (defaults to false) |
| `GetUserFlags(userID string, segments map[string]interface{}, flagKeys []string) map[string]interface{}` | `map[string]interface{}` | Bulk flag evaluation |
| `GetAllFlags() map[string]Flag` | `map[string]Flag` | Returns all cached flags |

### Management Methods

| Method | Return Type | Description |
|--------|-------------|-------------|
| `RefreshFlags() bool` | `bool` | Manually refresh flags from server |
| `FlushLogs() bool` | `bool` | Manually upload pending logs |
| `GetStats() map[string]interface{}` | `map[string]interface{}` | Get detailed SDK statistics |
| `GetHealthCheck() map[string]interface{}` | `map[string]interface{}` | Get SDK health status |
| `Shutdown()` | `void` | Gracefully shutdown the SDK |

## 🔧 Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `ClientID` | `string` | **required** | Your FeatureFlagsHQ client ID |
| `ClientSecret` | `string` | **required** | Your FeatureFlagsHQ client secret |
| `APIBaseURL` | `string` | `https://api.featureflagshq.com` | API base URL |
| `Environment` | `string` | `production` | Environment name |
| `Timeout` | `time.Duration` | `30s` | HTTP request timeout |
| `MaxRetries` | `int` | `3` | Maximum retry attempts |
| `OfflineMode` | `bool` | `false` | Enable offline mode |
| `EnableMetrics` | `bool` | `true` | Enable metrics collection |
| `OnFlagChange` | `func(string, interface{}, interface{})` | `nil` | Flag change callback |

## 🔗 Integration Examples

### Docker Configuration

```dockerfile
# Dockerfile
FROM golang:1.19-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .

# Set environment variables
ENV FEATUREFLAGSHQ_CLIENT_ID=""
ENV FEATUREFLAGSHQ_CLIENT_SECRET=""
ENV FEATUREFLAGSHQ_ENVIRONMENT="production"

CMD ["./main"]
```

### Kubernetes Configuration

```yaml
# k8s-configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: featureflagshq-config
data:
  FEATUREFLAGSHQ_ENVIRONMENT: "production"
  FEATUREFLAGSHQ_API_BASE_URL: "https://api.featureflagshq.com"

---
apiVersion: v1
kind: Secret
metadata:
  name: featureflagshq-secret
type: Opaque
stringData:
  FEATUREFLAGSHQ_CLIENT_ID: "your-client-id"
  FEATUREFLAGSHQ_CLIENT_SECRET: "your-client-secret"
```

## 🐛 Troubleshooting

### Common Issues

**Issue: "Client ID and client secret are required"**
```bash
# Solution: Set environment variables
export FEATUREFLAGSHQ_CLIENT_ID="your-client-id"
export FEATUREFLAGSHQ_CLIENT_SECRET="your-client-secret"
```

**Issue: Always getting default values**
```go
// Check SDK health
health := client.GetHealthCheck()
fmt.Printf("Status: %s\n", health["status"])
fmt.Printf("Cached flags: %d\n", health["cached_flags_count"])

// Verify network connectivity
success := client.RefreshFlags()
if !success {
    fmt.Println("Failed to connect to FeatureFlagsHQ API")
}
```

**Issue: High memory usage**
```go
// Check stats for potential issues
stats := client.GetStats()
fmt.Printf("Unique users tracked: %d\n", stats["unique_users_count"])
fmt.Printf("Pending logs: %d\n", stats["pending_user_logs"])

// Consider reducing tracking or increasing flush frequency
```

### Debug Mode

```go
// Enable debug logging temporarily
config := featureflagshq.Config{
    // ... your config
}

client, _ := featureflagshq.NewClient(config)

// Check detailed health information
health := client.GetHealthCheck()
for key, value := range health {
    fmt.Printf("%s: %v\n", key, value)
}
```

## 🤝 Support & Contributing

### Getting Help

- **Documentation**: [https://docs.featureflagshq.com](https://featureflagshq.com/documentation/)
- **Issues**: [GitHub Issues](https://github.com/FeatureFlagsHQ/go-sdk/issues)
- **Email**: hello@featureflagshq.com

### Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Setup

```bash
# Clone the repository
git clone https://github.com/FeatureFlagsHQ/go-sdk.git
cd go-sdk

# Install dependencies
go mod tidy

# Run tests
go test ./tests/... -v

# Run tests with coverage
go test ./tests/... -coverpkg=./internal/... -cover

# Build examples
go build ./cmd/examples
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with ❤️ by the FeatureFlagsHQ team
- Inspired by the Go community's best practices
- Special thanks to all contributors and users