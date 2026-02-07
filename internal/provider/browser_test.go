package provider

import (
	"context"
	"testing"
)

func TestBrowserFetcher_Fetch(t *testing.T) {
	fetcher, err := NewBrowserFetcher()
	if err != nil {
		t.Fatalf("Failed to create browser fetcher: %v", err)
	}
	defer fetcher.Close()
	html, err := fetcher.Fetch(context.Background(), "https://www.google.com")
	if err != nil {
		t.Fatalf("Failed to create browser fetcher: %v", err)
	}
	if len(html) == 0 {
		t.Fatal("No HTML returned")
	}
}

func TestBrowserFetcher_Close(t *testing.T) {
	fetcher, err := NewBrowserFetcher()
	if err != nil {
		t.Fatalf("Failed to create browser fetcher: %v", err)
	}
	err = fetcher.Close()
	if err != nil {
		t.Fatalf("Failed to close: %v", err)
	}
}
