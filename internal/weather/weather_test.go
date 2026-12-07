package weather

import (
	"math"
	"os"
	"regexp"
	"strconv"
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

// Keep the independently deployed UI labels aligned with the backend validator.
func TestWeatherSymbolCodesMatchWeb(t *testing.T) {
	source, err := os.ReadFile("../../web/src/weatherSymbols.ts")
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`\b([0-9]+):\s*'[^']+'`).FindAllSubmatch(source, -1)
	if len(matches) == 0 {
		t.Fatal("no weather symbol labels found")
	}
	ui := make(map[int]bool, len(matches))
	for _, match := range matches {
		code, err := strconv.Atoi(string(match[1]))
		if err != nil {
			t.Fatal(err)
		}
		if ui[code] {
			t.Errorf("duplicate UI symbol %d", code)
		}
		ui[code] = true
		if !ValidValue(WeatherSymbol, float64(code)) {
			t.Errorf("UI symbol %d is not accepted by the backend", code)
		}
	}
	// WeatherSymbol3 is a small nonnegative index; also check unassigned codes.
	for code := 0; code <= 9999; code++ {
		if ValidValue(WeatherSymbol, float64(code)) && !ui[code] {
			t.Errorf("backend symbol %d has no UI label", code)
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
