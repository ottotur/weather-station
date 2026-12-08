package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"weather-station/internal/weather"
)

type CottageWeatherAPI struct {
	Service   *weather.Service
	Harmonie  *weather.Service
	Now       func() time.Time
	Requested *weather.Location
}

type weatherCoverage struct {
	Temperature   *time.Time `json:"temperature"`
	WindSpeed     *time.Time `json:"windSpeed"`
	WindGust      *time.Time `json:"windGust"`
	WindDirection *time.Time `json:"windDirection"`
	WeatherSymbol *time.Time `json:"weatherSymbol"`
}

func weatherPoints(f *weather.Forecast, now time.Time) ([]weather.Point, weatherCoverage) {
	points := []weather.Point{}
	var last weatherCoverage
	if f == nil {
		return points, last
	}
	for _, p := range f.Points {
		if p.Time.Before(now) || p.Time.After(now.Add(48*time.Hour)) {
			continue
		}
		if len(points) > 0 {
			for t := points[len(points)-1].Time.Add(time.Hour); t.Before(p.Time); t = t.Add(time.Hour) {
				points = append(points, weather.Point{Time: t})
			}
		}
		points = append(points, p)
		t := p.Time
		if p.Temperature != nil {
			last.Temperature = &t
		}
		if p.WindSpeed != nil {
			last.WindSpeed = &t
		}
		if p.WindGust != nil {
			last.WindGust = &t
		}
		if p.WindDirection != nil {
			last.WindDirection = &t
		}
		if p.WeatherSymbol != nil {
			last.WeatherSymbol = &t
		}
	}
	return points, last
}

func weatherSource(snapshot weather.Snapshot, now time.Time, dataset string) any {
	points, coverage := weatherPoints(snapshot.Forecast, now)
	var metadata *struct {
		Returned     weather.Location `json:"returned"`
		AnalysisTime time.Time        `json:"analysisTime"`
		ResultTime   time.Time        `json:"resultTime"`
		FetchedAt    time.Time        `json:"fetchedAt"`
	}
	if f := snapshot.Forecast; f != nil {
		metadata = &struct {
			Returned     weather.Location `json:"returned"`
			AnalysisTime time.Time        `json:"analysisTime"`
			ResultTime   time.Time        `json:"resultTime"`
			FetchedAt    time.Time        `json:"fetchedAt"`
		}{f.Returned, f.AnalysisTime, f.ResultTime, f.FetchedAt}
	}
	return struct {
		Units        any               `json:"units"`
		Status       string            `json:"status"`
		FetchError   bool              `json:"fetchError"`
		FetchErrorAt time.Time         `json:"fetchErrorAt"`
		Attempt      weather.Attempt   `json:"attempt"`
		Metadata     any               `json:"metadata"`
		Coverage     weatherCoverage   `json:"coverage"`
		Points       []weather.Point   `json:"points"`
		Source       map[string]string `json:"source"`
	}{
		Units: struct {
			weather.Units
			WeatherSymbol string `json:"weatherSymbol"`
		}{weather.ForecastUnits(), "index"},
		Status: snapshot.Status(now), FetchError: snapshot.FetchError(now), FetchErrorAt: snapshot.FetchErrorAt(), Attempt: snapshot.Attempt,
		Metadata: metadata, Coverage: coverage, Points: points,
		Source: map[string]string{"name": "Ilmatieteen laitos", "dataset": dataset, "licence": "CC BY 4.0", "licenceUrl": "https://creativecommons.org/licenses/by/4.0/"},
	}
}

func (a CottageWeatherAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	now := a.Now().UTC()
	requested := weather.DefaultCottageLocation()
	if a.Requested != nil {
		requested = *a.Requested
	}
	empty := weather.Snapshot{Started: now, Attempt: weather.Attempt{Result: "pending"}}
	edited, harmonie := empty, empty
	if a.Service != nil {
		edited = a.Service.Snapshot()
	}
	if a.Harmonie != nil {
		harmonie = a.Harmonie.Snapshot()
	}
	response := struct {
		SchemaVersion int              `json:"schemaVersion"`
		ServerTime    time.Time        `json:"serverTime"`
		Requested     weather.Location `json:"requested"`
		Edited        any              `json:"edited"`
		Harmonie      any              `json:"harmonie"`
	}{
		SchemaVersion: 2, ServerTime: now, Requested: requested,
		Edited:   weatherSource(edited, now, "Edited-ennuste"),
		Harmonie: weatherSource(harmonie, now, "HARMONIE (MEPS) -pistesääennuste"),
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(response)
}
