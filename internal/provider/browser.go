package provider

import (
	"context"
	"fmt"

	"github.com/playwright-community/playwright-go"
)

type BrowserFetcher struct {
	pw      *playwright.Playwright
	browser playwright.Browser
}

func NewBrowserFetcher() (*BrowserFetcher, error) {
	err := playwright.Install()
	if err != nil {
		return nil, fmt.Errorf("failed to install playwright: %w", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run playwright: %w", err)
	}

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to launch browser: %w", err)
	}

	return &BrowserFetcher{
		pw:      pw,
		browser: browser,
	}, nil
}

func (bf *BrowserFetcher) Fetch(ctx context.Context, url string) (string, error) {
	page, err := bf.browser.NewPage()
	if err != nil {
		return "", fmt.Errorf("failed to create page: %w", err)
	}
	defer page.Close()

	_, err = page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	})
	if err != nil {
		return "", fmt.Errorf("failed to goto url: %w", err)
	}

	html, err := page.Content()
	if err != nil {
		return "", fmt.Errorf("failed to get content: %w", err)
	}

	return html, nil
}

func (bf *BrowserFetcher) Close() error {
	err := bf.browser.Close()
	if err != nil {
		return fmt.Errorf("failed to close browser: %w", err)
	}
	return bf.pw.Stop()
}
