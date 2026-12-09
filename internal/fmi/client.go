package fmi

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"weather-station/internal/waterlevel"
	"weather-station/internal/weather"
)

const maxResponseBytes = 2 << 20

type Client struct {
	BaseURL         string
	HTTP            *http.Client
	CottageLocation weather.Location
}

func NewClient(baseURL string) *Client {
	return &Client{BaseURL: baseURL, HTTP: &http.Client{Timeout: 30 * time.Second}, CottageLocation: weather.DefaultCottageLocation()}
}

func (c *Client) get(ctx context.Context, query string, now time.Time, forecast bool) ([]byte, error) {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("service", "WFS")
	q.Set("version", "2.0.0")
	q.Set("request", "GetFeature")
	q.Set("storedquery_id", query)
	q.Set("fmisid", "134254")
	q.Set("timezone", "UTC")
	start, end := now.Add(-time.Hour), now
	if forecast {
		start = now
		end = now.Add(48 * time.Hour)
		q.Set("timestep", "60")
		q.Del("parameters")
	} else {
		q.Set("timestep", "1")
		q.Set("parameters", "WLEVN2K_PT1S_INSTANT")
	}
	q.Set("starttime", start.UTC().Format(time.RFC3339))
	q.Set("endtime", end.UTC().Format(time.RFC3339))
	u.RawQuery = q.Encode()
	return c.fetch(ctx, u.String())
}

// CottageWeather fetches the raw, bounded forecast for the test cottage.
// Validation and interpretation of the response are separate from this query.
func (c *Client) CottageWeather(ctx context.Context, now time.Time) ([]byte, error) {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, err
	}
	start := now.UTC().Truncate(time.Hour)
	q := url.Values{}
	q.Set("service", "WFS")
	q.Set("version", "2.0.0")
	q.Set("request", "GetFeature")
	q.Set("storedquery_id", "fmi::forecast::harmonie::surface::point::multipointcoverage")
	q.Set("latlon", c.CottageLocation.Key())
	q.Set("parameters", "Temperature,WindSpeedMS,WindGust,WindDirection,WeatherSymbol3")
	q.Set("timestep", "60")
	q.Set("starttime", start.Format(time.RFC3339))
	q.Set("endtime", start.Add(48*time.Hour).Format(time.RFC3339))
	u.RawQuery = q.Encode()
	return c.fetch(ctx, u.String())
}

func (c *Client) CottageForecast(ctx context.Context, now time.Time) (*weather.Forecast, error) {
	data, err := c.CottageWeather(ctx, now)
	if err != nil {
		return nil, err
	}
	return parseCottageWeather(data, now, c.CottageLocation)
}

// CottageSourceForecast requests and validates one explicitly named forecast source.
func (c *Client) CottageSourceForecast(ctx context.Context, now time.Time, source string) (*weather.Forecast, error) {
	var query, parameters string
	switch source {
	case "edited":
		query = "fmi::forecast::edited::weather::scandinavia::point::multipointcoverage"
		parameters = "Temperature,WeatherSymbol3,WindSpeedMS,WindDirection,HourlyMaximumGust,Precipitation1h,FeelsLike"
	case "harmonie":
		query = "fmi::forecast::harmonie::surface::point::multipointcoverage"
		parameters = "WindSpeedMS,WindDirection,WindGust"
	default:
		return nil, fmt.Errorf("unknown cottage forecast source %q", source)
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, err
	}
	start := now.UTC().Truncate(time.Hour)
	q := url.Values{}
	q.Set("service", "WFS")
	q.Set("version", "2.0.0")
	q.Set("request", "GetFeature")
	q.Set("storedquery_id", query)
	q.Set("latlon", c.CottageLocation.Key())
	q.Set("parameters", parameters)
	q.Set("timestep", "60")
	q.Set("starttime", start.Format(time.RFC3339))
	q.Set("endtime", start.Add(48*time.Hour).Format(time.RFC3339))
	u.RawQuery = q.Encode()
	data, err := c.fetch(ctx, u.String())
	if err != nil {
		return nil, err
	}
	forecast, err := parseWeatherSource(data, now, c.CottageLocation, source)
	if err != nil && source == "edited" && strings.HasPrefix(err.Error(), "invalid FeelsLike metadata:") {
		log.Printf("Edited forecast rejected: %v", err)
	}
	return forecast, err
}

// CottageSource adapts one FMI dataset to the independent weather service.
type CottageSource struct {
	Client *Client
	Name   string
}

func (s CottageSource) CottageForecast(ctx context.Context, now time.Time) (*weather.Forecast, error) {
	return s.Client.CottageSourceForecast(ctx, now, s.Name)
}

func (c *Client) fetch(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("FMI HTTP status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxResponseBytes {
		return nil, fmt.Errorf("FMI response exceeds limit")
	}
	return data, nil
}

func (c *Client) Observation(ctx context.Context, now time.Time) (*waterlevel.Observation, error) {
	data, err := c.get(ctx, "fmi::observations::mareograph::instant::timevaluepair", now, false)
	if err != nil {
		return nil, err
	}
	return ParseObservation(data, now)
}

func (c *Client) Forecast(ctx context.Context, now time.Time) (*waterlevel.Forecast, error) {
	data, err := c.get(ctx, "fmi::forecast::sealevel::point::timevaluepair", now, true)
	if err != nil {
		return nil, err
	}
	return ParseForecast(data, now)
}
