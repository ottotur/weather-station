package weather

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"

	"weather-station/internal/persistence"
)

type Source interface {
	CottageForecast(context.Context, time.Time) (*Forecast, error)
}

type Persistence interface {
	LoadCottageWeather() (*Forecast, error)
	SaveCottageWeather(*Forecast) error
}

type Attempt struct {
	At        *time.Time `json:"lastAttemptAt"`
	Result    string     `json:"result"`
	ErrorCode *string    `json:"errorCode"`
}

type Snapshot struct {
	Forecast *Forecast
	Attempt  Attempt
	Started  time.Time
}

// Status evaluates source age independently from the most recent fetch.
func (s Snapshot) Status(now time.Time) string {
	if s.Forecast == nil {
		return "missing"
	}
	if s.Forecast.AnalysisTime.After(now) {
		return "invalid"
	}
	if now.Sub(s.Forecast.AnalysisTime) > 12*time.Hour {
		return "stale"
	}
	return "fresh"
}

// FetchError distinguishes source availability from model freshness.
func (s Snapshot) FetchError(now time.Time) bool {
	if s.Attempt.Result == "error" {
		return true
	}
	return !now.Before(s.FetchErrorAt())
}

// FetchErrorAt is the deadline after the last success or process start.
func (s Snapshot) FetchErrorAt() time.Time {
	reference := s.Started
	if s.Forecast != nil {
		reference = s.Forecast.FetchedAt
	}
	return reference.Add(2 * time.Hour)
}

type Service struct {
	mu        sync.RWMutex
	refreshMu sync.Mutex
	source    Source
	store     Persistence
	now       func() time.Time
	state     Snapshot
}

func NewService(source Source, store Persistence, now func() time.Time) *Service {
	s := &Service{source: source, store: store, now: now, state: Snapshot{Attempt: Attempt{Result: "pending"}, Started: now().UTC()}}
	if forecast, err := store.LoadCottageWeather(); err == nil {
		s.state.Forecast = forecast
	}
	return s
}

func copyValue(v *float64) *float64 {
	if v == nil {
		return nil
	}
	value := *v
	return &value
}

func clone(f *Forecast) *Forecast {
	if f == nil {
		return nil
	}
	result := *f
	result.Points = append([]Point(nil), f.Points...)
	for i := range result.Points {
		p := &result.Points[i]
		p.Temperature = copyValue(p.Temperature)
		p.FeelsLike = copyValue(p.FeelsLike)
		p.WindSpeed = copyValue(p.WindSpeed)
		p.WindGust = copyValue(p.WindGust)
		p.WindDirection = copyValue(p.WindDirection)
		p.Precipitation = copyValue(p.Precipitation)
		if p.WeatherSymbol != nil {
			symbol := *p.WeatherSymbol
			p.WeatherSymbol = &symbol
		}
	}
	return &result
}

func (s *Service) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := s.state
	result.Forecast = clone(result.Forecast)
	if result.Attempt.At != nil {
		at := *result.Attempt.At
		result.Attempt.At = &at
	}
	if result.Attempt.ErrorCode != nil {
		code := *result.Attempt.ErrorCode
		result.Attempt.ErrorCode = &code
	}
	return result
}

func (s *Service) Refresh(ctx context.Context) {
	s.refreshAt(ctx, s.now().UTC())
}

func (s *Service) refreshAt(ctx context.Context, now time.Time) {
	if !s.refreshMu.TryLock() {
		return
	}
	defer s.refreshMu.Unlock()
	forecast, sourceErr := s.source.CottageForecast(ctx, now)
	if sourceErr == nil && !hasFutureValues(forecast, s.now().UTC()) {
		sourceErr = errors.New("forecast has no current or future values")
	}
	var cacheErr error
	if sourceErr == nil {
		cacheErr = s.store.SaveCottageWeather(forecast)
	}
	attempt := Attempt{At: &now, Result: "success"}
	var code string
	switch {
	case sourceErr != nil:
		code = "source_error"
	case errors.Is(cacheErr, persistence.ErrDurabilityUncertain):
		code = "cache_durability_uncertain"
	case cacheErr != nil:
		code = "cache_error"
	}
	if code != "" {
		attempt.Result = "error"
		attempt.ErrorCode = &code
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Attempt = attempt
	if code == "" {
		s.state.Forecast = clone(forecast)
	}
}

// Pair runs the two independent source services from the same hourly clock.
type Pair struct {
	Edited   *Service
	Harmonie *Service
	Now      func() time.Time
}

func (p Pair) Refresh(ctx context.Context) {
	now := p.Now().UTC()
	go p.Edited.refreshAt(ctx, now)
	go p.Harmonie.refreshAt(ctx, now)
}

func (p Pair) Run(ctx context.Context) {
	go schedule(ctx, time.Hour, p.Refresh, func(d time.Duration) (<-chan time.Time, func()) {
		ticker := time.NewTicker(d)
		return ticker.C, ticker.Stop
	})
}

func hasFutureValues(f *Forecast, now time.Time) bool {
	if f == nil {
		return false
	}
	for _, point := range f.Points {
		if point.Time.Before(now) || point.Time.After(now.Add(48*time.Hour)) {
			continue
		}
		for _, value := range []*float64{point.Temperature, point.WindSpeed, point.WindGust, point.WindDirection} {
			if value != nil && !math.IsNaN(*value) && !math.IsInf(*value, 0) {
				return true
			}
		}
	}
	return false
}

func (s *Service) Run(ctx context.Context) {
	go schedule(ctx, time.Hour, s.Refresh, func(d time.Duration) (<-chan time.Time, func()) {
		ticker := time.NewTicker(d)
		return ticker.C, ticker.Stop
	})
}

func schedule(ctx context.Context, interval time.Duration, refresh func(context.Context), newTicker func(time.Duration) (<-chan time.Time, func())) {
	ticks, stop := newTicker(interval)
	defer stop()
	active := make(chan struct{}, 1)
	start := func() {
		select {
		case active <- struct{}{}:
			go func() {
				defer func() { <-active }()
				refresh(ctx)
			}()
		default:
			// Skip ticks while a fetch is running instead of queuing a retry.
		}
	}
	start()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			start()
		}
	}
}
