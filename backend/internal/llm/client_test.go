package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testKey = "test-key-not-real"

// fakeMessage builds a minimal Messages API response.
func fakeMessage(stopReason string, content string) string {
	return `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",` +
		`"content":` + content + `,"stop_reason":"` + stopReason + `","stop_sequence":null,` +
		`"usage":{"input_tokens":10,"output_tokens":5}}`
}

const textContent = `[{"type":"text","text":"{\"candidate_ids\":[\"a\"],\"reason\":\"ok\"}"}]`

func newTestClient(t *testing.T, baseURL string, timeout time.Duration) *Client {
	t.Helper()
	c, err := New(Config{BaseURL: baseURL, APIKey: testKey, Model: "claude-opus-5-5", Timeout: timeout})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	return c
}

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func TestNewRejectsMissingConfig(t *testing.T) {
	tests := map[string]Config{
		"no key":       {Model: "claude-opus-5-5", Timeout: time.Second},
		"no model":     {APIKey: testKey, Timeout: time.Second},
		"no timeout":   {APIKey: testKey, Model: "claude-opus-5-5"},
		"zero timeout": {APIKey: testKey, Model: "claude-opus-5-5", Timeout: 0},
	}
	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := New(cfg); err == nil {
				t.Error("New() error = nil, want error")
			}
		})
	}
}

func TestCompleteSendsExpectedRequestAndReturnsText(t *testing.T) {
	var gotKey, gotBeta string
	var body map[string]any

	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Authorization")
		gotBeta = r.Header.Get("Anthropic-Beta")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fakeMessage("end_turn", textContent))
	})

	text, err := newTestClient(t, srv.URL, 5*time.Second).Complete(context.Background(), "system prompt", "user message", nil)
	if err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if !strings.Contains(text, "candidate_ids") {
		t.Errorf("text = %q, want the JSON returned by the model", text)
	}
	if gotKey != "Bearer "+testKey {
		t.Error("request did not carry the configured API key as a Bearer token")
	}
	if !strings.Contains(gotBeta, "server-side-fallback-2026-07-01") {
		t.Errorf("anthropic-beta = %q, want server-side fallback beta", gotBeta)
	}
	if body["model"] != "claude-opus-5-5" {
		t.Errorf("model = %v, want claude-opus-5-5", body["model"])
	}
	if body["fallbacks"] != "default" {
		t.Errorf("fallbacks = %v, want \"default\"", body["fallbacks"])
	}
	if body["system"] == nil || body["messages"] == nil || body["max_tokens"] == nil {
		t.Errorf("request body missing system, messages or max_tokens: %v", body)
	}
}

func TestCompleteOmitsFallbackForHaiku(t *testing.T) {
	var gotBeta string
	var body map[string]any

	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		gotBeta = r.Header.Get("Anthropic-Beta")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fakeMessage("end_turn", textContent))
	})

	c, err := New(Config{BaseURL: srv.URL, APIKey: testKey, Model: "claude-haiku-5-5", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	if _, err := c.Complete(context.Background(), "s", "u", nil); err != nil {
		t.Fatalf("Complete() unexpected error: %v", err)
	}
	if strings.Contains(gotBeta, "server-side-fallback") {
		t.Errorf("anthropic-beta = %q, Haiku must not send the fallback beta", gotBeta)
	}
	if _, ok := body["fallbacks"]; ok {
		t.Errorf("request body has fallbacks for Haiku: %v", body["fallbacks"])
	}
}

func TestCompleteReturnsRefusedAndTruncatedErrors(t *testing.T) {
	tests := []struct {
		name       string
		stopReason string
		want       error
	}{
		{name: "refusal", stopReason: "refusal", want: ErrRefused},
		{name: "max tokens", stopReason: "max_tokens", want: ErrTruncated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, fakeMessage(tt.stopReason, textContent))
			})

			_, err := newTestClient(t, srv.URL, 5*time.Second).Complete(context.Background(), "s", "u", nil)
			if !errors.Is(err, tt.want) {
				t.Errorf("Complete() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCompleteReturnsErrEmptyWithoutTextBlock(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fakeMessage("end_turn", `[{"type":"thinking","thinking":"","signature":"x"}]`))
	})

	_, err := newTestClient(t, srv.URL, 5*time.Second).Complete(context.Background(), "s", "u", nil)
	if !errors.Is(err, ErrEmpty) {
		t.Errorf("Complete() error = %v, want ErrEmpty", err)
	}
}

func TestCompleteReturnsErrorOnClientErrorStatus(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"bad"}}`)
	})

	if _, err := newTestClient(t, srv.URL, 5*time.Second).Complete(context.Background(), "s", "u", nil); err == nil {
		t.Error("Complete() error = nil on HTTP 400, want error")
	}
}

func TestCompleteEnforcesTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		// Hold the response until the client gives up or the test ends.
		select {
		case <-r.Context().Done():
		case <-release:
		}
	})
	// Registered after serve, so it runs before srv.Close and unblocks the handler.
	t.Cleanup(func() { close(release) })

	start := time.Now()
	_, err := newTestClient(t, srv.URL, 100*time.Millisecond).Complete(context.Background(), "s", "u", nil)
	if err == nil {
		t.Fatal("Complete() error = nil, want timeout error")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Complete() took %s, timeout of 100ms was not enforced", elapsed)
	}
}
