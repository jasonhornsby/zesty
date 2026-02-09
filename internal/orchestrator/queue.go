package orchestrator

import (
	"context"
)

type Queue interface {
	Push(ctx context.Context, job *Job) error
	Pop(ctx context.Context) (*Job, error)
	Len() int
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
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (mq *MemoryQueue) Pop(ctx context.Context) (*Job, error) {
	select {
	case job := <-mq.ch:
		return &job, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (mq *MemoryQueue) Len() int {
	return len(mq.ch)
}

func (mq *MemoryQueue) Close(ctx context.Context) error {
	close(mq.ch)
	return nil
}
