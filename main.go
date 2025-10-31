package main

import (
	"context"
	"github.com/joho/godotenv"
	"log"
)

func main() {
	log.SetFlags(0)
	godotenv.Load(".env")

	cfg := loadConfig()
	log.Printf("using LLM provider=%s model=%s release=%s", cfg.Provider.GetName(), cfg.Model, cfg.Release)

	ctx := context.Background()

	artifacts, metrics, err := runPipeline(ctx, cfg)
	if err != nil {
		log.Fatalf("pipeline execution failed: %v", err)
	}

	log.Printf("exported sections=%d highlights=%d",
		len(artifacts.Structured.Sections),
		len(artifacts.Structured.TopHighlights),
	)

	log.Printf("execution metrics: tasks=%d success=%d failed=%d skipped=%d max-concurrency=%d duration=%s",
		metrics.TasksTotal,
		metrics.TasksSucceeded,
		metrics.TasksFailed,
		metrics.TasksSkipped,
		metrics.MaxConcurrency,
		metrics.Duration,
	)
}
