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

type cottageWeatherSource uint8

const (
	editedWeatherSource cottageWeatherSource = iota
	harmonieWeatherSource
)

func weatherPoints(f *weather.Forecast, now time.Time, preserveLeadingGap bool) ([]weather.Point, weatherCoverage) {
	points := []weather.Point{}
	var last weatherCoverage
	if f == nil {
		return points, last
	}
	var previous time.Time
	for _, p := range f.Points {
		if p.Time.Before(now) {
			previous = p.Time
			continue
		}
		if p.Time.After(now.Add(48 * time.Hour)) {
			continue
		}
		var gapAfter time.Time
		if len(points) > 0 {
			gapAfter = points[len(points)-1].Time
		} else if preserveLeadingGap {
			gapAfter = previous
		}
		if !gapAfter.IsZero() {
			t := gapAfter.Add(time.Hour)
			if t.Before(now) {
				t = t.Add((now.Sub(t) / time.Hour) * time.Hour)
				if t.Before(now) {
					t = t.Add(time.Hour)
				}
			}
			for ; t.Before(p.Time); t = t.Add(time.Hour) {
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

func weatherSource(snapshot weather.Snapshot, now time.Time, source cottageWeatherSource) any {
	isEdited := source == editedWeatherSource
	dataset := "HARMONIE (MEPS) -pistesääennuste"
	if isEdited {
		dataset = "Edited-ennuste"
	}
	points, coverage := weatherPoints(snapshot.Forecast, now, isEdited)
	units := any(struct {
		weather.Units
		WeatherSymbol string `json:"weatherSymbol"`
	}{weather.ForecastUnits(), "index"})
	responsePoints := any(points)
	responseCoverage := any(coverage)
	if !isEdited {
		for i := range points {
			points[i].Precipitation = nil
		}
	}
	if isEdited {
		currentHourStart := now.UTC().Truncate(time.Hour)
		windowEnd := now.Add(48 * time.Hour)
		type editedPoint struct {
			weather.Point
			Precipitation *float64 `json:"precipitation"`
		}
		editedPoints := make([]editedPoint, 0, len(points))
		var precipitationCoverage *time.Time
		for _, p := range points {
			rain := p.Precipitation
			isHourly := p.Time.Equal(p.Time.Truncate(time.Hour))
			startsInWindow := !p.Time.Add(-time.Hour).Before(currentHourStart)
			endsInWindow := !p.Time.After(windowEnd)
			if !isHourly || !startsInWindow || !endsInWindow {
				rain = nil
			}
			if rain != nil {
				t := p.Time
				precipitationCoverage = &t
			}
			editedPoints = append(editedPoints, editedPoint{p, rain})
		}
		responsePoints = editedPoints
		responseCoverage = struct {
			weatherCoverage
			Precipitation *time.Time `json:"precipitation"`
		}{coverage, precipitationCoverage}
		units = struct {
			weather.Units
			WeatherSymbol string `json:"weatherSymbol"`
			Precipitation string `json:"precipitation"`
		}{weather.ForecastUnits(), "index", "mm"}
	}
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
		Coverage     any               `json:"coverage"`
		Points       any               `json:"points"`
		Source       map[string]string `json:"source"`
	}{
		Units:  units,
		Status: snapshot.Status(now), FetchError: snapshot.FetchError(now), FetchErrorAt: snapshot.FetchErrorAt(), Attempt: snapshot.Attempt,
		Metadata: metadata, Coverage: responseCoverage, Points: responsePoints,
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
		Edited:   weatherSource(edited, now, editedWeatherSource),
		Harmonie: weatherSource(harmonie, now, harmonieWeatherSource),
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(response)
}
