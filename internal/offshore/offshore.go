// Package offshore contains the wave forecast independently of cottage weather.
package offshore

import (
	"math"
	"time"

	"weather-station/internal/weather"
)

type Point struct {
	Time      time.Time `json:"time"`
	Height    *float64  `json:"height"`
	Direction *float64  `json:"direction"`
}

type Forecast struct {
	Requested    weather.Location `json:"requested"`
	Returned     weather.Location `json:"returned"`
	AnalysisTime time.Time        `json:"analysisTime"`
	ResultTime   time.Time        `json:"resultTime"`
	FetchedAt    time.Time        `json:"fetchedAt"`
	Points       []Point          `json:"points"`
}

func ValidHeight(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func ValidDirection(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 360
}

// HasHeight checks the display window again after a fetch completes.
func HasHeight(f *Forecast, now time.Time) bool {
	if f == nil {
		return false
	}
	start := now.UTC().Truncate(time.Hour)
	for _, p := range f.Points {
		if !p.Time.Before(start) && !p.Time.After(now.Add(48*time.Hour)) && p.Height != nil && ValidHeight(*p.Height) {
			return true
		}
	}
	return false
}
