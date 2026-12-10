package fmi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"weather-station/internal/weather"
)

func TestOffshoreSampleAndQuery(t *testing.T) {
	data, err := os.ReadFile("../../docs/feasibility/evidence/wam-lilla-kroko-2026-12-10.xml")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 10, 19, 5, 0, 0, time.UTC)
	point := weather.Location{Latitude: 60.414616, Longitude: 26.697395}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		expected := map[string]string{
			"storedquery_id": "fmi::forecast::wam::point::multipointcoverage",
			"parameters":     "SigWaveHeight,WaveDirection", "latlon": "60.414616,26.697395",
			"timestep": "60", "starttime": "2026-12-10T19:00:00Z", "endtime": "2026-12-12T19:00:00Z",
		}
		for key, value := range expected {
			if q.Get(key) != value {
				t.Errorf("%s = %q, want %q", key, q.Get(key), value)
			}
		}
		_, _ = w.Write(data)
	}))
	defer s.Close()
	f, err := (OffshoreSource{Client: NewClient(s.URL), Location: point}).Forecast(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if f.Requested != point || !f.Returned.WithinMetre(point) || f.AnalysisTime.Format(time.RFC3339) != "2026-12-10T12:00:00Z" || f.ResultTime.Format(time.RFC3339) != "2026-12-10T15:48:06Z" || len(f.Points) != 49 {
		t.Fatalf("unexpected metadata: %+v", f)
	}
	p := f.Points[0]
	if p.Time.Format(time.RFC3339) != "2026-12-10T19:00:00Z" || p.Height == nil || *p.Height != 1.53 || p.Direction == nil || *p.Direction != 159 {
		t.Fatalf("unexpected first point: %+v", p)
	}
	for name, changed := range map[string]string{
		"wrong shape":    strings.Replace(string(data), "<gml:pos>60.41462 26.69740", "<gml:pos>60.41562 26.69740", 1),
		"wrong series":   strings.Replace(string(data), "60.41462 26.69740  1796929200", "60.41562 26.69740  1796929200", 1),
		"wrong crs":      strings.Replace(string(data), "EPSG/0/4258", "EPSG/0/4326", 1),
		"wrong field":    strings.Replace(string(data), "param=SigWaveHeight&amp;language=eng", "param=other&amp;language=eng", 1),
		"missing shape":  strings.Replace(string(data), "<gml:pos>60.41462 26.69740 </gml:pos>", "", 1),
		"duplicate time": strings.Replace(string(data), "1796932800", "1796929200", 1),
		"wfs exception":  `<ExceptionReport/>`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseOffshore([]byte(changed), now, point); err == nil {
				t.Fatal("invalid source accepted")
			}
		})
	}
}

func TestOffshorePartialValues(t *testing.T) {
	data, err := os.ReadFile("../../docs/feasibility/evidence/wam-lilla-kroko-2026-12-10.xml")
	if err != nil {
		t.Fatal(err)
	}
	xml := strings.Replace(string(data), "1.525 157", "0 0", 1)
	xml = strings.Replace(xml, "1.502 155", "-1 361", 1)
	xml = strings.Replace(xml, "1.495 153", "NaN 180", 1)
	xml = strings.Replace(xml, "60.41462 26.69740  1796943600", "", 1)
	xml = strings.Replace(xml, "1.501 151", "", 1)
	now := time.Date(2026, 12, 10, 19, 5, 0, 0, time.UTC)
	f, err := ParseOffshore([]byte(xml), now, weather.Location{Latitude: 60.414616, Longitude: 26.697395})
	if err != nil {
		t.Fatal(err)
	}
	if f.Points[1].Height == nil || *f.Points[1].Height != 0 || f.Points[1].Direction == nil || *f.Points[1].Direction != 0 {
		t.Fatal("zero values not preserved")
	}
	if f.Points[2].Height != nil || f.Points[2].Direction != nil || f.Points[3].Height != nil || f.Points[3].Direction == nil || *f.Points[3].Direction != 180 {
		t.Fatal("invalid and partial values not handled independently")
	}
	if f.Points[4].Time.Sub(f.Points[3].Time) != 2*time.Hour {
		t.Fatal("missing hour was fabricated")
	}
}
