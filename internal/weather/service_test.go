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
