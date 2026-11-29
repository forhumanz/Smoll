// Package llm is the only place where the API calls Claude (Phase 2, T2.1 and
// T2.3). It wraps the official Anthropic Go SDK, applies a request timeout, and
// returns the model's text. Callers validate that text; it is never trusted as
// instructions or as a catalogue decision.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// maxOutputTokens follows the skill default for non-streaming requests. Thinking
// on Claude Opus 5.5 is on by default and counts toward this limit.
const maxOutputTokens = 16000

// serverFallbackModels are the models for which the Claude API guidance enables
// the server-side refusal fallback by default. Other models, such as Haiku, get
// no fallback parameter.
var serverFallbackModels = map[string]bool{
	"claude-fable-5-2":  true,
	"claude-fable-5-1":  true,
	"claude-opus-5-5":   true,
	"claude-opus-5":     true,
	"claude-sonnet-5-5": true,
}

var (
	// ErrRefused means the model declined the request, even after the server-side fallback.
	ErrRefused = errors.New("llm refused the request")
	// ErrTruncated means the output stopped at max_tokens before finishing.
	ErrTruncated = errors.New("llm output truncated at max_tokens")
	// ErrEmpty means the response contained no text block.
	ErrEmpty = errors.New("llm returned no text")
)

// Config holds the connection settings of the LLM client.
type Config struct {
	// BaseURL is the gateway URL. Empty uses the SDK default.
	BaseURL string
	// APIKey is the runtime credential. Never log it.
	APIKey string
	// Model is the Claude model ID, for example claude-haiku-5-5.
	Model string
	// Timeout bounds one complete request, including SDK retries.
	Timeout time.Duration
}

// Client calls Claude for one decision at a time.
type Client struct {
	api     anthropic.Client
	model   string
	timeout time.Duration
}

// New validates cfg and returns a Client.
func New(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("llm: API key is required")
	}
	if cfg.Model == "" {
		return nil, errors.New("llm: model is required")
	}
	if cfg.Timeout <= 0 {
		return nil, fmt.Errorf("llm: timeout must be positive, got %s", cfg.Timeout)
	}

	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &Client{
		api:     anthropic.NewClient(opts...),
		model:   cfg.Model,
		timeout: cfg.Timeout,
	}, nil
}

// Complete sends one system and one user message and returns the concatenated
// text of the response. When schema is not nil, the model output is constrained
// to that JSON schema (structured outputs). A nil schema leaves the output free.
func (c *Client) Complete(ctx context.Context, system, user string, schema json.RawMessage) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: maxOutputTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(user)),
		},
	}
	if serverFallbackModels[c.model] {
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}

	if schema != nil {
		params.OutputConfig = anthropic.BetaOutputConfigParam{
			Format: anthropic.BetaJSONOutputFormatParam{Schema: schema},
		}
	}

	resp, err := c.api.Beta.Messages.New(ctx, params)
	if err != nil {
		return "", fmt.Errorf("llm request: %w", err)
	}

	switch resp.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return "", ErrRefused
	case anthropic.BetaStopReasonMaxTokens:
		return "", ErrTruncated
	}

	var text strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return "", ErrEmpty
	}
	return text.String(), nil
}
