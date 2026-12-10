package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"weather-station/internal/offshore"
	"weather-station/internal/weather"
)

type offshoreTestSource struct{ forecast *offshore.Forecast }

func (s offshoreTestSource) Forecast(context.Context, time.Time) (*offshore.Forecast, error) {
	return s.forecast, nil
}

type toggledOffshoreSource struct {
	forecast *offshore.Forecast
	err      error
}

func (s *toggledOffshoreSource) Forecast(context.Context, time.Time) (*offshore.Forecast, error) {
	return s.forecast, s.err
}

type offshoreTestStore struct{}

func (offshoreTestStore) LoadOffshore() (*offshore.Forecast, error) { return nil, nil }
func (offshoreTestStore) SaveOffshore(*offshore.Forecast) error     { return nil }

func TestOffshoreAPI(t *testing.T) {
	now := time.Date(2026, 12, 10, 21, 5, 0, 0, time.UTC)
	loc := weather.Location{Latitude: 60.414616, Longitude: 26.697395}
	h, direction := 1.53, 159.0
	f := &offshore.Forecast{Requested: loc, Returned: loc, AnalysisTime: now.Add(-12 * time.Hour), ResultTime: now.Add(-time.Hour), FetchedAt: now,
		Points: []offshore.Point{{Time: now.Truncate(time.Hour).Add(-time.Hour), Height: &h}, {Time: now.Truncate(time.Hour), Height: &h, Direction: &direction}, {Time: now.Truncate(time.Hour).Add(time.Hour), Direction: &direction}, {Time: now.Truncate(time.Hour).Add(2 * time.Hour), Height: &h}}}
	s := offshore.NewService(offshoreTestSource{f}, offshoreTestStore{}, func() time.Time { return now })
	s.Refresh(context.Background())
	a := OffshoreAPI{Service: s, Requested: &OffshoreLocation{Location: loc, Name: "Lilla Krokö"}, Now: func() time.Time { return now }}
	read := func() map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/offshore", nil))
		var result map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	result := read()
	if result["status"] != "fresh" || result["fetchError"] != false {
		t.Fatalf("status: %+v", result)
	}
	requested := result["requested"].(map[string]any)
	sourceInfo := result["source"].(map[string]any)
	if result["serverTime"] != "2026-12-10T21:05:00Z" || requested["latitude"] != loc.Latitude || requested["name"] != "Lilla Krokö" || sourceInfo["name"] != "Ilmatieteen laitos" || sourceInfo["dataset"] != "WAM-aaltoennuste" {
		t.Fatalf("identity: %+v", result)
	}
	metadata := result["metadata"].(map[string]any)
	if metadata["analysisTime"] != "2026-12-10T09:05:00Z" || metadata["resultTime"] != "2026-12-10T20:05:00Z" || metadata["fetchedAt"] != "2026-12-10T21:05:00Z" {
		t.Fatalf("source times: %+v", metadata)
	}
	points := result["points"].([]any)
	first, partial, last := points[0].(map[string]any), points[1].(map[string]any), points[2].(map[string]any)
	if first["time"] != "2026-12-10T21:00:00Z" || first["height"] != 1.53 || first["direction"] != 159.0 || partial["height"] != nil || partial["direction"] != 159.0 || last["direction"] != nil {
		t.Fatalf("points: %+v", points)
	}
	coverage := result["coverage"].(map[string]any)
	if coverage["height"] != "2026-12-10T23:00:00Z" || coverage["direction"] != "2026-12-10T22:00:00Z" {
		t.Fatalf("coverage: %+v", coverage)
	}
	now = now.Add(time.Second)
	if read()["status"] != "stale" {
		t.Fatal("forecast did not age")
	}
	a.Requested, a.Service = nil, nil
	if read()["status"] != "unconfigured" {
		t.Fatal("unconfigured status missing")
	}
	a.Requested = &OffshoreLocation{Location: loc, Name: "Lilla Krokö"}
	if read()["status"] != "missing" {
		t.Fatal("configured missing status missing")
	}
}

func TestOffshorePartialCoverage(t *testing.T) {
	now := time.Date(2026, 12, 10, 21, 5, 0, 0, time.UTC)
	loc := weather.Location{Latitude: 60.414616, Longitude: 26.697395}
	height, direction := 1.53, 159.0
	f := &offshore.Forecast{Requested: loc, Returned: loc, AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []offshore.Point{{Time: now.Truncate(time.Hour), Direction: &direction}, {Time: now.Truncate(time.Hour).Add(time.Hour), Height: &height}}}
	s := offshore.NewService(offshoreTestSource{f}, offshoreTestStore{}, func() time.Time { return now })
	s.Refresh(context.Background())
	a := OffshoreAPI{Service: s, Requested: &OffshoreLocation{Location: loc, Name: "Lilla Krokö"}, Now: func() time.Time { return now }}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/offshore", nil))
	var result struct {
		Points   []offshore.Point `json:"points"`
		Coverage struct {
			Height    *time.Time `json:"height"`
			Direction *time.Time `json:"direction"`
		} `json:"coverage"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Points[0].Height != nil || *result.Points[0].Direction != 159 || result.Points[1].Direction != nil || result.Coverage.Height == nil || result.Coverage.Direction == nil {
		t.Fatalf("partial data: %+v", result)
	}
	f.Points = []offshore.Point{{Time: now.Truncate(time.Hour), Height: &height}}
	s.Refresh(context.Background())
	w = httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/offshore", nil))
	result.Coverage.Height, result.Coverage.Direction = nil, nil
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Coverage.Height == nil || result.Coverage.Direction != nil || result.Points[0].Direction != nil {
		t.Fatalf("directionless forecast: %+v %v", result, err)
	}
	f.Points = []offshore.Point{{Time: now.Truncate(time.Hour), Direction: &direction}}
	cold := offshore.NewService(offshoreTestSource{f}, offshoreTestStore{}, func() time.Time { return now })
	cold.Refresh(context.Background())
	a.Service = cold
	w = httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/offshore", nil))
	result.Coverage.Height, result.Coverage.Direction = nil, nil
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Coverage.Height != nil || result.Coverage.Direction != nil || len(result.Points) != 0 {
		t.Fatalf("direction-only cold start: %+v %v", result, err)
	}
}

func TestOffshoreAPIInsertsMissingHour(t *testing.T) {
	now := time.Date(2026, 12, 10, 21, 5, 0, 0, time.UTC)
	loc := weather.Location{Latitude: 60.414616, Longitude: 26.697395}
	height := 1.53
	f := &offshore.Forecast{Requested: loc, Returned: loc, AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []offshore.Point{{Time: now.Truncate(time.Hour), Height: &height}, {Time: now.Truncate(time.Hour).Add(2 * time.Hour), Height: &height}}}
	s := offshore.NewService(offshoreTestSource{f}, offshoreTestStore{}, func() time.Time { return now })
	s.Refresh(context.Background())
	a := OffshoreAPI{Service: s, Requested: &OffshoreLocation{Location: loc, Name: "Lilla Krokö"}, Now: func() time.Time { return now }}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/offshore", nil))
	var result struct {
		Points []offshore.Point `json:"points"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Points) != 3 || !result.Points[1].Time.Equal(now.Truncate(time.Hour).Add(time.Hour)) || result.Points[1].Height != nil || result.Points[1].Direction != nil {
		t.Fatalf("missing hour not represented: %+v", result.Points)
	}
}

func TestCottageRequestedName(t *testing.T) {
	now := time.Date(2026, 12, 10, 21, 0, 0, 0, time.UTC)
	a := CottageWeatherAPI{Now: func() time.Time { return now }, Name: "Kesämökki"}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/cottage", nil))
	var result struct {
		Requested struct {
			Name string `json:"name"`
		} `json:"requested"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.Requested.Name != "Kesämökki" {
		t.Fatalf("name: %+v %v", result, err)
	}
}

func TestOffshoreAgeAndFetchErrorAreIndependent(t *testing.T) {
	now := time.Date(2026, 12, 10, 21, 0, 0, 0, time.UTC)
	loc := weather.Location{Latitude: 60.414616, Longitude: 26.697395}
	height := 1.53
	f := &offshore.Forecast{Requested: loc, Returned: loc, AnalysisTime: now.Add(-12 * time.Hour), ResultTime: now.Add(-time.Hour), FetchedAt: now,
		Points: []offshore.Point{{Time: now, Height: &height}, {Time: now.Add(time.Hour), Height: &height}}}
	source := &toggledOffshoreSource{forecast: f}
	s := offshore.NewService(source, offshoreTestStore{}, func() time.Time { return now })
	s.Refresh(context.Background())
	a := OffshoreAPI{Service: s, Requested: &OffshoreLocation{Location: loc, Name: "Lilla Krokö"}, Now: func() time.Time { return now }}
	read := func() struct {
		Status     string           `json:"status"`
		FetchError bool             `json:"fetchError"`
		Metadata   *weatherMetadata `json:"metadata"`
	} {
		t.Helper()
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "/api/weather/offshore", nil))
		var result struct {
			Status     string           `json:"status"`
			FetchError bool             `json:"fetchError"`
			Metadata   *weatherMetadata `json:"metadata"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	if read().Status != "fresh" {
		t.Fatal("exactly twelve hours should be fresh")
	}
	source.err = errors.New("unavailable")
	s.Refresh(context.Background())
	if state := read(); state.Status != "fresh" || !state.FetchError {
		t.Fatalf("fetch failure should be independent: %+v", state)
	}
	now = now.Add(time.Second)
	source.err = nil
	f.FetchedAt = now
	s.Refresh(context.Background())
	if state := read(); state.Status != "stale" || state.FetchError || !state.Metadata.AnalysisTime.Equal(f.AnalysisTime) {
		t.Fatalf("refetch must not refresh model age: %+v", state)
	}
}
