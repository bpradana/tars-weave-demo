package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/bpradana/weave"
)

type pipelineHandles struct {
	loadInputs        *weave.Handle[[]Commit]
	featureSummary    *weave.Handle[ReleaseSummary]
	fixSummary        *weave.Handle[ReleaseSummary]
	choreSummary      *weave.Handle[ReleaseSummary]
	aggregateRelease  *weave.Handle[AggregatedRelease]
	draftNotes        *weave.Handle[string]
	complianceCheck   *weave.Handle[ComplianceReport]
	exportDiagnostics *weave.Handle[DemoArtifacts]
}

func runPipeline(ctx context.Context, cfg demoConfig) (DemoArtifacts, weave.ExecutionMetrics, error) {
	graph := weave.NewGraph()

	handles, err := registerTasks(graph, cfg)
	if err != nil {
		return DemoArtifacts{}, weave.ExecutionMetrics{}, err
	}

	results, metrics, err := graph.Run(ctx, weave.WithGlobalHooks(pipelineHooks()))
	if err != nil {
		return DemoArtifacts{}, metrics, err
	}

	artifacts, err := handles.exportDiagnostics.Value(results)
	return artifacts, metrics, err
}

func registerTasks(graph *weave.Graph, cfg demoConfig) (pipelineHandles, error) {
	var handles pipelineHandles

	loadInputs, err := weave.AddTask(graph, "load-inputs", func(ctx context.Context, deps weave.DependencyResolver) ([]Commit, error) {
		return sampleCommits(), nil
	})
	if err != nil {
		return handles, fmt.Errorf("register load-inputs: %w", err)
	}
	handles.loadInputs = loadInputs

	featureSummary, err := weave.AddTask(graph, "feature-summary", func(ctx context.Context, deps weave.DependencyResolver) (ReleaseSummary, error) {
		commits, err := loadInputs.Value(deps)
		if err != nil {
			return ReleaseSummary{}, err
		}
		return summarizeCategory(ctx, cfg, categoryFeature, commitsByType(commits, commitTypeFeature))
	}, weave.DependsOn(loadInputs))
	if err != nil {
		return handles, err
	}
	handles.featureSummary = featureSummary

	fixSummary, err := weave.AddTask(graph, "fix-summary", func(ctx context.Context, deps weave.DependencyResolver) (ReleaseSummary, error) {
		commits, err := loadInputs.Value(deps)
		if err != nil {
			return ReleaseSummary{}, err
		}
		return summarizeCategory(ctx, cfg, categoryFix, commitsByType(commits, commitTypeFix))
	}, weave.DependsOn(loadInputs))
	if err != nil {
		return handles, err
	}
	handles.fixSummary = fixSummary

	choreSummary, err := weave.AddTask(graph, "chore-summary", func(ctx context.Context, deps weave.DependencyResolver) (ReleaseSummary, error) {
		commits, err := loadInputs.Value(deps)
		if err != nil {
			return ReleaseSummary{}, err
		}
		return summarizeCategory(ctx, cfg, categoryChore, commitsByType(commits, commitTypeChore))
	}, weave.DependsOn(loadInputs))
	if err != nil {
		return handles, err
	}
	handles.choreSummary = choreSummary

	aggregateRelease, err := weave.AddTask(graph, "aggregate-release-notes", func(ctx context.Context, deps weave.DependencyResolver) (AggregatedRelease, error) {
		feature, err := featureSummary.Value(deps)
		if err != nil {
			return AggregatedRelease{}, err
		}
		fix, err := fixSummary.Value(deps)
		if err != nil {
			return AggregatedRelease{}, err
		}
		chore, err := choreSummary.Value(deps)
		if err != nil {
			return AggregatedRelease{}, err
		}

		return assembleRelease(cfg, time.Now().UTC(), feature, fix, chore), nil
	}, weave.DependsOn(featureSummary, fixSummary, choreSummary))
	if err != nil {
		return handles, fmt.Errorf("register aggregate-release-notes: %w", err)
	}
	handles.aggregateRelease = aggregateRelease

	draftNotes, err := weave.AddTask(graph, "draft-release-notes", func(ctx context.Context, deps weave.DependencyResolver) (string, error) {
		release, err := aggregateRelease.Value(deps)
		if err != nil {
			return "", err
		}
		return draftMarkdown(ctx, cfg, release)
	}, weave.DependsOn(aggregateRelease))
	if err != nil {
		return handles, fmt.Errorf("register draft-release-notes: %w", err)
	}
	handles.draftNotes = draftNotes

	complianceCheck, err := weave.AddTask(graph, "compliance-check", func(ctx context.Context, deps weave.DependencyResolver) (ComplianceReport, error) {
		release, err := aggregateRelease.Value(deps)
		if err != nil {
			return ComplianceReport{}, err
		}
		return runCompliance(ctx, cfg, release)
	}, weave.DependsOn(aggregateRelease))
	if err != nil {
		return handles, fmt.Errorf("register compliance-check: %w", err)
	}
	handles.complianceCheck = complianceCheck

	exportArtifacts, err := weave.AddTask(graph, "export-artifacts", func(ctx context.Context, deps weave.DependencyResolver) (DemoArtifacts, error) {
		release, err := aggregateRelease.Value(deps)
		if err != nil {
			return DemoArtifacts{}, err
		}
		markdown, err := draftNotes.Value(deps)
		if err != nil {
			return DemoArtifacts{}, err
		}
		compliance, err := complianceCheck.Value(deps)
		if err != nil {
			return DemoArtifacts{}, err
		}

		printArtifacts(markdown, release, compliance)

		return DemoArtifacts{
			Markdown:   markdown,
			Structured: release,
			Compliance: compliance,
		}, nil
	}, weave.DependsOn(aggregateRelease, draftNotes, complianceCheck))
	if err != nil {
		return handles, fmt.Errorf("register export-artifacts: %w", err)
	}
	handles.exportDiagnostics = exportArtifacts

	return handles, nil
}

func pipelineHooks() weave.Hooks {
	return weave.Hooks{
		OnStart: func(ctx context.Context, event weave.TaskEvent) {
			log.Printf("▶ start %-22s deps=%v", event.Metadata.Name, event.Metadata.Dependencies)
		},
		OnSuccess: func(ctx context.Context, event weave.TaskEvent) {
			log.Printf("✓ done  %-22s duration=%s", event.Metadata.Name, event.Metrics.Duration.Round(time.Millisecond))
		},
		OnFailure: func(ctx context.Context, event weave.TaskEvent) {
			log.Printf("✗ fail  %-22s err=%v", event.Metadata.Name, event.Metrics.Error)
		},
	}
}

func printArtifacts(markdown string, release AggregatedRelease, compliance ComplianceReport) {
	log.Println("---- release-notes.md ----")
	fmt.Println(markdown)

	log.Println("---- structured.json ----")
	encoded, err := json.MarshalIndent(release, "", "  ")
	if err == nil {
		fmt.Println(string(encoded))
	} else {
		log.Printf("unable to encode structured output: %v", err)
	}

	log.Println("---- compliance.json ----")
	complianceJSON, err := json.MarshalIndent(compliance, "", "  ")
	if err == nil {
		fmt.Println(string(complianceJSON))
	} else {
		log.Printf("unable to encode compliance report: %v", err)
	}
}
