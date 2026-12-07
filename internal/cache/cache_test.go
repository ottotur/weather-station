package cache

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"weather-station/internal/waterlevel"
	"weather-station/internal/weather"
)

type cottageSource struct{ value *weather.Forecast }

func (s cottageSource) CottageForecast(context.Context, time.Time) (*weather.Forecast, error) {
	return s.value, nil
}

func TestCottageWeatherLegacyAndSymbolCache(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	temp, symbol := 5.0, 32
	f := &weather.Forecast{
		Requested: weather.DefaultCottageLocation(), Returned: weather.DefaultCottageLocation(),
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Units:  weather.ForecastUnits(),
		Points: []weather.Point{{Time: now.Add(time.Hour), Temperature: &temp, WeatherSymbol: &symbol}},
	}
	store := Store{Dir: t.TempDir()}
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	restarted := weather.NewService(nil, store, func() time.Time { return now })
	if got := restarted.Snapshot().Forecast; got == nil || got.Points[0].WeatherSymbol == nil || *got.Points[0].WeatherSymbol != 32 {
		t.Fatalf("symbol not restored: %+v", got)
	}
	path := filepath.Join(store.Dir, "cottage-weather.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	legacy := strings.Replace(string(b), `,"weatherSymbol":32`, "", 1)
	if legacy == string(b) {
		t.Fatal("symbol field missing")
	}
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := store.LoadCottageWeather()
	if err != nil || got.Points[0].WeatherSymbol != nil || !got.AnalysisTime.Equal(f.AnalysisTime) || !got.FetchedAt.Equal(f.FetchedAt) || !got.Points[0].Time.Equal(f.Points[0].Time) {
		t.Fatalf("legacy cache: %+v %v", got, err)
	}
}

func TestCottageAtomicWritesAndIsolation(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	normal := Store{Dir: dir}
	value := 5.0
	old := &weather.Forecast{
		Requested:    weather.Location{Latitude: 60.434318, Longitude: 26.687825},
		Returned:     weather.Location{Latitude: 60.43432, Longitude: 26.68783},
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Units:  weather.Units{Temperature: "degC", WindSpeed: "m/s", WindGust: "m/s", WindDirection: "deg"},
		Points: []weather.Point{{Time: now.Add(time.Hour), Temperature: &value}},
	}
	next := *old
	next.AnalysisTime = now
	obs := &waterlevel.Observation{ValueCM: 10, ObservedAt: now, FetchedAt: now}
	if err := normal.SaveObservation(obs); err != nil {
		t.Fatal(err)
	}
	if err := normal.SaveCottageWeather(old); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		broken   Store
		code     string
		diskTime time.Time
	}{
		{"before rename", Store{Dir: dir, beforeRename: func(string) error { return errors.New("interrupted") }}, "cache_error", old.AnalysisTime},
		{"after rename", Store{Dir: dir, syncDir: func(string) error { return errors.New("sync") }}, "cache_durability_uncertain", next.AnalysisTime},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := normal.SaveCottageWeather(old); err != nil {
				t.Fatal(err)
			}
			service := weather.NewService(cottageSource{&next}, tc.broken, func() time.Time { return now })
			service.Refresh(context.Background())
			state := service.Snapshot()
			if !state.Forecast.AnalysisTime.Equal(old.AnalysisTime) || state.Attempt.ErrorCode == nil || *state.Attempt.ErrorCode != tc.code {
				t.Fatalf("invalid state: %+v", state)
			}
			restarted := weather.NewService(cottageSource{&next}, normal, func() time.Time { return now })
			if got := restarted.Snapshot().Forecast; got == nil || !got.AnalysisTime.Equal(tc.diskTime) {
				t.Fatalf("restart state: %+v", got)
			}
			if got, err := normal.LoadObservation(); err != nil || got.ValueCM != 10 {
				t.Fatalf("water level changed: %+v %v", got, err)
			}
		})
	}
}

func TestCottageCacheRejectsInvalidCoordinates(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	v := 5.0
	f := &weather.Forecast{
		Requested:    weather.DefaultCottageLocation(),
		Returned:     weather.Location{Latitude: 420.434318, Longitude: 26.687825},
		AnalysisTime: now, ResultTime: now, FetchedAt: now,
		Units:  weather.Units{Temperature: "degC", WindSpeed: "m/s", WindGust: "m/s", WindDirection: "deg"},
		Points: []weather.Point{{Time: now.Add(time.Hour), Temperature: &v}},
	}
	store := Store{Dir: t.TempDir()}
	if err := store.SaveCottageWeather(f); err == nil {
		t.Fatal("invalid source coordinate accepted")
	}
	// Corrupt an on-disk envelope independently of Save's validation.
	data, err := json.Marshal(envelope[*weather.Forecast]{Version: 1, Source: "FMI", Station: weather.DefaultCottageLocation().Key(), Parameter: "cottage-weather", Data: f})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store.Dir, "cottage-weather.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.LoadCottageWeather(); err == nil {
		t.Fatal("invalid cached coordinate accepted")
	}
}

func TestCottageCacheSuppliedLocationIsolation(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	location := weather.Location{Latitude: 61.25, Longitude: 27.5}
	v := 5.0
	f := &weather.Forecast{
		Requested: location, Returned: location,
		AnalysisTime: now, ResultTime: now, FetchedAt: now,
		Units:  weather.Units{Temperature: "degC", WindSpeed: "m/s", WindGust: "m/s", WindDirection: "deg"},
		Points: []weather.Point{{Time: now.Add(time.Hour), Temperature: &v}},
	}
	store := Store{Dir: t.TempDir(), CottageLocation: &location}
	if err := store.SaveCottageWeather(f); err != nil {
		t.Fatal(err)
	}
	if loaded, err := store.LoadCottageWeather(); err != nil || loaded.Requested != location {
		t.Fatalf("supplied location cache: %+v, %v", loaded, err)
	}
	if _, err := (Store{Dir: store.Dir}).LoadCottageWeather(); err == nil {
		t.Fatal("cache from another location accepted")
	}
}

type observationSource struct{ value *waterlevel.Observation }

func (s observationSource) Observation(context.Context, time.Time) (*waterlevel.Observation, error) {
	return s.value, nil
}
func (s observationSource) Forecast(context.Context, time.Time) (*waterlevel.Forecast, error) {
	return nil, errors.New("not used")
}

func TestSyncFailureAfterReplacement(t *testing.T) {
	now := time.Date(2026, 11, 16, 18, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	normal := Store{Dir: dir}
	old := &waterlevel.Observation{ValueCM: 10, ObservedAt: now, FetchedAt: now}
	next := &waterlevel.Observation{ValueCM: 20, ObservedAt: now, FetchedAt: now}
	v := 40.0
	forecast := &waterlevel.Forecast{AnalysisTime: now, ResultTime: now, FetchedAt: now, UnitStatus: "assumed-cm", Points: []waterlevel.Point{{Time: now, ValueCM: &v}}}
	if err := normal.SaveObservation(old); err != nil {
		t.Fatal(err)
	}
	if err := normal.SaveForecast(forecast); err != nil {
		t.Fatal(err)
	}
	broken := Store{Dir: dir, syncDir: func(string) error { return errors.New("simulated sync failure") }}
	service := waterlevel.NewService(observationSource{next}, broken, func() time.Time { return now })
	service.RefreshObservation(context.Background())
	snapshot := service.Snapshot()
	if snapshot.Observation.ValueCM != 10 || snapshot.ObservationAttempt.ErrorCode == nil || *snapshot.ObservationAttempt.ErrorCode != "cache_durability_uncertain" {
		t.Fatalf("unexpected in-memory state: %+v", snapshot)
	}
	if snapshot.Forecast == nil || *snapshot.Forecast.Points[0].ValueCM != v {
		t.Fatal("other dataset changed")
	}
	restarted := waterlevel.NewService(observationSource{next}, normal, func() time.Time { return now })
	if got := restarted.Snapshot().Observation; got == nil || got.ValueCM != 20 {
		t.Fatalf("replacement not visible after restart: %+v", got)
	}
}

func TestInterruptedBeforeRenamePreservesPublishedAndDisk(t *testing.T) {
	now := time.Date(2026, 11, 16, 18, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	normal := Store{Dir: dir}
	old := &waterlevel.Observation{ValueCM: 10, ObservedAt: now, FetchedAt: now}
	next := &waterlevel.Observation{ValueCM: 20, ObservedAt: now, FetchedAt: now}
	if err := normal.SaveObservation(old); err != nil {
		t.Fatal(err)
	}
	broken := Store{Dir: dir, beforeRename: func(path string) error {
		if err := os.WriteFile(path, []byte(`{"version":1`), 0600); err != nil {
			return err
		}
		return errors.New("interrupted write")
	}}
	service := waterlevel.NewService(observationSource{next}, broken, func() time.Time { return now })
	service.RefreshObservation(context.Background())
	snapshot := service.Snapshot()
	if snapshot.Observation.ValueCM != 10 || snapshot.ObservationAttempt.ErrorCode == nil || *snapshot.ObservationAttempt.ErrorCode != "cache_error" {
		t.Fatalf("%+v", snapshot)
	}
	restarted, err := normal.LoadObservation()
	if err != nil || restarted.ValueCM != 10 {
		t.Fatalf("%+v %v", restarted, err)
	}
}

func TestIndependentRestartAndCorruption(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: dir}
	now := time.Date(2026, 11, 16, 18, 0, 0, 0, time.UTC)
	v := 40.0
	o := &waterlevel.Observation{ValueCM: 32.1, ObservedAt: now, FetchedAt: now}
	f := &waterlevel.Forecast{AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now, UnitStatus: "assumed-cm", Points: []waterlevel.Point{{Time: now.Add(time.Hour), ValueCM: &v}, {Time: now.Add(2 * time.Hour)}}}
	if err := s.SaveObservation(o); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveForecast(f); err != nil {
		t.Fatal(err)
	}
	loadedObservation, err := (Store{Dir: dir}).LoadObservation()
	if err != nil || !loadedObservation.ObservedAt.Equal(o.ObservedAt) || !loadedObservation.FetchedAt.Equal(o.FetchedAt) {
		t.Fatalf("%+v %v", loadedObservation, err)
	}
	got, err := (Store{Dir: dir}).LoadForecast()
	if err != nil || got.UnitStatus != "assumed-cm" || !got.AnalysisTime.Equal(f.AnalysisTime) || !got.ResultTime.Equal(f.ResultTime) || !got.FetchedAt.Equal(f.FetchedAt) || got.Points[1].ValueCM != nil {
		t.Fatalf("%+v %v", got, err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "forecast.json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]any
	if err := json.Unmarshal(b, &stored); err != nil {
		t.Fatal(err)
	}
	if stored["source"] != "FMI" || stored["station"] != "-10022823" || stored["parameter"] != "SeaLevelN2000" {
		t.Fatalf("source metadata: %v", stored)
	}
	stored["parameter"] = "SeaLevel"
	b, err = json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "forecast.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadForecast(); err == nil {
		t.Fatal("incorrect parameter accepted")
	}
	if err := s.SaveForecast(f); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".forecast.json-interrupted.tmp"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadForecast(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "observation.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadObservation(); err == nil {
		t.Fatal("accepted corrupt observation")
	}
	if _, err := s.LoadForecast(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "observation.json"), []byte(`{"version":42,"data":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadObservation(); err == nil {
		t.Fatal("accepted unknown version")
	}
}

func TestFailedWritePreservesPrevious(t *testing.T) {
	dir := t.TempDir()
	s := Store{Dir: dir}
	now := time.Now().UTC()
	o := &waterlevel.Observation{ValueCM: 32.1, ObservedAt: now, FetchedAt: now}
	if err := s.SaveObservation(o); err != nil {
		t.Fatal(err)
	}
	invalid := *o
	invalid.ObservedAt = now.Add(time.Hour)
	if err := s.SaveObservation(&invalid); err == nil {
		t.Fatal("invalid value accepted")
	}
	old, err := s.LoadObservation()
	if err != nil || old.ValueCM != 32.1 {
		t.Fatalf("%+v %v", old, err)
	}
	bad := Store{Dir: filepath.Join(dir, "not-a-directory")}
	if err := bad.SaveObservation(o); err == nil {
		t.Fatal("write unexpectedly succeeded")
	}
}

func TestObservationMissingOrNullValueRejected(t *testing.T) {
	now := time.Date(2026, 11, 16, 18, 0, 0, 0, time.UTC)
	for _, value := range []string{"missing", "null"} {
		t.Run(value, func(t *testing.T) {
			store := Store{Dir: t.TempDir()}
			o := &waterlevel.Observation{ValueCM: 32.1, ObservedAt: now, FetchedAt: now}
			if err := store.SaveObservation(o); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(store.Dir, "observation.json")
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatal(err)
			}
			data := doc["data"].(map[string]any)
			if value == "missing" {
				delete(data, "valueCm")
			} else {
				data["valueCm"] = nil
			}
			b, err = json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, b, 0600); err != nil {
				t.Fatal(err)
			}
			if got, err := store.LoadObservation(); err == nil {
				t.Fatalf("invalid cache accepted: %+v", got)
			}
		})
	}
}

func TestZeroObservationIsValid(t *testing.T) {
	now := time.Date(2026, 11, 16, 18, 0, 0, 0, time.UTC)
	store := Store{Dir: t.TempDir()}
	if err := store.SaveObservation(&waterlevel.Observation{ValueCM: 0, ObservedAt: now, FetchedAt: now}); err != nil {
		t.Fatal(err)
	}
	got, err := store.LoadObservation()
	if err != nil || got.ValueCM != 0 {
		t.Fatalf("valid zero rejected: %+v %v", got, err)
	}
}

func TestLegacyObservationHasUnknownResultTime(t *testing.T) {
	now := time.Date(2026, 11, 16, 18, 0, 0, 0, time.UTC)
	store := Store{Dir: t.TempDir()}
	if err := store.SaveObservation(&waterlevel.Observation{ValueCM: 32.1, ObservedAt: now, FetchedAt: now}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Dir, "observation.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc["data"].(map[string]any), "resultTime")
	b, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := store.LoadObservation()
	if err != nil || got.ResultTime != nil || got.ValueCM != 32.1 {
		t.Fatalf("legacy cache: %+v %v", got, err)
	}
}
