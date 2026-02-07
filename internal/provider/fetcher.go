package provider

import "context"

type Fetcher interface {
	Fetch(ctx context.Context, url string) (string, error)
	Close() error
}
