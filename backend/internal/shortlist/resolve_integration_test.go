package shortlist

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/forhumanz/smoll/backend/internal/catalog"
	"github.com/forhumanz/smoll/backend/internal/compatibility"
	"github.com/forhumanz/smoll/backend/internal/contracts"
	"github.com/forhumanz/smoll/backend/internal/llm"
)

// TestIntegrationResolveWithRealModel sends one real shortlist request through
// Resolve. It runs only when SMOLL_LLM_INTEGRATION=1, so a normal test run never
// spends tokens. Required: HACKATHON_AI_KEY; optional HACKATHON_AI_BASE_URL and
// LLM_MODEL (default claude-haiku). The key is never printed.
func TestIntegrationResolveWithRealModel(t *testing.T) {
	if os.Getenv("SMOLL_LLM_INTEGRATION") != "1" {
		t.Skip("set SMOLL_LLM_INTEGRATION=1 to run the real shortlist call")
	}
	key := os.Getenv("HACKATHON_AI_KEY")
	if key == "" {
		t.Fatal("HACKATHON_AI_KEY is required for the integration call")
	}
	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "claude-haiku"
	}

	client, err := llm.New(llm.Config{
		BaseURL: os.Getenv("HACKATHON_AI_BASE_URL"),
		APIKey:  key,
		Model:   model,
		Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("llm.New() unexpected error: %v", err)
	}

	decision := contracts.Context{
		TimeOfDay:        "afternoon",
		Location:         "office",
		Availability:     "available",
		Energy:           "medium",
		SedentaryMinutes: intPtr(150),
		RecentActivity:   "none",
		OutdoorAccess:    "no",
		WithOtherPeople:  "no",
		CanStand:         "no",
	}
	admissible := compatibility.Filter(decision, catalog.All()).Admissible

	got, err := Resolve(context.Background(), client, decision, catalog.All(), admissible)
	if err != nil {
		t.Fatalf("Resolve() unexpected error: %v", err)
	}
	t.Logf("model %s: llm_used=%v fallback_reason=%q candidates=%v rejected=%d",
		model, got.LLMUsed, got.FallbackReason, got.Candidates, len(got.Rejected))
	if !got.LLMUsed {
		t.Errorf("the real model response was not used: fallback_reason=%q", got.FallbackReason)
	}
	if len(got.Candidates) != Size {
		t.Errorf("candidates = %d, want %d", len(got.Candidates), Size)
	}
}

func intPtr(v int) *int { return &v }
