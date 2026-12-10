package httpapi

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"weather-station/internal/weather"
)

func rainDay(t *testing.T, year int, month time.Month, day int) (time.Time, []editedWeatherPoint) {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Helsinki")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(year, month, day, 0, 0, 0, 0, loc)
	var points []editedWeatherPoint
	for at := start.Add(time.Hour); !at.After(start.AddDate(0, 0, 1)); at = at.Add(time.Hour) {
		v := 1.0
		points = append(points, editedWeatherPoint{Point: weather.Point{Time: at}, Precipitation: &v})
	}
	return start, points
}

func TestDailyPrecipitationAPI(t *testing.T) {
	start, first := rainDay(t, 2027, time.March, 28)
	_, second := rainDay(t, 2027, time.March, 29)
	for i := range first {
		*first[i].Precipitation = 0.125
	}
	for i := range second {
		*second[i].Precipitation = 0.25
	}
	var points []weather.Point
	for _, p := range append(first, second...) {
		p.Point.Precipitation = p.Precipitation
		points = append(points, p.Point)
	}
	now := start.Add(-time.Hour)
	clock := func() time.Time { return now }
	f := &weather.Forecast{Points: points}
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	read := func() map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		var response map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response
	}
	response := read()
	edited := response["edited"].(map[string]any)
	want := []any{map[string]any{"date": "2027-03-28", "amount": 2.875}, map[string]any{"date": "2027-03-29", "amount": float64(6)}}
	if response["schemaVersion"] != float64(2) || !reflect.DeepEqual(edited["dailyPrecipitation"], want) {
		t.Fatalf("response: %+v", response)
	}
	if _, ok := response["harmonie"].(map[string]any)["dailyPrecipitation"]; ok {
		t.Fatal("HARMONIE has daily precipitation")
	}
	for i := range f.Points {
		*f.Points[i].Precipitation = 0
	}
	edited = read()["edited"].(map[string]any)
	got := edited["dailyPrecipitation"].([]any)
	if len(got) != 2 || got[0].(map[string]any)["amount"] != float64(0) {
		t.Fatalf("zero: %+v", got)
	}
	f.Points = f.Points[:10]
	if got := read()["edited"].(map[string]any)["dailyPrecipitation"]; !reflect.DeepEqual(got, []any{}) {
		t.Fatalf("partial: %+v", got)
	}
	api.Service = nil
	if got := read()["edited"].(map[string]any)["dailyPrecipitation"]; !reflect.DeepEqual(got, []any{}) {
		t.Fatalf("missing: %+v", got)
	}
}

func TestDailyRainCalendarDays(t *testing.T) {
	for _, tc := range []struct {
		year  int
		month time.Month
		day   int
		want  float64
	}{
		{2026, time.December, 9, 27},
		{2027, time.March, 28, 23},
		{2027, time.October, 31, 28},
	} {
		start, points := rainDay(t, tc.year, tc.month, tc.day)
		if tc.month == time.December {
			*points[0].Precipitation = 2
			*points[len(points)-1].Precipitation = 3
			a, b := 99.0, 88.0
			points = append([]editedWeatherPoint{{Point: weather.Point{Time: start}, Precipitation: &a}}, points...)
			points = append(points, editedWeatherPoint{Point: weather.Point{Time: start.AddDate(0, 0, 1).Add(time.Hour)}, Precipitation: &b})
		}
		if tc.month == time.October {
			n := 0
			for i := range points {
				if points[i].Time.Add(-time.Hour).In(start.Location()).Hour() == 3 {
					n++
					*points[i].Precipitation = float64(n + 1)
				}
			}
			if n != 2 {
				t.Fatalf("repeated hours: %d", n)
			}
		}
		want := []dailyPrecipitation{{start.Format("2006-01-02"), tc.want}}
		if got := dailyRain(points, start.Add(-time.Hour)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v want %+v", start, got, want)
		}
	}
}

func TestDailyRainIncomplete(t *testing.T) {
	start, original := rainDay(t, 2026, time.December, 9)
	for _, index := range []int{0, 12, 23} {
		points := append([]editedWeatherPoint(nil), original[:index]...)
		points = append(points, original[index+1:]...)
		if got := dailyRain(points, start.Add(-time.Hour)); len(got) != 0 {
			t.Errorf("missing %d: %+v", index, got)
		}
		if index == 12 {
			points = append(points, original[0])
			if got := dailyRain(points, start.Add(-time.Hour)); len(got) != 0 {
				t.Errorf("duplicate: %+v", got)
			}
		}
	}
	for _, value := range []float64{-1, math.NaN(), math.Inf(1)} {
		points := append([]editedWeatherPoint(nil), original...)
		points[12].Precipitation = &value
		if got := dailyRain(points, start.Add(-time.Hour)); len(got) != 0 {
			t.Errorf("invalid %v: %+v", value, got)
		}
	}
	if got := dailyRain(original, start); len(got) != 0 {
		t.Errorf("current day: %+v", got)
	}
}
