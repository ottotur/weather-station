package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"weather-station/internal/weather"
)

type weatherStore struct{ f *weather.Forecast }

func (s weatherStore) LoadCottageWeather() (*weather.Forecast, error) { return s.f, nil }
func (s weatherStore) SaveCottageWeather(*weather.Forecast) error     { return nil }

func TestCottageWeatherAPI(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	value := 5.0
	symbol := 3
	f := &weather.Forecast{
		AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(-time.Hour), WindGust: &value},
			{Time: now, Temperature: &value, WeatherSymbol: &symbol},
			{Time: now.Add(2 * time.Hour), WindSpeed: &value},
			{Time: now.Add(48 * time.Hour), WindDirection: &value},
			{Time: now.Add(49 * time.Hour), WindGust: &value},
		},
	}
	service := weather.NewService(nil, weatherStore{f}, func() time.Time { return now })
	api := CottageWeatherAPI{Service: service, Now: func() time.Time { return now }}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var wrapper struct {
		SchemaVersion int `json:"schemaVersion"`
		Edited        struct {
			Status       string          `json:"status"`
			Points       []weather.Point `json:"points"`
			Coverage     weatherCoverage `json:"coverage"`
			FetchErrorAt time.Time       `json:"fetchErrorAt"`
			Units        struct {
				WeatherSymbol string `json:"weatherSymbol"`
			} `json:"units"`
		} `json:"edited"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &wrapper); err != nil {
		t.Fatal(err)
	}
	response := wrapper.Edited
	if w.Code != http.StatusOK || wrapper.SchemaVersion != 2 || response.Status != "fresh" || !response.FetchErrorAt.Equal(now.Add(2*time.Hour)) || len(response.Points) != 49 ||
		response.Points[0].WeatherSymbol == nil || *response.Points[0].WeatherSymbol != 3 || response.Units.WeatherSymbol != "index" ||
		response.Points[1].WeatherSymbol != nil || response.Points[1].Temperature != nil || response.Points[1].WindSpeed != nil ||
		!response.Points[0].Time.Equal(now) || !response.Points[48].Time.Equal(now.Add(48*time.Hour)) {
		t.Fatalf("bad result: %s", w.Body.String())
	}
	if response.Coverage.Temperature == nil || !response.Coverage.Temperature.Equal(now) ||
		response.Coverage.WindSpeed == nil || !response.Coverage.WindSpeed.Equal(now.Add(2*time.Hour)) ||
		response.Coverage.WindGust != nil || response.Coverage.WindDirection == nil || response.Coverage.WeatherSymbol == nil || !response.Coverage.WeatherSymbol.Equal(now) {
		t.Fatalf("bad coverage: %+v", response.Coverage)
	}
	api.Now = func() time.Time { return now.Add(time.Nanosecond) }
	w = httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &wrapper); err != nil || wrapper.Edited.Coverage.Temperature != nil || wrapper.Edited.Coverage.WeatherSymbol != nil {
		t.Fatalf("past value retained: %s %v", w.Body.String(), err)
	}
}

func TestCottageWeatherAPIEmpty(t *testing.T) {
	now := time.Now().UTC()
	service := weather.NewService(nil, weatherStore{}, func() time.Time { return now })
	api := CottageWeatherAPI{Service: service, Now: func() time.Time { return now }}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response["schemaVersion"] != float64(2) {
		t.Fatalf("wrong version: %s", w.Body.String())
	}
	for _, name := range []string{"edited", "harmonie"} {
		source := response[name].(map[string]any)
		if source["status"] != "missing" || source["metadata"] != nil || len(source["points"].([]any)) != 0 {
			t.Fatalf("bad empty response: %s", w.Body.String())
		}
		coverage := source["coverage"].(map[string]any)
		for _, field := range []string{"temperature", "windSpeed", "windGust", "windDirection", "weatherSymbol"} {
			if value, ok := coverage[field]; !ok || value != nil {
				t.Fatalf("missing empty coverage for %s: %s", field, w.Body.String())
			}
		}
		expectedCoverage := 5
		if name == "edited" {
			expectedCoverage++
			if v, ok := coverage["precipitation"]; !ok || v != nil || source["units"].(map[string]any)["precipitation"] != "mm" {
				t.Fatalf("missing precipitation coverage or unit: %s", w.Body.String())
			}
		}
		if len(coverage) != expectedCoverage || source["units"].(map[string]any)["weatherSymbol"] != "index" {
			t.Fatalf("unexpected coverage or units: %s", w.Body.String())
		}
		deadline, err := time.Parse(time.RFC3339Nano, source["fetchErrorAt"].(string))
		if err != nil || !deadline.Equal(now.Add(2*time.Hour)) {
			t.Fatalf("unexpected empty-start fetch deadline: %v, %v", deadline, err)
		}
	}
}

func TestCottageWeatherAPIUsesSuppliedLocation(t *testing.T) {
	now := time.Now().UTC()
	location := weather.Location{Latitude: 61.25, Longitude: 27.5}
	service := weather.NewService(nil, weatherStore{}, func() time.Time { return now })
	api := CottageWeatherAPI{Service: service, Now: func() time.Time { return now }, Requested: &location}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response struct {
		Requested weather.Location `json:"requested"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Requested != location {
		t.Fatalf("unexpected requested point: %+v, %v", response.Requested, err)
	}
}

func TestEditedPrecipitationAPI(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	rain, zero, temp := 0.3, 0.0, 5.0
	f := &weather.Forecast{AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(time.Hour), Temperature: &temp, Precipitation: &rain},
			{Time: now.Add(2 * time.Hour), Temperature: &temp, Precipitation: &zero},
			{Time: now.Add(3 * time.Hour), Temperature: &temp},
			{Time: now.Add(5 * time.Hour), Temperature: &temp},
		}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Harmonie: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var response map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	edited := response["edited"].(map[string]any)
	points := edited["points"].([]any)
	if len(points) != 5 || edited["units"].(map[string]any)["precipitation"] != "mm" ||
		edited["coverage"].(map[string]any)["precipitation"] != "2026-12-08T01:00:00Z" {
		t.Fatalf("unexpected edited response: %s", w.Body.String())
	}
	for i, want := range []any{0.3, 0.0, nil, nil, nil} {
		p := points[i].(map[string]any)
		if got, ok := p["precipitation"]; !ok || got != want {
			t.Fatalf("point %d = %v, want %v", i, p, want)
		}
	}
	if points[0].(map[string]any)["time"] != "2026-12-08T00:00:00Z" {
		t.Fatalf("unexpected time: %s", w.Body.String())
	}
	doc, err := os.ReadFile("../../docs/api.md")
	if err != nil {
		t.Fatal(err)
	}
	const example = `{"time":"2026-12-08T00:00:00Z","temperature":5,"windSpeed":null,"windGust":null,"windDirection":null,"weatherSymbol":null,"precipitation":0.3}`
	if !strings.Contains(string(doc), example) || !strings.Contains(w.Body.String(), example) {
		t.Fatalf("API documentation example differs from response: %s", w.Body.String())
	}
	h := response["harmonie"].(map[string]any)
	if _, ok := h["coverage"].(map[string]any)["precipitation"]; ok {
		t.Fatal("HARMONIE coverage changed")
	}
	if _, ok := h["points"].([]any)[0].(map[string]any)["precipitation"]; ok {
		t.Fatal("HARMONIE point changed")
	}
}

func TestWeatherSourceJSONContract(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	temp, wind, zero := 5.0, 4.0, 0.0
	location := weather.DefaultCottageLocation()
	edited := &weather.Forecast{Returned: location, AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(time.Hour), Temperature: &temp, Precipitation: &zero},
			{Time: now.Add(2 * time.Hour), Temperature: &temp},
		}}
	harmonie := &weather.Forecast{Returned: location, AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{{Time: now.Add(time.Hour), WindSpeed: &wind}}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{edited}, clock), Harmonie: weather.NewService(nil, weatherStore{harmonie}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var got, want any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	const expected = `{
	  "schemaVersion": 2, "serverTime": "2026-12-08T12:00:00Z",
	  "requested": {"latitude": 60.434318, "longitude": 26.687825},
	  "edited": {
	    "units": {"temperature":"degC","windSpeed":"m/s","windGust":"m/s","windDirection":"deg","weatherSymbol":"index","precipitation":"mm"},
	    "status":"fresh","fetchError":false,"fetchErrorAt":"2026-12-08T14:00:00Z",
	    "attempt":{"lastAttemptAt":null,"result":"pending","errorCode":null},
	    "metadata":{"returned":{"latitude":60.434318,"longitude":26.687825},"analysisTime":"2026-12-08T11:00:00Z","resultTime":"2026-12-08T12:00:00Z","fetchedAt":"2026-12-08T12:00:00Z"},
	    "coverage":{"temperature":"2026-12-08T14:00:00Z","windSpeed":null,"windGust":null,"windDirection":null,"weatherSymbol":null,"precipitation":"2026-12-08T13:00:00Z"},
	    "points":[{"time":"2026-12-08T13:00:00Z","temperature":5,"windSpeed":null,"windGust":null,"windDirection":null,"weatherSymbol":null,"precipitation":0},{"time":"2026-12-08T14:00:00Z","temperature":5,"windSpeed":null,"windGust":null,"windDirection":null,"weatherSymbol":null,"precipitation":null}],
	    "source":{"name":"Ilmatieteen laitos","dataset":"Edited-ennuste","licence":"CC BY 4.0","licenceUrl":"https://creativecommons.org/licenses/by/4.0/"}
	  },
	  "harmonie": {
	    "units":{"temperature":"degC","windSpeed":"m/s","windGust":"m/s","windDirection":"deg","weatherSymbol":"index"},
	    "status":"fresh","fetchError":false,"fetchErrorAt":"2026-12-08T14:00:00Z",
	    "attempt":{"lastAttemptAt":null,"result":"pending","errorCode":null},
	    "metadata":{"returned":{"latitude":60.434318,"longitude":26.687825},"analysisTime":"2026-12-08T11:00:00Z","resultTime":"2026-12-08T12:00:00Z","fetchedAt":"2026-12-08T12:00:00Z"},
	    "coverage":{"temperature":null,"windSpeed":"2026-12-08T13:00:00Z","windGust":null,"windDirection":null,"weatherSymbol":null},
	    "points":[{"time":"2026-12-08T13:00:00Z","temperature":null,"windSpeed":4,"windGust":null,"windDirection":null,"weatherSymbol":null}],
	    "source":{"name":"Ilmatieteen laitos","dataset":"HARMONIE (MEPS) -pistesääennuste","licence":"CC BY 4.0","licenceUrl":"https://creativecommons.org/licenses/by/4.0/"}
	  }
	}`
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("weather JSON contract changed: %s", w.Body.String())
	}
}

func TestEditedPrecipitationPreservesSourcePrecision(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	temp, first, second := 5.0, 0.065, 0.001
	f := &weather.Forecast{AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(time.Hour), Temperature: &temp, Precipitation: &first},
			{Time: now.Add(2 * time.Hour), Temperature: &temp, Precipitation: &second},
		}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var response struct {
		Edited struct {
			Points []weather.Point `json:"points"`
		} `json:"edited"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	points := response.Edited.Points
	if len(points) != 2 || points[0].Precipitation == nil || *points[0].Precipitation != first ||
		points[1].Precipitation == nil || *points[1].Precipitation != second {
		t.Fatalf("precipitation precision changed: %s", w.Body.String())
	}
}

func TestPrecipitationWindow(t *testing.T) {
	base := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	now := base
	rain, zero, temp := 0.3, 0.0, 5.0
	f := &weather.Forecast{AnalysisTime: base.Add(-time.Hour), ResultTime: base, FetchedAt: base,
		Points: []weather.Point{
			{Time: base.Add(time.Hour), Temperature: &temp, Precipitation: &rain},
			{Time: base.Add(2 * time.Hour), Temperature: &temp, Precipitation: &rain},
			{Time: base.Add(48 * time.Hour), Temperature: &temp, Precipitation: &zero},
			{Time: base.Add(49 * time.Hour), Temperature: &temp, Precipitation: &rain},
		}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	read := func() (map[string]any, map[string]any) {
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		var result map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		edited := result["edited"].(map[string]any)
		byTime := map[string]any{}
		for _, raw := range edited["points"].([]any) {
			p := raw.(map[string]any)
			byTime[p["time"].(string)] = p
		}
		return edited["coverage"].(map[string]any), byTime
	}
	at := func(t time.Time) string { return t.Format(time.RFC3339) }
	coverage, points := read()
	if points[at(base.Add(time.Hour))].(map[string]any)["precipitation"] != 0.3 ||
		points[at(base.Add(48*time.Hour))].(map[string]any)["precipitation"] != 0.0 ||
		coverage["precipitation"] != at(base.Add(48*time.Hour)) {
		t.Fatal("inclusive window boundary or zero not preserved", coverage)
	}
	if _, ok := points[at(base.Add(49*time.Hour))]; ok {
		t.Fatal("point beyond window returned")
	}
	now = base.Add(30 * time.Minute)
	coverage, points = read()
	if points[at(base.Add(time.Hour))].(map[string]any)["precipitation"] != 0.3 ||
		points[at(base.Add(2*time.Hour))].(map[string]any)["precipitation"] != 0.3 {
		t.Fatal("ongoing and future hours must both be included", coverage)
	}
	// Reuse a forecast with one final future rain interval and temperature.
	f.Points = []weather.Point{{Time: base.Add(2 * time.Hour), Temperature: &temp, Precipitation: &rain}}
	now = base
	api.Service = weather.NewService(nil, weatherStore{f}, clock)
	now = base.Add(time.Hour + time.Nanosecond)
	coverage, points = read()
	p := points[at(base.Add(2*time.Hour))].(map[string]any)
	if p["precipitation"] != 0.3 || coverage["precipitation"] != at(base.Add(2*time.Hour)) || p["temperature"] != 5.0 {
		t.Fatal("ongoing hour must remain visible", p, coverage)
	}
	now = base.Add(2 * time.Hour)
	coverage, points = read()
	p = points[at(base.Add(2*time.Hour))].(map[string]any)
	if p["precipitation"] != nil || coverage["precipitation"] != nil || p["temperature"] != 5.0 {
		t.Fatal("elapsed interval or remaining temperature incorrect", p, coverage)
	}
}

// The browser uses the same cases to keep the independent moving-window rules aligned.
func TestSharedPrecipitationWindowCases(t *testing.T) {
	data, err := os.ReadFile("../../testdata/precipitation-window.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name         string    `json:"name"`
		Now          time.Time `json:"now"`
		End          time.Time `json:"end"`
		Value        float64   `json:"value"`
		PointVisible bool      `json:"pointVisible"`
		Expected     *float64  `json:"expected"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			temp := 5.0
			f := &weather.Forecast{AnalysisTime: tc.Now.Add(-time.Hour), ResultTime: tc.Now, FetchedAt: tc.Now,
				Points: []weather.Point{{Time: tc.End, Temperature: &temp, Precipitation: &tc.Value}}}
			clock := func() time.Time { return tc.Now }
			api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
			w := httptest.NewRecorder()
			api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			var response struct {
				Edited struct {
					Points   []map[string]any `json:"points"`
					Coverage struct {
						Precipitation *time.Time `json:"precipitation"`
					} `json:"coverage"`
				} `json:"edited"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			points := response.Edited.Points
			wantCount := 0
			if tc.PointVisible {
				wantCount = 1
			}
			if len(points) != wantCount {
				t.Fatalf("got %d points, want %d: %s", len(points), wantCount, w.Body.String())
			}
			if tc.PointVisible {
				value, exists := points[0]["precipitation"]
				var want any
				if tc.Expected != nil {
					want = *tc.Expected
				}
				if !exists || value != want {
					t.Fatalf("precipitation: got %v, want %v", value, want)
				}
			}
			coverage := response.Edited.Coverage.Precipitation
			if (coverage != nil) != (tc.Expected != nil) || (coverage != nil && !coverage.Equal(tc.End)) {
				t.Fatalf("coverage: %v", coverage)
			}
		})
	}
}

func TestPrecipitationCoverageAfterGapAndOffHour(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	rain, temp := 0.3, 5.0
	f := &weather.Forecast{AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(time.Hour), Temperature: &temp},
			{Time: now.Add(3 * time.Hour), Precipitation: &rain},
			{Time: now.Add(3*time.Hour + 30*time.Minute), Temperature: &temp, Precipitation: &rain},
			{Time: now.Add(6 * time.Hour), Temperature: &temp},
		}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var response map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	edited := response["edited"].(map[string]any)
	coverage := edited["coverage"].(map[string]any)
	if coverage["precipitation"] != "2026-12-08T15:00:00Z" || coverage["temperature"] != "2026-12-08T18:00:00Z" {
		t.Fatalf("coverage: %v", coverage)
	}
	byTime := map[string]map[string]any{}
	for _, raw := range edited["points"].([]any) {
		p := raw.(map[string]any)
		byTime[p["time"].(string)] = p
	}
	hour, hourExists := byTime["2026-12-08T15:00:00Z"]
	offHour, offHourExists := byTime["2026-12-08T15:30:00Z"]
	gap, gapExists := byTime["2026-12-08T14:00:00Z"]
	offHourRain, hasRain := offHour["precipitation"]
	if !hourExists || hour["precipitation"] != 0.3 || !offHourExists || !hasRain || offHourRain != nil ||
		offHour["temperature"] != 5.0 || !gapExists || gap["precipitation"] != nil {
		t.Fatalf("unexpected values: %v", byTime)
	}
	for _, at := range []string{"2026-12-08T16:00:00Z", "2026-12-08T17:00:00Z"} {
		point, exists := byTime[at]
		if !exists || point["precipitation"] != nil || point["temperature"] != nil {
			t.Errorf("missing hourly gap at %s: %v", at, point)
		}
	}
	for _, at := range []string{"2026-12-08T16:30:00Z", "2026-12-08T17:30:00Z"} {
		if _, exists := byTime[at]; exists {
			t.Errorf("invented off-hour gap at %s", at)
		}
	}
	now = time.Date(2026, 12, 8, 15, 45, 0, 0, time.UTC)
	w = httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	response = nil
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	points := response["edited"].(map[string]any)["points"].([]any)
	want := []string{"2026-12-08T16:00:00Z", "2026-12-08T17:00:00Z", "2026-12-08T18:00:00Z"}
	if len(points) != len(want) {
		t.Fatalf("moving window: got %v, want %v", points, want)
	}
	for i, at := range want {
		if points[i].(map[string]any)["time"] != at {
			t.Errorf("moving window point %d: got %v, want %s", i, points[i], at)
		}
	}
}

func TestEditedConsecutiveOffHourPointsDoNotCreateGaps(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	temp := 5.0
	f := &weather.Forecast{AnalysisTime: now.Add(-time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{
			{Time: now.Add(3*time.Hour + 59*time.Minute), Temperature: &temp},
			{Time: now.Add(4*time.Hour + 59*time.Minute), Temperature: &temp},
		}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var response struct {
		Edited struct {
			Points []weather.Point `json:"points"`
		} `json:"edited"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	points := response.Edited.Points
	if len(points) != 2 || !points[0].Time.Equal(f.Points[0].Time) || !points[1].Time.Equal(f.Points[1].Time) {
		t.Fatalf("consecutive points gained gap rows: %s", w.Body.String())
	}
}

func TestHarmonieOffHourGapBehaviorUnchanged(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	f := &weather.Forecast{Points: []weather.Point{
		{Time: now.Add(3 * time.Hour)},
		{Time: now.Add(3*time.Hour + 30*time.Minute)},
		{Time: now.Add(6 * time.Hour)},
	}}
	points, _ := weatherPoints(f, now, harmonieGaps)
	want := []time.Time{now.Add(3 * time.Hour), now.Add(3*time.Hour + 30*time.Minute), now.Add(4*time.Hour + 30*time.Minute), now.Add(5*time.Hour + 30*time.Minute), now.Add(6 * time.Hour)}
	if len(points) != len(want) {
		t.Fatalf("HARMONIE points changed: %+v", points)
	}
	for i, at := range want {
		if !points[i].Time.Equal(at) {
			t.Errorf("HARMONIE point %d: got %v, want %v", i, points[i].Time, at)
		}
	}
}

func TestEditedGapSurvivesMovingWindow(t *testing.T) {
	base := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	now := base.Add(30 * time.Minute)
	rain, temp := 0.3, 5.0
	f := &weather.Forecast{AnalysisTime: base.Add(-time.Hour), ResultTime: base, FetchedAt: base,
		Points: []weather.Point{
			{Time: base.Add(time.Hour), Temperature: &temp, Precipitation: &rain},
			{Time: base.Add(3 * time.Hour), Temperature: &temp, Precipitation: &rain},
		}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	read := func() []map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		var response struct {
			Edited struct {
				Points []map[string]any `json:"points"`
			} `json:"edited"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response.Edited.Points
	}
	for _, tc := range []struct {
		name string
		now  time.Time
		want []string
	}{
		{"before gap", base.Add(30 * time.Minute), []string{"2026-12-08T13:00:00Z", "2026-12-08T14:00:00Z", "2026-12-08T15:00:00Z"}},
		{"ongoing gap", base.Add(90 * time.Minute), []string{"2026-12-08T14:00:00Z", "2026-12-08T15:00:00Z"}},
		{"gap expired", base.Add(2*time.Hour + time.Second), []string{"2026-12-08T15:00:00Z"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now = tc.now
			points := read()
			if len(points) != len(tc.want) {
				t.Fatalf("got points %v, want times %v", points, tc.want)
			}
			for i, want := range tc.want {
				if points[i]["time"] != want {
					t.Fatalf("point %d = %v, want %s", i, points[i], want)
				}
				if want == "2026-12-08T14:00:00Z" {
					if value, ok := points[i]["precipitation"]; !ok || value != nil || points[i]["temperature"] != nil {
						t.Fatalf("gap must remain missing: %v", points[i])
					}
				}
			}
		})
	}
}

func TestLeadingGapRequiresEarlierEditedPoint(t *testing.T) {
	now := time.Date(2026, 12, 8, 13, 30, 0, 0, time.UTC)
	f := &weather.Forecast{Points: []weather.Point{
		{Time: time.Date(2026, 12, 8, 13, 0, 0, 0, time.UTC)},
		{Time: time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)},
	}}
	edited, _ := weatherPoints(f, now, editedGaps)
	harmonie, _ := weatherPoints(f, now, harmonieGaps)
	if len(edited) != 2 || !edited[0].Time.Equal(time.Date(2026, 12, 8, 14, 0, 0, 0, time.UTC)) {
		t.Fatalf("missing edited gap: %+v", edited)
	}
	if len(harmonie) != 1 || !harmonie[0].Time.Equal(f.Points[1].Time) {
		t.Fatalf("HARMONIE behavior changed: %+v", harmonie)
	}
	edited, _ = weatherPoints(&weather.Forecast{Points: f.Points[1:]}, now, editedGaps)
	if len(edited) != 1 || !edited[0].Time.Equal(f.Points[1].Time) {
		t.Fatalf("gap invented before first source point: %+v", edited)
	}
}

func TestCottageWeatherAPISourcesAreIndependent(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	wind := 5.0
	f := &weather.Forecast{AnalysisTime: now.Add(-13 * time.Hour), ResultTime: now, FetchedAt: now,
		Points: []weather.Point{{Time: now.Add(time.Hour), WindSpeed: &wind}, {Time: now.Add(49 * time.Hour), WindGust: &wind}}}
	clock := func() time.Time { return now }
	api := CottageWeatherAPI{Service: weather.NewService(nil, weatherStore{}, clock), Harmonie: weather.NewService(nil, weatherStore{f}, clock), Now: clock}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/weather/cottage", nil))
	var response struct {
		Edited struct {
			Status   string          `json:"status"`
			Metadata any             `json:"metadata"`
			Points   []weather.Point `json:"points"`
		} `json:"edited"`
		Harmonie struct {
			Status   string          `json:"status"`
			Points   []weather.Point `json:"points"`
			Coverage weatherCoverage `json:"coverage"`
		} `json:"harmonie"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Edited.Status != "missing" || response.Edited.Metadata != nil || len(response.Edited.Points) != 0 ||
		response.Harmonie.Status != "stale" || len(response.Harmonie.Points) != 1 || response.Harmonie.Coverage.WindSpeed == nil || response.Harmonie.Coverage.WindGust != nil {
		t.Fatalf("sources or coverage incorrect: %s", w.Body.String())
	}
}
