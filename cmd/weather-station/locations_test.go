package main

import (
	"os"
	"path/filepath"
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
	for _, invalid := range []string{
		`null`, `[]`, `{ } { }`, `{"other":{}}`, `{"cottage":null}`,
		`{"cottage":{"latitude":null,"longitude":0}}`,
		`{"cottage":{"longitude":0}}`, `{"cottage":{"latitude":91,"longitude":0}}`,
		`{"cottage":{"latitude":0,"longitude":181}}`,
		`{"cottage":{"name":"","latitude":0,"longitude":0}}`,
		`{"cottage":{"name":null,"latitude":0,"longitude":0}}`,
		`{"cottage":{"latitude":0,"longitude":0,"unknown":1}}`,
		`{"offshore":{"latitude":0,"longitude":0}}`,
	} {
		test(invalid, false)
	}
	if _, err := loadLocations(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing file accepted")
	}
}
