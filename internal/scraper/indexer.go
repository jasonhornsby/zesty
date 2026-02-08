package scraper

import (
	"fmt"
	"strings"
	"zest/internal/schema"

	"github.com/PuerkitoBio/goquery"
)

type GenericIndexer struct {
	validator *schema.DataValidator
}

type IndexItem struct {
	Name string
	URL  string
}

type IndexResult struct {
	Items   []IndexItem
	NextUrl string
}

func NewGenericIndexer(dv *schema.DataValidator) *GenericIndexer {
	return &GenericIndexer{validator: dv}
}

func (gi *GenericIndexer) Index(html string, cfg SiteConfig) (IndexResult, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return IndexResult{}, fmt.Errorf("failed to load document: %w", err)
	}
	selection := doc.Selection
	if cfg.Indexing.EntrySelector != "" {
		selection = selection.Find(cfg.Indexing.EntrySelector)
	}

	items := []IndexItem{}

	// TODO: Add validation for the indexer

	doc.Find(cfg.Indexing.ContainerSelector).Each(func(i int, s *goquery.Selection) {
		name := s.Find(cfg.Indexing.NameSelector).Text()
		url := s.Find(cfg.Indexing.URLSelector).AttrOr("href", "")

		items = append(
			items,
			IndexItem{
				Name: schema.SanitizeString(name),
				URL:  schema.SanitizeUrl(url, cfg.BaseURL),
			})
	})

	nextUrl := doc.Find(cfg.Indexing.NextURLSelector)
	var nextUrlString string
	if nextUrl.Length() > 0 {
		nextUrlString = nextUrl.AttrOr("href", "NO_NEXT_URL")
	}

	return IndexResult{Items: items, NextUrl: nextUrlString}, nil
}
