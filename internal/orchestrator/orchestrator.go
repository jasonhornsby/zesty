package orchestrator

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
	"zest/internal/storage"
)

type Orchestrator struct {
	queue         Queue
	worker        *Worker
	storage       storage.Storage
	resultQueue   chan ScrapeResult
	visited       sync.Map
	activeWorkers int32
	totalDone     int32
}

func NewOrchestrator(q Queue, w *Worker, s storage.Storage) *Orchestrator {
	return &Orchestrator{
		queue:         q,
		worker:        w,
		storage:       s,
		resultQueue:   make(chan ScrapeResult, 100),
		activeWorkers: 0,
		totalDone:     0,
	}
}

type Status struct {
	ActiveWorkers int32 `json:"active_workers"`
	TotalDone     int32 `json:"total_done"`
	QueueLen      int   `json:"queue_len"`
}

func (o *Orchestrator) Status() Status {
	return Status{
		ActiveWorkers: atomic.LoadInt32(&o.activeWorkers),
		TotalDone:     atomic.LoadInt32(&o.totalDone),
		QueueLen:      o.queue.Len(),
	}
}

func (o *Orchestrator) Start(ctx context.Context, numWorkers int) error {
	slog.Info("Starting orchestrator", "num_workers", numWorkers)

	go o.pulse(ctx)

	for i := range numWorkers {
		go func(i int) {
			for {
				job, err := o.queue.Pop(ctx)
				if err != nil {
					return
				}
				atomic.AddInt32(&o.activeWorkers, 1)
				slog.Info("Job received", "worker", i, "job", job.ID)
				result := o.worker.ProcessJob(job)
				o.resultQueue <- result
				atomic.AddInt32(&o.activeWorkers, -1)
				atomic.AddInt32(&o.totalDone, 1)
			}
		}(i)
	}

	go o.listen(ctx)
	return nil
}

// EnqueueResult holds the result of an enqueue operation.
type EnqueueResult struct {
	JobID    string
	Enqueued bool
}

// Enqueue adds a job to the queue. Returns the job ID, whether it was actually enqueued
// (false if skipped due to deduplication), and any error.
func (o *Orchestrator) Enqueue(ctx context.Context, slug string, schemaVersion string, jType JobType, url string, depth int) (EnqueueResult, error) {
	job := NewJob(slug, jType, url, schemaVersion, depth)
	result := EnqueueResult{JobID: job.ID}

	// Make sure we don't queue a page we already have in the DB
	item, err := o.storage.GetItemByID(ctx, job.ID)
	if err == nil && !item.Dirty {
		slog.Info("Page already in the DB and not dirty, skipping", "job", job.ID)
		return result, nil
	}

	// Not sure if I still need this. Since jobs are only written to the DB when the result is processed...
	if _, loaded := o.visited.LoadOrStore(job.ID, true); loaded {
		return result, nil
	}
	if err := o.queue.Push(ctx, job); err != nil {
		return result, err
	}
	result.Enqueued = true
	return result, nil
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
				slog.Error("Error processing result", "type", res.Type, "job_id", res.JobID, "error", res.Error)
				continue
			}

			slog.Debug("Result received", "result", res.JobID, "type", res.Type)

			switch res.Type {
			case JobTypeIndex:
				o.handleIndexResult(ctx, res)
			case JobTypeScrape:
				o.handleScrapeResult(ctx, res)
			}
		}
	}
}

func (o *Orchestrator) pulse(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	for {
		select {
		case <-ticker.C:
			active := atomic.LoadInt32(&o.activeWorkers)
			total := atomic.LoadInt32(&o.totalDone)
			slog.Info("Pulse", "active_workers", active, "total_done", total, "queue_len", o.queue.Len())
		case <-ctx.Done():
			ticker.Stop()
			return
		}
	}
}

func (o *Orchestrator) handleIndexResult(ctx context.Context, res ScrapeResult) {
	if res.Index == nil {
		slog.Error("Index result received with no index", "result", res.JobID)
		return
	}

	slog.Debug("Index result received", "result", res.JobID, "items", len(res.Index.Items), "next_url", res.Index.NextURL)

	cfg, ok := o.worker.configManager.GetConfig(res.SiteSlug)
	if !ok {
		slog.Error("Config not found for site", "site", res.SiteSlug)
		return
	}

	// Queue the newly discovered Detail pages
	for _, url := range res.Index.Items {
		_, err := o.Enqueue(ctx, res.SiteSlug, cfg.Version, JobTypeScrape, url, 0)
		if err != nil {
			slog.Error("Failed to enqueue detail job", "error", err)
		}
	}

	// Queue the "Next Page" of the index if it exists
	if res.Index.NextURL != "" {
		// Increment depth to allow for a "MaxDepth" safety cutoff later
		_, err := o.Enqueue(ctx, res.SiteSlug, cfg.Version, JobTypeIndex, res.Index.NextURL, 1)
		if err != nil {
			slog.Error("Failed to enqueue next index page", "error", err)
		}
	}
}

func (o *Orchestrator) handleScrapeResult(ctx context.Context, res ScrapeResult) {
	if res.Scrape == nil || res.Scrape.Model == nil {
		slog.Error("Scrape result received with no model", "result", res.JobID)
		return
	}

	slog.Debug("Scrape result received", "result", res.JobID)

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
