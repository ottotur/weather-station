package httpapi

import (
	"encoding/json"
	"math"
	"net/http"
	"time"
	_ "time/tzdata"

	"weather-station/internal/weather"
)

type CottageWeatherAPI struct {
	Service   *weather.Service
	Harmonie  *weather.Service
	Now       func() time.Time
	Requested *weather.Location
	Name      string
}

type weatherCoverage struct {
	Temperature   *time.Time `json:"temperature"`
	WindSpeed     *time.Time `json:"windSpeed"`
	WindGust      *time.Time `json:"windGust"`
	WindDirection *time.Time `json:"windDirection"`
	WeatherSymbol *time.Time `json:"weatherSymbol"`
}

type weatherUnits struct {
	weather.Units
	WeatherSymbol string `json:"weatherSymbol"`
}

type editedWeatherUnits struct {
	weatherUnits
	Precipitation string `json:"precipitation"`
	FeelsLike     string `json:"feelsLike"`
}

type editedWeatherCoverage struct {
	weatherCoverage
	Precipitation *time.Time `json:"precipitation"`
	FeelsLike     *time.Time `json:"feelsLike"`
}

type editedWeatherPoint struct {
	weather.Point
	Precipitation *float64 `json:"precipitation"`
	FeelsLike     *float64 `json:"feelsLike"`
}

type dailyPrecipitation struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
}

func dailyRain(points []editedWeatherPoint, now time.Time) []dailyPrecipitation {
	result := []dailyPrecipitation{}
	location, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		return result
	}
	type hour struct {
		count int
		value float64
		valid bool
	}
	hours := make(map[int64]hour)
	for _, p := range points {
		key := p.Time.Unix()
		if !p.Time.Equal(p.Time.Truncate(time.Hour)) {
			continue
		}
		h := hours[key]
		h.count++
		if p.Precipitation != nil && *p.Precipitation >= 0 && !math.IsNaN(*p.Precipitation) && !math.IsInf(*p.Precipitation, 0) {
			h.value = *p.Precipitation
			h.valid = true
		}
		hours[key] = h
	}
	local := now.In(location)
	start := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, location)
	for start.Before(now.Add(48 * time.Hour)) {
		end := start.AddDate(0, 0, 1)
		amount, complete := 0.0, true
		for at := start.Add(time.Hour); !at.After(end); at = at.Add(time.Hour) {
			h := hours[at.Unix()]
			if h.count != 1 || !h.valid {
				complete = false
				break
			}
			amount += h.value
		}
		if complete {
			result = append(result, dailyPrecipitation{start.Format("2006-01-02"), amount})
		}
		start = end
	}
	return result
}

type weatherMetadata struct {
	Returned     weather.Location `json:"returned"`
	AnalysisTime time.Time        `json:"analysisTime"`
	ResultTime   time.Time        `json:"resultTime"`
	FetchedAt    time.Time        `json:"fetchedAt"`
}

type weatherSourceState struct {
	Status       string           `json:"status"`
	FetchError   bool             `json:"fetchError"`
	FetchErrorAt time.Time        `json:"fetchErrorAt"`
	Attempt      weather.Attempt  `json:"attempt"`
	Metadata     *weatherMetadata `json:"metadata"`
}

type weatherSourceInfo struct {
	Name       string `json:"name"`
	Dataset    string `json:"dataset"`
	Licence    string `json:"licence"`
	LicenceURL string `json:"licenceUrl"`
}

type editedWeatherResponse struct {
	Units editedWeatherUnits `json:"units"`
	weatherSourceState
	Coverage           editedWeatherCoverage `json:"coverage"`
	Points             []editedWeatherPoint  `json:"points"`
	DailyPrecipitation []dailyPrecipitation  `json:"dailyPrecipitation"`
	Source             weatherSourceInfo     `json:"source"`
}

type harmonieWeatherResponse struct {
	Units weatherUnits `json:"units"`
	weatherSourceState
	Coverage weatherCoverage   `json:"coverage"`
	Points   []weather.Point   `json:"points"`
	Source   weatherSourceInfo `json:"source"`
}

type weatherGapPolicy uint8

const (
	editedGaps weatherGapPolicy = iota
	harmonieGaps
)

func weatherPoints(f *weather.Forecast, now time.Time, policy weatherGapPolicy) ([]weather.Point, weatherCoverage) {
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
		} else if policy == editedGaps {
			gapAfter = previous
		}
		if !gapAfter.IsZero() && p.Time.Sub(gapAfter) > time.Hour {
			t := gapAfter.Add(time.Hour)
			if policy == editedGaps {
				t = gapAfter.UTC().Truncate(time.Hour).Add(time.Hour)
			}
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

func sourceState(snapshot weather.Snapshot, now time.Time) weatherSourceState {
	var metadata *weatherMetadata
	if f := snapshot.Forecast; f != nil {
		metadata = &weatherMetadata{f.Returned, f.AnalysisTime, f.ResultTime, f.FetchedAt}
	}
	return weatherSourceState{
		Status: snapshot.Status(now), FetchError: snapshot.FetchError(now), FetchErrorAt: snapshot.FetchErrorAt(), Attempt: snapshot.Attempt,
		Metadata: metadata,
	}
}

func sourceInfo(dataset string) weatherSourceInfo {
	return weatherSourceInfo{"Ilmatieteen laitos", dataset, "CC BY 4.0", "https://creativecommons.org/licenses/by/4.0/"}
}

func editedWeather(snapshot weather.Snapshot, now time.Time) editedWeatherResponse {
	points, coverage := weatherPoints(snapshot.Forecast, now, editedGaps)
	currentHourStart := now.UTC().Truncate(time.Hour)
	windowEnd := now.Add(48 * time.Hour)
	editedPoints := make([]editedWeatherPoint, 0, len(points))
	var precipitationCoverage, feelsLikeCoverage *time.Time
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
		if p.FeelsLike != nil {
			t := p.Time
			feelsLikeCoverage = &t
		}
		editedPoints = append(editedPoints, editedWeatherPoint{p, rain, p.FeelsLike})
	}
	return editedWeatherResponse{
		Units:              editedWeatherUnits{weatherUnits{weather.ForecastUnits(), "index"}, "mm", "degC"},
		weatherSourceState: sourceState(snapshot, now),
		Coverage:           editedWeatherCoverage{coverage, precipitationCoverage, feelsLikeCoverage},
		Points:             editedPoints,
		DailyPrecipitation: dailyRain(editedPoints, now),
		Source:             sourceInfo("Edited-ennuste"),
	}
}

func harmonieWeather(snapshot weather.Snapshot, now time.Time) harmonieWeatherResponse {
	points, coverage := weatherPoints(snapshot.Forecast, now, harmonieGaps)
	for i := range points {
		points[i].Precipitation = nil
		points[i].FeelsLike = nil
	}
	return harmonieWeatherResponse{
		Units:              weatherUnits{weather.ForecastUnits(), "index"},
		weatherSourceState: sourceState(snapshot, now),
		Coverage:           coverage,
		Points:             points,
		Source:             sourceInfo("HARMONIE (MEPS) -pistesääennuste"),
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
		SchemaVersion int       `json:"schemaVersion"`
		ServerTime    time.Time `json:"serverTime"`
		Requested     struct {
			weather.Location
			Name string `json:"name,omitempty"`
		} `json:"requested"`
		Edited   editedWeatherResponse   `json:"edited"`
		Harmonie harmonieWeatherResponse `json:"harmonie"`
	}{
		SchemaVersion: 2, ServerTime: now,
		Edited:   editedWeather(edited, now),
		Harmonie: harmonieWeather(harmonie, now),
	}
	response.Requested.Location = requested
	response.Requested.Name = a.Name
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(response)
}
