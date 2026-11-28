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
