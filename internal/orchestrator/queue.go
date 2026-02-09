package orchestrator

import (
	"context"
	"log/slog"
)

type Queue interface {
	Push(ctx context.Context, job *Job) error
	Pop(ctx context.Context) (*Job, error)
	Close(ctx context.Context) error
}

type MemoryQueue struct {
	ch chan Job
}

func NewMemoryQueue(buffer int) *MemoryQueue {
	return &MemoryQueue{
		ch: make(chan Job, buffer),
	}
}

func (mq *MemoryQueue) Push(ctx context.Context, job *Job) error {
	select {
	case mq.ch <- *job:
		slog.Info("Pushed job to queue", "cap", cap(mq.ch), "len", len(mq.ch))
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (mq *MemoryQueue) Pop(ctx context.Context) (*Job, error) {
	select {
	case job := <-mq.ch:
		slog.Info("Popped job from queue", "cap", cap(mq.ch), "len", len(mq.ch))
		return &job, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (mq *MemoryQueue) Close(ctx context.Context) error {
	close(mq.ch)
	return nil
}
