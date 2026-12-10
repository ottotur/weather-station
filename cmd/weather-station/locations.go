package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"weather-station/internal/weather"
)

type namedLocation struct {
	Location weather.Location
	Name     string
}

type locations struct {
	Cottage  namedLocation
	Offshore *namedLocation
}

func loadLocations(path string) (locations, error) {
	result := locations{Cottage: namedLocation{Location: weather.DefaultCottageLocation()}}
	if path == "" {
		return result, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: %w", err)
	}
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: expected JSON object")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: unexpected trailing data")
	}
	for key, raw := range fields {
		if key != "cottage" && key != "offshore" {
			return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: unknown field %q", key)
		}
		var locationFields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &locationFields); err != nil || locationFields == nil {
			return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: invalid %s fields", key)
		}
		for field := range locationFields {
			if field != "name" && field != "latitude" && field != "longitude" {
				return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: unknown %s field %q", key, field)
			}
		}
		var values struct {
			Name      json.RawMessage `json:"name"`
			Latitude  *float64        `json:"latitude"`
			Longitude *float64        `json:"longitude"`
		}
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if string(raw) == "null" || d.Decode(&values) != nil || values.Latitude == nil || values.Longitude == nil {
			return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: invalid %s coordinates or fields", key)
		}
		location := weather.Location{Latitude: *values.Latitude, Longitude: *values.Longitude}
		if !location.Valid() {
			return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: invalid %s coordinates", key)
		}
		name := ""
		if values.Name != nil {
			if string(values.Name) == "null" || json.Unmarshal(values.Name, &name) != nil || strings.TrimSpace(name) == "" {
				return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: invalid %s name", key)
			}
		} else if key == "offshore" {
			return result, fmt.Errorf("WEATHER_LOCATIONS_FILE: offshore name is required")
		}
		location.Latitude = math.Round(location.Latitude*1e6) / 1e6
		location.Longitude = math.Round(location.Longitude*1e6) / 1e6
		// Normalize negative zero so equal rounded coordinates share one cache key.
		if location.Latitude == 0 {
			location.Latitude = 0
		}
		if location.Longitude == 0 {
			location.Longitude = 0
		}
		named := namedLocation{Location: location, Name: name}
		if key == "cottage" {
			result.Cottage = named
		} else {
			result.Offshore = &named
		}
	}
	return result, nil
}
