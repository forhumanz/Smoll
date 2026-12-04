package httpapi

import (
	"net/http"
	"strconv"

	"github.com/forhumanz/smoll/app/api/internal/contracts"
	"github.com/forhumanz/smoll/app/api/internal/weather"
)

// handleWeather serves GET /api/weather. It accepts either:
//   - ?lat=48.8566&lon=2.3522  (coordinates)
//   - ?city=Paris               (city name, resolved via geocoding)
// At least one of the two must be provided.
func handleWeather(client weather.Fetcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		latStr := q.Get("lat")
		lonStr := q.Get("lon")
		city := q.Get("city")

		var (
			current weather.Current
			err     error
		)
		switch {
		case latStr != "" && lonStr != "":
			lat, latErr := strconv.ParseFloat(latStr, 64)
			lon, lonErr := strconv.ParseFloat(lonStr, 64)
			if latErr != nil || lonErr != nil {
				writeError(w, http.StatusBadRequest, "invalid_coordinates", "lat and lon must be numbers", nil)
				return
			}
			current, err = client.FetchByCoords(r.Context(), lat, lon)
		case city != "":
			current, err = client.FetchByCity(r.Context(), city)
		default:
			writeError(w, http.StatusBadRequest, "missing_params", "provide lat+lon or city", nil)
			return
		}
		if err != nil {
			writeError(w, http.StatusBadGateway, "weather_fetch_failed", err.Error(), nil)
			return
		}

		signals := current.Signals()
		resp := contracts.WeatherResponse{
			Condition:       string(current.Condition),
			Temperature:     current.Temperature,
			WindSpeed:       current.WindSpeed,
			Description:     current.Description,
			OutdoorFriendly: signals.IsOutdoorFriendly(),
			Hot:             signals.Hot,
			Cold:            signals.Cold,
			Windy:           signals.Windy,
			Weather:         string(current.Condition),
			FetchedAt:       current.FetchedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		writeJSON(w, http.StatusOK, resp)
	}
}
