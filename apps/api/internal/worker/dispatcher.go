package worker

import (
	"context"
	"sync"
)

// EmailDispatcher defines the interface for asynchronous email tasks.
type EmailDispatcher interface {
	DispatchWelcomeEmail(ctx context.Context, email, name string) error
	DispatchPasswordResetEmail(ctx context.Context, email, resetToken string) error
	Close()
}

// EmailJob represents an asynchronous email delivery task.
type EmailJob struct {
	JobType    string
	Email      string
	Name       string
	ResetToken string
}

type asyncEmailDispatcher struct {
	jobs    chan EmailJob
	wg      sync.WaitGroup
	handler func(job EmailJob)
}

// NewAsyncEmailDispatcher initializes a background job channel with a worker goroutine.
func NewAsyncEmailDispatcher(bufferSize int, handler func(job EmailJob)) EmailDispatcher {
	if bufferSize <= 0 {
		bufferSize = 100
	}
	d := &asyncEmailDispatcher{
		jobs:    make(chan EmailJob, bufferSize),
		handler: handler,
	}

	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		for job := range d.jobs {
			if d.handler != nil {
				d.handler(job)
			}
		}
	}()

	return d
}

// DispatchWelcomeEmail pushes a welcome email job to the asynchronous worker pool.
func (d *asyncEmailDispatcher) DispatchWelcomeEmail(ctx context.Context, email, name string) error {
	select {
	case d.jobs <- EmailJob{JobType: "welcome", Email: email, Name: name}:
	default:
		// Queue is full; drop or process in non-blocking manner to preserve API availability
	}
	return nil
}

// DispatchPasswordResetEmail pushes a password reset email job to the worker pool.
func (d *asyncEmailDispatcher) DispatchPasswordResetEmail(ctx context.Context, email, resetToken string) error {
	select {
	case d.jobs <- EmailJob{JobType: "password_reset", Email: email, ResetToken: resetToken}:
	default:
	}
	return nil
}

// Close gracefully closes the job queue and waits for in-flight tasks to terminate.
func (d *asyncEmailDispatcher) Close() {
	close(d.jobs)
	d.wg.Wait()
}

// NoopEmailDispatcher is a mock-ready implementation for testing.
type NoopEmailDispatcher struct{}

func NewNoopEmailDispatcher() EmailDispatcher {
	return &NoopEmailDispatcher{}
}

func (d *NoopEmailDispatcher) DispatchWelcomeEmail(ctx context.Context, email, name string) error {
	return nil
}

func (d *NoopEmailDispatcher) DispatchPasswordResetEmail(ctx context.Context, email, resetToken string) error {
	return nil
}

func (d *NoopEmailDispatcher) Close() {
	_ = d
}
