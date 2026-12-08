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
	var wrapper struct {
		SchemaVersion int `json:"schemaVersion"`
		Edited        struct {
			Status       string          `json:"status"`
			Points       []weather.Point `json:"points"`
			Coverage     weatherCoverage `json:"coverage"`
			FetchErrorAt time.Time       `json:"fetchErrorAt"`
			Units        struct {
				WeatherSymbol string `json:"weatherSymbol"`
			} `json:"units"`
		} `json:"edited"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &wrapper); err != nil {
		t.Fatal(err)
	}
	response := wrapper.Edited
	if w.Code != http.StatusOK || wrapper.SchemaVersion != 2 || response.Status != "fresh" || !response.FetchErrorAt.Equal(now.Add(2*time.Hour)) || len(response.Points) != 49 ||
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
	if err := json.Unmarshal(w.Body.Bytes(), &wrapper); err != nil || wrapper.Edited.Coverage.Temperature != nil || wrapper.Edited.Coverage.WeatherSymbol != nil {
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
	if response["schemaVersion"] != float64(2) {
		t.Fatalf("wrong version: %s", w.Body.String())
	}
	for _, name := range []string{"edited", "harmonie"} {
		source := response[name].(map[string]any)
		if source["status"] != "missing" || source["metadata"] != nil || len(source["points"].([]any)) != 0 {
			t.Fatalf("bad empty response: %s", w.Body.String())
		}
		coverage := source["coverage"].(map[string]any)
		for _, field := range []string{"temperature", "windSpeed", "windGust", "windDirection", "weatherSymbol"} {
			if value, ok := coverage[field]; !ok || value != nil {
				t.Fatalf("missing empty coverage for %s: %s", field, w.Body.String())
			}
		}
		if len(coverage) != 5 || source["units"].(map[string]any)["weatherSymbol"] != "index" {
			t.Fatalf("unexpected coverage or units: %s", w.Body.String())
		}
		deadline, err := time.Parse(time.RFC3339Nano, source["fetchErrorAt"].(string))
		if err != nil || !deadline.Equal(now.Add(2*time.Hour)) {
			t.Fatalf("unexpected empty-start fetch deadline: %v, %v", deadline, err)
		}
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

func TestCottageWeatherAPISourcesAreIndependent(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	wind := 5.0
	f := &weather.Forecast{AnalysisTime: now.Add(-13 * time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{{Time: now.Add(time.Hour), WindSpeed: &wind}, {Time: now.Add(49 * time.Hour), WindGust: &wind}}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{}, clock), Harmonie: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response struct {
		Edited struct {
			Status   string          `json:"status"`
			Metadata any             `json:"metadata"`
			Points   []weather.Point `json:"points"`
		} `json:"edited"`
		Harmonie struct {
			Status   string          `json:"status"`
			Points   []weather.Point `json:"points"`
			Coverage weatherCoverage `json:"coverage"`
		} `json:"harmonie"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Edited.Status != "missing" || response.Edited.Metadata != nil || len(response.Edited.Points) != 0 ||
		response.Harmonie.Status != "stale" || len(response.Harmonie.Points) != 1 || response.Harmonie.Coverage.WindSpeed == nil || response.Harmonie.Coverage.WindGust != nil {
		t.Fatalf("sources or coverage incorrect: %s", w.Body.String())
	}
}
