package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"weather-station/internal/weather"
)

func TestCottageSourceCachesAndLegacy(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	temp, wind, symbol := 5.0, 8.0, 32
	f := &weather.Forecast{
		Requested: weather.DefaultCottageLocation(), Returned: weather.DefaultCottageLocation(),
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Units: weather.ForecastUnits(), Points: []weather.Point{{Time: now.Add(time.Hour), Temperature: &temp, WindSpeed: &wind, WeatherSymbol: &symbol}},
	}
	store := Store{Dir: t.TempDir()}
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	edited := CottageSourceStore{Store: store, Source: "edited"}
	harmonie := CottageSourceStore{Store: store, Source: "harmonie"}
	if _, err := edited.LoadCottageWeather(); err == nil {
		t.Fatal("edited used legacy cache")
	}
	old, err := harmonie.LoadCottageWeather()
	if err != nil || old.Points[0].WindSpeed == nil || old.Points[0].Temperature != nil || old.Points[0].WeatherSymbol != nil ||
		!old.AnalysisTime.Equal(f.AnalysisTime) || !old.ResultTime.Equal(f.ResultTime) || !old.FetchedAt.Equal(f.FetchedAt) {
		t.Fatalf("legacy migration: %+v %v", old, err)
	}
	if err := edited.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	f2 := *f
	f2.AnalysisTime = now
	if err := harmonie.SaveCottageWeather(&f2); err != nil {
		t.Fatal(err)
	}
	e, err := edited.LoadCottageWeather()
	if err != nil || e.Points[0].Temperature == nil || !e.AnalysisTime.Equal(f.AnalysisTime) {
		t.Fatalf("edited restart: %+v %v", e, err)
	}
	h, err := harmonie.LoadCottageWeather()
	if err != nil || !h.AnalysisTime.Equal(now) || h.Points[0].Temperature != nil {
		t.Fatalf("harmonie restart: %+v %v", h, err)
	}
	b, err := os.ReadFile(filepath.Join(store.Dir, "cottage-weather-edited.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, "cottage-weather-harmonie.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := harmonie.LoadCottageWeather(); err == nil {
		t.Fatal("wrong source cache accepted")
	}
}

func TestLegacyCottageWithoutWindIsNotPublished(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	temp, symbol := 5.0, 32
	store := Store{Dir: t.TempDir()}
	f := &weather.Forecast{
		Requested: weather.DefaultCottageLocation(), Returned: weather.DefaultCottageLocation(),
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Units: weather.ForecastUnits(), Points: []weather.Point{{Time: now.Add(time.Hour), Temperature: &temp, WeatherSymbol: &symbol}},
	}
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	harmonie := CottageSourceStore{Store: store, Source: "harmonie"}
	if _, err := harmonie.LoadCottageWeather(); err == nil {
		t.Fatal("legacy temperature and symbol must not validate a wind-only forecast")
	}
}
