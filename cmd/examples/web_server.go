package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/pkg/featureflagshq"
)

// User represents a user in our system
type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Plan         string `json:"plan"`
	Region       string `json:"region"`
	CreatedAt    string `json:"created_at"`
	IsActive     bool   `json:"is_active"`
	LifetimeValue float64 `json:"lifetime_value"`
}

// FeatureFlagMiddleware wraps handlers with feature flag context
func FeatureFlagMiddleware(client *featureflagshq.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// In a real app, you'd get this from authentication middleware
			userID := r.Header.Get("X-User-ID")
			if userID == "" {
				userID = "anonymous"
			}

			// Build user segments for targeting
			segments := buildUserSegments(r)

			// Evaluate common feature flags
			featureFlags := map[string]interface{}{
				"new_ui_enabled":    client.GetBool(userID, "new-ui", false, segments),
				"beta_features":     client.GetBool(userID, "beta-features", false, segments),
				"premium_features":  client.GetBool(userID, "premium-features", false, segments),
				"max_api_calls":     client.GetInt(userID, "max-api-calls", 1000, segments),
				"rate_limit_window": client.GetInt(userID, "rate-limit-window", 3600, segments),
			}

			// Store in request context for handlers to use
			r = r.WithContext(r.Context())
			r.Header.Set("X-Feature-Flags", mustMarshal(featureFlags))

			next.ServeHTTP(w, r)
		})
	}
}

// buildUserSegments creates targeting segments from request
func buildUserSegments(r *http.Request) map[string]interface{} {
	segments := map[string]interface{}{
		"user_agent": r.UserAgent(),
		"ip_address": r.RemoteAddr,
		"method":     r.Method,
		"path":       r.URL.Path,
	}

	// Add user-specific segments if available
	if plan := r.Header.Get("X-User-Plan"); plan != "" {
		segments["plan"] = plan
	}
	if region := r.Header.Get("X-User-Region"); region != "" {
		segments["region"] = region
	}

	return segments
}

// mustMarshal helper function
func mustMarshal(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// getFeatureFlags helper to parse feature flags from request
func getFeatureFlags(r *http.Request) map[string]interface{} {
	flagsHeader := r.Header.Get("X-Feature-Flags")
	if flagsHeader == "" {
		return make(map[string]interface{})
	}

	var flags map[string]interface{}
	json.Unmarshal([]byte(flagsHeader), &flags)
	return flags
}

// Dashboard handler shows different UI based on feature flags
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	flags := getFeatureFlags(r)

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"message": "Dashboard data",
		"version": "v1",
		"features": map[string]interface{}{
			"analytics_enabled": false,
			"export_enabled":    false,
		},
	}

	// Check for new UI feature
	if newUI, ok := flags["new_ui_enabled"].(bool); ok && newUI {
		response["version"] = "v2"
		response["features"] = map[string]interface{}{
			"analytics_enabled": true,
			"export_enabled":    true,
			"dark_mode":         true,
		}
	}

	// Check for beta features
	if betaFeatures, ok := flags["beta_features"].(bool); ok && betaFeatures {
		features := response["features"].(map[string]interface{})
		features["experimental_charts"] = true
		features["ai_insights"] = true
	}

	json.NewEncoder(w).Encode(response)
}

// API handler with rate limiting based on feature flags
func apiHandler(w http.ResponseWriter, r *http.Request) {
	flags := getFeatureFlags(r)

	// Get rate limit from feature flags
	maxCalls := 1000 // default
	if max, ok := flags["max_api_calls"].(float64); ok {
		maxCalls = int(max)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Rate-Limit-Max", fmt.Sprintf("%d", maxCalls))

	response := map[string]interface{}{
		"data": "API response data",
		"rate_limit": map[string]interface{}{
			"max_calls": maxCalls,
			"window":    3600,
		},
	}

	// Premium features
	if premium, ok := flags["premium_features"].(bool); ok && premium {
		response["premium_data"] = "Exclusive premium content"
		response["rate_limit"].(map[string]interface{})["max_calls"] = maxCalls * 2
	}

	json.NewEncoder(w).Encode(response)
}

// Health check handler
func healthHandler(client *featureflagshq.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Get SDK health
		health := client.GetHealthCheck()
		stats := client.GetStats()

		response := map[string]interface{}{
			"status": "healthy",
			"featureflagshq": map[string]interface{}{
				"sdk_status":        health["status"],
				"cached_flags":      health["cached_flags_count"],
				"last_sync":         health["last_sync"],
				"total_evaluations": stats["total_user_accesses"],
				"unique_users":      stats["unique_users_count"],
			},
		}

		// Determine overall health
		if health["status"] != "healthy" {
			response["status"] = "degraded"
			w.WriteHeader(http.StatusServiceUnavailable)
		}

		json.NewEncoder(w).Encode(response)
	}
}

func main() {
	fmt.Println("=== FeatureFlagsHQ Web Server Example ===")

	// Initialize feature flags client
	config := featureflagshq.Config{
		ClientID:      getEnv("FEATUREFLAGSHQ_CLIENT_ID", "demo-client-id"),
		ClientSecret:  getEnv("FEATUREFLAGSHQ_CLIENT_SECRET", "demo-client-secret"),
		Environment:   getEnv("FEATUREFLAGSHQ_ENVIRONMENT", "development"),
		OfflineMode:   true, // Set to true for demo purposes
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			log.Printf("🚩 Flag updated: %s changed from %v to %v", flagName, oldValue, newValue)
		},
	}

	client, err := featureflagshq.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to initialize FeatureFlagsHQ client: %v", err)
	}
	defer client.Shutdown()

	// Wait for initialization
	time.Sleep(100 * time.Millisecond)

	// Setup HTTP server with middleware
	mux := http.NewServeMux()

	// Add feature flag middleware to all routes
	handler := FeatureFlagMiddleware(client)(mux)

	// Define routes
	mux.HandleFunc("/dashboard", dashboardHandler)
	mux.HandleFunc("/api/data", apiHandler)
	mux.HandleFunc("/health", healthHandler(client))

	// Root handler
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		flags := getFeatureFlags(r)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "FeatureFlagsHQ Web Server Example",
			"endpoints": []string{"/dashboard", "/api/data", "/health"},
			"feature_flags": flags,
			"instructions": map[string]string{
				"dashboard": "Try with headers: X-User-ID: user123, X-User-Plan: premium",
				"api":       "Rate limits adjust based on user plan",
				"health":    "Shows FeatureFlagsHQ SDK health status",
			},
		})
	})

	// Start server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// Graceful shutdown handling
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down server...")

		// Shutdown FeatureFlagsHQ client first
		client.Shutdown()

		// Then shutdown HTTP server
		server.Close()
	}()

	log.Printf("🚀 Server starting on http://localhost:8080")
	log.Printf("Try these endpoints:")
	log.Printf("  curl http://localhost:8080/")
	log.Printf("  curl -H 'X-User-ID: user123' -H 'X-User-Plan: premium' http://localhost:8080/dashboard")
	log.Printf("  curl http://localhost:8080/health")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}

	log.Println("Server shutdown complete")
}

// getEnv helper function
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}