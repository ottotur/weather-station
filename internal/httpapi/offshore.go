package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"weather-station/internal/offshore"
	"weather-station/internal/weather"
)

type OffshoreLocation struct {
	weather.Location
	Name string `json:"name"`
}

type OffshoreAPI struct {
	Service   *offshore.Service
	Requested *OffshoreLocation
	Now       func() time.Time
}

func (a OffshoreAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	now := a.Now().UTC()
	var snapshot offshore.Snapshot
	if a.Service != nil {
		snapshot = a.Service.Snapshot()
	}
	status := "missing"
	if a.Requested == nil {
		status = "unconfigured"
	} else if offshore.HasHeight(snapshot.Forecast, now) {
		status = "fresh"
		if snapshot.Forecast.AnalysisTime.After(now) {
			status = "invalid"
		} else if now.Sub(snapshot.Forecast.AnalysisTime) > 12*time.Hour {
			status = "stale"
		}
	}
	type coverage struct {
		Height    *time.Time `json:"height"`
		Direction *time.Time `json:"direction"`
	}
	points := []offshore.Point{}
	last := coverage{}
	var metadata *weatherMetadata
	if f := snapshot.Forecast; f != nil {
		metadata = &weatherMetadata{Returned: f.Returned, AnalysisTime: f.AnalysisTime, ResultTime: f.ResultTime, FetchedAt: f.FetchedAt}
		start := now.Truncate(time.Hour)
		for _, p := range f.Points {
			if p.Time.Before(start) || p.Time.After(now.Add(48*time.Hour)) {
				continue
			}
			if len(points) > 0 {
				for gap := points[len(points)-1].Time.Add(time.Hour); gap.Before(p.Time); gap = gap.Add(time.Hour) {
					points = append(points, offshore.Point{Time: gap})
				}
			}
			points = append(points, p)
			at := p.Time
			if p.Height != nil {
				last.Height = &at
			}
			if p.Direction != nil {
				last.Direction = &at
			}
		}
	}
	response := struct {
		SchemaVersion int               `json:"schemaVersion"`
		ServerTime    time.Time         `json:"serverTime"`
		Requested     *OffshoreLocation `json:"requested"`
		Status        string            `json:"status"`
		FetchError    bool              `json:"fetchError"`
		Attempt       weather.Attempt   `json:"attempt"`
		Source        weatherSourceInfo `json:"source"`
		Units         map[string]string `json:"units"`
		Metadata      *weatherMetadata  `json:"metadata"`
		Coverage      coverage          `json:"coverage"`
		Points        []offshore.Point  `json:"points"`
	}{1, now, a.Requested, status, snapshot.Attempt.Result == "error", snapshot.Attempt, sourceInfo("WAM-aaltoennuste"), map[string]string{"height": "m", "direction": "deg"}, metadata, last, points}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(response)
}
