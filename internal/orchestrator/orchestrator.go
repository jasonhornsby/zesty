package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"zest/internal/storage"
)

type Orchestrator struct {
	queue       Queue
	worker      *Worker
	storage     storage.Storage
	resultQueue chan ScrapeResult
	visited     sync.Map
}

func NewOrchestrator(q Queue, w *Worker, s storage.Storage) *Orchestrator {
	return &Orchestrator{
		queue:       q,
		worker:      w,
		storage:     s,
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

func (o *Orchestrator) Enqueue(ctx context.Context, slug string, schemaVersion string, jType JobType, url string, depth int) error {
	job := NewJob(slug, jType, url, schemaVersion, depth)

	// Make sure we don't queue a page we already have in the DB
	item, err := o.storage.GetItemByID(ctx, job.ID)
	if err == nil && !item.Dirty {
		slog.Info("Page already in the DB and not dirty, skipping", "job", job.ID)
		return nil
	}

	// Not sure if I still need this. Since jobs are only written to the DB when the result is processed...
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

	cfg, ok := o.worker.configManager.GetConfig(res.SiteSlug)
	if !ok {
		slog.Error("Config not found for site", "site", res.SiteSlug)
		return
	}

	// Queue the newly discovered Detail pages
	for _, url := range res.Index.Items {
		err := o.Enqueue(ctx, res.SiteSlug, cfg.Version, JobTypeScrape, url, 0)
		if err != nil {
			fmt.Printf("Failed to enqueue detail job: %v\n", err)
		}
	}

	// Queue the "Next Page" of the index if it exists
	if res.Index.NextURL != "" {
		// Increment depth to allow for a "MaxDepth" safety cutoff later
		err := o.Enqueue(ctx, res.SiteSlug, cfg.Version, JobTypeIndex, res.Index.NextURL, 1)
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

	cfg, ok := o.worker.configManager.GetConfig(res.SiteSlug)
	if !ok {
		slog.Error("Config not found for site", "site", res.SiteSlug)
		return
	}

	// Save the result to the storage
	err := o.storage.Save(ctx, storage.Item{
		ID:            res.JobID,
		SchemaName:    cfg.TargetModel,
		SchemaVersion: cfg.Version,
		SiteSlug:      res.SiteSlug,
		URL:           res.URL,
		ScrapedAt:     time.Now(),
		Dirty:         false,
		Data:          res.Scrape.Model,
	})
	if err != nil {
		slog.Error("Failed to save result to storage", "error", err)
	}
}
