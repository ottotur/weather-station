package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"weather-station/internal/weather"
)

type weatherStore struct{ f *weather.Forecast }

func (s weatherStore) LoadCottageWeather() (*weather.Forecast, error) { return s.f, nil }
func (s weatherStore) SaveCottageWeather(*weather.Forecast) error     { return nil }

func TestCottageWeatherAPI(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	value := 5.0
	symbol := 3
	f := &weather.Forecast{
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(-time.Hour), WindGust: &value},
			{Time: now, Temperature: &value, WeatherSymbol: &symbol},
			{Time: now.Add(2 * time.Hour), WindSpeed: &value},
			{Time: now.Add(48 * time.Hour), WindDirection: &value},
			{Time: now.Add(49 * time.Hour), WindGust: &value},
		},
	}
	service := weather.NewService(nil, weatherStore{f}, func() time.Time { return now })
	api := CottageWeatherAPI{Service: service, Now: func() time.Time { return now }}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response struct {
		Status       string          `json:"status"`
		Points       []weather.Point `json:"points"`
		Coverage     weatherCoverage `json:"coverage"`
		FetchErrorAt time.Time       `json:"fetchErrorAt"`
		Units        struct {
			WeatherSymbol string `json:"weatherSymbol"`
		} `json:"units"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || response.Status != "fresh" || !response.FetchErrorAt.Equal(now.Add(2*time.Hour)) || len(response.Points) != 49 ||
		response.Points[0].WeatherSymbol == nil || *response.Points[0].WeatherSymbol != 3 || response.Units.WeatherSymbol != "index" ||
		response.Points[1].WeatherSymbol != nil || response.Points[1].Temperature != nil || response.Points[1].WindSpeed != nil ||
		!response.Points[0].Time.Equal(now) || !response.Points[48].Time.Equal(now.Add(48*time.Hour)) {
		t.Fatalf("bad result: %s", w.Body.String())
	}
	if response.Coverage.Temperature == nil || !response.Coverage.Temperature.Equal(now) ||
		response.Coverage.WindSpeed == nil || !response.Coverage.WindSpeed.Equal(now.Add(2*time.Hour)) ||
		response.Coverage.WindGust != nil || response.Coverage.WindDirection == nil || response.Coverage.WeatherSymbol == nil || !response.Coverage.WeatherSymbol.Equal(now) {
		t.Fatalf("bad coverage: %+v", response.Coverage)
	}
	api.Now = func() time.Time { return now.Add(time.Nanosecond) }
	w = httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Coverage.Temperature != nil || response.Coverage.WeatherSymbol != nil {
		t.Fatalf("past value retained: %s %v", w.Body.String(), err)
	}
}

func TestCottageWeatherAPIEmpty(t *testing.T) {
	now := time.Now().UTC()
	service := weather.NewService(nil, weatherStore{}, func() time.Time { return now })
	api := CottageWeatherAPI{Service: service, Now: func() time.Time { return now }}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response["status"] != "missing" || response["metadata"] != nil || len(response["points"].([]any)) != 0 {
		t.Fatalf("bad empty response: %s", w.Body.String())
	}
	coverage := response["coverage"].(map[string]any)
	for _, field := range []string{"temperature", "windSpeed", "windGust", "windDirection", "weatherSymbol"} {
		if value, ok := coverage[field]; !ok || value != nil {
			t.Fatalf("missing empty coverage for %s: %s", field, w.Body.String())
		}
	}
	if len(coverage) != 5 || response["units"].(map[string]any)["weatherSymbol"] != "index" {
		t.Fatalf("unexpected coverage or units: %s", w.Body.String())
	}
	deadline, err := time.Parse(time.RFC3339Nano, response["fetchErrorAt"].(string))
	if err != nil || !deadline.Equal(now.Add(2*time.Hour)) {
		t.Fatalf("unexpected empty-start fetch deadline: %v, %v", deadline, err)
	}
}

func TestCottageWeatherAPIUsesSuppliedLocation(t *testing.T) {
	now := time.Now().UTC()
	location := weather.Location{Latitude: 61.25, Longitude: 27.5}
	service := weather.NewService(nil, weatherStore{}, func() time.Time { return now })
	api := CottageWeatherAPI{Service: service, Now: func() time.Time { return now }, Requested: &location}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response struct {
		Requested weather.Location `json:"requested"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Requested != location {
		t.Fatalf("unexpected requested point: %+v, %v", response.Requested, err)
	}
}
