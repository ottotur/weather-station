package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"weather-station/internal/weather"
)

func TestLoadLocations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "locations.json")
	test := func(body string, valid bool) locations {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := loadLocations(path)
		if (err == nil) != valid {
			t.Fatalf("%s: got error %v", body, err)
		}
		return got
	}
	defaults, err := loadLocations("")
	if err != nil || defaults.Cottage.Location != weather.DefaultCottageLocation() || defaults.Offshore != nil {
		t.Fatalf("defaults: %+v, %v", defaults, err)
	}
	got := test(`{"cottage":{"name":"Kesämökki","latitude":60.4343181,"longitude":26.687825},"offshore":{"name":"Lilla Krokö","latitude":60.414616,"longitude":26.697395}}`, true)
	if got.Cottage.Name != "Kesämökki" || got.Cottage.Location.Latitude != 60.434318 || got.Offshore == nil || got.Offshore.Name != "Lilla Krokö" || got.Offshore.Location.Latitude != 60.414616 {
		t.Fatalf("locations: %+v", got)
	}
	got = test(`{"cottage":{"latitude":0,"longitude":0}}`, true)
	if got.Cottage.Location.Latitude != 0 || got.Offshore != nil {
		t.Fatalf("zero: %+v", got)
	}
	got = test(`{"cottage":{"latitude":-0.0000001,"longitude":-0.0}}`, true)
	if got.Cottage.Location.Key() != "0.000000,0.000000" {
		t.Fatalf("negative zero must share the zero point key: %+v", got.Cottage)
	}
	got = test(`{"offshore":{"name":"Lilla Krokö","latitude":60.414616,"longitude":26.697395}}`, true)
	if got.Cottage.Location != weather.DefaultCottageLocation() || got.Offshore == nil {
		t.Fatalf("missing cottage should use default: %+v", got)
	}
	for _, invalid := range []string{
		`null`, `[]`, `{ } { }`, `{"other":{}}`, `{"cottage":null}`,
		`{"cottage":{"latitude":null,"longitude":0}}`,
		`{"cottage":{"longitude":0}}`, `{"cottage":{"latitude":91,"longitude":0}}`,
		`{"cottage":{"latitude":0,"longitude":181}}`,
		`{"cottage":{"name":"","latitude":0,"longitude":0}}`,
		`{"cottage":{"name":null,"latitude":0,"longitude":0}}`,
		`{"cottage":{"latitude":0,"longitude":0,"unknown":1}}`,
		`{"cottage":{"Latitude":0,"longitude":0}}`,
		`{"offshore":{"Name":"X","latitude":0,"longitude":0}}`,
		`{"offshore":{"latitude":0,"longitude":0}}`,
	} {
		test(invalid, false)
	}
	if _, err := loadLocations(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing file accepted")
	}
	if _, err := loadLocations(dir); err == nil {
		t.Fatal("directory accepted as locations file")
	}
}

func TestInvalidLocationsStopStartupBeforeRequests(t *testing.T) {
	if os.Getenv("WEATHER_LOCATIONS_HELPER") == "1" {
		main()
		return
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "locations.json")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	for _, body := range []string{
		`not json`, `{"extra":1}`, `{"offshore":{"latitude":0,"longitude":0}}`,
		`{"cottage":{"name":" ","latitude":0,"longitude":0}}`,
		`{"offshore":{"name":"X","latitude":null,"longitude":0}}`,
		`{"cottage":{"latitude":0}}`, `{"cottage":{"latitude":91,"longitude":0}}`,
	} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestInvalidLocationsStopStartupBeforeRequests$")
		cmd.Env = append(os.Environ(), "WEATHER_LOCATIONS_HELPER=1", "WEATHER_LOCATIONS_FILE="+path,
			"WEATHER_STATIC_DIR="+dir, "WEATHER_CACHE_DIR="+filepath.Join(dir, "cache"), "WEATHER_SOURCE_URL="+server.URL)
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "WEATHER_LOCATIONS_FILE") {
			t.Fatalf("invalid input %s: %s (%v)", body, out, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("invalid configuration started source requests")
	}
}
