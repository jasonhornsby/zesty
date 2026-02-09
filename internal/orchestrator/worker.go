package orchestrator

import (
	"context"
	"fmt"
	"zest/internal/scraper"
)

type Worker struct {
	configManager *scraper.ConfigManager
	engine        *scraper.GenericEngine
	indexer       *scraper.GenericIndexer
}

func NewWorker(cm *scraper.ConfigManager, engine *scraper.GenericEngine, indexer *scraper.GenericIndexer) *Worker {
	return &Worker{
		configManager: cm,
		engine:        engine,
		indexer:       indexer,
	}
}

func (w *Worker) ProcessJob(job *Job) ScrapeResult {
	res := ScrapeResult{
		JobID:    job.ID,
		URL:      job.URL,
		SiteSlug: job.SiteSlug,
		Type:     job.Type,
	}

	// Get config for the site
	config, ok := w.configManager.GetConfig(job.SiteSlug)
	if !ok {
		res.Error = fmt.Sprintf("config not found for site %s", job.SiteSlug)
		return res
	}

	fetcher, err := w.configManager.GetFetcher(config.Fetcher)
	if err != nil {
		res.Error = fmt.Sprintf("fetcher not found for site %s", job.SiteSlug)
		return res
	}

	html, err := fetcher.Fetch(context.Background(), job.URL)
	if err != nil {
		res.Error = fmt.Sprintf("failed to fetch %s: %v", job.URL, err)
		return res
	}

	switch job.Type {
	case JobTypeIndex:
		indexData, err := w.indexer.Index(html, config)
		if err != nil {
			res.Error = fmt.Sprintf("failed to index %s: %v", job.URL, err)
			return res
		}
		items := make([]string, len(indexData.Items))
		for i, item := range indexData.Items {
			items[i] = item.URL
		}
		res.Index = &IndexData{
			Items:   items,
			NextURL: indexData.NextUrl,
		}
	case JobTypeScrape:
		scrapeData, err := w.engine.Parse(html, config)
		if err != nil {
			res.Error = fmt.Sprintf("failed to scrape %s: %v", job.URL, err)
			return res
		}
		res.Scrape = &ScrapeData{
			Model: scrapeData,
		}
	default:
		res.Error = fmt.Sprintf("invalid job type: %s", job.Type)
		return res
	}

	return res
}
