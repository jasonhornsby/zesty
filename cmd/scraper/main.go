package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"zest/internal/orchestrator"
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
				Usage: "(index <config-slug> <url>) Runs the full orchestrator starting from an index URL",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.Args().Len() < 2 {
						return fmt.Errorf("missing config slug and URL")
					}
					configSlug := cmd.Args().Get(0)
					startURL := cmd.Args().Get(1)

					// 1. Setup Dependencies
					cm, err := scraper.NewConfigManager("configs")
					if err != nil {
						return err
					}

					validator := schema.NewDataValidator()
					engine := scraper.NewGenericEngine(validator)
					indexer := scraper.NewGenericIndexer(validator)

					// 2. Initialize Orchestrator Components
					// We pass the config manager and tools into the worker
					worker := orchestrator.NewWorker(cm, engine, indexer)

					// Initialize our abstract queue (In-Memory for now)
					queue := orchestrator.NewMemoryQueue(100)

					orch := orchestrator.NewOrchestrator(queue, worker)

					fmt.Printf("Starting Orchestrator for [%s] at %s\n", configSlug, startURL)
					fmt.Println("Press Ctrl+C to stop...")

					// 3. Start the Orchestrator with 3 workers
					orch.Start(ctx, 3)

					// 4. Seed the first job
					// This triggers the chain reaction: Index -> Details -> Next Page -> Index...
					err = orch.Enqueue(ctx, configSlug, orchestrator.JobTypeIndex, startURL, 1)
					if err != nil {
						return fmt.Errorf("failed to seed initial job: %w", err)
					}

					// 5. Block and wait
					// For a simple CLI, we wait until the context is cancelled (Ctrl+C)
					// In the future, we can add logic to detect when the queue is drained
					<-ctx.Done()
					fmt.Println("\nShutting down gracefully...")

					return nil
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatalf("Failed to run command: %v", err)
	}
}
