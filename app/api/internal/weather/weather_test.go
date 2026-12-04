package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMapWeatherCode(t *testing.T) {
	tests := []struct {
		code int
		want Condition
	}{
		{0, ConditionSunny},
		{1, ConditionCloudy},
		{3, ConditionCloudy},
		{45, ConditionCloudy},
		{51, ConditionRainy},
		{61, ConditionRainy},
		{65, ConditionRainy},
		{71, ConditionSnowy},
		{75, ConditionSnowy},
		{80, ConditionRainy},
		{95, ConditionStormy},
		{96, ConditionStormy},
		{999, ConditionUnknown},
	}
	for _, tt := range tests {
		got, _ := mapWeatherCode(tt.code)
		if got != tt.want {
			t.Errorf("mapWeatherCode(%d) = %s, want %s", tt.code, got, tt.want)
		}
	}
}

func TestConditionIsOutdoorFriendly(t *testing.T) {
	friendly := []Condition{ConditionSunny, ConditionCloudy}
	unfriendly := []Condition{ConditionRainy, ConditionSnowy, ConditionStormy, ConditionUnknown}
	for _, c := range friendly {
		if !c.IsOutdoorFriendly() {
			t.Errorf("%s should be outdoor friendly", c)
		}
	}
	for _, c := range unfriendly {
		if c.IsOutdoorFriendly() {
			t.Errorf("%s should NOT be outdoor friendly", c)
		}
	}
}

func TestFetchByCoords(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("current") != "temperature_2m,weather_code" {
			t.Errorf("unexpected current param: %s", r.URL.Query().Get("current"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{
				"temperature_2m": 22.5,
				"weather_code":   0,
			},
		})
	}))
	defer server.Close()

	client := New(server.Client(), server.URL)
	got, err := client.FetchByCoords(context.Background(), 48.8566, 2.3522)
	if err != nil {
		t.Fatalf("FetchByCoords: %v", err)
	}
	if got.Condition != ConditionSunny {
		t.Errorf("Condition = %s, want %s", got.Condition, ConditionSunny)
	}
	if got.Temperature != 22.5 {
		t.Errorf("Temperature = %f, want 22.5", got.Temperature)
	}
}

func TestFetchByCoordsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := New(server.Client(), server.URL)
	_, err := client.FetchByCoords(context.Background(), 0, 0)
	if err == nil {
		t.Fatal("expected error for status 500")
	}
}
