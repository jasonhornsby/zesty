package orchestrator

type ScrapeResult struct {
	JobID    string  `json:"job_id"`
	URL      string  `json:"url"`
	SiteSlug string  `json:"site_slug"`
	Type     JobType `json:"type"`

	Index  *IndexData  `json:"index"`
	Scrape *ScrapeData `json:"scrape"`
	Error  string      `json:"error"`
}

type IndexData struct {
	Items   []string `json:"items"`
	NextURL string   `json:"next_url"`
}

type ScrapeData struct {
	Model any `json:"model"`
}
