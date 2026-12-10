// Package cache stores the two independently versioned, validated datasets.
package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"weather-station/internal/offshore"
	"weather-station/internal/persistence"
	"weather-station/internal/waterlevel"
	"weather-station/internal/weather"
)

type Store struct {
	Dir             string
	CottageLocation *weather.Location
	syncDir         func(string) error
	beforeRename    func(string) error
}

// OffshoreStore keeps the WAM cache isolated by requested coordinates.
type OffshoreStore struct {
	Store    Store
	Location weather.Location
}

func (s OffshoreStore) validate(f *offshore.Forecast) error {
	if f == nil || !s.Location.Valid() || f.Requested != s.Location || !f.Returned.WithinMetre(s.Location) ||
		f.AnalysisTime.IsZero() || f.ResultTime.IsZero() || f.FetchedAt.IsZero() || f.AnalysisTime.After(f.FetchedAt) || len(f.Points) == 0 {
		return errors.New("invalid cached offshore forecast")
	}
	var previous time.Time
	hasHeight := false
	for _, p := range f.Points {
		if p.Time.IsZero() || !p.Time.Equal(p.Time.UTC().Truncate(time.Hour)) || (!previous.IsZero() && !p.Time.After(previous)) ||
			(p.Height != nil && !offshore.ValidHeight(*p.Height)) || (p.Direction != nil && !offshore.ValidDirection(*p.Direction)) {
			return errors.New("invalid cached offshore point")
		}
		previous = p.Time
		hasHeight = hasHeight || p.Height != nil
	}
	if !hasHeight {
		return errors.New("missing cached wave heights")
	}
	return nil
}

func (s OffshoreStore) SaveOffshore(f *offshore.Forecast) error {
	if err := s.validate(f); err != nil {
		return err
	}
	return s.Store.write("offshore-wam.json", envelope[*offshore.Forecast]{Version: 1, Source: "FMI", Station: s.Location.Key(), Parameter: "wam", Data: f})
}

func (s OffshoreStore) LoadOffshore() (*offshore.Forecast, error) {
	f, err := read[*offshore.Forecast](s.Store, "offshore-wam.json", s.Location.Key(), "wam")
	if err != nil {
		return nil, err
	}
	if err := s.validate(f); err != nil {
		return nil, err
	}
	return f, nil
}

type envelope[T any] struct {
	Version   int    `json:"version"`
	Source    string `json:"source"`
	Station   string `json:"station"`
	Parameter string `json:"parameter"`
	Data      T      `json:"data"`
}

func (s Store) write(name string, value any) (err error) {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.Dir, "."+name+"-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() { _ = f.Close(); _ = os.Remove(tmp) }()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if s.beforeRename != nil {
		if err = s.beforeRename(tmp); err != nil {
			return err
		}
	}
	if err = os.Rename(tmp, filepath.Join(s.Dir, name)); err != nil {
		return err
	}
	syncDir := s.syncDir
	if syncDir == nil {
		syncDir = syncDirectory
	}
	if err := syncDir(s.Dir); err != nil {
		return fmt.Errorf("%w: %v", persistence.ErrDurabilityUncertain, err)
	}
	return nil
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func read[T any](s Store, name, station, parameter string) (T, error) {
	var zero T
	b, err := os.ReadFile(filepath.Join(s.Dir, name))
	if err != nil {
		return zero, err
	}
	var e envelope[T]
	if err = json.Unmarshal(b, &e); err != nil {
		return zero, err
	}
	if e.Version != 1 {
		return zero, errors.New("unsupported cache version")
	}
	if e.Source != "FMI" || e.Station != station || e.Parameter != parameter {
		return zero, errors.New("invalid cache source metadata")
	}
	return e.Data, nil
}

func validObservation(o *waterlevel.Observation) error {
	if o == nil || o.ObservedAt.IsZero() || o.FetchedAt.IsZero() || o.ObservedAt.After(o.FetchedAt) || (o.ResultTime != nil && o.ResultTime.IsZero()) || math.IsNaN(o.ValueCM) || math.IsInf(o.ValueCM, 0) {
		return errors.New("invalid cached observation")
	}
	return nil
}
func validForecast(f *waterlevel.Forecast) error {
	if f == nil || f.AnalysisTime.IsZero() || f.ResultTime.IsZero() || f.FetchedAt.IsZero() || f.AnalysisTime.After(f.FetchedAt) || f.UnitStatus != "assumed-cm" || len(f.Points) == 0 {
		return errors.New("invalid cached forecast")
	}
	var previous time.Time
	finite := false
	for _, p := range f.Points {
		if p.Time.IsZero() || (!previous.IsZero() && !p.Time.After(previous)) {
			return errors.New("invalid cached forecast time")
		}
		previous = p.Time
		if p.ValueCM != nil {
			if math.IsNaN(*p.ValueCM) || math.IsInf(*p.ValueCM, 0) {
				return errors.New("invalid cached value")
			}
			finite = true
		}
	}
	if !finite {
		return errors.New("no cached forecast values")
	}
	return nil
}

func (s Store) SaveObservation(o *waterlevel.Observation) error {
	if err := validObservation(o); err != nil {
		return err
	}
	return s.write("observation.json", envelope[*waterlevel.Observation]{Version: 1, Source: "FMI", Station: "134254", Parameter: "WLEVN2K_PT1S_INSTANT", Data: o})
}
func (s Store) SaveForecast(f *waterlevel.Forecast) error {
	if err := validForecast(f); err != nil {
		return err
	}
	return s.write("forecast.json", envelope[*waterlevel.Forecast]{Version: 1, Source: "FMI", Station: "-10022823", Parameter: "SeaLevelN2000", Data: f})
}
func (s Store) LoadObservation() (*waterlevel.Observation, error) {
	type storedObservation struct {
		ValueCM    *float64   `json:"valueCm"`
		ObservedAt time.Time  `json:"observedAt"`
		ResultTime *time.Time `json:"resultTime"`
		FetchedAt  time.Time  `json:"fetchedAt"`
	}
	stored, err := read[*storedObservation](s, "observation.json", "134254", "WLEVN2K_PT1S_INSTANT")
	if err != nil {
		return nil, fmt.Errorf("observation cache: %w", err)
	}
	if stored == nil || stored.ValueCM == nil {
		return nil, errors.New("missing cached observation value")
	}
	o := &waterlevel.Observation{ValueCM: *stored.ValueCM, ObservedAt: stored.ObservedAt, ResultTime: stored.ResultTime, FetchedAt: stored.FetchedAt}
	if err = validObservation(o); err != nil {
		return nil, err
	}
	return o, nil
}
func (s Store) LoadForecast() (*waterlevel.Forecast, error) {
	f, err := read[*waterlevel.Forecast](s, "forecast.json", "-10022823", "SeaLevelN2000")
	if err != nil {
		return nil, fmt.Errorf("forecast cache: %w", err)
	}
	if err = validForecast(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s Store) cottageLocation() weather.Location {
	if s.CottageLocation != nil {
		return *s.CottageLocation
	}
	return weather.DefaultCottageLocation()
}

func validCottageWeather(f *weather.Forecast, requested weather.Location) error {
	if f == nil || f.AnalysisTime.IsZero() || f.ResultTime.IsZero() || f.FetchedAt.IsZero() ||
		!requested.Valid() || f.AnalysisTime.After(f.FetchedAt) || f.Requested != requested ||
		f.Units != weather.ForecastUnits() || len(f.Points) == 0 {
		return errors.New("invalid cached cottage forecast")
	}
	if !f.Returned.WithinMetre(f.Requested) {
		return errors.New("invalid cached location")
	}
	var previous time.Time
	finite := false
	for _, p := range f.Points {
		if p.Time.IsZero() || (!previous.IsZero() && !p.Time.After(previous)) {
			return errors.New("invalid cached forecast time")
		}
		previous = p.Time
		if p.WeatherSymbol != nil && !weather.ValidValue(weather.WeatherSymbol, float64(*p.WeatherSymbol)) {
			return errors.New("invalid cached weather symbol")
		}
		if p.Precipitation != nil && !weather.ValidValue(weather.Precipitation, *p.Precipitation) {
			return errors.New("invalid cached precipitation")
		}
		if p.FeelsLike != nil && !weather.ValidValue(weather.FeelsLike, *p.FeelsLike) {
			return errors.New("invalid cached feels-like value")
		}
		for _, item := range []struct {
			field weather.Field
			value *float64
		}{{weather.Temperature, p.Temperature}, {weather.WindSpeed, p.WindSpeed}, {weather.WindGust, p.WindGust}, {weather.WindDirection, p.WindDirection}} {
			if item.value == nil {
				continue
			}
			if !weather.ValidValue(item.field, *item.value) {
				return errors.New("invalid cached forecast value")
			}
			finite = true
		}
	}
	if !finite {
		return errors.New("no cached forecast values")
	}
	return nil
}

func (s Store) SaveCottageWeather(f *weather.Forecast) error {
	if err := validCottageWeather(f, s.cottageLocation()); err != nil {
		return err
	}
	return s.write("cottage-weather.json", envelope[*weather.Forecast]{Version: 1, Source: "FMI", Station: s.cottageLocation().Key(), Parameter: "cottage-weather", Data: f})
}

func (s Store) LoadCottageWeather() (*weather.Forecast, error) {
	f, err := read[*weather.Forecast](s, "cottage-weather.json", s.cottageLocation().Key(), "cottage-weather")
	if err != nil {
		return nil, fmt.Errorf("cottage weather cache: %w", err)
	}
	if err := validCottageWeather(f, s.cottageLocation()); err != nil {
		return nil, err
	}
	return f, nil
}

// CottageSourceStore isolates the caches and their source identities.
type CottageSourceStore struct {
	Store  Store
	Source string
}

func (s CottageSourceStore) name() (string, error) {
	switch s.Source {
	case "edited", "harmonie":
		return "cottage-weather-" + s.Source + ".json", nil
	default:
		return "", errors.New("unknown cottage weather source")
	}
}

func (s CottageSourceStore) SaveCottageWeather(f *weather.Forecast) error {
	name, err := s.name()
	if err != nil {
		return err
	}
	if err := s.validForecast(f); err != nil {
		return err
	}
	return s.Store.write(name, envelope[*weather.Forecast]{Version: 1, Source: "FMI", Station: s.Store.cottageLocation().Key(), Parameter: "cottage-weather-" + s.Source, Data: f})
}

func (s CottageSourceStore) validForecast(f *weather.Forecast) error {
	if err := validCottageWeather(f, s.Store.cottageLocation()); err != nil {
		return err
	}
	if s.Source == "harmonie" {
		for _, p := range f.Points {
			if p.WindSpeed != nil || p.WindGust != nil || p.WindDirection != nil {
				return nil
			}
		}
		return errors.New("no cached HARMONIE wind values")
	}
	return nil
}

func clearNonWind(f *weather.Forecast) {
	for i := range f.Points {
		f.Points[i].Temperature = nil
		f.Points[i].FeelsLike = nil
		f.Points[i].WeatherSymbol = nil
		f.Points[i].Precipitation = nil
	}
}

func (s CottageSourceStore) LoadCottageWeather() (*weather.Forecast, error) {
	name, err := s.name()
	if err != nil {
		return nil, err
	}
	f, err := read[*weather.Forecast](s.Store, name, s.Store.cottageLocation().Key(), "cottage-weather-"+s.Source)
	if errors.Is(err, os.ErrNotExist) && s.Source == "harmonie" {
		f, err = s.Store.LoadCottageWeather()
	}
	if err != nil {
		return nil, err
	}
	if err := s.validForecast(f); err != nil {
		return nil, err
	}
	if s.Source == "harmonie" {
		clearNonWind(f)
	}
	return f, nil
}
