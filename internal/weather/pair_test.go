package weather

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPairSlowAndFailedSourceIsolation(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	value := 3.0
	f := &Forecast{AnalysisTime: now.Add(-time.Hour), FetchedAt: now, Points: []Point{{Time: now.Add(time.Hour), WindSpeed: &value}}}
	slow := &testSource{value: f, started: make(chan struct{}), release: make(chan struct{})}
	fast := &testSource{value: f}
	p := Pair{Edited: NewService(slow, &testStore{}, func() time.Time { return now }), Harmonie: NewService(fast, &testStore{}, func() time.Time { return now }), Now: func() time.Time { return now }}
	p.Refresh(context.Background())
	<-slow.started
	deadline := time.After(time.Second)
	for p.Harmonie.Snapshot().Forecast == nil {
		select {
		case <-deadline:
			t.Fatal("fast source waited for slow source")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	p.Edited.Refresh(context.Background())
	close(slow.release)
	// Wait for the first fetch to publish without depending on scheduler timing.
	deadline = time.After(time.Second)
	for p.Edited.Snapshot().Attempt.Result == "pending" {
		select {
		case <-deadline:
			t.Fatal("slow source did not finish")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	slow.mu.Lock()
	calls := slow.calls
	slow.mu.Unlock()
	if calls != 1 {
		t.Fatalf("overlapping slow fetch: %d", calls)
	}
	// Existing source-level status and failure tests exercise boundaries and recovery.
	if p.Edited.Snapshot().Status(now) != "fresh" || !p.Edited.Snapshot().FetchError(now.Add(2*time.Hour)) {
		t.Fatal("source-specific status boundary")
	}
}

func TestPairFailedSourceDoesNotAffectOther(t *testing.T) {
	now := time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)
	value := 3.0
	f := &Forecast{AnalysisTime: now.Add(-time.Hour), FetchedAt: now, Points: []Point{{Time: now.Add(time.Hour), WindSpeed: &value}}}
	p := Pair{
		Edited:   NewService(&testSource{err: errors.New("unavailable")}, &testStore{}, func() time.Time { return now }),
		Harmonie: NewService(&testSource{value: f}, &testStore{}, func() time.Time { return now }),
		Now:      func() time.Time { return now },
	}
	p.Refresh(context.Background())
	deadline := time.After(time.Second)
	for p.Edited.Snapshot().Attempt.Result == "pending" || p.Harmonie.Snapshot().Attempt.Result == "pending" {
		select {
		case <-deadline:
			t.Fatal("sources did not finish")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if !p.Edited.Snapshot().FetchError(now) || p.Edited.Snapshot().Forecast != nil || p.Harmonie.Snapshot().Forecast == nil || p.Harmonie.Snapshot().FetchError(now) {
		t.Fatal("failure leaked between sources")
	}
}
