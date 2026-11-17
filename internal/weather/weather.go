// Package weather contains the source-independent cottage forecast data.
package weather

import "time"

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Point struct {
	Time          time.Time `json:"time"`
	Temperature   *float64  `json:"temperature"`
	WindSpeed     *float64  `json:"windSpeed"`
	WindGust      *float64  `json:"windGust"`
	WindDirection *float64  `json:"windDirection"`
}

type Units struct {
	Temperature   string `json:"temperature"`
	WindSpeed     string `json:"windSpeed"`
	WindGust      string `json:"windGust"`
	WindDirection string `json:"windDirection"`
}

type Forecast struct {
	Requested    Location  `json:"requested"`
	Returned     Location  `json:"returned"`
	AnalysisTime time.Time `json:"analysisTime"`
	ResultTime   time.Time `json:"resultTime"`
	FetchedAt    time.Time `json:"fetchedAt"`
	Units        Units     `json:"units"`
	Points       []Point   `json:"points"`
}
