package config

import "testing"

func TestLoadFromDemoMode(t *testing.T) {
	tests := map[string]struct {
		value   string
		want    bool
		wantErr bool
	}{
		"unset":      {value: "", want: false},
		"true":       {value: "true", want: true},
		"false":      {value: "false", want: false},
		"not a bool": {value: "yes", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg, err := loadFrom(func(key string) string {
				if key == "DEMO_MODE" {
					return tt.value
				}
				return ""
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("loadFrom() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && cfg.DemoMode != tt.want {
				t.Errorf("DemoMode = %v, want %v", cfg.DemoMode, tt.want)
			}
		})
	}
}

func TestLoadFromAllowedOrigins(t *testing.T) {
	tests := map[string]struct {
		value string
		want  []string
	}{
		"unset uses the local frontend": {value: "", want: []string{"http://localhost:3000"}},
		"one origin":                    {value: "https://smoll.example", want: []string{"https://smoll.example"}},
		"list is trimmed":               {value: " https://a.example , https://b.example,", want: []string{"https://a.example", "https://b.example"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg, err := loadFrom(func(key string) string {
				if key == "CORS_ALLOWED_ORIGINS" {
					return tt.value
				}
				return ""
			})
			if err != nil {
				t.Fatalf("loadFrom() unexpected error: %v", err)
			}
			if len(cfg.AllowedOrigins) != len(tt.want) {
				t.Fatalf("AllowedOrigins = %v, want %v", cfg.AllowedOrigins, tt.want)
			}
			for i := range tt.want {
				if cfg.AllowedOrigins[i] != tt.want[i] {
					t.Fatalf("AllowedOrigins = %v, want %v", cfg.AllowedOrigins, tt.want)
				}
			}
		})
	}
}
