package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"zest/internal/api"
	"zest/internal/orchestrator"
	"zest/internal/schema"
	"zest/internal/scraper"
	"zest/internal/storage"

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

					cm, err := scraper.NewConfigManager("configs")
					if err != nil {
						return err
					}

					validator := schema.NewDataValidator()
					engine := scraper.NewGenericEngine(validator)
					indexer := scraper.NewGenericIndexer(validator)

					// Initialize Orchestrator Components
					// Pass the config manager and tools into the worker
					worker := orchestrator.NewWorker(cm, engine, indexer)

					// Initialize our queue (In-Memory for now)
					queue := orchestrator.NewMemoryQueue(100)
					// Initialize our storage (SQLite for now)
					sqliteStorage, err := storage.NewSQLiteStorage("main.db")

					if err != nil {
						return fmt.Errorf("failed to initialize storage: %v", err)
					}

					orch := orchestrator.NewOrchestrator(queue, worker, sqliteStorage)

					slog.Info("Starting Orchestrator", "config_slug", configSlug, "start_url", startURL)
					slog.Info("Press Ctrl+C to stop...")

					// Start the Orchestrator with 10 workers
					orch.Start(ctx, 10)

					// Seed the first job (Later from UI/DB)
					config, ok := cm.GetConfig(configSlug)
					if !ok {
						return fmt.Errorf("config not found: %s", configSlug)
					}
					err = orch.Enqueue(ctx, configSlug, config.Version, orchestrator.JobTypeIndex, startURL, 1)
					if err != nil {
						return fmt.Errorf("failed to seed initial job: %w", err)
					}
					sigChan := make(chan os.Signal, 1)
					signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
					// Block and wait until the context is cancelled (Ctrl+C)
					<-sigChan
					slog.Info("Shutting down gracefully...")
					return nil
				},
			},
			{
				Name:  "serve",
				Usage: "(serve) Starts the API-Server",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					cm, err := scraper.NewConfigManager("configs")
					if err != nil {
						return fmt.Errorf("failed to load config: %v", err)
					}
					validator := schema.NewDataValidator()
					engine := scraper.NewGenericEngine(validator)
					indexer := scraper.NewGenericIndexer(validator)
					queue := orchestrator.NewMemoryQueue(100)
					worker := orchestrator.NewWorker(cm, engine, indexer)
					storage, err := storage.NewSQLiteStorage("main.db")
					if err != nil {
						return fmt.Errorf("failed to initialize storage: %v", err)
					}
					orch := orchestrator.NewOrchestrator(queue, worker, storage)
					orch.Start(ctx, 10)

					server := api.NewServer(orch, storage)
					slog.Info("Starting API Server on port 8080")
					slog.Info("Press Ctrl+C to stop...")
					return server.Start(":8080")
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatalf("Failed to run command: %v", err)
	}
}
