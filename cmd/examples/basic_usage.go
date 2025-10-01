package main

import (
	"fmt"
	"log"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/pkg/featureflagshq"
)

func main() {
	// Example 1: Basic client creation and usage
	fmt.Println("=== Basic FeatureFlagsHQ SDK Usage ===")

	// Create a client configuration
	config := featureflagshq.Config{
		ClientID:      "your-client-id",
		ClientSecret:  "your-client-secret",
		Environment:   "development",
		APIBaseURL:    "https://api.featureflagshq.com",
		Timeout:       30 * time.Second,
		OfflineMode:   true, // Set to true for this example
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			fmt.Printf("Flag '%s' changed from %v to %v\n", flagName, oldValue, newValue)
		},
	}

	// Create the client
	client, err := featureflagshq.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Shutdown()

	// Example 2: Get different types of flags
	userID := "user-12345"
	segments := map[string]interface{}{
		"plan":    "premium",
		"region":  "us-east",
		"age":     25,
		"is_beta": true,
	}

	// Get a boolean flag
	darkModeEnabled := client.GetBool(userID, "dark-mode", false, segments)
	fmt.Printf("Dark mode enabled: %t\n", darkModeEnabled)

	// Get a string flag
	welcomeMessage := client.GetString(userID, "welcome-message", "Welcome!", segments)
	fmt.Printf("Welcome message: %s\n", welcomeMessage)

	// Get an integer flag
	maxItems := client.GetInt(userID, "max-items", 10, segments)
	fmt.Printf("Max items: %d\n", maxItems)

	// Get a float flag
	priceMultiplier := client.GetFloat(userID, "price-multiplier", 1.0, segments)
	fmt.Printf("Price multiplier: %.2f\n", priceMultiplier)

	// Get a JSON flag
	features := client.GetJSON(userID, "feature-config", map[string]interface{}{
		"notifications": true,
		"max_uploads":   5,
	}, segments)
	fmt.Printf("Feature config: %+v\n", features)

	// Example 3: Check if a feature is enabled
	chatEnabled := client.IsFlagEnabledForUser(userID, "chat-feature", segments)
	fmt.Printf("Chat feature enabled: %t\n", chatEnabled)

	// Example 4: Get all flags for a user
	allFlags := client.GetUserFlags(userID, segments, nil)
	fmt.Printf("All flags for user: %+v\n", allFlags)

	// Get specific flags only
	specificFlags := client.GetUserFlags(userID, segments, []string{"dark-mode", "chat-feature"})
	fmt.Printf("Specific flags: %+v\n", specificFlags)

	// Example 5: Get SDK statistics
	stats := client.GetStats()
	fmt.Printf("SDK Stats: %+v\n", stats)

	// Example 6: Health check
	health := client.GetHealthCheck()
	fmt.Printf("Health: %+v\n", health)

	// Example 7: Production client with validation
	fmt.Println("\n=== Production Client Example ===")
	prodOptions := map[string]interface{}{
		"timeout":        45 * time.Second,
		"offline_mode":   false,
		"enable_metrics": true,
	}

	prodClient, err := featureflagshq.CreateProductionClient(
		"prod-client-id",
		"very-secure-client-secret-for-production-use",
		"production",
		prodOptions,
	)
	if err != nil {
		log.Printf("Production client creation failed (expected in example): %v", err)
	} else {
		defer prodClient.Shutdown()
		fmt.Println("Production client created successfully!")

		// Use the production client
		feature := prodClient.GetBool("prod-user-123", "new-feature", false, nil)
		fmt.Printf("Production feature enabled: %t\n", feature)
	}

	fmt.Println("\n=== Example completed ===")
}
