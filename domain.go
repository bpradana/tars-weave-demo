package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Commit struct {
	Type        string `json:"type"`
	Scope       string `json:"scope"`
	Description string `json:"description"`
	Ticket      string `json:"ticket"`
}

type ReleaseSummary struct {
	Category   string   `json:"category"`
	Highlights []string `json:"highlights"`
	Impact     string   `json:"impact"`
	RiskLevel  string   `json:"riskLevel"`
	Audience   []string `json:"audience"`
}

type AggregatedRelease struct {
	ReleaseName   string           `json:"releaseName"`
	GeneratedAt   string           `json:"generatedAt"`
	TopHighlights []string         `json:"topHighlights"`
	Sections      []ReleaseSummary `json:"sections"`
}

type ComplianceReport struct {
	Status     string   `json:"status"`
	Findings   []string `json:"findings"`
	Reviewer   string   `json:"reviewer"`
	Confidence string   `json:"confidence"`
}

type DemoArtifacts struct {
	Markdown   string            `json:"markdown"`
	Structured AggregatedRelease `json:"structured"`
	Compliance ComplianceReport  `json:"compliance"`
}

func assembleRelease(cfg demoConfig, generatedAt time.Time, sections ...ReleaseSummary) AggregatedRelease {
	cleaned := make([]ReleaseSummary, 0, len(sections))
	for _, section := range sections {
		if section.Category == "" {
			continue
		}
		if len(section.Highlights) == 0 {
			section.Highlights = []string{"No highlights provided."}
		}
		if section.RiskLevel == "" {
			section.RiskLevel = "Unknown"
		}
		if len(section.Audience) == 0 {
			section.Audience = defaultAudience(section.Category)
		}
		cleaned = append(cleaned, section)
	}

	ordered := orderSections(cleaned)
	return AggregatedRelease{
		ReleaseName:   cfg.Release,
		GeneratedAt:   generatedAt.Format(time.RFC3339),
		TopHighlights: topHighlights(ordered),
		Sections:      ordered,
	}
}

func orderSections(sections []ReleaseSummary) []ReleaseSummary {
	if len(sections) == 0 {
		return sections
	}

	order := map[string]int{
		strings.ToLower(categoryFeature): 0,
		strings.ToLower(categoryFix):     1,
		strings.ToLower(categoryChore):   2,
	}

	ordered := make([]ReleaseSummary, len(sections))
	copy(ordered, sections)

	sort.SliceStable(ordered, func(i, j int) bool {
		left := strings.ToLower(ordered[i].Category)
		right := strings.ToLower(ordered[j].Category)

		li, lok := order[left]
		rj, rok := order[right]

		switch {
		case lok && rok:
			if li == rj {
				return left < right
			}
			return li < rj
		case lok:
			return true
		case rok:
			return false
		default:
			return left < right
		}
	})

	return ordered
}

func topHighlights(sections []ReleaseSummary) []string {
	points := make([]string, 0, len(sections))
	for _, section := range sections {
		if len(section.Highlights) == 0 {
			continue
		}
		points = append(points, fmt.Sprintf("%s: %s", section.Category, section.Highlights[0]))
	}
	return points
}

func commitsByType(commits []Commit, commitType string) []Commit {
	filtered := make([]Commit, 0, len(commits))
	for _, commit := range commits {
		if strings.EqualFold(commit.Type, commitType) {
			filtered = append(filtered, commit)
		}
	}
	return filtered
}

func formatCommits(commits []Commit) string {
	if len(commits) == 0 {
		return "(none)"
	}

	var b strings.Builder
	for _, commit := range commits {
		b.WriteString("- ")
		if commit.Scope != "" {
			b.WriteString("[")
			b.WriteString(commit.Scope)
			b.WriteString("] ")
		}
		b.WriteString(commit.Description)
		if commit.Ticket != "" {
			b.WriteString(" (")
			b.WriteString(commit.Ticket)
			b.WriteString(")")
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func renderSectionsForPrompt(sections []ReleaseSummary) string {
	if len(sections) == 0 {
		return "(no sections)"
	}

	var b strings.Builder
	for _, section := range sections {
		b.WriteString(section.Category)
		b.WriteString(":\n")
		for _, highlight := range section.Highlights {
			b.WriteString("  - ")
			b.WriteString(highlight)
			b.WriteString("\n")
		}
		b.WriteString("  Impact: ")
		b.WriteString(section.Impact)
		b.WriteString("\n  Risk: ")
		b.WriteString(section.RiskLevel)
		if len(section.Audience) > 0 {
			b.WriteString("\n  Audience: ")
			b.WriteString(strings.Join(section.Audience, ", "))
		}
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

func defaultAudience(category string) []string {
	switch category {
	case categoryFeature:
		return []string{"Product Management", "Marketing", "Customer Success"}
	case categoryFix:
		return []string{"Support", "Quality Engineering", "Incident Response"}
	case categoryChore:
		return []string{"Platform Engineering", "DevOps", "FinOps"}
	default:
		return []string{"Engineering", "Product"}
	}
}
