package main

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/bpradana/tars/llm"
)

type demoConfig struct {
	Provider llm.BaseProvider
	Model    string
	Release  string
}

func (cfg demoConfig) isMockProvider() bool {
	return strings.EqualFold(cfg.Provider.GetName(), mockProviderName)
}

func loadConfig() demoConfig {
	provider := pickProvider()
	model := pickModel(provider)
	release := pickReleaseName()

	return demoConfig{
		Provider: provider,
		Model:    model,
		Release:  release,
	}
}

func pickProvider() llm.BaseProvider {
	choice := strings.TrimSpace(strings.ToLower(os.Getenv("TARS_WEAVE_PROVIDER")))

	switch choice {
	case "openai", "":
		if key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); key != "" {
			return llm.NewOpenAI(
				llm.WithAPIKey(key),
				llm.WithTimeout(60*time.Second),
				llm.WithMaxAttempts(2),
			)
		}
	case "anthropic":
		if key := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")); key != "" {
			return llm.NewAnthropic(
				llm.WithAPIKey(key),
				llm.WithTimeout(60*time.Second),
				llm.WithMaxAttempts(2),
			)
		}
	case "ollama":
		baseURL := strings.TrimSpace(os.Getenv("OLLAMA_HOST"))
		if baseURL == "" {
			baseURL = "http://localhost:11434"
		}
		return llm.NewOllama(
			llm.WithBaseURL(baseURL),
			llm.WithTimeout(60*time.Second),
		)
	case mockProviderName:
		return mockProvider{}
	default:
		log.Printf("unknown provider %q, falling back to mock provider", choice)
	}

	log.Println("falling back to mock provider (set OPENAI_API_KEY or TARS_WEAVE_PROVIDER to use a live LLM)")
	return mockProvider{}
}

func pickModel(provider llm.BaseProvider) string {
	if explicit := strings.TrimSpace(os.Getenv("TARS_WEAVE_MODEL")); explicit != "" {
		return explicit
	}

	switch strings.ToLower(provider.GetName()) {
	case "openai":
		return "gpt-4o-mini"
	case "anthropic":
		return "claude-3-5-sonnet-20240620"
	case "ollama":
		return "llama3.1"
	default:
		return "mock-model"
	}
}

func pickReleaseName() string {
	if override := strings.TrimSpace(os.Getenv("TARS_WEAVE_RELEASE")); override != "" {
		return override
	}
	return defaultReleaseName
}
