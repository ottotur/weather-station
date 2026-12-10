package fmi

import (
	"context"
	"net/url"
	"time"

	"weather-station/internal/offshore"
	"weather-station/internal/weather"
)

func ParseOffshore(data []byte, now time.Time, requested weather.Location) (*offshore.Forecast, error) {
	f, err := parseForecastCoverage(data, now, requested, "wam")
	if err != nil {
		return nil, err
	}
	result := &offshore.Forecast{
		Requested: f.requested, Returned: f.returned,
		AnalysisTime: f.analysisTime, ResultTime: f.resultTime, FetchedAt: f.fetchedAt,
	}
	for _, p := range f.points {
		result.Points = append(result.Points, offshore.Point{Time: p.time, Height: p.values["SigWaveHeight"], Direction: p.values["WaveDirection"]})
	}
	return result, nil
}

type OffshoreSource struct {
	Client   *Client
	Location weather.Location
}

func (s OffshoreSource) Forecast(ctx context.Context, now time.Time) (*offshore.Forecast, error) {
	u, err := url.Parse(s.Client.BaseURL)
	if err != nil {
		return nil, err
	}
	start := now.UTC().Truncate(time.Hour)
	q := url.Values{}
	q.Set("service", "WFS")
	q.Set("version", "2.0.0")
	q.Set("request", "GetFeature")
	q.Set("storedquery_id", "fmi::forecast::wam::point::multipointcoverage")
	q.Set("latlon", s.Location.Key())
	q.Set("parameters", "SigWaveHeight,WaveDirection")
	q.Set("timestep", "60")
	q.Set("starttime", start.Format(time.RFC3339))
	q.Set("endtime", start.Add(48*time.Hour).Format(time.RFC3339))
	u.RawQuery = q.Encode()
	data, err := s.Client.fetch(ctx, u.String())
	if err != nil {
		return nil, err
	}
	return ParseOffshore(data, now, s.Location)
}
