package cron

import (
	"context"
	"cryptocurrency_rates/pkg/logger"
	"cryptocurrency_rates/services/currency-storage/internal/ports"
	"fmt"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron *cron.Cron
	jobs map[string]cron.EntryID
	log  *logger.Logger
}

func NewSchedule(log *logger.Logger) *Scheduler {
	return &Scheduler{
		cron: cron.New(cron.WithSeconds()),
		jobs: make(map[string]cron.EntryID),
		log:  log,
	}
}

func (s *Scheduler) Start() {
	s.cron.Start()
}

func (s *Scheduler) Stop() {
	if s.cron != nil {
		s.cron.Stop()
	}
}

func (s *Scheduler) AddJob(shedule string, job ports.Job) error {
	const methodName = "scheduler.AddJob"
	wrapper := func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		if err := job.Run(ctx); err != nil {
			s.log.Error("Job %s failed^ %v", job.Name(), err)
		}
	}
	id, err := s.cron.AddFunc(shedule, wrapper)
	if err != nil {
		return fmt.Errorf("could not add cron job: %v", err, methodName)
	}
	s.jobs[shedule] = id

	return nil
}
