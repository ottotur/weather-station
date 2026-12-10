package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"weather-station/internal/offshore"
	"weather-station/internal/weather"
)

type waveSource struct{ forecast *offshore.Forecast }

func (s *waveSource) Forecast(context.Context, time.Time) (*offshore.Forecast, error) {
	return s.forecast, nil
}

func TestOffshoreCachePointAndAtomicFailure(t *testing.T) {
	dir := t.TempDir()
	loc := weather.Location{Latitude: 60.414616, Longitude: 26.697395}
	at := time.Date(2026, 12, 10, 19, 0, 0, 0, time.UTC)
	h, d := 1.53, 159.0
	f := &offshore.Forecast{Requested: loc, Returned: loc, AnalysisTime: at.Add(-time.Hour), ResultTime: at.Add(-time.Minute), FetchedAt: at, Points: []offshore.Point{{Time: at, Height: &h, Direction: &d}}}
	s := OffshoreStore{Store: Store{Dir: dir}, Location: loc}
	if err := s.SaveOffshore(f); err != nil {
		t.Fatal(err)
	}
	other := s
	other.Location.Latitude += 0.000001
	if _, err := other.LoadOffshore(); err == nil {
		t.Fatal("different point cache accepted")
	}
	s.Store.beforeRename = func(string) error { return errors.New("injected failure") }
	newHeight := 2.1
	next := *f
	next.AnalysisTime = at.Add(-30 * time.Minute)
	next.ResultTime = at
	next.FetchedAt = at.Add(time.Minute)
	next.Points = append([]offshore.Point(nil), f.Points...)
	next.Points[0].Height = &newHeight
	source := &waveSource{forecast: &next}
	service := offshore.NewService(source, s, func() time.Time { return at })
	service.Refresh(context.Background())
	if snapshot := service.Snapshot(); snapshot.Attempt.Result != "error" || *snapshot.Forecast.Points[0].Height != 1.53 || *snapshot.Forecast.Points[0].Direction != 159 || snapshot.Forecast.AnalysisTime != f.AnalysisTime || snapshot.Forecast.ResultTime != f.ResultTime || snapshot.Forecast.FetchedAt != f.FetchedAt {
		t.Fatalf("memory replaced on failed save: %+v", snapshot)
	}
	got, err := s.LoadOffshore()
	if err != nil || *got.Points[0].Height != 1.53 || *got.Points[0].Direction != 159 || got.AnalysisTime != f.AnalysisTime || got.ResultTime != f.ResultTime || got.FetchedAt != f.FetchedAt {
		t.Fatalf("previous cache not retained: %+v %v", got, err)
	}
}
