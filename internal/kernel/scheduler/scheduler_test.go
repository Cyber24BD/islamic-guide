package scheduler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	tickers []*fakeTicker
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) NewTicker(d time.Duration) Ticker {
	t := &fakeTicker{ch: make(chan time.Time, 8), step: d}
	f.mu.Lock()
	f.tickers = append(f.tickers, t)
	f.mu.Unlock()
	return t
}

func (f *fakeClock) advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	now := f.now
	ts := append([]*fakeTicker(nil), f.tickers...)
	f.mu.Unlock()
	for _, t := range ts {
		select {
		case t.ch <- now:
		default:
		}
	}
}

type fakeTicker struct {
	ch   chan time.Time
	step time.Duration
}

func (f *fakeTicker) C() <-chan time.Time { return f.ch }
func (f *fakeTicker) Stop()               {}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not reached")
}

func TestSchedulerRunsJobsOnInterval(t *testing.T) {
	clk := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	s := NewWithClock(clk)
	var mu sync.Mutex
	runs := 0
	s.Add(Job{Name: "tick", Interval: 2 * time.Second, Run: func(context.Context) error {
		mu.Lock()
		runs++
		mu.Unlock()
		return nil
	}})
	ctx := context.Background()
	s.Start(ctx)
	waitFor(t, func() bool { return len(clk.tickers) == 1 })
	clk.advance(time.Second)
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return runs == 1 })
	clk.advance(time.Second) // only 1s since last run -> skipped
	time.Sleep(20 * time.Millisecond)
	clk.advance(time.Second)
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return runs == 2 })
	s.Stop()
	st := s.Statuses()
	if len(st) != 1 || st[0].RunCount != 2 || st[0].LastError != "" {
		t.Fatalf("unexpected status %+v", st)
	}
}

func TestSchedulerRecoversPanicAndRecordsError(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	s := NewWithClock(clk)
	s.Add(Job{Name: "panic", Interval: time.Second, Run: func(context.Context) error { panic("boom") }})
	s.Add(Job{Name: "err", Interval: time.Second, Run: func(context.Context) error { return errors.New("nope") }})
	ctx, cancel := context.WithCancel(context.Background())
	s.Start(ctx)
	waitFor(t, func() bool { return len(clk.tickers) == 1 })
	clk.advance(time.Second)
	waitFor(t, func() bool {
		for _, st := range s.Statuses() {
			if st.RunCount == 0 {
				return false
			}
		}
		return true
	})
	cancel()
	s.Stop()
	for _, st := range s.Statuses() {
		if st.LastError == "" || st.RunCount != 1 {
			t.Fatalf("unexpected status %+v", st)
		}
	}
	if err := s.RunNow(context.Background(), "missing"); !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}
