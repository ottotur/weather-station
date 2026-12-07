package fmi

import (
	"bytes"
	"context"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"weather-station/internal/cache"
	"weather-station/internal/weather"
)

func TestCottageWeatherInvalidResponsePreservesPublishedForecast(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)
	response := cottageSample(t)
	client := NewClient("https://example.invalid/wfs")
	client.HTTP.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	store := cache.Store{Dir: t.TempDir()}
	service := weather.NewService(client, store, func() time.Time { return now })
	service.Refresh(context.Background())
	first := service.Snapshot()
	if first.Forecast == nil || first.Attempt.Result != "success" {
		t.Fatalf("valid response not published: %+v", first)
	}
	if first.Forecast.Points[0].WeatherSymbol == nil || *first.Forecast.Points[0].WeatherSymbol != 32 {
		t.Fatal("weather symbol not published")
	}
	*first.Forecast.Points[0].WeatherSymbol = 3
	if *service.Snapshot().Forecast.Points[0].WeatherSymbol != 32 {
		t.Fatal("snapshot shares symbol pointer")
	}
	first = service.Snapshot()
	cachePath := filepath.Join(store.Dir, "cottage-weather.json")
	originalCache, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	sample := cottageSample(t)
	const originalValues = "5.0 6.91 12.7 169.0 32.0 0.9"
	const changedValues = "99.0 6.91 12.7 169.0 32.0 0.9"
	if !strings.Contains(sample, originalValues) {
		t.Fatal("fixture's first forecast value not found")
	}
	changedSample := strings.Replace(sample, originalValues, changedValues, 1)
	changedForecast, err := ParseCottageWeather([]byte(changedSample), now)
	if err != nil || changedForecast.Points[0].Temperature == nil || *changedForecast.Points[0].Temperature != 99 {
		t.Fatalf("changed value is not distinguishable: %v", err)
	}
	for _, invalid := range []string{
		`<ExceptionReport/>`,
		strings.Replace(sample, "</gml:DataBlock>", `</gml:DataBlock><gml:File/>`, 1),
		strings.Replace(sample, "</gml:TimePeriod>", `</gml:TimePeriod><gml:TimeInstant gml:id="other-time"><gml:timePosition>2026-11-17T18:00:00Z</gml:timePosition></gml:TimeInstant>`, 1),
		strings.Replace(sample, "<om:featureOfInterest>", `<om:featureOfInterest xlink:href="https://example.invalid/other-point">`, 1),
		strings.Replace(sample, "<gml:pos>", `<gml:pos srsName="urn:unknown">`, 1),
		strings.Replace(sample, "<gmlcov:positions>", `<gmlcov:positions srsDimension="2">`, 1),
		strings.Replace(sample, "<gml:pos>", `<gml:pos srsDimension="2" srsDimension="3">`, 1),
		strings.Replace(sample, "<gmlcov:positions>", `<gmlcov:positions srsName="`+strings.ReplaceAll(weatherCRS, "&", "&amp;")+`" srsName="urn:unknown">`, 1),
	} {
		if invalid != `<ExceptionReport/>` {
			if !strings.Contains(invalid, originalValues) {
				t.Fatal("invalid fixture is missing the value to change")
			}
			invalid = strings.Replace(invalid, originalValues, changedValues, 1)
		}
		response = invalid
		service.Refresh(context.Background())
		after := service.Snapshot()
		if !reflect.DeepEqual(after.Forecast, first.Forecast) || after.Attempt.Result != "error" {
			t.Fatalf("invalid response replaced forecast: %+v", after)
		}
		persisted, err := os.ReadFile(cachePath)
		if err != nil || !bytes.Equal(persisted, originalCache) {
			t.Fatalf("invalid response changed the persisted forecast: %v", err)
		}
		restarted := weather.NewService(client, store, func() time.Time { return now })
		if got := restarted.Snapshot().Forecast; !reflect.DeepEqual(got, first.Forecast) {
			t.Fatal("last valid forecast not retained after restart")
		}
	}
}

func cottageSample(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/feasibility/evidence/weather-wind/cottage.xml")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCottageWeatherSample(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 6, 12, 261681000, time.UTC)
	f, err := ParseCottageWeather([]byte(cottageSample(t)), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Points) != 49 || f.Returned.Latitude != 60.43432 || f.Returned.Longitude != 26.68783 ||
		f.Requested != weather.DefaultCottageLocation() {
		t.Fatalf("unexpected forecast: %+v", f)
	}
	if f.AnalysisTime.Format(time.RFC3339) != "2026-11-17T12:00:00Z" ||
		f.ResultTime.Format(time.RFC3339) != "2026-11-17T15:04:04Z" || !f.FetchedAt.Equal(now) ||
		f.Points[0].Time.Format(time.RFC3339) != "2026-11-17T18:00:00Z" ||
		f.Points[48].Time.Format(time.RFC3339) != "2026-11-19T18:00:00Z" {
		t.Fatal("wrong source times")
	}
	p := f.Points[0]
	if f.Units.Temperature != "degC" || f.Units.WindSpeed != "m/s" || f.Units.WindGust != "m/s" || f.Units.WindDirection != "deg" {
		t.Fatalf("wrong units: %+v", f.Units)
	}
	if p.Temperature == nil || *p.Temperature != 5 ||
		p.WindSpeed == nil || *p.WindSpeed != 6.91 ||
		p.WindGust == nil || *p.WindGust != 12.7 ||
		p.WindDirection == nil || *p.WindDirection != 169 {
		t.Fatalf("wrong first point: %+v", p)
	}
}

func TestCottageWeatherAlternativeNamespacePrefix(t *testing.T) {
	sample := cottageSample(t)
	if !strings.Contains(sample, `xmlns:gml="http://www.opengis.net/gml/3.2"`) || !strings.Contains(sample, "gml:") {
		t.Fatal("fixture's GML prefix not found")
	}
	alternative := strings.Replace(sample, `xmlns:gml="http://www.opengis.net/gml/3.2"`, `xmlns:geo="http://www.opengis.net/gml/3.2"`, 1)
	alternative = strings.ReplaceAll(alternative, "gml:", "geo:")
	now := time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)
	want, err := ParseCottageWeather([]byte(sample), now)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseCottageWeather([]byte(alternative), now)
	if err != nil {
		t.Fatalf("valid namespace prefix rejected: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("changing the namespace prefix altered the forecast")
	}
}

func TestCottageWeatherFieldOrder(t *testing.T) {
	s := cottageSample(t)
	temp := `              <swe:field name="Temperature"  xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=Temperature&amp;language=eng"/>`
	wind := `              <swe:field name="WindSpeedMS"  xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=WindSpeedMS&amp;language=eng"/>`
	if !strings.Contains(s, temp+"\n"+wind) {
		t.Fatal("sample field format changed")
	}
	s = strings.Replace(s, temp+"\n"+wind, wind+"\n"+temp, 1)
	start := strings.Index(s, "<gml:doubleOrNilReasonTupleList>")
	end := strings.Index(s, "</gml:doubleOrNilReasonTupleList>")
	lines := strings.Split(s[start:end], "\n")
	for i := 1; i < len(lines); i++ {
		parts := strings.Fields(lines[i])
		if len(parts) == 6 {
			parts[0], parts[1] = parts[1], parts[0]
			lines[i] = strings.Join(parts, " ")
		}
	}
	s = s[:start] + strings.Join(lines, "\n") + s[end:]
	f, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if *f.Points[0].Temperature != 5 || *f.Points[0].WindSpeed != 6.91 {
		t.Fatal("field order changed values")
	}
}

func TestCottageWeatherInvalidResponses(t *testing.T) {
	sample := cottageSample(t)
	now := time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		old  string
		new  string
	}{
		{"malformed", "</wfs:FeatureCollection>", ""},
		{"unit reference", "param=Temperature&amp;language=eng", "param=Wrong&amp;language=eng"},
		{"wrong CRS", "crs=4326&amp;time=unixtime", "crs=4258&amp;time=unixtime"},
		{"position wrong CRS", "<gml:pos>", `<gml:pos srsName="urn:unknown">`},
		{"position wrong dimension", "<gml:pos>", `<gml:pos srsDimension="3">`},
		{"position empty CRS", "<gml:pos>", `<gml:pos srsName="">`},
		{"positions wrong CRS", "<gmlcov:positions>", `<gmlcov:positions srsName="urn:unknown">`},
		{"positions wrong dimension", "<gmlcov:positions>", `<gmlcov:positions srsDimension="2">`},
		{"positions empty dimension", "<gmlcov:positions>", `<gmlcov:positions srsDimension="">`},
		{"position duplicate dimension", "<gml:pos>", `<gml:pos srsDimension="2" srsDimension="3">`},
		{"position duplicate CRS", "<gml:pos>", `<gml:pos srsName="` + pointCRS + `" srsName="urn:unknown">`},
		{"position duplicate identical", "<gml:pos>", `<gml:pos srsDimension="2" srsDimension="2">`},
		{"positions duplicate dimension", "<gmlcov:positions>", `<gmlcov:positions srsDimension="3" srsDimension="2">`},
		{"positions duplicate CRS", "<gmlcov:positions>", `<gmlcov:positions srsName="` + strings.ReplaceAll(weatherCRS, "&", "&amp;") + `" srsName="urn:unknown">`},
		{"point duplicate dimension", `srsDimension="2"`, `srsDimension="2" srsDimension="3"`},
		{"domain duplicate dimension", `srsDimension="3"`, `srsDimension="3" srsDimension="2"`},
		{"wrong location", "60.43432 26.68783", "60.45 26.68783"},
		{"wrong point reference", `xlink:href="#point-844637"`, `xlink:href="#other-point"`},
		{"unknown mapping", "<gml:ruleDefinition>Linear</gml:ruleDefinition>", "<gml:ruleDefinition>Spiral</gml:ruleDefinition>"},
		{"no mapping", `<gml:coverageFunction>
            <gml:CoverageMappingRule>
              <gml:ruleDefinition>Linear</gml:ruleDefinition>
            </gml:CoverageMappingRule>
          </gml:coverageFunction>`, ""},
		{"contradictory unit", `name="Temperature"`, `name="Temperature" uom="K"`},
		{"unknown field", `name="WindGust"`, `name="Unknown"`},
		{"bad source time", "2026-11-17T15:04:04Z", "not-a-time"},
		{"external result reference", "<om:resultTime>", `<om:resultTime xlink:href="https://example.invalid/time">`},
		{"unknown frame", "<gml:timePosition>2026-11-17T15:04:04Z", `<gml:timePosition frame="urn:unknown">2026-11-17T15:04:04Z`},
		{"unknown instant frame", `<gml:TimeInstant gml:id="time-1-1">`, `<gml:TimeInstant gml:id="time-1-1" frame="urn:unknown">`},
		{"future analysis", "2026-11-17T12:00:00Z", "2026-11-18T12:00:00Z"},
		{"wrong width", "5.0 6.91 12.7 169.0 32.0 0.9", "5.0 6.91 12.7 169.0 32.0"},
		{"extra range file", "</gml:DataBlock>", `</gml:DataBlock><gml:File/>`},
		{"range reference with inline content", "<gml:rangeSet>", `<gml:rangeSet xlink:href="https://example.invalid/range">`},
		{"domain reference with inline content", "<gml:domainSet>", `<gml:domainSet xlink:href="https://example.invalid/domain">`},
		{"extra mapping", "</gml:CoverageMappingRule>", `</gml:CoverageMappingRule><gml:GridFunction/>`},
		{"extra tuple encoding", "</gml:doubleOrNilReasonTupleList>", `</gml:doubleOrNilReasonTupleList><gml:tupleList>1,2</gml:tupleList>`},
		{"range parameters reference", "<gml:rangeParameters/>", `<gml:rangeParameters xlink:href="https://example.invalid/parameters"/>`},
		{"range type reference", "<gmlcov:rangeType>", `<gmlcov:rangeType xlink:href="https://example.invalid/type">`},
		{"competing phenomenon instant", "</gml:TimePeriod>", `</gml:TimePeriod><gml:TimeInstant gml:id="other-time"><gml:timePosition>2026-11-17T18:00:00Z</gml:timePosition></gml:TimeInstant>`},
		{"phenomenon mixed text", "<om:phenomenonTime>", "<om:phenomenonTime>conflict"},
		{"competing result period", "</om:resultTime>", `<gml:TimePeriod gml:id="other-period"><gml:beginPosition>2026-11-17T10:00:00Z</gml:beginPosition><gml:endPosition>2026-11-17T11:00:00Z</gml:endPosition></gml:TimePeriod></om:resultTime>`},
		{"nested result position", `<gml:timePosition>2026-11-17T15:04:04Z</gml:timePosition>`, `<gml:wrapper><gml:timePosition>2026-11-17T15:04:04Z</gml:timePosition></gml:wrapper>`},
		{"instant competing time", "</gml:timePosition>", `</gml:timePosition><gml:beginPosition>2026-11-17T14:00:00Z</gml:beginPosition>`},
		{"feature reference with inline point", "<om:featureOfInterest>", `<om:featureOfInterest xlink:href="https://example.invalid/other-point">`},
		{"shape reference with inline point", "<sams:shape>", `<sams:shape xlink:href="https://example.invalid/other-shape">`},
		{"competing point representation", "</gml:pointMembers>", `</gml:pointMembers><gml:pointMember xlink:href="https://example.invalid/other-point"/>`},
		{"point has alternative position", "</gml:pos>", `</gml:pos><gml:coordinates>0,0</gml:coordinates>`},
		{"representative point inline and reference", `<target:representativePoint xlink:href="#point-844637"/>`, `<target:representativePoint xlink:href="#point-844637"><gml:Point gml:id="other-point"/></target:representativePoint>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(sample, tc.old) {
				t.Fatal("fixture text not found")
			}
			s := strings.Replace(sample, tc.old, tc.new, 1)
			if _, err := ParseCottageWeather([]byte(s), now); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}
	if _, err := ParseCottageWeather([]byte(`<ExceptionReport/>`), now); err == nil {
		t.Error("WFS exception must be rejected")
	}
}

func TestCottageWeatherMatchingCoordinateAttributes(t *testing.T) {
	s := cottageSample(t)
	s = strings.Replace(s, "<gml:pos>", `<gml:pos srsName="`+pointCRS+`" srsDimension="2">`, 1)
	s = strings.Replace(s, "<gmlcov:positions>", `<gmlcov:positions srsName="`+strings.ReplaceAll(weatherCRS, "&", "&amp;")+`" srsDimension="3">`, 1)
	if _, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)); err != nil {
		t.Fatalf("matching coordinate attributes rejected: %v", err)
	}
}

func TestCottageWeatherRejectsDuplicateExpandedAttributeNames(t *testing.T) {
	s := cottageSample(t)
	s = strings.Replace(s, `xmlns:xlink="http://www.w3.org/1999/xlink"`, `xmlns:xlink="http://www.w3.org/1999/xlink" xmlns:other="http://www.w3.org/1999/xlink"`, 1)
	s = strings.Replace(s, `xlink:href="#point-844637"`, `xlink:href="#point-844637" other:href="#different-point"`, 1)
	if _, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)); err == nil {
		t.Fatal("duplicate attribute with a different namespace prefix accepted")
	}
}

func TestCottageWeatherHourGap(t *testing.T) {
	s := cottageSample(t)
	s = strings.Replace(s, "60.43432 26.68783  1794942000", "", 1)
	s = strings.Replace(s, "4.7 6.37 12.2 169.0 32.0 1.0", "", 1)
	f, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Points) != 48 || f.Points[1].Time.Sub(f.Points[0].Time) != 2*time.Hour {
		t.Fatal("source hour gap was not preserved")
	}
}

func TestCottageWeatherMetadataQueryOrder(t *testing.T) {
	s := cottageSample(t)
	old := "observableProperty=forecast&amp;param=Temperature&amp;language=eng"
	next := "language=eng&amp;param=Temperature&amp;observableProperty=forecast"
	if !strings.Contains(s, old) {
		t.Fatal("metadata reference not found")
	}
	s = strings.Replace(s, old, next, 1)
	if _, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
}

func TestCottageWeatherRejectsWrappedCoordinates(t *testing.T) {
	s := strings.ReplaceAll(cottageSample(t), "60.43432 26.68783", "420.43432 26.68783")
	_, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC))
	if err == nil {
		t.Fatal("out-of-range latitude accepted")
	}
}

func TestCottageForecastUsesSuppliedLocation(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)
	location := weather.Location{Latitude: 61.25, Longitude: 27.5}
	sample := strings.ReplaceAll(cottageSample(t), "60.43432 26.68783", "61.25 27.5")
	c := NewClient("https://example.invalid/wfs")
	c.CottageLocation = location
	c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.Query().Get("latlon"); got != location.Key() {
			t.Errorf("unexpected location %q", got)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(sample))}, nil
	})
	f, err := c.CottageForecast(context.Background(), now)
	if err != nil || f.Requested != location || f.Returned != location {
		t.Fatalf("forecast location: %+v, %v", f, err)
	}
}

func TestCottageDistanceLimit(t *testing.T) {
	// An angular latitude displacement is converted using the same Earth radius.
	delta := 180 / (math.Pi * 6371008.8)
	location := weather.DefaultCottageLocation()
	if !(weather.Location{Latitude: location.Latitude + 0.999*delta, Longitude: location.Longitude}).WithinMetre(location) {
		t.Fatal("distance below one metre rejected")
	}
	if (weather.Location{Latitude: location.Latitude + 1.001*delta, Longitude: location.Longitude}).WithinMetre(location) {
		t.Fatal("distance above one metre accepted")
	}
}

func TestCottageWeatherMissingValues(t *testing.T) {
	s := cottageSample(t)
	s = strings.Replace(s, "4.7 6.37 12.2 169.0 32.0 1.0", "NaN -1 missing 361 32.0 1.0", 1)
	f, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	p := f.Points[1]
	if p.Temperature != nil || p.WindSpeed != nil || p.WindGust != nil || p.WindDirection != nil {
		t.Fatalf("values should be missing: %+v", p)
	}
	if f.Points[2].Temperature == nil {
		t.Fatal("other points must remain valid")
	}
}

func TestCottageWeatherSymbols(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)
	sample := cottageSample(t)
	f, err := ParseCottageWeather([]byte(sample), now)
	if err != nil {
		t.Fatal(err)
	}
	found := map[int]bool{}
	for _, p := range f.Points {
		if p.WeatherSymbol != nil {
			found[*p.WeatherSymbol] = true
		}
	}
	for _, code := range []int{3, 31, 32} {
		if !found[code] {
			t.Errorf("sample code %d missing", code)
		}
	}
	for _, code := range []string{"999", "3.5", "NaN"} {
		s := strings.Replace(sample, "5.0 6.91 12.7 169.0 32.0 0.9", "5.0 6.91 12.7 169.0 "+code+" 0.9", 1)
		got, err := ParseCottageWeather([]byte(s), now)
		if err != nil || got.Points[0].WeatherSymbol != nil || got.Points[0].Temperature == nil {
			t.Fatalf("invalid symbol %s: %v", code, err)
		}
	}
	bad := strings.Replace(sample, "param=WeatherSymbol3&amp;language=eng", "param=Temperature&amp;language=eng", 1)
	if bad == sample {
		t.Fatal("symbol reference missing from fixture")
	}
	if _, err := ParseCottageWeather([]byte(bad), now); err == nil {
		t.Fatal("contradictory symbol reference accepted")
	}
	transform := func(removeSymbol, symbolsOnly, reorder bool) string {
		s := sample
		symbolField := `              <swe:field name="WeatherSymbol3"  xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=WeatherSymbol3&amp;language=eng"/>`
		temperatureField := `              <swe:field name="Temperature"  xlink:href="https://opendata.fmi.fi/meta?observableProperty=forecast&amp;param=Temperature&amp;language=eng"/>`
		if !strings.Contains(s, symbolField) {
			t.Fatal("symbol field missing from fixture")
		}
		if removeSymbol {
			s = strings.Replace(s, symbolField+"\n", "", 1)
		}
		if reorder {
			s = strings.Replace(s, temperatureField, "TEMP_FIELD", 1)
			s = strings.Replace(s, symbolField, temperatureField, 1)
			s = strings.Replace(s, "TEMP_FIELD", symbolField, 1)
		}
		start := strings.Index(s, "<gml:doubleOrNilReasonTupleList>")
		end := strings.Index(s, "</gml:doubleOrNilReasonTupleList>")
		lines := strings.Split(s[start:end], "\n")
		for i := 1; i < len(lines); i++ {
			parts := strings.Fields(lines[i])
			if len(parts) != 6 {
				continue
			}
			if symbolsOnly {
				for j := 0; j < 4; j++ {
					parts[j] = "NaN"
				}
			}
			if reorder {
				parts[0], parts[4] = parts[4], parts[0]
			}
			if removeSymbol {
				parts = append(parts[:4], parts[5:]...)
			}
			lines[i] = strings.Join(parts, " ")
		}
		return s[:start] + strings.Join(lines, "\n") + s[end:]
	}
	without, err := ParseCottageWeather([]byte(transform(true, false, false)), now)
	if err != nil || without.Points[0].WeatherSymbol != nil || without.Points[0].Temperature == nil {
		t.Fatalf("missing symbol column: %v", err)
	}
	reordered, err := ParseCottageWeather([]byte(transform(false, false, true)), now)
	if err != nil || *reordered.Points[0].WeatherSymbol != 32 || *reordered.Points[0].Temperature != 5 {
		t.Fatalf("reordered symbol: %v", err)
	}
	if _, err := ParseCottageWeather([]byte(transform(false, true, false)), now); err == nil {
		t.Fatal("symbol-only forecast accepted")
	}
}

func TestCottageWeatherTimeReference(t *testing.T) {
	s := cottageSample(t)
	old := `<om:resultTime>
                <gml:TimeInstant gml:id="time-1-1">
                    <gml:timePosition>2026-11-17T15:04:04Z</gml:timePosition>
                </gml:TimeInstant>
            </om:resultTime>`
	newValue := `<om:resultTime xlink:href="#time-1-1"/>
            <gml:TimeInstant gml:id="time-1-1"><gml:timePosition>2026-11-17T15:04:04Z</gml:timePosition></gml:TimeInstant>`
	if !strings.Contains(s, old) {
		t.Fatal("fixture time format changed")
	}
	s = strings.Replace(s, old, newValue, 1)
	if _, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
}

func TestCottageWeatherPeriodBoundaryReferenceAndMetadata(t *testing.T) {
	s := cottageSample(t)
	old := `<gml:beginPosition>2026-11-17T18:00:00Z</gml:beginPosition>`
	replacement := `<gml:begin xlink:href="#begin-time"/>`
	if !strings.Contains(s, old) {
		t.Fatal("fixture begin not found")
	}
	s = strings.Replace(s, old, replacement, 1)
	s = strings.Replace(s, "</om:resultTime>", `</om:resultTime><gml:TimeInstant gml:id="begin-time"><gml:name>Alku</gml:name><gml:timePosition>2026-11-17T18:00:00Z</gml:timePosition></gml:TimeInstant>`, 1)
	if _, err := ParseCottageWeather([]byte(s), time.Date(2026, 11, 17, 18, 6, 0, 0, time.UTC)); err != nil {
		t.Fatalf("valid local boundary reference rejected: %v", err)
	}
}
