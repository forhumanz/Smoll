package config

import (
	"testing"
	"time"
)

func TestLoadFromPort(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		wantPort int
		wantErr  bool
	}{
		{name: "defaults to 8080 when PORT is unset", env: map[string]string{}, wantPort: 8080},
		{name: "defaults to 8080 when PORT is empty", env: map[string]string{"PORT": ""}, wantPort: 8080},
		{name: "reads PORT", env: map[string]string{"PORT": "3000"}, wantPort: 3000},
		{name: "accepts lowest valid port", env: map[string]string{"PORT": "1"}, wantPort: 1},
		{name: "accepts highest valid port", env: map[string]string{"PORT": "65535"}, wantPort: 65535},
		{name: "rejects non-numeric PORT", env: map[string]string{"PORT": "abc"}, wantErr: true},
		{name: "rejects zero", env: map[string]string{"PORT": "0"}, wantErr: true},
		{name: "rejects negative port", env: map[string]string{"PORT": "-1"}, wantErr: true},
		{name: "rejects port above 65535", env: map[string]string{"PORT": "65536"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }

			cfg, err := loadFrom(getenv)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("loadFrom() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadFrom() unexpected error: %v", err)
			}
			if cfg.Port != tt.wantPort {
				t.Errorf("Port = %d, want %d", cfg.Port, tt.wantPort)
			}
		})
	}
}

func TestLoadFromLLMSettings(t *testing.T) {
	env := map[string]string{
		"HACKATHON_AI_BASE_URL": "https://gateway.example",
		"HACKATHON_AI_KEY":      "test-key",
		"LLM_MODEL":             "claude-haiku-5-5",
	}
	cfg, err := loadFrom(func(key string) string { return env[key] })
	if err != nil {
		t.Fatalf("loadFrom() unexpected error: %v", err)
	}
	if cfg.LLMBaseURL != "https://gateway.example" || cfg.LLMAPIKey != "test-key" || cfg.LLMModel != "claude-haiku-5-5" {
		t.Errorf("LLM settings = %+v, want values from environment", cfg)
	}
}

func TestLoadFromLLMDefaults(t *testing.T) {
	cfg, err := loadFrom(func(string) string { return "" })
	if err != nil {
		t.Fatalf("loadFrom() unexpected error: %v", err)
	}
	if cfg.LLMModel != "claude-haiku-5-5" {
		t.Errorf("LLMModel = %q, want claude-haiku-5-5", cfg.LLMModel)
	}
	if cfg.LLMTimeout != 10*time.Second {
		t.Errorf("LLMTimeout = %s, want 10s", cfg.LLMTimeout)
	}
	if cfg.LLMAPIKey != "" {
		t.Error("LLMAPIKey must stay empty when unset, so the LLM is disabled")
	}
}
