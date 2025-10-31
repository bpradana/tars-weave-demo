package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/bpradana/tars/llm"
	"github.com/bpradana/tars/message"
	ttemplate "github.com/bpradana/tars/template"
)

type mockProvider struct{}

func (mockProvider) Invoke(ctx context.Context, tpl ttemplate.Template, options ...llm.InvokeOption) (message.Message, error) {
	return message.FromAssistant("mock provider does not generate remote content"), nil
}

func (mockProvider) GetName() string {
	return mockProviderName
}

func sampleCommits() []Commit {
	return []Commit{
		{Type: commitTypeFeature, Scope: "Onboarding", Description: "Add interactive checklist for first-time administrators", Ticket: "REL-102"},
		{Type: commitTypeFeature, Scope: "Analytics", Description: "Introduce engagement heatmaps for dashboards", Ticket: "REL-117"},
		{Type: commitTypeFix, Scope: "Billing", Description: "Fix prorated credit calculation for annual plans", Ticket: "BUG-342"},
		{Type: commitTypeFix, Scope: "Mobile", Description: "Resolve crash when toggling offline mode with large workspaces", Ticket: "BUG-351"},
		{Type: commitTypeChore, Scope: "CI/CD", Description: "Upgrade deployment pipeline to reusable workflows"},
		{Type: commitTypeChore, Scope: "Observability", Description: "Tighten alert thresholds for latency SLO"},
	}
}

func mockSummary(category string, commits []Commit) ReleaseSummary {
	highlights := make([]string, 0, len(commits))
	for _, commit := range commits {
		var builder strings.Builder
		if commit.Scope != "" {
			builder.WriteString(commit.Scope)
			builder.WriteString(": ")
		}
		builder.WriteString(commit.Description)
		if commit.Ticket != "" {
			builder.WriteString(" (")
			builder.WriteString(commit.Ticket)
			builder.WriteString(")")
		}
		highlights = append(highlights, builder.String())
	}

	risk := "Low"
	if len(commits) >= 3 && category != categoryChore {
		risk = "Medium"
	}
	if category == categoryFix && len(commits) > 0 {
		risk = "Low"
	}

	return ReleaseSummary{
		Category:   category,
		Highlights: highlights,
		Impact:     fmt.Sprintf("%d update(s) ready for release.", len(commits)),
		RiskLevel:  risk,
		Audience:   defaultAudience(category),
	}
}

func renderMockMarkdown(release AggregatedRelease) string {
	var b strings.Builder
	b.WriteString("# Release Notes ")
	b.WriteString(release.ReleaseName)
	b.WriteString("\n\nGenerated at ")
	b.WriteString(release.GeneratedAt)
	b.WriteString("\n\n")

	for _, section := range release.Sections {
		b.WriteString("## ")
		b.WriteString(section.Category)
		b.WriteString("\n\n")
		for _, highlight := range section.Highlights {
			b.WriteString("- ")
			b.WriteString(highlight)
			b.WriteString("\n")
		}
		b.WriteString("\n")
		b.WriteString("**Impact:** ")
		b.WriteString(section.Impact)
		b.WriteString("\n\n")
		b.WriteString("**Risk:** ")
		b.WriteString(section.RiskLevel)
		if len(section.Audience) > 0 {
			b.WriteString("\n\n**Audience:** ")
			b.WriteString(strings.Join(section.Audience, ", "))
		}
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

func mockCompliance(release AggregatedRelease) ComplianceReport {
	findings := make([]string, 0)
	status := "approved"

	for _, section := range release.Sections {
		if strings.EqualFold(section.RiskLevel, "high") {
			status = "needs-review"
			findings = append(findings, fmt.Sprintf("Review %s highlights flagged as high risk.", section.Category))
		}
		if len(section.Highlights) == 0 {
			findings = append(findings, fmt.Sprintf("%s section missing highlights.", section.Category))
		}
	}

	if len(findings) == 0 {
		findings = append(findings, "No compliance issues detected in mock path.")
	}

	return ComplianceReport{
		Status:     status,
		Findings:   findings,
		Reviewer:   "mock-auditor",
		Confidence: "medium",
	}
}
