package fmi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCottageWeatherQuery(t *testing.T) {
	for _, tc := range []struct {
		name  string
		now   time.Time
		start string
	}{
		{"within hour", time.Date(2026, 11, 17, 18, 6, 12, 1, time.UTC), "2026-11-17T18:00:00Z"},
		{"on hour", time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC), "2026-11-17T18:00:00Z"},
		{"non UTC", time.Date(2026, 11, 18, 0, 59, 0, 0, time.FixedZone("offset", 5*3600+30*60)), "2026-11-17T19:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient("https://example.invalid/wfs?fmisid=134254&crs=unexpected")
			c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.Path != "/wfs" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				q := r.URL.Query()
				start, err := time.Parse(time.RFC3339, q.Get("starttime"))
				if err != nil {
					t.Fatal(err)
				}
				end, err := time.Parse(time.RFC3339, q.Get("endtime"))
				if err != nil {
					t.Fatal(err)
				}
				if start.Format(time.RFC3339) != tc.start || start.After(tc.now) || end.Sub(start) != 48*time.Hour {
					t.Errorf("invalid window: %s–%s, now %s", start, end, tc.now)
				}
				want := map[string][]string{
					"service":        {"WFS"},
					"version":        {"2.0.0"},
					"request":        {"GetFeature"},
					"storedquery_id": {"fmi::forecast::harmonie::surface::point::multipointcoverage"},
					"latlon":         {"60.434318,26.687825"},
					"parameters":     {"Temperature,WindSpeedMS,WindGust,WindDirection,WeatherSymbol3"},
					"timestep":       {"60"},
					"starttime":      {tc.start},
					"endtime":        {start.Add(48 * time.Hour).Format(time.RFC3339)},
				}
				if !reflect.DeepEqual(map[string][]string(q), want) {
					t.Errorf("query = %#v, want %#v", q, want)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("response")), Header: make(http.Header)}, nil
			})
			got, err := c.CottageWeather(context.Background(), tc.now)
			if err != nil || string(got) != "response" {
				t.Fatalf("CottageWeather = %q, %v", got, err)
			}
		})
	}
}

func TestCottageWeatherHTTPFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"status", http.StatusTooManyRequests, "busy"},
		{"size", http.StatusOK, strings.Repeat("x", maxResponseBytes+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient("https://example.invalid/wfs")
			c.HTTP.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
			})
			if _, err := c.CottageWeather(context.Background(), time.Now()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestClientQueries(t *testing.T) {
	now := time.Date(2026, 11, 16, 18, 8, 0, 0, time.UTC)
	obs, forecast := sample(t, "observation"), sample(t, "forecast")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		for key, value := range map[string]string{"service": "WFS", "version": "2.0.0", "request": "GetFeature", "fmisid": "134254", "timezone": "UTC"} {
			if q.Get(key) != value {
				t.Errorf("%s=%q", key, q.Get(key))
			}
		}
		switch q.Get("storedquery_id") {
		case "fmi::observations::mareograph::instant::timevaluepair":
			if q.Get("timestep") != "1" || q.Get("parameters") != "WLEVN2K_PT1S_INSTANT" || q.Get("starttime") != "2026-11-16T17:08:00Z" || q.Get("endtime") != "2026-11-16T18:08:00Z" {
				t.Errorf("observation query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(obs))
		case "fmi::forecast::sealevel::point::timevaluepair":
			if q.Get("timestep") != "60" || q.Has("parameters") || q.Get("starttime") != "2026-11-16T18:08:00Z" || q.Get("endtime") != "2026-11-18T18:08:00Z" {
				t.Errorf("forecast query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(forecast))
		default:
			t.Error("unexpected query")
		}
	}))
	defer server.Close()
	c := NewClient(server.URL)
	if _, err := c.Observation(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Forecast(context.Background(), now); err != nil {
		t.Fatal(err)
	}
}

func TestClientFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"HTTP", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "busy", 429) }},
		{"WFS", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`<ExceptionReport/>`)) }},
		{"size", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat("x", maxResponseBytes+1)))
		}},
		{"slow", func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(tc.handler)
			defer server.Close()
			c := NewClient(server.URL)
			c.HTTP.Timeout = 50 * time.Millisecond
			if _, err := c.Observation(context.Background(), time.Now()); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
