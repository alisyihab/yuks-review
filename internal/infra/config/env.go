package config

import (
	"fmt"
	"os"
	"strconv"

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

	return &domain.Config{
		GroqAPIKey:  groqKey,
		GitHubToken: ghToken,
		PRNumber:    prNum,
		RepoName:    repo,
		CommitSHA:   sha,
		AIModel:     model,
	}, nil
}
