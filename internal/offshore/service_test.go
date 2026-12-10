package offshore

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeSource struct {
	f   *Forecast
	err error
	run func()
}

func (s *fakeSource) Forecast(context.Context, time.Time) (*Forecast, error) {
	if s.run != nil {
		s.run()
	}
	return s.f, s.err
}

type fakeStore struct {
	f   *Forecast
	err error
}

func (s *fakeStore) LoadOffshore() (*Forecast, error) { return s.f, nil }
func (s *fakeStore) SaveOffshore(f *Forecast) error {
	if s.err != nil {
		return s.err
	}
	s.f = clone(f)
	return nil
}

func ptr(v float64) *float64 { return &v }

func TestRefreshRetainsLastHeight(t *testing.T) {
	now := time.Date(2026, 12, 10, 19, 5, 0, 0, time.UTC)
	nowFn := func() time.Time { return now }
	point := now.Truncate(time.Hour)
	source := &fakeSource{f: &Forecast{Points: []Point{{Time: point, Height: ptr(1.53), Direction: ptr(159)}}}}
	store := &fakeStore{}
	s := NewService(source, store, nowFn)
	s.Refresh(context.Background())
	for name, next := range map[string]*Forecast{
		"directions only": {Points: []Point{{Time: point, Direction: ptr(180)}}},
		"empty":           {Points: []Point{{Time: point}}},
		"ended":           {Points: []Point{{Time: point.Add(-time.Hour), Height: ptr(2)}}},
	} {
		t.Run(name, func(t *testing.T) {
			source.f = next
			s.Refresh(context.Background())
			snap := s.Snapshot()
			if snap.Attempt.Result != "error" || *snap.Forecast.Points[0].Height != 1.53 || *snap.Forecast.Points[0].Direction != 159 {
				t.Fatalf("previous forecast not retained: %+v", snap)
			}
		})
	}
	cold := NewService(source, &fakeStore{}, nowFn)
	source.f = &Forecast{Points: []Point{{Time: point, Direction: ptr(0)}}}
	cold.Refresh(context.Background())
	if cold.Snapshot().Forecast != nil {
		t.Fatal("direction-only cold start published")
	}
	source.f = &Forecast{Points: []Point{{Time: point, Direction: ptr(180)}, {Time: point.Add(time.Hour), Height: ptr(2.1)}}}
	s.Refresh(context.Background())
	if s.Snapshot().Attempt.Result != "success" || *s.Snapshot().Forecast.Points[1].Height != 2.1 {
		t.Fatal("partial valid forecast rejected")
	}
	store.err = errors.New("disk full")
	source.f = &Forecast{Points: []Point{{Time: point, Height: ptr(3)}}}
	s.Refresh(context.Background())
	if *s.Snapshot().Forecast.Points[1].Height != 2.1 || *store.f.Points[1].Height != 2.1 {
		t.Fatal("cache failure replaced last good forecast")
	}
}

func TestFetchExpiresBeforeCompletion(t *testing.T) {
	now := time.Date(2026, 12, 10, 19, 59, 0, 0, time.UTC)
	source := &fakeSource{f: &Forecast{Points: []Point{{Time: now.Truncate(time.Hour), Height: ptr(1)}}}}
	source.run = func() { now = now.Add(2 * time.Minute) }
	s := NewService(source, &fakeStore{}, func() time.Time { return now })
	s.Refresh(context.Background())
	if s.Snapshot().Forecast != nil || s.Snapshot().Attempt.Result != "error" {
		t.Fatal("expired forecast accepted")
	}
}
