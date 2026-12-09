package fmi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"weather-station/internal/weather"
)

func TestCottageSourceForecast(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 43, 0, 0, time.UTC)
	for _, tc := range []struct {
		source, query, parameters string
	}{
		{"edited", "fmi::forecast::edited::weather::scandinavia::point::multipointcoverage", "Temperature,WeatherSymbol3,WindSpeedMS,WindDirection,HourlyMaximumGust,Precipitation1h,FeelsLike"},
		{"harmonie", "fmi::forecast::harmonie::surface::point::multipointcoverage", "WindSpeedMS,WindDirection,WindGust"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			data, err := os.ReadFile("testdata/" + tc.source + ".xml")
			if err != nil {
				t.Fatal(err)
			}
			c := NewClient("https://example.invalid/wfs")
			c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				q := r.URL.Query()
				for key, want := range map[string]string{
					"storedquery_id": tc.query, "parameters": tc.parameters,
					"latlon": weather.DefaultCottageLocation().Key(), "timestep": "60",
					"starttime": "2026-12-07T23:00:00Z", "endtime": "2026-12-09T23:00:00Z",
				} {
					if q.Get(key) != want {
						t.Errorf("%s = %q, want %q", key, q.Get(key), want)
					}
				}
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})
			f, err := c.CottageSourceForecast(context.Background(), now, tc.source)
			if err != nil {
				t.Fatal(err)
			}
			if len(f.Points) != 49 || f.Points[0].WindGust == nil || f.AnalysisTime.IsZero() || f.ResultTime.IsZero() {
				t.Fatalf("incomplete forecast: %+v", f)
			}
			other := "edited"
			if tc.source == other {
				other = "harmonie"
			}
			if _, err := parseWeatherSource(data, now, c.CottageLocation, other); err == nil {
				t.Fatal("wrong source accepted")
			}
			bad := strings.Replace(string(data), "param="+strings.Split(tc.parameters, ",")[0]+"&amp;language=eng", "param=Wrong&amp;language=eng", 1)
			if bad == string(data) {
				t.Fatal("field metadata missing")
			}
			if _, err := parseWeatherSource([]byte(bad), now, c.CottageLocation, tc.source); err == nil {
				t.Fatal("contradictory field accepted")
			}
			badTime := strings.Replace(string(data), "<om:resultTime>", `<om:resultTime xlink:href="#missing-time">`, 1)
			if _, err := parseWeatherSource([]byte(badTime), now, c.CottageLocation, tc.source); err == nil {
				t.Fatal("contradictory time reference accepted")
			}
		})
	}
}

func TestEditedPrecipitation(t *testing.T) {
	data, err := os.ReadFile("testdata/edited-precipitation-sample.xml")
	if err != nil {
		t.Fatal(err)
	}
	sample := string(data)
	now := time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)
	row := "-0.02 3.0 3.5 310.0 7.3 0.0"
	for _, tc := range []struct {
		input string
		want  *float64
	}{
		{"0.3", floatPointer(0.3)},
		{"0", floatPointer(0)},
		{"NaN", nil},
		{"+Inf", nil},
		{"-Inf", nil},
		{"-0.1", nil},
	} {
		t.Run(tc.input, func(t *testing.T) {
			xml := strings.Replace(sample, row, "-0.02 3.0 3.5 310.0 7.3 "+tc.input, 1)
			f, err := parseWeatherSource([]byte(xml), now, weather.DefaultCottageLocation(), "edited")
			if err != nil {
				t.Fatal(err)
			}
			got := f.Points[0]
			if got.Temperature == nil || *got.Temperature != -0.02 || (got.Precipitation == nil) != (tc.want == nil) || (tc.want != nil && *got.Precipitation != *tc.want) {
				t.Fatalf("unexpected point: %+v", got)
			}
		})
	}
	old, err := os.ReadFile("testdata/edited.xml")
	if err != nil {
		t.Fatal(err)
	}
	forecast, err := parseWeatherSource(old, time.Date(2026, 12, 7, 23, 43, 0, 0, time.UTC), weather.DefaultCottageLocation(), "edited")
	if err != nil || forecast.Points[0].Precipitation != nil || forecast.Points[0].Temperature == nil {
		t.Fatalf("missing field: forecast=%+v err=%v", forecast, err)
	}
	bad := strings.Replace(sample, `param=Precipitation1h&amp;language=eng"/>`, `param=Temperature&amp;language=eng"/>`, 1)
	if bad == sample {
		t.Fatal("precipitation field not found")
	}
	if _, err := parseWeatherSource([]byte(bad), now, weather.DefaultCottageLocation(), "edited"); err == nil {
		t.Fatal("contradictory precipitation reference accepted")
	}
}

func floatPointer(value float64) *float64 { return &value }

func TestEditedFeelsLike(t *testing.T) {
	data, err := os.ReadFile("testdata/edited-precipitation-sample.xml")
	if err != nil {
		t.Fatal(err)
	}
	sample := string(data)
	now := time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)
	field := `<swe:field name="FeelsLike" xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=FeelsLike&amp;language=eng"/>`
	makeSample := func(value string) string {
		s := strings.Replace(sample, "</swe:DataRecord>", field+"\n</swe:DataRecord>", 1)
		start := strings.Index(s, "<gml:doubleOrNilReasonTupleList>")
		end := strings.Index(s, "</gml:doubleOrNilReasonTupleList>")
		lines := strings.Split(s[start:end], "\n")
		for i := 1; i < len(lines); i++ {
			if len(strings.Fields(lines[i])) == 6 {
				lines[i] += " " + value
			}
		}
		return s[:start] + strings.Join(lines, "\n") + s[end:]
	}
	for _, tc := range []struct {
		raw  string
		want *float64
	}{
		{"-8.2", floatPointer(-8.2)}, {"0", floatPointer(0)},
		{"NaN", nil}, {"+Inf", nil}, {"-Inf", nil}, {"invalid", nil},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			f, err := parseWeatherSource([]byte(makeSample(tc.raw)), now, weather.DefaultCottageLocation(), "edited")
			if err != nil {
				t.Fatal(err)
			}
			got := f.Points[0]
			if got.Temperature == nil || got.WindSpeed == nil || (got.FeelsLike == nil) != (tc.want == nil) || (tc.want != nil && *got.FeelsLike != *tc.want) {
				t.Fatalf("unexpected point: %+v", got)
			}
		})
	}
	old, err := parseWeatherSource(data, now, weather.DefaultCottageLocation(), "edited")
	if err != nil || old.Points[0].FeelsLike != nil || old.Points[0].Temperature == nil || old.Points[0].WindSpeed == nil {
		t.Fatalf("missing field: forecast=%+v err=%v", old, err)
	}
	for name, broken := range map[string]string{
		"reference": strings.Replace(makeSample("0"), "param=FeelsLike&amp;language=eng", "param=Temperature&amp;language=eng", 1),
		"unit":      strings.Replace(makeSample("0"), field, `<swe:field name="FeelsLike" unit="K" xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=FeelsLike&amp;language=eng"/>`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseWeatherSource([]byte(broken), now, weather.DefaultCottageLocation(), "edited"); !errors.Is(err, errFeelsLikeMetadata) {
				t.Fatalf("expected FeelsLike metadata error, got %v", err)
			}
		})
	}
	brokenTemperature := strings.Replace(sample, "param=Temperature&amp;language=eng", "param=Wrong&amp;language=eng", 1)
	if _, err := parseWeatherSource([]byte(brokenTemperature), now, weather.DefaultCottageLocation(), "edited"); err == nil || errors.Is(err, errFeelsLikeMetadata) {
		t.Fatalf("unrelated field error misclassified: %v", err)
	}
}

func TestEditedAllNaNRowValidation(t *testing.T) {
	data, err := os.ReadFile("testdata/edited-precipitation-sample.xml")
	if err != nil {
		t.Fatal(err)
	}
	sample := string(data)
	now := time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)
	row := "-0.01 51.0 3.3 311.0 7.3 0.065"
	sample = strings.Replace(sample, row, "NaN NaN NaN NaN NaN NaN", 1)
	if strings.Contains(sample, row) {
		t.Fatal("row not replaced")
	}
	parse := func(s string) (*weather.Forecast, error) {
		return parseWeatherSource([]byte(s), now, weather.DefaultCottageLocation(), "edited")
	}
	f, err := parse(sample)
	if err != nil || len(f.Points) != 48 || !f.Points[1].Time.Equal(now.Add(2*time.Hour)) {
		t.Fatalf("NaN row not skipped: %+v, %v", f, err)
	}
	for name, broken := range map[string]string{
		"duplicate":               strings.Replace(sample, "60.43432 26.68783  1796745600", "60.43432 26.68783  1796742000", 1),
		"outside":                 strings.Replace(sample, "60.43432 26.68783  1796745600", "60.43432 26.68783  1796918400", 1),
		"duplicate after skipped": strings.Replace(sample, "60.43432 26.68783  1796749200", "60.43432 26.68783  1796745600", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parse(broken); err == nil {
				t.Fatal("invalid time accepted")
			}
		})
	}
}

func TestEditedPartialValuesAndSymbol(t *testing.T) {
	data, err := os.ReadFile("testdata/edited.xml")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 7, 23, 43, 0, 0, time.UTC)
	sample := string(data)
	transform := func(removeSymbol, symbolsOnly, missingGust bool) string {
		s := sample
		if removeSymbol {
			field := `              <swe:field name="WeatherSymbol3"  xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=WeatherSymbol3&amp;language=eng"/>`
			if !strings.Contains(s, field) {
				t.Fatal("symbol field missing")
			}
			s = strings.Replace(s, field+"\n", "", 1)
		}
		start := strings.Index(s, "<gml:doubleOrNilReasonTupleList>")
		end := strings.Index(s, "</gml:doubleOrNilReasonTupleList>")
		lines := strings.Split(s[start:end], "\n")
		for i := 1; i < len(lines); i++ {
			values := strings.Fields(lines[i])
			if len(values) != 5 {
				continue
			}
			if symbolsOnly {
				values[0], values[2], values[3], values[4] = "NaN", "NaN", "NaN", "NaN"
			}
			if missingGust {
				values[4] = "NaN"
			}
			if removeSymbol {
				values = append(values[:1], values[2:]...)
			}
			lines[i] = strings.Join(values, " ")
		}
		return s[:start] + strings.Join(lines, "\n") + s[end:]
	}
	for _, tc := range []struct {
		name string
		data string
	}{
		{"missing symbol", transform(true, false, false)},
		{"missing gust", transform(false, false, true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parseWeatherSource([]byte(tc.data), now, weather.DefaultCottageLocation(), "edited")
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "missing symbol" && (f.Points[1].WeatherSymbol != nil || f.Points[1].Temperature == nil) {
				t.Fatal("missing symbol affected temperature")
			}
			if tc.name == "missing gust" && (f.Points[1].WindGust != nil || f.Points[1].WindSpeed == nil) {
				t.Fatal("missing gust affected wind speed")
			}
		})
	}
	if _, err := parseWeatherSource([]byte(transform(false, true, false)), now, weather.DefaultCottageLocation(), "edited"); err == nil {
		t.Fatal("symbol-only forecast accepted")
	}
}
