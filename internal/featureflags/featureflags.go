package featureflags

import (
	"context"
	"log"
	"sync"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/spotify/confidence-resolver/openfeature-provider/go/confidence"
)

// FeatureFlags manages feature flag evaluation using Confidence.
type FeatureFlags struct {
	client *openfeature.Client
	log    *log.Logger
	mu     sync.RWMutex
	ready  bool
}

// Config holds the configuration for the feature flags service.
type Config struct {
	ClientSecret string
	Enabled      bool
}

// FlagValues represents the feature flag values exposed to the frontend.
type FlagValues struct {
	HideCampaignsSidebar bool `json:"hide_campaigns_sidebar"`
}

// New creates a new FeatureFlags instance.
func New(ctx context.Context, cfg Config, lo *log.Logger) (*FeatureFlags, error) {
	ff := &FeatureFlags{
		log:   lo,
		ready: false,
	}

	if !cfg.Enabled || cfg.ClientSecret == "" {
		lo.Println("feature flags disabled (no client secret configured)")
		return ff, nil
	}

	// Create the Confidence provider with the client secret.
	provider, err := confidence.NewProvider(ctx, confidence.ProviderConfig{
		ClientSecret: cfg.ClientSecret,
	})
	if err != nil {
		lo.Printf("error creating Confidence provider: %v", err)
		return ff, nil
	}

	// Set the provider and wait for initialization.
	if err := openfeature.SetProviderAndWait(provider); err != nil {
		lo.Printf("error initializing Confidence provider: %v", err)
		return ff, nil
	}

	// Create a client for flag evaluation.
	ff.client = openfeature.NewClient("listmonk")
	ff.ready = true

	lo.Println("feature flags initialized with Confidence")
	return ff, nil
}

// GetFlagValues returns all feature flag values for a given evaluation context.
func (ff *FeatureFlags) GetFlagValues(ctx context.Context, targetingKey string) FlagValues {
	values := FlagValues{
		HideCampaignsSidebar: false, // Default value
	}

	ff.mu.RLock()
	defer ff.mu.RUnlock()

	if !ff.ready || ff.client == nil {
		ff.log.Printf("[featureflags] not ready or no client, returning defaults")
		return values
	}

	// Create evaluation context with the targeting key (e.g., user ID).
	evalCtx := openfeature.NewEvaluationContext(targetingKey, map[string]interface{}{
		"user_id":  targetingKey,
		"platform": "web",
	})

	// Evaluate the hide-campaigns-sidebar flag with detailed evaluation.
	details, err := ff.client.BooleanValueDetails(ctx, "hide-campaigns-sidebar.enabled", false, evalCtx)
	if err != nil {
		ff.log.Printf("[featureflags] error evaluating hide-campaigns-sidebar flag: %v", err)
	}
	ff.log.Printf("[featureflags] hide-campaigns-sidebar.enabled: value=%v, reason=%s, variant=%s, errorCode=%s, errorMsg=%s",
		details.Value, details.Reason, details.Variant, details.ErrorCode, details.ErrorMessage)
	values.HideCampaignsSidebar = details.Value

	return values
}

// IsReady returns whether the feature flags service is ready.
func (ff *FeatureFlags) IsReady() bool {
	ff.mu.RLock()
	defer ff.mu.RUnlock()
	return ff.ready
}

// Close shuts down the feature flags service.
func (ff *FeatureFlags) Close() {
	openfeature.Shutdown()
}
