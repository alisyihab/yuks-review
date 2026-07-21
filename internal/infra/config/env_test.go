package config

import (
	"os"
	"testing"
)

func TestEnvLoader(t *testing.T) {
	// Save original env values to avoid side effects
	originalEnv := make(map[string]string)
	keys := []string{"GROQ_API_KEY", "GITHUB_TOKEN", "PR_NUMBER", "REPO_NAME", "COMMIT_SHA", "AI_MODEL", "LANGUAGE", "REVIEW_INSTRUCTIONS", "TEMPERATURE", "EXCLUDE_PATHS", "INCLUDE_PATHS", "MAX_DIFF_TOKENS", "MIN_CONFIDENCE"}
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

	// Start from a clean slate so an ambient value for an optional variable
	// (e.g. a stray MAX_DIFF_TOKENS in the runner's environment) cannot leak
	// into subtests that don't set it and cause environment-dependent failures.
	for _, k := range []string{"AI_MODEL", "LANGUAGE", "REVIEW_INSTRUCTIONS", "TEMPERATURE", "EXCLUDE_PATHS", "INCLUDE_PATHS", "MAX_DIFF_TOKENS", "MIN_CONFIDENCE"} {
		os.Unsetenv(k)
	}

	loader := NewEnvLoader()

	t.Run("ValidConfig", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")
		os.Setenv("AI_MODEL", "llama-3.3-70b-versatile")

		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.GroqAPIKey != "gsk_test" || cfg.PRNumber != 42 || cfg.RepoName != "org/repo" || cfg.CommitSHA != "sha123" || cfg.AIModel != "llama-3.3-70b-versatile" {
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
		if cfg.AIModel != "llama-3.3-70b-versatile" {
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

	t.Run("DefaultLanguageAndTemperature", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")
		os.Unsetenv("LANGUAGE")
		os.Unsetenv("REVIEW_INSTRUCTIONS")
		os.Unsetenv("TEMPERATURE")

		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.Language != "en" {
			t.Errorf("expected default language 'en', got %q", cfg.Language)
		}
		if cfg.Temperature != 0 {
			t.Errorf("expected default temperature 0, got %v", cfg.Temperature)
		}
		if cfg.ReviewInstructions != "" {
			t.Errorf("expected empty review instructions, got %q", cfg.ReviewInstructions)
		}
	})

	t.Run("CustomOptionalFields", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")
		os.Setenv("LANGUAGE", "id")
		os.Setenv("REVIEW_INSTRUCTIONS", "Focus on SQL injection.")
		os.Setenv("TEMPERATURE", "0.5")

		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.Language != "id" {
			t.Errorf("expected language 'id', got %q", cfg.Language)
		}
		if cfg.ReviewInstructions != "Focus on SQL injection." {
			t.Errorf("unexpected review instructions: %q", cfg.ReviewInstructions)
		}
		if cfg.Temperature != 0.5 {
			t.Errorf("expected temperature 0.5, got %v", cfg.Temperature)
		}
	})

	t.Run("InvalidTemperature", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")

		// "NaN" parses without error but must still be rejected by the range
		// guard; otherwise it silently reaches the AI payload and fails at marshal.
		for _, bad := range []string{"abc", "-0.5", "2.5", "NaN"} {
			os.Setenv("TEMPERATURE", bad)
			if _, err := loader.Load(); err == nil {
				t.Errorf("expected error for TEMPERATURE %q, got nil", bad)
			}
		}
		os.Unsetenv("TEMPERATURE")
	})

	t.Run("MaxDiffTokens", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")

		// Default when unset.
		os.Unsetenv("MAX_DIFF_TOKENS")
		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.MaxDiffTokens != 8000 {
			t.Errorf("expected default 8000, got %d", cfg.MaxDiffTokens)
		}

		// Valid custom value.
		os.Setenv("MAX_DIFF_TOKENS", "12000")
		cfg, err = loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.MaxDiffTokens != 12000 {
			t.Errorf("expected 12000, got %d", cfg.MaxDiffTokens)
		}

		// Invalid values must error.
		for _, bad := range []string{"abc", "0", "-100"} {
			os.Setenv("MAX_DIFF_TOKENS", bad)
			if _, err := loader.Load(); err == nil {
				t.Errorf("expected error for MAX_DIFF_TOKENS %q, got nil", bad)
			}
		}
		os.Unsetenv("MAX_DIFF_TOKENS")
	})

	t.Run("ExcludeAndIncludePaths", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")
		os.Setenv("EXCLUDE_PATHS", "migrations/, testdata/\nvendor-extra/")
		os.Setenv("INCLUDE_PATHS", "internal/")

		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		wantExclude := []string{"migrations/", "testdata/", "vendor-extra/"}
		if len(cfg.ExcludePaths) != len(wantExclude) {
			t.Fatalf("expected %d exclude paths, got %v", len(wantExclude), cfg.ExcludePaths)
		}
		for i, w := range wantExclude {
			if cfg.ExcludePaths[i] != w {
				t.Errorf("exclude[%d]: expected %q, got %q", i, w, cfg.ExcludePaths[i])
			}
		}
		if len(cfg.IncludePaths) != 1 || cfg.IncludePaths[0] != "internal/" {
			t.Errorf("unexpected include paths: %v", cfg.IncludePaths)
		}

		os.Unsetenv("EXCLUDE_PATHS")
		os.Unsetenv("INCLUDE_PATHS")
	})

	t.Run("MinConfidence", func(t *testing.T) {
		os.Setenv("GROQ_API_KEY", "gsk_test")
		os.Setenv("GITHUB_TOKEN", "gh_test")
		os.Setenv("PR_NUMBER", "42")
		os.Setenv("REPO_NAME", "org/repo")
		os.Setenv("COMMIT_SHA", "sha123")

		// Default when unset.
		os.Unsetenv("MIN_CONFIDENCE")
		cfg, err := loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.MinConfidence != 75 {
			t.Errorf("expected default 75, got %d", cfg.MinConfidence)
		}

		// Valid custom value.
		os.Setenv("MIN_CONFIDENCE", "90")
		cfg, err = loader.Load()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.MinConfidence != 90 {
			t.Errorf("expected 90, got %d", cfg.MinConfidence)
		}

		// Invalid values must error.
		for _, bad := range []string{"abc", "-1", "101"} {
			os.Setenv("MIN_CONFIDENCE", bad)
			if _, err := loader.Load(); err == nil {
				t.Errorf("expected error for MIN_CONFIDENCE %q, got nil", bad)
			}
		}
		os.Unsetenv("MIN_CONFIDENCE")
	})
}
