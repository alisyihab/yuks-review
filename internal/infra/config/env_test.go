package config

import (
	"os"
	"testing"
)

func TestEnvLoader(t *testing.T) {
	// Save original env values to avoid side effects
	originalEnv := make(map[string]string)
	keys := []string{"GROQ_API_KEY", "GITHUB_TOKEN", "PR_NUMBER", "REPO_NAME", "COMMIT_SHA", "AI_MODEL"}
	for _, k := range keys {
		if val, exists := os.LookupEnv(k); exists {
			originalEnv[k] = val
		}
	}

	// Ensure cleanup restores env
	defer func() {
		for _, k := range keys {
			if val, exists := originalEnv[k]; exists {
				os.Setenv(k, val)
			} else {
				os.Unsetenv(k)
			}
		}
	}()

	loader := NewEnvLoader()

	t.Run("ValidConfig", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")
		os.Setenv("AI_MODEL", "llama-3.1-70b-versatile")

		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.GroqAPIKey != "gsk_test" || cfg.PRNumber != 42 || cfg.RepoName != "org/repo" || cfg.CommitSHA != "sha123" || cfg.AIModel != "llama-3.1-70b-versatile" {
			t.Errorf("config parsed incorrectly: %+v", cfg)
		}
	})

	t.Run("DefaultModel", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")
		os.Unsetenv("AI_MODEL")

		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.AIModel != "llama-3.1-70b-versatile" {
			t.Errorf("expected default model, got %s", cfg.AIModel)
		}
	})

	t.Run("MissingRequired", func(t *testing.T) {
		requiredVars := []string{"GROQ_API_KEY", "GITHUB_TOKEN", "PR_NUMBER", "REPO_NAME", "COMMIT_SHA"}
		for _, requiredVar := range requiredVars {
			t.Run("Missing_"+requiredVar, func(t *testing.T) {
				// Set all to valid values first
				os.Setenv("GROQ_API_KEY", "gsk_test")
				os.Setenv("GITHUB_TOKEN", "gh_test")
				os.Setenv("PR_NUMBER", "42")
				os.Setenv("REPO_NAME", "org/repo")
				os.Setenv("COMMIT_SHA", "sha123")

				// Unset the one we are testing
				os.Unsetenv(requiredVar)

				_, err := loader.Load()
				if err == nil {
					t.Errorf("expected error when %s is missing, got nil", requiredVar)
				}
			})
		}
	})

	t.Run("InvalidPRNumber", func(t *testing.T) {
		// Valid cases except PR_NUMBER
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")

		invalidPRs := []string{"invalid", "0", "-5", ""}
		for _, invalidPR := range invalidPRs {
			t.Run("PR_"+invalidPR, func(t *testing.T) {
				if invalidPR == "" {
					os.Unsetenv("PR_NUMBER")
				} else {
					os.Setenv("PR_NUMBER", invalidPR)
				}
				_, err := loader.Load()
				if err == nil {
					t.Errorf("expected error for invalid PR_NUMBER %q, got nil", invalidPR)
				}
			})
		}
	})
}
