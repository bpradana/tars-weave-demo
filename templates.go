package main

import (
	"github.com/bpradana/tars/message"
	ttemplate "github.com/bpradana/tars/template"
)

var (
	summaryTemplate = ttemplate.From(
		message.FromSystem("You are a release notes assistant. Return structured JSON summaries using keys category, highlights, impact, riskLevel, audience."),
		message.FromUser(`Release {{.Release}} -> Category {{.Category}}
Commits:
{{.Commits}}

Reply with JSON only.`),
	)

	markdownTemplate = ttemplate.From(
		message.FromSystem("You are a senior technical writer. Produce polished Markdown release notes with headings per category."),
		message.FromUser(`Draft release notes for {{.Release}} generated on {{.Generated}}.
Source material:
{{.Sections}}

Return Markdown only.`),
	)

	complianceTemplate = ttemplate.From(
		message.FromSystem("You are a compliance reviewer. Evaluate tone and claims, respond with JSON keys status, findings, confidence."),
		message.FromUser(`Assess release {{.Release}} using the section summaries below:
{{.Sections}}

Respond in JSON.`),
	)
)

type summaryPromptData struct {
	Release  string
	Category string
	Commits  string
}

type markdownPromptData struct {
	Release   string
	Generated string
	Sections  string
}

type compliancePromptData struct {
	Release  string
	Sections string
}
