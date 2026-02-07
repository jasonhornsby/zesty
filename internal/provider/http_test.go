package provider

import (
	"context"
	"testing"
)

func TestHTTPFetcher_Fetch(t *testing.T) {
	fetcher := NewHTTPFetcher()
	html, err := fetcher.Fetch(context.Background(), "https://www.google.com")
	if err != nil {
		t.Fatalf("Failed to fetch: %v", err)
	}
	if len(html) == 0 {
		t.Fatal("No HTML returned")
	}
}

func TestHTTPFetcher_Close(t *testing.T) {
	fetcher := NewHTTPFetcher()
	err := fetcher.Close()
	if err != nil {
		t.Fatalf("Failed to close: %v", err)
	}
}
