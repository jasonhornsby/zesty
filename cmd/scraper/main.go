package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"zest/internal/schema"
	"zest/internal/scraper"

	"github.com/urfave/cli/v3"
)

func main() {
	// Create a little CLI to run the scraper for a given config
	// The inital command should be 'scrape <config-slug>'

	cmd := &cli.Command{
		Name:    "zest",
		Usage:   "Your zesty tool for finding the data you need",
		Suggest: true,
		Commands: []*cli.Command{
			{
				Name:  "scrape",
				Usage: "(scrape <config-slug> <url>) Runs the scraper for a given config",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() < 2 {
						return fmt.Errorf("missing config slug and URL")
					}
					configSlug := cmd.Args().Get(0)
					url := cmd.Args().Get(1)

					fmt.Println("Config slug: ", configSlug)
					fmt.Println("URL: ", url)

					// Load the config
					cm, err := scraper.NewConfigManager("configs")
					if err != nil {
						return fmt.Errorf("failed to load config: %v", err)
					}

					config, ok := cm.GetConfig(configSlug)
					if !ok {
						return fmt.Errorf("config not found: %s", configSlug)
					}

					fetcher, err := cm.GetFetcher(config.Fetcher)

					if err != nil {
						return fmt.Errorf("failed to get fetcher: %v", err)
					}

					html, err := fetcher.Fetch(ctx, url)
					if err != nil {
						return fmt.Errorf("failed to fetch: %v", err)
					}

					engine := scraper.NewGenericEngine(schema.NewDataValidator())

					model, err := engine.Parse(html, config)
					if err != nil {
						return fmt.Errorf("failed to parse: %v", err)
					}

					// Marshal the struct to indented JSON
					jsonBytes, err := json.MarshalIndent(model, "", "  ") // Use "  " for two-space indentation
					if err != nil {
						log.Fatal(err)
					}

					fmt.Println(string(jsonBytes))

					return nil
				},
			},
			{
				Name:  "index",
				Usage: "(index <config-slug> <url>) Runs the indexer for a given config",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() < 2 {
						return fmt.Errorf("missing config slug and URL")
					}
					configSlug := cmd.Args().Get(0)
					url := cmd.Args().Get(1)

					// Load the config
					cm, err := scraper.NewConfigManager("configs")
					if err != nil {
						return fmt.Errorf("failed to load config: %v", err)
					}

					config, ok := cm.GetConfig(configSlug)
					if !ok {
						return fmt.Errorf("config not found: %s", configSlug)
					}

					fetcher, err := cm.GetFetcher(config.Fetcher)
					if err != nil {
						return fmt.Errorf("failed to get fetcher: %v", err)
					}

					html, err := fetcher.Fetch(ctx, url)
					if err != nil {
						return fmt.Errorf("failed to fetch: %v", err)
					}

					indexer := scraper.NewGenericIndexer(schema.NewDataValidator())
					result, err := indexer.Index(html, config)
					if err != nil {
						return fmt.Errorf("failed to index: %v", err)
					}

					fmt.Println("Indexed ", len(result.Items), " items")
					fmt.Println("Next URL: ", result.NextUrl)

					// Marshal the struct to indented JSON
					jsonBytes, err := json.MarshalIndent(result, "", "  ") // Use "  " for two-space indentation
					if err != nil {
						log.Fatal(err)
					}

					fmt.Println(string(jsonBytes))

					return nil
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatalf("Failed to run command: %v", err)
	}
}
