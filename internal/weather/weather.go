// Package weather contains the source-independent cottage forecast data.
package weather

import (
	"math"
	"strconv"
	"time"
)

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// DefaultCottageLocation is the currently selected test point. A future
// configuration loader can supply a Location through the same value type.
func DefaultCottageLocation() Location {
	return Location{Latitude: 60.434318, Longitude: 26.687825}
}

func (l Location) Key() string {
	return strconv.FormatFloat(l.Latitude, 'f', 6, 64) + "," + strconv.FormatFloat(l.Longitude, 'f', 6, 64)
}

func (l Location) Valid() bool {
	return !math.IsNaN(l.Latitude) && !math.IsNaN(l.Longitude) &&
		!math.IsInf(l.Latitude, 0) && !math.IsInf(l.Longitude, 0) &&
		l.Latitude >= -90 && l.Latitude <= 90 && l.Longitude >= -180 && l.Longitude <= 180
}

// WithinMetre compares valid EPSG:4326 locations using mean-earth-radius haversine.
func (l Location) WithinMetre(other Location) bool {
	if !l.Valid() || !other.Valid() {
		return false
	}
	const radius = 6371008.8
	rad := math.Pi / 180
	dlat := (l.Latitude - other.Latitude) * rad
	dlon := (l.Longitude - other.Longitude) * rad
	a := math.Sin(dlat/2)*math.Sin(dlat/2) + math.Cos(l.Latitude*rad)*math.Cos(other.Latitude*rad)*math.Sin(dlon/2)*math.Sin(dlon/2)
	distance := 2 * radius * math.Asin(math.Sqrt(a))
	return !math.IsNaN(distance) && !math.IsInf(distance, 0) && distance < 1
}

type Point struct {
	Time          time.Time `json:"time"`
	WaveHeight    *float64  `json:"-"`
	WaveDirection *float64  `json:"-"`
	Temperature   *float64  `json:"temperature"`
	FeelsLike     *float64  `json:"feelsLike,omitempty"`
	WindSpeed     *float64  `json:"windSpeed"`
	WindGust      *float64  `json:"windGust"`
	WindDirection *float64  `json:"windDirection"`
	WeatherSymbol *int      `json:"weatherSymbol"`
	Precipitation *float64  `json:"precipitation,omitempty"`
}

type Units struct {
	Temperature   string `json:"temperature"`
	WindSpeed     string `json:"windSpeed"`
	WindGust      string `json:"windGust"`
	WindDirection string `json:"windDirection"`
}

// ForecastUnits returns the canonical source units for the four displayed fields.
func ForecastUnits() Units {
	return Units{Temperature: "degC", WindSpeed: "m/s", WindGust: "m/s", WindDirection: "deg"}
}

type Field string

const (
	Temperature       Field = "Temperature"
	FeelsLike         Field = "FeelsLike"
	WindSpeed         Field = "WindSpeedMS"
	WindGust          Field = "WindGust"
	HourlyMaximumGust Field = "HourlyMaximumGust"
	WindDirection     Field = "WindDirection"
	WeatherSymbol     Field = "WeatherSymbol3"
	Precipitation     Field = "Precipitation1h"
)

// ValidValue validates source values; callers decide whether to reject or mark missing.
func ValidValue(field Field, value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	switch field {
	case Temperature, FeelsLike:
		return true
	case Precipitation:
		return value >= 0
	case WeatherSymbol:
		switch value {
		case 1, 2, 3, 21, 22, 23, 31, 32, 33, 41, 42, 43, 51, 52, 53, 61, 62, 63, 64, 71, 72, 73, 81, 82, 83, 91, 92:
			return true
		}
		return false
	case WindSpeed, WindGust, HourlyMaximumGust:
		return value >= 0
	case WindDirection:
		return value >= 0 && value <= 360
	default:
		return false
	}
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
