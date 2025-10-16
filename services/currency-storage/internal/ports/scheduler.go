package ports

import "context"

type Job interface {
	Name() string
	Run(ctx context.Context) error
}

type Scheduler interface {
	Start() error
	Stop() error
	AddJob(schedule string, job Job) error
}
