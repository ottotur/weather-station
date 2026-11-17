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

	"weather-station/internal/waterlevel"
	"weather-station/internal/weather"
)

type Store struct {
	Dir          string
	syncDir      func(string) error
	beforeRename func(string) error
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
		return fmt.Errorf("%w: %v", waterlevel.ErrDurabilityUncertain, err)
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

func validCottageWeather(f *weather.Forecast) error {
	if f == nil || f.AnalysisTime.IsZero() || f.ResultTime.IsZero() || f.FetchedAt.IsZero() ||
		f.AnalysisTime.After(f.FetchedAt) || f.Requested.Latitude != 60.434318 || f.Requested.Longitude != 26.687825 ||
		f.Units != (weather.Units{Temperature: "degC", WindSpeed: "m/s", WindGust: "m/s", WindDirection: "deg"}) || len(f.Points) == 0 {
		return errors.New("invalid cached cottage forecast")
	}
	if math.IsNaN(f.Returned.Latitude) || math.IsNaN(f.Returned.Longitude) || math.IsInf(f.Returned.Latitude, 0) || math.IsInf(f.Returned.Longitude, 0) {
		return errors.New("invalid cached location")
	}
	const radius = 6371008.8
	rad := math.Pi / 180
	dlat := (f.Returned.Latitude - f.Requested.Latitude) * rad
	dlon := (f.Returned.Longitude - f.Requested.Longitude) * rad
	a := math.Sin(dlat/2)*math.Sin(dlat/2) + math.Cos(f.Returned.Latitude*rad)*math.Cos(f.Requested.Latitude*rad)*math.Sin(dlon/2)*math.Sin(dlon/2)
	if 2*radius*math.Asin(math.Sqrt(a)) >= 1 {
		return errors.New("invalid cached location")
	}
	var previous time.Time
	finite := false
	for _, p := range f.Points {
		if p.Time.IsZero() || (!previous.IsZero() && !p.Time.After(previous)) {
			return errors.New("invalid cached forecast time")
		}
		previous = p.Time
		for i, value := range []*float64{p.Temperature, p.WindSpeed, p.WindGust, p.WindDirection} {
			if value == nil {
				continue
			}
			if math.IsNaN(*value) || math.IsInf(*value, 0) || ((i == 1 || i == 2) && *value < 0) || (i == 3 && (*value < 0 || *value > 360)) {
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
	if err := validCottageWeather(f); err != nil {
		return err
	}
	return s.write("cottage-weather.json", envelope[*weather.Forecast]{Version: 1, Source: "FMI", Station: "60.434318,26.687825", Parameter: "cottage-weather", Data: f})
}

func (s Store) LoadCottageWeather() (*weather.Forecast, error) {
	f, err := read[*weather.Forecast](s, "cottage-weather.json", "60.434318,26.687825", "cottage-weather")
	if err != nil {
		return nil, fmt.Errorf("cottage weather cache: %w", err)
	}
	if err := validCottageWeather(f); err != nil {
		return nil, err
	}
	return f, nil
}
