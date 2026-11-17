package weather

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"weather-station/internal/waterlevel"
)

type testSource struct {
	mu      sync.Mutex
	calls   int
	value   *Forecast
	err     error
	started chan struct{}
	release chan struct{}
}

func (s *testSource) CottageForecast(ctx context.Context, now time.Time) (*Forecast, error) {
	s.mu.Lock()
	s.calls++
	s.mu.Unlock()
	if s.started != nil {
		close(s.started)
		<-s.release
	}
	return s.value, s.err
}

type testStore struct {
	value *Forecast
	err   error
}

func (s *testStore) LoadCottageWeather() (*Forecast, error) { return s.value, nil }
func (s *testStore) SaveCottageWeather(f *Forecast) error {
	if s.err != nil {
		return s.err
	}
	s.value = clone(f)
	return nil
}

func TestRefreshPreservesForecast(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	old := &Forecast{AnalysisTime: now.Add(-time.Hour)}
	newer := &Forecast{AnalysisTime: now}
	source := &testSource{value: newer}
	store := &testStore{value: old}
	s := NewService(source, store, func() time.Time { return now })
	for _, tc := range []struct {
		name      string
		sourceErr error
		storeErr  error
		code      string
	}{
		{"source", errors.New("failed"), nil, "source_error"},
		{"before rename", nil, errors.New("disk"), "cache_error"},
		{"after rename", nil, waterlevel.ErrDurabilityUncertain, "cache_durability_uncertain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source.err, store.err = tc.sourceErr, tc.storeErr
			s.Refresh(context.Background())
			got := s.Snapshot()
			if !got.Forecast.AnalysisTime.Equal(old.AnalysisTime) || got.Attempt.ErrorCode == nil || *got.Attempt.ErrorCode != tc.code {
				t.Fatalf("old forecast not retained: %+v", got)
			}
		})
	}
	source.err, store.err = nil, nil
	s.Refresh(context.Background())
	if got := s.Snapshot(); !got.Forecast.AnalysisTime.Equal(now) || got.Attempt.Result != "success" {
		t.Fatalf("success not published: %+v", got)
	}
}

func TestNoOverlappingRefresh(t *testing.T) {
	source := &testSource{value: &Forecast{}, started: make(chan struct{}), release: make(chan struct{})}
	s := NewService(source, &testStore{}, time.Now)
	done := make(chan struct{})
	go func() { s.Refresh(context.Background()); close(done) }()
	<-source.started
	s.Refresh(context.Background())
	close(source.release)
	<-done
	if source.calls != 1 {
		t.Fatalf("calls = %d", source.calls)
	}
}

func TestScheduleImmediateAndHourly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticks := make(chan time.Time)
	calls := make(chan struct{}, 2)
	intervals := make(chan time.Duration, 2)
	done := make(chan struct{})
	go func() {
		defer close(done)
		schedule(ctx, time.Hour, func(context.Context) { calls <- struct{}{} }, func(d time.Duration) (<-chan time.Time, func()) {
			intervals <- d
			return ticks, func() {}
		})
	}()
	<-calls
	if d := <-intervals; d != time.Hour {
		t.Fatalf("interval %v", d)
	}
	select {
	case <-calls:
		t.Fatal("unexpected retry")
	default:
	}
	ticks <- time.Now()
	<-calls
	cancel()
	<-done
}

func TestStatusAndFetchErrorBoundaries(t *testing.T) {
	now := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	s := Snapshot{Started: now, Attempt: Attempt{Result: "pending"}}
	if s.Status(now) != "missing" || s.FetchError(now.Add(2*time.Hour-time.Nanosecond)) || !s.FetchError(now.Add(2*time.Hour)) {
		t.Fatal("empty startup boundaries")
	}
	s.Forecast = &Forecast{AnalysisTime: now.Add(-12 * time.Hour), FetchedAt: now}
	s.Attempt.Result = "success"
	if s.Status(now) != "fresh" || s.Status(now.Add(time.Nanosecond)) != "stale" {
		t.Fatal("model freshness boundary")
	}
	if s.FetchError(now.Add(2*time.Hour-time.Nanosecond)) || !s.FetchError(now.Add(2*time.Hour)) {
		t.Fatal("fetch error boundary")
	}
	s.Forecast.FetchedAt = now.Add(time.Hour)
	if s.Status(now.Add(time.Hour)) != "stale" || s.FetchError(now.Add(time.Hour)) {
		t.Fatal("refetch must not refresh old model")
	}
	s.Forecast.AnalysisTime = now.Add(time.Second)
	if s.Status(now) != "invalid" {
		t.Fatal("future model must not be fresh")
	}
	s.Attempt.Result = "error"
	if !s.FetchError(now) {
		t.Fatal("failure should be immediate")
	}
	s.Attempt.Result = "success"
	if s.FetchError(now) {
		t.Fatal("successful retry should recover")
	}
}
