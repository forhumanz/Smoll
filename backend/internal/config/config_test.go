package config

import "testing"

func TestLoadFrom(t *testing.T) {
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
