package cache

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"weather-station/internal/weather"
)

func cottageForecastFixture(now time.Time, points ...weather.Point) *weather.Forecast {
	return &weather.Forecast{
		Requested: weather.DefaultCottageLocation(), Returned: weather.DefaultCottageLocation(),
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Units: weather.ForecastUnits(), Points: points,
	}
}

func TestEditedPrecipitationRestartAndLegacy(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	temp, zero, rain := 5.0, 0.0, 0.3
	store := CottageSourceStore{Store: Store{Dir: t.TempDir()}, Source: "edited"}
	f := cottageForecastFixture(now,
		weather.Point{Time: now.Add(time.Hour), Temperature: &temp, Precipitation: &zero},
		weather.Point{Time: now.Add(2 * time.Hour), Temperature: &temp, Precipitation: &rain})
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	service := weather.NewService(nil, store, func() time.Time { return now })
	got := service.Snapshot().Forecast
	if !reflect.DeepEqual(got, f) {
		t.Fatalf("restart: got %+v want %+v", got, f)
	}
	*got.Points[0].Precipitation = 99
	if *service.Snapshot().Forecast.Points[0].Precipitation != 0 {
		t.Fatal("snapshot shares precipitation pointer")
	}
	f.Points[0].Precipitation, f.Points[1].Precipitation = nil, nil
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	got = weather.NewService(nil, store, func() time.Time { return now }).Snapshot().Forecast
	if !reflect.DeepEqual(got, f) {
		t.Fatalf("legacy cache: got %+v want %+v", got, f)
	}
}

func TestEditedFeelsLikeRestartAndLegacy(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	temp, feels, wind := 5.0, -2.0, 3.0
	base := Store{Dir: t.TempDir()}
	edited := CottageSourceStore{Store: base, Source: "edited"}
	harmonie := CottageSourceStore{Store: base, Source: "harmonie"}
	f := cottageForecastFixture(now, weather.Point{Time: now.Add(time.Hour), Temperature: &temp, WindSpeed: &wind, FeelsLike: &feels})
	if err := edited.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	service := weather.NewService(nil, edited, func() time.Time { return now })
	got := service.Snapshot().Forecast
	if !reflect.DeepEqual(got, f) {
		t.Fatalf("restart: got %+v want %+v", got, f)
	}
	*got.Points[0].FeelsLike = 100
	if *service.Snapshot().Forecast.Points[0].FeelsLike != feels {
		t.Fatal("snapshot shares feels-like pointer")
	}
	if err := harmonie.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	h, err := harmonie.LoadCottageWeather()
	if err != nil || h.Points[0].FeelsLike != nil || h.Points[0].Temperature != nil || *h.Points[0].WindSpeed != wind {
		t.Fatalf("non-wind data leaked: %+v %v", h, err)
	}
	f.Points[0].FeelsLike = nil
	if err := edited.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	legacy, err := edited.LoadCottageWeather()
	if err != nil || !reflect.DeepEqual(legacy, f) {
		t.Fatalf("legacy cache changed: %+v %v", legacy, err)
	}
}

func TestCottageSourceCachesAndLegacy(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	temp, wind, symbol := 5.0, 8.0, 32
	f := cottageForecastFixture(now, weather.Point{Time: now.Add(time.Hour), Temperature: &temp, WindSpeed: &wind, WeatherSymbol: &symbol})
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
	f := cottageForecastFixture(now, weather.Point{Time: now.Add(time.Hour), Temperature: &temp, WeatherSymbol: &symbol})
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	harmonie := CottageSourceStore{Store: store, Source: "harmonie"}
	if _, err := harmonie.LoadCottageWeather(); err == nil {
		t.Fatal("legacy temperature and symbol must not validate a wind-only forecast")
	}
}

func TestHarmonieSourceCacheRequiresWind(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	temp, symbol := 5.0, 32
	store := Store{Dir: t.TempDir()}
	f := cottageForecastFixture(now, weather.Point{Time: now.Add(time.Hour), Temperature: &temp, WeatherSymbol: &symbol})
	harmonie := CottageSourceStore{Store: store, Source: "harmonie"}
	if err := harmonie.SaveCottageWeather(f); err == nil {
		t.Fatal("temperature-only HARMONIE forecast was saved")
	}
	// Write an independently created cache, bypassing Save's validation.
	err := store.write("cottage-weather-harmonie.json", envelope[*weather.Forecast]{
		Version: 1, Source: "FMI", Station: store.cottageLocation().Key(), Parameter: "cottage-weather-harmonie", Data: f,
	})
	if err != nil {
		t.Fatal(err)
	}
	service := weather.NewService(nil, harmonie, func() time.Time { return now })
	if service.Snapshot().Forecast != nil {
		t.Fatal("temperature-only HARMONIE cache published on restart")
	}
	edited := CottageSourceStore{Store: store, Source: "edited"}
	if err := edited.SaveCottageWeather(f); err != nil {
		t.Fatalf("temperature-only Edited forecast must remain valid: %v", err)
	}
	if _, err := edited.LoadCottageWeather(); err != nil {
		t.Fatalf("temperature-only Edited cache must remain valid: %v", err)
	}
}

func TestHarmonieSourceCacheAcceptsEachWindField(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	value, zero := 5.0, 0.0
	for name, point := range map[string]weather.Point{
		"speed":          {Time: now.Add(time.Hour), WindSpeed: &value},
		"gust":           {Time: now.Add(time.Hour), WindGust: &value},
		"direction":      {Time: now.Add(time.Hour), WindDirection: &value},
		"zero speed":     {Time: now.Add(time.Hour), WindSpeed: &zero},
		"zero gust":      {Time: now.Add(time.Hour), WindGust: &zero},
		"zero direction": {Time: now.Add(time.Hour), WindDirection: &zero},
	} {
		t.Run(name, func(t *testing.T) {
			store := CottageSourceStore{Store: Store{Dir: t.TempDir()}, Source: "harmonie"}
			f := cottageForecastFixture(now, point)
			if err := store.SaveCottageWeather(f); err != nil {
				t.Fatal(err)
			}
			got, err := store.LoadCottageWeather()
			if err != nil || len(got.Points) != 1 || !reflect.DeepEqual(got.Points[0], point) {
				t.Fatalf("valid wind forecast not restored: %+v, %v", got, err)
			}
		})
	}
}

func TestHarmonieSourceCacheRejectsInvalidWind(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	negative, tooLarge, temp := -1.0, 361.0, 5.0
	for name, point := range map[string]weather.Point{
		"negative speed":     {Time: now.Add(time.Hour), WindSpeed: &negative, Temperature: &temp},
		"negative gust":      {Time: now.Add(time.Hour), WindGust: &negative, Temperature: &temp},
		"negative direction": {Time: now.Add(time.Hour), WindDirection: &negative, Temperature: &temp},
		"direction over 360": {Time: now.Add(time.Hour), WindDirection: &tooLarge, Temperature: &temp},
	} {
		t.Run(name, func(t *testing.T) {
			store := Store{Dir: t.TempDir()}
			harmonie := CottageSourceStore{Store: store, Source: "harmonie"}
			f := cottageForecastFixture(now, point)
			if err := harmonie.SaveCottageWeather(f); err == nil {
				t.Fatal("invalid wind was saved")
			}
			if err := store.write("cottage-weather-harmonie.json", envelope[*weather.Forecast]{
				Version: 1, Source: "FMI", Station: store.cottageLocation().Key(), Parameter: "cottage-weather-harmonie", Data: f,
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := harmonie.LoadCottageWeather(); err == nil {
				t.Fatal("invalid cached wind was restored")
			}
		})
	}
}

func TestHarmonieStaleCacheRestoredWithOriginalTimes(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	wind := 5.0
	for _, legacy := range []bool{false, true} {
		t.Run(map[bool]string{false: "source", true: "legacy"}[legacy], func(t *testing.T) {
			store := Store{Dir: t.TempDir()}
			harmonie := CottageSourceStore{Store: store, Source: "harmonie"}
			f := cottageForecastFixture(now, weather.Point{Time: now.Add(time.Hour), WindSpeed: &wind})
			f.AnalysisTime = now.Add(-12*time.Hour - time.Second)
			var err error
			if legacy {
				err = store.SaveCottageWeather(f)
			} else {
				err = harmonie.SaveCottageWeather(f)
			}
			if err != nil {
				t.Fatal(err)
			}
			snapshot := weather.NewService(nil, harmonie, func() time.Time { return now }).Snapshot()
			got := snapshot.Forecast
			if got == nil || snapshot.Status(now) != "stale" || !got.AnalysisTime.Equal(f.AnalysisTime) ||
				!got.ResultTime.Equal(f.ResultTime) || !got.FetchedAt.Equal(f.FetchedAt) ||
				!got.Points[0].Time.Equal(f.Points[0].Time) || got.Points[0].WindSpeed == nil || *got.Points[0].WindSpeed != wind {
				t.Fatalf("stale forecast or original times lost: %+v", snapshot)
			}
		})
	}
}
