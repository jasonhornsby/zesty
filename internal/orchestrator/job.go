package orchestrator

import (
	"crypto/sha256"
	"fmt"
	"time"
)

type JobType string

const (
	JobTypeIndex  JobType = "index"
	JobTypeScrape JobType = "scrape"
)

type Job struct {
	ID       string  `json:"id"`
	SiteSlug string  `json:"site_slug"`
	Type     JobType `json:"type"`
	URL      string  `json:"url"`

	// Metadata
	Depth      int       `json:"depth"`
	Retries    int       `json:"retries"`
	MaxRetries int       `json:"max_retries"`
	CreatedAt  time.Time `json:"created_at"`

	// Maybe an optional payload
}

func NewJob(slug string, jobType JobType, rawUrl string, schemaVersion string, depth int) *Job {
	return &Job{
		ID:         generateID(slug, rawUrl, schemaVersion),
		SiteSlug:   slug,
		Type:       jobType,
		URL:        rawUrl,
		Depth:      depth,
		Retries:    0,
		MaxRetries: 3,
		CreatedAt:  time.Now(),
	}
}

func generateID(slug, url, schemaVersion string) string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s", slug, url, schemaVersion)))
	return fmt.Sprintf("%x", hash)[:16]
}

func (j *Job) ShouldRetry() bool {
	return j.Retries < j.MaxRetries
}
