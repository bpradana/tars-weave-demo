# TARS + Weave Release Notes Demo

Intelligent release notes generation that combines [TARS](https://github.com/bpradana/tars) for provider-agnostic LLM interactions with [Weave](https://github.com/bpradana/weave) for deterministic task orchestration. The demo shows how Go teams can build resilient AI features that transform raw commits into polished Markdown, structured JSON, and a compliance audit in a single pipeline.

<!-- toc -->
## Contents
- [Highlights](#highlights)
- [Architecture](#architecture)
- [Repository Layout](#repository-layout)
- [Requirements](#requirements)
- [Setup](#setup)
- [Running the Demo](#running-the-demo)
- [What the Pipeline Emits](#what-the-pipeline-emits)
- [Observability & Metrics](#observability--metrics)
- [Customising the Demo](#customising-the-demo)
- [Troubleshooting](#troubleshooting)
- [Reference Material](#reference-material)
<!-- /toc -->

## Highlights
- Provider-agnostic LLM calls via TARS templates, with optional structured output validation.
- DAG-based orchestration in Weave with parallel fan-out, dependency management, and lifecycle hooks.
- Deterministic mock path for offline demos, plus configurable OpenAI/Anthropic/Ollama providers for live runs.
- Release-ready Markdown, machine-readable JSON, and compliance findings generated from the same graph.
- Detailed execution metrics and task-level logging to understand timing, retries, and skipped dependencies.

## Architecture
```mermaid
flowchart LR
    Inputs[[Commit feed]] --> Load["load-inputs"]
    subgraph Parallel Summaries
        direction LR
        Feature["feature-summary\n(TARS JSON template)"]
        Fix["fix-summary\n(TARS JSON template)"]
        Chore["chore-summary\n(TARS JSON template)"]
    end
    Provider[/TARS provider factory/] -.-> Feature
    Provider -.-> Fix
    Provider -.-> Chore
    Load --> Feature
    Load --> Fix
    Load --> Chore
    Feature --> Aggregate["aggregate-release-notes"]
    Fix --> Aggregate
    Chore --> Aggregate
    Aggregate --> Draft["draft-release-notes\n(TARS Markdown template)"]
    Aggregate --> Compliance["compliance-check\n(TARS JSON template)"]
    Draft --> Export["export-artifacts\n(print + return structs)"]
    Compliance --> Export
```

Each node is a strongly typed Weave task. TARS templates handle prompt composition, provider selection, and structured response enforcement. The `export-artifacts` task writes artifacts to stdout and returns them for downstream consumers or tests.

## Repository Layout
- `main.go` – CLI entrypoint that loads `.env`, initialises configuration, and executes the graph.
- `config.go` – Provider/model selection logic with environment overrides and mock fallback.
- `pipeline.go` – Weave graph definition, task registration, and lifecycle hooks.
- `llm_ops.go` – TARS-backed LLM calls for summaries, Markdown drafting, and compliance checks.
- `domain.go` – Typed models plus helper functions for aggregation and prompt rendering.
- `mock.go` – Deterministic provider, sample commit data, and local-only Markdown/compliance generators.
- `templates.go` – TARS prompt templates used by the pipeline.
- `docs/` – In-repo copies of the upstream TARS and Weave documentation for quick reference.

## Requirements
- Go **1.24** or newer.
- Access to at least one supported LLM provider (OpenAI, Anthropic, Ollama) *or* use the built-in mock provider for offline demos.

## Setup
1. **Clone and install dependencies**
   ```bash
   git clone https://github.com/bpradana/tars-weave-demo.git
   cd tars-weave-demo
   go mod download
   ```
2. **Configure environment (optional but recommended)**
   ```env
   # .env template
   OPENAI_API_KEY=your-openai-key            # or ANTHROPIC_API_KEY / other provider
   TARS_WEAVE_PROVIDER=openai                # openai | anthropic | ollama | mock
   TARS_WEAVE_MODEL=gpt-4o-mini              # overrides provider default
   TARS_WEAVE_RELEASE=v1.4.0                 # printed release label
   OLLAMA_HOST=http://localhost:11434        # required only for Ollama
   ```
   If no valid provider credentials are detected the demo automatically falls back to the mock provider.

## Running the Demo
- **Offline / deterministic run**
  ```bash
  TARS_WEAVE_PROVIDER=mock go run .
  ```
  Uses the mock provider to generate reproducible artifacts without network access.

- **Live LLM run (example with OpenAI)**
  ```bash
  export OPENAI_API_KEY=sk-...
  export TARS_WEAVE_PROVIDER=openai
  go run .
  ```

- **Switching providers**
  - Anthropic: set `TARS_WEAVE_PROVIDER=anthropic` and `ANTHROPIC_API_KEY`.
  - Ollama: set `TARS_WEAVE_PROVIDER=ollama`, ensure the daemon is running, optionally set `OLLAMA_HOST`.
  - Custom: plug in future TARS providers by extending `pickProvider` in `config.go`.

The CLI logs every task start/finish, prints generated artifacts, and reports executor metrics.

## What the Pipeline Emits
Mock run sample (timestamps truncated for readability):
```text
using LLM provider=mock model=openai release=v1.4.0
▶ start load-inputs
...
---- release-notes.md ----
# Release Notes v1.4.0

Generated at 2025-10-31T15:39:25Z

## Features
- Onboarding: Add interactive checklist for first-time administrators (REL-102)
- Analytics: Introduce engagement heatmaps for dashboards (REL-117)

## Fixes
- Billing: Fix prorated credit calculation for annual plans (BUG-342)
- Mobile: Resolve crash when toggling offline mode with large workspaces (BUG-351)

## Chores
- CI/CD: Upgrade deployment pipeline to reusable workflows
- Observability: Tighten alert thresholds for latency SLO

---- structured.json ----
{ "releaseName": "v1.4.0", "topHighlights": [...], "sections": [...] }

---- compliance.json ----
{ "status": "approved", "findings": ["No compliance issues detected in mock path."], ... }

execution metrics: tasks=8 success=8 failed=0 skipped=0 max-concurrency=2 duration=0.0008s
```

Both JSON artifacts are strongly typed in Go (`AggregatedRelease`, `ComplianceReport`) so downstream consumers can be built without additional parsing logic.

## Observability & Metrics
- **Task hooks**: `pipelineHooks()` registers Weave `OnStart`, `OnSuccess`, and `OnFailure` hooks to log lifecycle events.
- **Execution metrics**: The graph run returns `weave.ExecutionMetrics` capturing total tasks, successes, failures, skips, max concurrency, and total duration.
- **Structured prompts**: TARS enforces templates and, when running against real providers, validates responses using `llm.WithStructuredOutput` to reduce parsing failures.
- **Mock parity**: The mock path simulates summaries, Markdown, and compliance reports so you can iterate on orchestration logic without incurring LLM cost.

## Customising the Demo
- **Change commit inputs**: Edit `sampleCommits()` in `mock.go` or replace the `load-inputs` task to pull from your data source (Git, REST API, etc.).
- **Adjust release templates**: Modify `summaryTemplate`, `markdownTemplate`, and `complianceTemplate` in `templates.go` to experiment with prompt strategies or additional sections.
- **Tune execution**: Update `weave.WithErrorStrategy`, swap in `weave.NewWorkerPoolDispatcher`, or add hooks/exporters for tracing or Prometheus sinks.
- **Extend artifacts**: Enhance `printArtifacts` or the `DemoArtifacts` struct to persist files, push to object storage, or integrate with release tooling.

Run `go run .` often and tweak the templates, orchestration strategy, or provider settings to explore how TARS and Weave build production-ready LLM workflows together.
