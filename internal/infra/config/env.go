package config

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

type EnvLoader struct{}

func NewEnvLoader() *EnvLoader {
	return &EnvLoader{}
}

func (l *EnvLoader) Load() (*domain.Config, error) {
	groqKey := os.Getenv("GROQ_API_KEY")
	if groqKey == "" {
		return nil, fmt.Errorf("GROQ_API_KEY is required")
	}
	ghToken := os.Getenv("GITHUB_TOKEN")
	if ghToken == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN is required")
	}
	prStr := os.Getenv("PR_NUMBER")
	prNum, err := strconv.Atoi(prStr)
	if err != nil || prNum <= 0 {
		return nil, fmt.Errorf("invalid PR_NUMBER: %s", prStr)
	}
	repo := os.Getenv("REPO_NAME")
	if repo == "" {
		return nil, fmt.Errorf("REPO_NAME is required")
	}
	sha := os.Getenv("COMMIT_SHA")
	if sha == "" {
		return nil, fmt.Errorf("COMMIT_SHA is required")
	}
	model := os.Getenv("AI_MODEL")
	if model == "" {
		model = "llama-3.3-70b-versatile"
	}

	// Language for review comments. Defaults to English when unset.
	language := os.Getenv("LANGUAGE")
	if language == "" {
		language = "en"
	}

	// Optional project-specific guidelines appended to the system prompt.
	reviewInstructions := os.Getenv("REVIEW_INSTRUCTIONS")

	// Sampling temperature. Defaults to 0 (most deterministic), which keeps
	// review output stable across runs so deduplication stays reliable.
	temperature := 0.0
	if tempStr := os.Getenv("TEMPERATURE"); tempStr != "" {
		t, err := strconv.ParseFloat(tempStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid TEMPERATURE: %s", tempStr)
		}
		if math.IsNaN(t) || t < 0 || t > 2 {
			return nil, fmt.Errorf("TEMPERATURE must be between 0 and 2, got %s", tempStr)
		}
		temperature = t
	}

	// Additional path patterns to exclude, and an optional whitelist. Both are
	// comma- or newline-separated and default to empty.
	excludePaths := parseList(os.Getenv("EXCLUDE_PATHS"))
	includePaths := parseList(os.Getenv("INCLUDE_PATHS"))

	// Maximum estimated tokens of diff content per AI request. Defaults to 8000.
	maxDiffTokens := 8000
	if tokStr := os.Getenv("MAX_DIFF_TOKENS"); tokStr != "" {
		n, err := strconv.Atoi(tokStr)
		if err != nil {
			return nil, fmt.Errorf("invalid MAX_DIFF_TOKENS: %s", tokStr)
		}
		if n <= 0 {
			return nil, fmt.Errorf("MAX_DIFF_TOKENS must be greater than 0, got %s", tokStr)
		}
		maxDiffTokens = n
	}

	// Minimum AI-reported confidence (0-100) required for a finding to be
	// reported. Defaults to 75, per the reviewer's confidence guidelines:
	// findings below that are speculative and just add noise.
	minConfidence := 75
	if confStr := os.Getenv("MIN_CONFIDENCE"); confStr != "" {
		n, err := strconv.Atoi(confStr)
		if err != nil {
			return nil, fmt.Errorf("invalid MIN_CONFIDENCE: %s", confStr)
		}
		if n < 0 || n > 100 {
			return nil, fmt.Errorf("MIN_CONFIDENCE must be between 0 and 100, got %s", confStr)
		}
		minConfidence = n
	}

	return &domain.Config{
		GroqAPIKey:         groqKey,
		GitHubToken:        ghToken,
		PRNumber:           prNum,
		RepoName:           repo,
		CommitSHA:          sha,
		AIModel:            model,
		Language:           language,
		ReviewInstructions: reviewInstructions,
		Temperature:        temperature,
		ExcludePaths:       excludePaths,
		IncludePaths:       includePaths,
		MaxDiffTokens:      maxDiffTokens,
		MinConfidence:      minConfidence,
	}, nil
}

// parseList splits a comma- or newline-separated string into a slice of
// trimmed, non-empty entries. It returns nil when the input yields no entries.
func parseList(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	})
	var out []string
	for _, f := range fields {
		if trimmed := strings.TrimSpace(f); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
