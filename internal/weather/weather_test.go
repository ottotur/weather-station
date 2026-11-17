package weather

import (
	"math"
	"testing"
)

func TestLocationValidationAndDistance(t *testing.T) {
	point := Location{Latitude: 61.25, Longitude: 27.5}
	if point.Key() != "61.250000,27.500000" || !point.WithinMetre(point) {
		t.Fatal("arbitrary point must use same location interface as default")
	}
	for _, invalid := range []Location{
		{Latitude: 420.434318, Longitude: 26.687825},
		{Latitude: -91, Longitude: 0},
		{Latitude: 0, Longitude: 181},
		{Latitude: math.NaN(), Longitude: 0},
		{Latitude: 0, Longitude: math.Inf(1)},
	} {
		if invalid.Valid() || invalid.WithinMetre(DefaultCottageLocation()) {
			t.Errorf("invalid point accepted: %+v", invalid)
		}
	}
}

func TestValidForecastValues(t *testing.T) {
	for _, tc := range []struct {
		field Field
		value float64
		valid bool
	}{
		{Temperature, -20, true},
		{WindSpeed, 0, true},
		{WindSpeed, -1, false},
		{WindGust, -1, false},
		{WindDirection, 0, true},
		{WindDirection, 360, true},
		{WindDirection, -1, false},
		{WindDirection, 361, false},
		{Temperature, math.NaN(), false},
		{WindSpeed, math.Inf(1), false},
		{Field("unknown"), 1, false},
	} {
		if got := ValidValue(tc.field, tc.value); got != tc.valid {
			t.Errorf("ValidValue(%s, %v) = %v", tc.field, tc.value, got)
		}
	}
}
