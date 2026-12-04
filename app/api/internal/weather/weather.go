// Package weather fetches current weather conditions from the Open-Meteo API,
// which is free and requires no API key. The result is mapped to a small set
// of condition values used by the decision pipeline to gate outdoor actions.
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Condition is the coarse weather condition used by the decision pipeline.
type Condition string

const (
	ConditionSunny  Condition = "sunny"
	ConditionCloudy Condition = "cloudy"
	ConditionRainy  Condition = "rainy"
	ConditionSnowy  Condition = "snowy"
	ConditionStormy Condition = "stormy"
	ConditionUnknown Condition = "unknown"
)

// Current is the weather at one location right now.
type Current struct {
	Condition   Condition `json:"condition"`
	Temperature float64   `json:"temperature_c"`
	WindSpeed   float64   `json:"wind_speed_kmh"`
	Description string    `json:"description"`
	FetchedAt   time.Time `json:"fetched_at"`
}

// Signals holds the derived weather signals used by the decision pipeline.
type Signals struct {
	Condition        Condition `json:"condition"`
	Temperature      float64   `json:"temperature_c"`
	WindSpeed        float64   `json:"wind_speed_kmh"`
	// Hot is true when temperature >= 30°C.
	Hot bool `json:"hot"`
	// Cold is true when temperature <= 5°C.
	Cold bool `json:"cold"`
	// Windy is true when wind speed >= 40 km/h.
	Windy bool `json:"windy"`
}

// Signals derives the decision-relevant signals from a Current reading.
func (c Current) Signals() Signals {
	return Signals{
		Condition:   c.Condition,
		Temperature: c.Temperature,
		WindSpeed:   c.WindSpeed,
		Hot:         c.Temperature >= 30,
		Cold:        c.Temperature <= 5,
		Windy:       c.WindSpeed >= 40,
	}
}

// IsOutdoorFriendly reports whether the condition allows outdoor actions.
// Windy or stormy conditions also block outdoor actions.
func (s Signals) IsOutdoorFriendly() bool {
	if s.Condition == ConditionRainy || s.Condition == ConditionSnowy || s.Condition == ConditionStormy {
		return false
	}
	if s.Windy {
		return false
	}
	return true
}

// Fetcher is anything that can return current weather by coordinates or city.
// *Client and *CachedClient both implement it.
type Fetcher interface {
	FetchByCoords(ctx context.Context, lat, lon float64) (Current, error)
	FetchByCity(ctx context.Context, city string) (Current, error)
}

// Client calls the Open-Meteo API. The zero value is not usable; use New.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// New returns a Client with the given HTTP client and timeout. baseURL
// defaults to the public Open-Meteo endpoint when empty.
func New(httpClient *http.Client, baseURL string) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	if baseURL == "" {
		baseURL = "https://api.open-meteo.com/v1/forecast"
	}
	return &Client{httpClient: httpClient, baseURL: baseURL}
}

// FetchByCoords returns the current weather for a latitude/longitude pair.
func (c *Client) FetchByCoords(ctx context.Context, lat, lon float64) (Current, error) {
	v := url.Values{}
	v.Set("latitude", fmt.Sprintf("%.4f", lat))
	v.Set("longitude", fmt.Sprintf("%.4f", lon))
	v.Set("current", "temperature_2m,weather_code,wind_speed_10m")
	return c.fetch(ctx, v)
}

// FetchByCity resolves a city name to coordinates via the Open-Meteo
// geocoding API, then fetches the current weather.
func (c *Client) FetchByCity(ctx context.Context, city string) (Current, error) {
	coords, err := c.geocode(ctx, city)
	if err != nil {
		return Current{}, err
	}
	return c.FetchByCoords(ctx, coords.Latitude, coords.Longitude)
}

type geocodeResult struct {
	Results []struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Name      string  `json:"name"`
	} `json:"results"`
}

type coords struct {
	Latitude  float64
	Longitude float64
}

func (c *Client) geocode(ctx context.Context, city string) (coords, error) {
	v := url.Values{}
	v.Set("name", city)
	v.Set("count", "1")
	v.Set("language", "en")
	v.Set("format", "json")

	endpoint := "https://geocoding-api.open-meteo.com/v1/search?" + v.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return coords{}, fmt.Errorf("build geocode request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return coords{}, fmt.Errorf("geocode request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return coords{}, fmt.Errorf("geocode status %d", resp.StatusCode)
	}
	var result geocodeResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return coords{}, fmt.Errorf("decode geocode response: %w", err)
	}
	if len(result.Results) == 0 {
		return coords{}, fmt.Errorf("city %q not found", city)
	}
	return coords{Latitude: result.Results[0].Latitude, Longitude: result.Results[0].Longitude}, nil
}

type openMeteoResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		WeatherCode int     `json:"weather_code"`
		WindSpeed   float64 `json:"wind_speed_10m"`
	} `json:"current"`
}

func (c *Client) fetch(ctx context.Context, v url.Values) (Current, error) {
	endpoint := c.baseURL + "?" + v.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Current{}, fmt.Errorf("build weather request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Current{}, fmt.Errorf("weather request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Current{}, fmt.Errorf("weather status %d", resp.StatusCode)
	}
	var result openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Current{}, fmt.Errorf("decode weather response: %w", err)
	}
	cond, desc := mapWeatherCode(result.Current.WeatherCode)
	return Current{
		Condition:   cond,
		Temperature: result.Current.Temperature,
		WindSpeed:   result.Current.WindSpeed,
		Description: desc,
		FetchedAt:   time.Now(),
	}, nil
}

// mapWeatherCode converts WMO weather interpretation codes to our Condition.
// https://open-meteo.com/en/docs
func mapWeatherCode(code int) (Condition, string) {
	switch {
	case code == 0:
		return ConditionSunny, "Clear sky"
	case code >= 1 && code <= 3:
		return ConditionCloudy, "Partly cloudy"
	case code == 45 || code == 48:
		return ConditionCloudy, "Foggy"
	case code >= 51 && code <= 57:
		return ConditionRainy, "Drizzle"
	case code >= 61 && code <= 67:
		return ConditionRainy, "Rain"
	case code >= 71 && code <= 77:
		return ConditionSnowy, "Snow"
	case code >= 80 && code <= 82:
		return ConditionRainy, "Rain showers"
	case code >= 85 && code <= 86:
		return ConditionSnowy, "Snow showers"
	case code == 95:
		return ConditionStormy, "Thunderstorm"
	case code == 96 || code == 99:
		return ConditionStormy, "Thunderstorm with hail"
	default:
		return ConditionUnknown, "Unknown"
	}
}

// IsOutdoorFriendly reports whether the condition allows outdoor actions.
func (c Condition) IsOutdoorFriendly() bool {
	return c == ConditionSunny || c == ConditionCloudy
}
