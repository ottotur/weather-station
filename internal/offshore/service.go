package offshore

import (
	"context"
	"errors"
	"sync"
	"time"

	"weather-station/internal/persistence"
	"weather-station/internal/weather"
)

type Source interface {
	Forecast(context.Context, time.Time) (*Forecast, error)
}

type Store interface {
	LoadOffshore() (*Forecast, error)
	SaveOffshore(*Forecast) error
}

type Snapshot struct {
	Forecast *Forecast
	Attempt  weather.Attempt
}

type Service struct {
	mu       sync.RWMutex
	active   sync.Mutex
	source   Source
	store    Store
	now      func() time.Time
	snapshot Snapshot
}

func NewService(source Source, store Store, now func() time.Time) *Service {
	s := &Service{source: source, store: store, now: now, snapshot: Snapshot{Attempt: weather.Attempt{Result: "pending"}}}
	if f, err := store.LoadOffshore(); err == nil {
		s.snapshot.Forecast = f
	}
	return s
}

func clone(f *Forecast) *Forecast {
	if f == nil {
		return nil
	}
	c := *f
	c.Points = append([]Point(nil), f.Points...)
	for i := range c.Points {
		if c.Points[i].Height != nil {
			v := *c.Points[i].Height
			c.Points[i].Height = &v
		}
		if c.Points[i].Direction != nil {
			v := *c.Points[i].Direction
			c.Points[i].Direction = &v
		}
	}
	return &c
}

func (s *Service) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := s.snapshot
	result.Forecast = clone(result.Forecast)
	return result
}

func (s *Service) Refresh(ctx context.Context) {
	if !s.active.TryLock() {
		return
	}
	defer s.active.Unlock()
	now := s.now().UTC()
	f, err := s.source.Forecast(ctx, now)
	if err == nil && !HasHeight(f, s.now().UTC()) {
		err = errors.New("no displayable wave heights")
	}
	code := ""
	if err != nil {
		code = "source_error"
	} else if err = s.store.SaveOffshore(f); errors.Is(err, persistence.ErrDurabilityUncertain) {
		code = "cache_durability_uncertain"
	} else if err != nil {
		code = "cache_error"
	}
	attempt := weather.Attempt{At: &now, Result: "success"}
	if code != "" {
		attempt.Result, attempt.ErrorCode = "error", &code
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot.Attempt = attempt
	if code == "" {
		s.snapshot.Forecast = clone(f)
	}
}

func (s *Service) Run(ctx context.Context) {
	go s.schedule(ctx, func() (<-chan time.Time, func()) {
		ticker := time.NewTicker(time.Hour)
		return ticker.C, ticker.Stop
	})
}

func (s *Service) schedule(ctx context.Context, ticker func() (<-chan time.Time, func())) {
	ticks, stop := ticker()
	defer stop()
	active := make(chan struct{}, 1)
	start := func() {
		select {
		case active <- struct{}{}:
			go func() {
				defer func() { <-active }()
				s.Refresh(ctx)
			}()
		default:
			// A scheduled fetch is still running; do not queue another.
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
