package fmi

import (
	"os"
	"strings"
	"testing"
	"time"
)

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
		f.Requested.Latitude != cottageLatitude || f.Requested.Longitude != cottageLongitude {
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
