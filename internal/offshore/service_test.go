package offshore

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"weather-station/internal/scheduler"
)

type fakeSource struct {
	f   *Forecast
	err error
	run func()
}

type scheduledSource struct {
	calls   atomic.Int32
	entered chan struct{}
	release chan struct{}
	f       *Forecast
}

func (s *scheduledSource) Forecast(context.Context, time.Time) (*Forecast, error) {
	s.calls.Add(1)
	s.entered <- struct{}{}
	<-s.release
	return s.f, nil
}

func TestScheduleSkipsOverlappingFetch(t *testing.T) {
	now := time.Date(2026, 12, 10, 19, 5, 0, 0, time.UTC)
	source := &scheduledSource{entered: make(chan struct{}, 10), release: make(chan struct{}, 10), f: &Forecast{Points: []Point{{Time: now.Truncate(time.Hour), Height: ptr(1.53)}}}}
	s := NewService(source, &fakeStore{}, func() time.Time { return now })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticks := make(chan time.Time)
	go scheduler.Run(ctx, time.Hour, s.Refresh, func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} })
	<-source.entered
	ticks <- now.Add(time.Hour)
	// A second tick must be consumed while the first fetch is still blocked.
	ticks <- now.Add(2 * time.Hour)
	select {
	case <-source.entered:
		t.Fatal("overlapping fetch")
	case <-time.After(25 * time.Millisecond):
	}
	source.release <- struct{}{}
	deadline := time.After(time.Second)
	for s.Snapshot().Attempt.Result != "success" {
		select {
		case <-deadline:
			t.Fatal("first fetch did not finish")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	ticks <- now.Add(3 * time.Hour)
	select {
	case <-source.entered:
	case <-time.After(time.Second):
		t.Fatal("next free tick did not start")
	}
	source.release <- struct{}{}
	if source.calls.Load() != 2 {
		t.Fatalf("fetch count: %d", source.calls.Load())
	}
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
	if restarted := NewService(source, store, nowFn).Snapshot(); *restarted.Forecast.Points[1].Height != 2.1 {
		t.Fatal("cache failure changed forecast on restart")
	}
}

func TestFetchExpiresBeforeCompletion(t *testing.T) {
	now := time.Date(2026, 12, 10, 19, 59, 0, 0, time.UTC)
	previous := &Forecast{Points: []Point{{Time: now.Truncate(time.Hour), Height: ptr(1.53), Direction: ptr(159)}}}
	source := &fakeSource{f: &Forecast{Points: []Point{{Time: now.Truncate(time.Hour), Height: ptr(1)}}}}
	source.run = func() { now = now.Add(2 * time.Minute) }
	s := NewService(source, &fakeStore{f: previous}, func() time.Time { return now })
	s.Refresh(context.Background())
	snapshot := s.Snapshot()
	if snapshot.Attempt.Result != "error" || snapshot.Forecast == nil || *snapshot.Forecast.Points[0].Height != 1.53 || *snapshot.Forecast.Points[0].Direction != 159 {
		t.Fatal("expired fetch replaced previous forecast")
	}
}
