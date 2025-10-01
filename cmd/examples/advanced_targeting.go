package main

import (
	"fmt"
	"log"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/pkg/featureflagshq"
)

// User represents a user in our system
type User struct {
	ID              string
	Email           string
	Plan            string
	Region          string
	AccountAge      int // days since registration
	LifetimeValue   float64
	IsActive        bool
	LastLoginDays   int
	SubscriptionTier string
	CompanySize     string
	Industry        string
}

// buildDetailedSegments creates comprehensive targeting segments
func buildDetailedSegments(user User) map[string]interface{} {
	return map[string]interface{}{
		// Basic user attributes
		"user_id":            user.ID,
		"email_domain":       getEmailDomain(user.Email),
		"subscription_plan":  user.Plan,
		"subscription_tier":  user.SubscriptionTier,
		"geographic_region":  user.Region,

		// Engagement metrics
		"account_age_days":   user.AccountAge,
		"lifetime_value":     user.LifetimeValue,
		"is_active_user":     user.IsActive,
		"last_login_days":    user.LastLoginDays,

		// Business attributes
		"company_size":       user.CompanySize,
		"industry":          user.Industry,

		// Computed segments
		"user_tier":         classifyUserTier(user),
		"engagement_level":  calculateEngagementLevel(user),
		"revenue_segment":   calculateRevenueSegment(user.LifetimeValue),
		"churn_risk":        calculateChurnRisk(user),
	}
}

func getEmailDomain(email string) string {
	for i := len(email) - 1; i >= 0; i-- {
		if email[i] == '@' {
			return email[i+1:]
		}
	}
	return "unknown"
}

func classifyUserTier(user User) string {
	if user.LifetimeValue > 10000 {
		return "enterprise"
	} else if user.LifetimeValue > 1000 {
		return "professional"
	} else if user.Plan == "premium" {
		return "premium"
	}
	return "basic"
}

func calculateEngagementLevel(user User) string {
	if !user.IsActive {
		return "inactive"
	}
	if user.LastLoginDays <= 1 {
		return "very_high"
	} else if user.LastLoginDays <= 7 {
		return "high"
	} else if user.LastLoginDays <= 30 {
		return "medium"
	}
	return "low"
}

func calculateRevenueSegment(ltv float64) string {
	if ltv >= 5000 {
		return "high_value"
	} else if ltv >= 1000 {
		return "medium_value"
	} else if ltv >= 100 {
		return "low_value"
	}
	return "no_value"
}

func calculateChurnRisk(user User) string {
	if !user.IsActive {
		return "high"
	}
	if user.LastLoginDays > 30 {
		return "high"
	} else if user.LastLoginDays > 14 {
		return "medium"
	}
	return "low"
}

// FeatureManager handles feature flag evaluations with caching
type FeatureManager struct {
	client *featureflagshq.Client
	cache  map[string]map[string]interface{} // userID -> cached flags
}

func NewFeatureManager(client *featureflagshq.Client) *FeatureManager {
	return &FeatureManager{
		client: client,
		cache:  make(map[string]map[string]interface{}),
	}
}

// EvaluateUserFeatures gets all feature flags for a user with caching
func (fm *FeatureManager) EvaluateUserFeatures(user User) map[string]interface{} {
	// Check cache first (in production, add TTL logic)
	if cached, exists := fm.cache[user.ID]; exists {
		return cached
	}

	segments := buildDetailedSegments(user)

	// Evaluate all relevant feature flags
	features := map[string]interface{}{
		// UI/UX Features
		"new_dashboard":      fm.client.GetBool(user.ID, "new-dashboard-v2", false, segments),
		"dark_mode":          fm.client.GetBool(user.ID, "dark-mode-toggle", false, segments),
		"beta_ui":           fm.client.GetBool(user.ID, "beta-ui-components", false, segments),

		// Premium Features
		"advanced_analytics": fm.client.GetBool(user.ID, "advanced-analytics", false, segments),
		"api_access":        fm.client.GetBool(user.ID, "api-access", false, segments),
		"white_label":       fm.client.GetBool(user.ID, "white-label-options", false, segments),
		"priority_support":  fm.client.GetBool(user.ID, "priority-support", false, segments),

		// Limits and Quotas
		"max_projects":      fm.client.GetInt(user.ID, "max-projects", 5, segments),
		"storage_limit_gb":  fm.client.GetInt(user.ID, "storage-limit-gb", 10, segments),
		"api_rate_limit":    fm.client.GetInt(user.ID, "api-rate-limit", 1000, segments),

		// Pricing and Billing
		"discount_percentage": fm.client.GetFloat(user.ID, "discount-percentage", 0.0, segments),
		"price_tier":         fm.client.GetString(user.ID, "price-tier", "standard", segments),

		// Experimental Features
		"ai_suggestions":     fm.client.GetBool(user.ID, "ai-suggestions", false, segments),
		"auto_optimization":  fm.client.GetBool(user.ID, "auto-optimization", false, segments),

		// Configuration
		"feature_config":     fm.client.GetJSON(user.ID, "feature-config", map[string]interface{}{
			"notifications": true,
			"auto_save":     true,
			"theme":         "light",
		}, segments),
	}

	// Cache the results
	fm.cache[user.ID] = features

	return features
}

// ClearUserCache clears cached flags for a user
func (fm *FeatureManager) ClearUserCache(userID string) {
	delete(fm.cache, userID)
}

func main() {
	fmt.Println("=== FeatureFlagsHQ Advanced Targeting Example ===")

	// Initialize FeatureFlagsHQ client
	config := featureflagshq.Config{
		ClientID:      "demo-client-id",
		ClientSecret:  "demo-client-secret",
		Environment:   "development",
		OfflineMode:   true, // For demo purposes
		EnableMetrics: true,
		OnFlagChange: func(flagName string, oldValue, newValue interface{}) {
			fmt.Printf("🔄 Flag '%s' changed: %v → %v\n", flagName, oldValue, newValue)
		},
	}

	client, err := featureflagshq.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to initialize client: %v", err)
	}
	defer client.Shutdown()

	// Create feature manager
	featureManager := NewFeatureManager(client)

	// Demo users with different profiles
	users := []User{
		{
			ID:              "user-enterprise-1",
			Email:           "cto@bigcorp.com",
			Plan:            "enterprise",
			Region:          "us-east",
			AccountAge:      730, // 2 years
			LifetimeValue:   25000,
			IsActive:        true,
			LastLoginDays:   1,
			SubscriptionTier: "enterprise",
			CompanySize:     "large",
			Industry:        "technology",
		},
		{
			ID:              "user-premium-1",
			Email:           "manager@startup.io",
			Plan:            "premium",
			Region:          "us-west",
			AccountAge:      180, // 6 months
			LifetimeValue:   2500,
			IsActive:        true,
			LastLoginDays:   3,
			SubscriptionTier: "premium",
			CompanySize:     "medium",
			Industry:        "startup",
		},
		{
			ID:              "user-basic-1",
			Email:           "user@gmail.com",
			Plan:            "basic",
			Region:          "europe",
			AccountAge:      30, // 1 month
			LifetimeValue:   50,
			IsActive:        true,
			LastLoginDays:   5,
			SubscriptionTier: "basic",
			CompanySize:     "small",
			Industry:        "consulting",
		},
		{
			ID:              "user-churning-1",
			Email:           "inactive@company.com",
			Plan:            "premium",
			Region:          "asia",
			AccountAge:      365, // 1 year
			LifetimeValue:   1200,
			IsActive:        false,
			LastLoginDays:   45,
			SubscriptionTier: "premium",
			CompanySize:     "medium",
			Industry:        "finance",
		},
	}

	fmt.Println("\n=== User Targeting Analysis ===")

	for i, user := range users {
		fmt.Printf("\n--- User %d: %s (%s) ---\n", i+1, user.ID, user.Plan)

		// Show detailed segments
		segments := buildDetailedSegments(user)
		fmt.Printf("Targeting Segments:\n")
		for key, value := range segments {
			fmt.Printf("  %s: %v\n", key, value)
		}

		// Evaluate features
		features := featureManager.EvaluateUserFeatures(user)
		fmt.Printf("\nFeature Flags:\n")
		for feature, enabled := range features {
			fmt.Printf("  %s: %v\n", feature, enabled)
		}

		// Show personalized experience
		fmt.Printf("\nPersonalized Experience:\n")
		showPersonalizedExperience(user, features)
	}

	// Demonstrate bulk evaluation
	fmt.Println("\n=== Bulk Feature Evaluation ===")

	start := time.Now()
	for _, user := range users {
		features := featureManager.EvaluateUserFeatures(user)
		fmt.Printf("User %s: %d features evaluated\n", user.ID, len(features))
	}
	elapsed := time.Since(start)
	fmt.Printf("Total evaluation time: %v\n", elapsed)

	// Show SDK statistics
	fmt.Println("\n=== SDK Statistics ===")
	stats := client.GetStats()
	fmt.Printf("Total Evaluations: %v\n", stats["total_user_accesses"])
	fmt.Printf("Unique Users: %v\n", stats["unique_users_count"])
	fmt.Printf("Unique Flags: %v\n", stats["unique_flags_count"])

	health := client.GetHealthCheck()
	fmt.Printf("SDK Status: %v\n", health["status"])
	fmt.Printf("Cached Flags: %v\n", health["cached_flags_count"])

	fmt.Println("\n=== Advanced Targeting Example Completed ===")
}

func showPersonalizedExperience(user User, features map[string]interface{}) {
	// UI Experience
	if features["new_dashboard"].(bool) {
		fmt.Printf("  ✨ New dashboard v2 enabled\n")
	} else {
		fmt.Printf("  📊 Classic dashboard\n")
	}

	if features["dark_mode"].(bool) {
		fmt.Printf("  🌙 Dark mode available\n")
	}

	// Feature Access
	if features["advanced_analytics"].(bool) {
		fmt.Printf("  📈 Advanced analytics unlocked\n")
	}

	if features["api_access"].(bool) {
		fmt.Printf("  🔌 API access enabled\n")
	}

	if features["priority_support"].(bool) {
		fmt.Printf("  🎧 Priority support available\n")
	}

	// Limits
	maxProjects := features["max_projects"].(float64) // JSON numbers are float64
	storageLimit := features["storage_limit_gb"].(float64)
	fmt.Printf("  📁 Max projects: %.0f\n", maxProjects)
	fmt.Printf("  💾 Storage limit: %.0f GB\n", storageLimit)

	// Pricing
	discount := features["discount_percentage"].(float64)
	if discount > 0 {
		fmt.Printf("  💰 Special discount: %.0f%%\n", discount)
	}

	priceTier := features["price_tier"].(string)
	fmt.Printf("  💎 Price tier: %s\n", priceTier)

	// Experimental
	if features["ai_suggestions"].(bool) {
		fmt.Printf("  🤖 AI suggestions beta access\n")
	}
}