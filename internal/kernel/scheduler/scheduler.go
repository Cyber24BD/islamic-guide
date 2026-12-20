// Package scheduler runs background jobs on a ticker. Jobs must be idempotent
// and panic-safe; tests inject a fake clock.
package scheduler

import (
	"context"
	"sync"
	"time"
)

// Job is one scheduled task.
type Job struct {
	Name     string
	Interval time.Duration
	Run      func(ctx context.Context) error
}

// Status describes a job's last execution.
type Status struct {
	Name      string    `json:"name"`
	IntervalS int64     `json:"intervalSeconds"`
	LastRun   time.Time `json:"lastRun"`
	LastError string    `json:"lastError"`
	RunCount  int64     `json:"runCount"`
}

// Clock abstracts time for tests.
type Clock interface {
	Now() time.Time
	NewTicker(d time.Duration) Ticker
}

// Ticker is the subset of *time.Ticker used by the scheduler.
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

// Scheduler runs registered jobs on a single goroutine.
type Scheduler struct {
	clock   Clock
	mu      sync.RWMutex
	jobs    []*jobState
	started bool
	cancel  context.CancelFunc
	done    chan struct{}
}

type jobState struct {
	job       Job
	lastRun   time.Time
	lastError string
	runCount  int64
}

// New creates a scheduler using the system clock.
func New() *Scheduler { return &Scheduler{clock: realClock{}} }

// NewWithClock creates a scheduler with a custom clock (tests).
func NewWithClock(c Clock) *Scheduler {
	if c == nil {
		c = realClock{}
	}
	return &Scheduler{clock: c}
}

// Add registers a job. Must be called before Start.
func (s *Scheduler) Add(j Job) {
	if j.Interval <= 0 {
		j.Interval = time.Minute
	}
	s.mu.Lock()
	s.jobs = append(s.jobs, &jobState{job: j})
	s.mu.Unlock()
}

// Start begins the tick loop.
func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.done = make(chan struct{})
	s.started = true
	s.mu.Unlock()
	go s.loop(ctx)
}

// Running reports whether the scheduler loop is active.
func (s *Scheduler) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.started
}

// Stop cancels the loop and waits for it to exit.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.started {
		s.mu.Unlock()
		return
	}
	cancel, done := s.cancel, s.done
	s.started = false
	s.mu.Unlock()
	cancel()
	<-done
}

func (s *Scheduler) loop(ctx context.Context) {
	defer close(s.done)
	// One-second resolution keeps the tick loop cheap and deterministic.
	ticker := s.clock.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C():
			s.tick(ctx, now)
		}
	}
}

func (s *Scheduler) tick(ctx context.Context, now time.Time) {
	s.mu.RLock()
	states := append([]*jobState(nil), s.jobs...)
	s.mu.RUnlock()
	for _, st := range states {
		if ctx.Err() != nil {
			return
		}
		if !st.lastRun.IsZero() && now.Sub(st.lastRun) < st.job.Interval {
			continue
		}
		s.runOnce(ctx, st, now)
	}
}

func (s *Scheduler) runOnce(ctx context.Context, st *jobState, now time.Time) {
	defer func() {
		if rec := recover(); rec != nil {
			s.mu.Lock()
			st.lastError = "panic in job"
			st.runCount++
			st.lastRun = now
			s.mu.Unlock()
		}
	}()
	err := st.job.Run(ctx)
	s.mu.Lock()
	st.lastRun = now
	st.runCount++
	if err != nil {
		st.lastError = err.Error()
	} else {
		st.lastError = ""
	}
	s.mu.Unlock()
}

// RunNow executes a job immediately by name (used by tests and the "run backup now" action).
func (s *Scheduler) RunNow(ctx context.Context, name string) error {
	s.mu.RLock()
	var target *jobState
	for _, st := range s.jobs {
		if st.job.Name == name {
			target = st
			break
		}
	}
	s.mu.RUnlock()
	if target == nil {
		return ErrJobNotFound
	}
	err := target.job.Run(ctx)
	s.mu.Lock()
	target.lastRun = s.clock.Now()
	target.runCount++
	if err != nil {
		target.lastError = err.Error()
	} else {
		target.lastError = ""
	}
	s.mu.Unlock()
	return err
}

// ErrJobNotFound is returned when RunNow is called for an unknown job.
var ErrJobNotFound = errNotFound{}

type errNotFound struct{}

func (errNotFound) Error() string { return "job not found" }

// Statuses returns a snapshot of job statuses.
func (s *Scheduler) Statuses() []Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Status, 0, len(s.jobs))
	for _, st := range s.jobs {
		out = append(out, Status{
			Name:      st.job.Name,
			IntervalS: int64(st.job.Interval / time.Second),
			LastRun:   st.lastRun,
			LastError: st.lastError,
			RunCount:  st.runCount,
		})
	}
	return out
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) NewTicker(d time.Duration) Ticker { return &realTicker{t: time.NewTicker(d)} }

type realTicker struct{ t *time.Ticker }

func (r *realTicker) C() <-chan time.Time { return r.t.C }
func (r *realTicker) Stop()               { r.t.Stop() }
