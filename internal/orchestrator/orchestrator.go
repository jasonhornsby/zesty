package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
)

type Orchestrator struct {
	queue       Queue
	worker      *Worker
	resultQueue chan ScrapeResult
	visited     sync.Map
}

func NewOrchestrator(q Queue, w *Worker) *Orchestrator {
	return &Orchestrator{
		queue:       q,
		worker:      w,
		resultQueue: make(chan ScrapeResult, 100),
	}
}

func (o *Orchestrator) Start(ctx context.Context, numWorkers int) error {
	slog.Info("Starting orchestrator", "num_workers", numWorkers)
	for i := range numWorkers {
		go func(i int) {
			for {
				job, err := o.queue.Pop(ctx)
				if err != nil {
					return
				}
				slog.Info("Job received", "worker", i, "job", job.ID)
				result := o.worker.ProcessJob(job)
				o.resultQueue <- result
			}
		}(i)
	}

	go o.listen(ctx)
	return nil
}

func (o *Orchestrator) Enqueue(ctx context.Context, slug string, jType JobType, url string, depth int) error {
	job := NewJob(slug, jType, url, depth)

	// Deduplication happens before it hits the queue
	if _, loaded := o.visited.LoadOrStore(job.ID, true); loaded {
		return nil
	}

	slog.Info("Enqueuing job", "job", job.ID, "type", jType)
	return o.queue.Push(ctx, job)
}

func (o *Orchestrator) listen(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case res, ok := <-o.resultQueue:
			if !ok {
				return
			}

			if res.Error != "" {
				// TODO: Potential future logic: Increment retry count and re-push to queue
				fmt.Printf("Error processing %s (%s): %v\n", res.Type, res.JobID, res.Error)
				continue
			}

			slog.Info("Result received", "result", res.JobID, "type", res.Type)

			// Branching logic based on Job Type
			switch res.Type {
			case JobTypeIndex:
				o.handleIndexResult(ctx, res)
			case JobTypeScrape:
				o.handleScrapeResult(ctx, res)
			}
		}
	}
}

func (o *Orchestrator) handleIndexResult(ctx context.Context, res ScrapeResult) {
	if res.Index == nil {
		slog.Error("Index result received with no index", "result", res.JobID)
		return
	}

	slog.Info("Index result received", "result", res.JobID, "items", len(res.Index.Items), "next_url", res.Index.NextURL)
	// Queue the newly discovered Detail pages
	for _, url := range res.Index.Items {
		err := o.Enqueue(ctx, res.SiteSlug, JobTypeScrape, url, 0)
		if err != nil {
			fmt.Printf("Failed to enqueue detail job: %v\n", err)
		}
	}

	// Queue the "Next Page" of the index if it exists
	if res.Index.NextURL != "" {
		// Increment depth to allow for a "MaxDepth" safety cutoff later
		err := o.Enqueue(ctx, res.SiteSlug, JobTypeIndex, res.Index.NextURL, 1)
		if err != nil {
			fmt.Printf("Failed to enqueue next index page: %v\n", err)
		}
	}
}

func (o *Orchestrator) handleScrapeResult(ctx context.Context, res ScrapeResult) {
	if res.Scrape == nil || res.Scrape.Model == nil {
		slog.Error("Scrape result received with no model", "result", res.JobID)
		return
	}

	slog.Info("Scrape result received", "result", res.JobID)
}
