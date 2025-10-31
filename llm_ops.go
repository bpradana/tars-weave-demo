package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bpradana/tars/llm"
)

func summarizeCategory(ctx context.Context, cfg demoConfig, category string, commits []Commit) (ReleaseSummary, error) {
	if len(commits) == 0 {
		return ReleaseSummary{
			Category:   category,
			Highlights: []string{"No updates in this category for this release."},
			Impact:     "No impact recorded.",
			RiskLevel:  "Low",
			Audience:   defaultAudience(category),
		}, nil
	}

	if cfg.isMockProvider() {
		return mockSummary(category, commits), nil
	}

	prompt := summaryTemplate.Invoke(summaryPromptData{
		Release:  cfg.Release,
		Category: category,
		Commits:  formatCommits(commits),
	})

	var summary ReleaseSummary

	invokeOpts := []llm.InvokeOption{
		llm.WithModel(cfg.Model),
		llm.WithTemperature(0.2),
		llm.WithMaxTokens(600),
		llm.WithStructuredOutput(&summary),
	}

	response, err := cfg.Provider.Invoke(ctx, prompt, invokeOpts...)
	if err != nil {
		return ReleaseSummary{}, fmt.Errorf("invoke %s summary: %w", category, err)
	}

	if summary.Category == "" {
		if err := json.Unmarshal([]byte(response.GetContent()), &summary); err != nil {
			return ReleaseSummary{}, fmt.Errorf("unmarshal %s summary: %w", category, err)
		}
	}

	if summary.Category == "" {
		summary.Category = category
	}
	if len(summary.Highlights) == 0 {
		summary.Highlights = []string{strings.TrimSpace(response.GetContent())}
	}
	if summary.RiskLevel == "" {
		summary.RiskLevel = "Unknown"
	}
	if len(summary.Audience) == 0 {
		summary.Audience = defaultAudience(category)
	}

	return summary, nil
}

func draftMarkdown(ctx context.Context, cfg demoConfig, release AggregatedRelease) (string, error) {
	if cfg.isMockProvider() {
		return renderMockMarkdown(release), nil
	}

	prompt := markdownTemplate.Invoke(markdownPromptData{
		Release:   release.ReleaseName,
		Generated: release.GeneratedAt,
		Sections:  renderSectionsForPrompt(release.Sections),
	})

	response, err := cfg.Provider.Invoke(ctx, prompt,
		llm.WithModel(cfg.Model),
		llm.WithTemperature(0.4),
		llm.WithMaxTokens(800),
	)
	if err != nil {
		return "", fmt.Errorf("invoke release markdown: %w", err)
	}
	return strings.TrimSpace(response.GetContent()), nil
}

func runCompliance(ctx context.Context, cfg demoConfig, release AggregatedRelease) (ComplianceReport, error) {
	if cfg.isMockProvider() {
		return mockCompliance(release), nil
	}

	prompt := complianceTemplate.Invoke(compliancePromptData{
		Release:  release.ReleaseName,
		Sections: renderSectionsForPrompt(release.Sections),
	})

	var report ComplianceReport

	invokeOpts := []llm.InvokeOption{
		llm.WithModel(cfg.Model),
		llm.WithTemperature(0.0),
		llm.WithMaxTokens(300),
		llm.WithStructuredOutput(&report),
	}

	response, err := cfg.Provider.Invoke(ctx, prompt, invokeOpts...)
	if err != nil {
		return ComplianceReport{}, fmt.Errorf("invoke compliance check: %w", err)
	}

	if report.Status == "" {
		if err := json.Unmarshal([]byte(response.GetContent()), &report); err != nil {
			return ComplianceReport{}, fmt.Errorf("unmarshal compliance: %w", err)
		}
	}

	if report.Status == "" {
		report.Status = "undetermined"
	}
	if len(report.Findings) == 0 {
		report.Findings = []string{"No findings returned by provider."}
	}
	if report.Confidence == "" {
		report.Confidence = "low"
	}
	if report.Reviewer == "" {
		report.Reviewer = "automated-checker"
	}
	return report, nil
}
