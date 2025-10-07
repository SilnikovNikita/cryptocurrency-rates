package scheduler

import (
	"context"
	"sync"
	"time"
)

type Scheduler struct {
	period  time.Duration
	job     func(ctx context.Context) error
	stop    chan bool
	mu      *sync.Mutex
	running bool
}

func NewScheduler(period time.Duration, job func(ctx context.Context) error) *Scheduler {
	return &Scheduler{
		period:  period,
		job:     job,
		stop:    make(chan bool),
		mu:      &sync.Mutex{},
		running: false,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return
	}
	s.running = true
	go s.run(ctx)
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}
	s.running = false
	s.stop <- true
}

func (s *Scheduler) SetPeriod(period time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.period = period
}

func (s *Scheduler) run(ctx context.Context) {
	ticker := time.NewTicker(s.period)
	defer ticker.Stop()
	s.job(ctx)
	for {
		select {
		case <-ticker.C:
			go s.job(ctx)
			s.mu.Lock()
			currentPeriod := s.period
			s.mu.Unlock()

			ticker.Reset(currentPeriod)
		case <-ctx.Done():
			return
		case <-s.stop:
			return
		}
	}
}
