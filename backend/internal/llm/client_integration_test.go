package llm

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestIntegrationMinimalCall makes one real request to the configured gateway.
// It runs only when SMOLL_LLM_INTEGRATION=1, so a normal `go test ./...` never
// spends tokens. Required: HACKATHON_AI_KEY, optional HACKATHON_AI_BASE_URL and
// LLM_MODEL (default claude-haiku-5-5). The key is never printed.
func TestIntegrationMinimalCall(t *testing.T) {
	if os.Getenv("SMOLL_LLM_INTEGRATION") != "1" {
		t.Skip("set SMOLL_LLM_INTEGRATION=1 to run the real LLM call")
	}
	key := os.Getenv("HACKATHON_AI_KEY")
	if key == "" {
		t.Fatal("HACKATHON_AI_KEY is required for the integration call")
	}
	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "claude-haiku"
	}

	client, err := New(Config{
		BaseURL: os.Getenv("HACKATHON_AI_BASE_URL"),
		APIKey:  key,
		Model:   model,
		Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	text, err := client.Complete(context.Background(), "Reply with the single word OK.", "ping", nil)
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	t.Logf("model %s replied with %d characters", model, len(text))
}
