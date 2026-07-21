package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

func TestGetReviewsRetry(t *testing.T) {
	t.Run("Retries transient 5xx then succeeds", func(t *testing.T) {
		var calls atomic.Int32
		okBody := `{"choices":[{"message":{"content":"{\"findings\": []}"}}]}`

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) <= 2 {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("temporary failure"))
				return
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(okBody))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second, 3, time.Millisecond)
		cfg := &domain.Config{GroqAPIKey: "gsk_test", AIModel: "llama-test"}

		if _, err := client.GetReviews(cfg, "diff ..."); err != nil {
			t.Fatalf("expected success after retries, got %v", err)
		}
		if got := calls.Load(); got != 3 {
			t.Errorf("expected 3 attempts (2 failures + 1 success), got %d", got)
		}
	})

	t.Run("Does not retry non-retryable 4xx", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("bad request"))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second, 3, time.Millisecond)
		cfg := &domain.Config{GroqAPIKey: "gsk_test", AIModel: "llama-test"}

		if _, err := client.GetReviews(cfg, "diff ..."); err == nil {
			t.Fatal("expected error on 400, got nil")
		}
		if got := calls.Load(); got != 1 {
			t.Errorf("expected exactly 1 attempt (no retry on 400), got %d", got)
		}
	})

	t.Run("Gives up after exhausting retries", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("rate limited"))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second, 2, time.Millisecond)
		cfg := &domain.Config{GroqAPIKey: "gsk_test", AIModel: "llama-test"}

		_, err := client.GetReviews(cfg, "diff ...")
		if err == nil {
			t.Fatal("expected error after exhausting retries, got nil")
		}
		if !strings.Contains(err.Error(), "groq api error 429") {
			t.Errorf("expected 429 error, got %v", err)
		}
		if got := calls.Load(); got != 3 {
			t.Errorf("expected 3 attempts (1 + 2 retries), got %d", got)
		}
	})
}

func TestCleanJSONResponse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "No markdown",
			input:    `{"findings":[]}`,
			expected: `{"findings":[]}`,
		},
		{
			name:     "Markdown with json",
			input:    "```json\n{\"findings\":[]}\n```",
			expected: `{"findings":[]}`,
		},
		{
			name:     "Markdown without json",
			input:    "```\n{\"findings\":[]}\n```",
			expected: `{"findings":[]}`,
		},
		{
			name:     "Whitespace",
			input:    "   \n```json\n{\"findings\":[]}\n``` \n  ",
			expected: `{"findings":[]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanJSONResponse(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGetReviews(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockResponse := `{
			"choices": [
				{
					"message": {
						"content": "{\"findings\": [{\"path\": \"main.go\", \"line\": 10, \"severity\": \"low\", \"category\": \"readability\", \"title\": \"Naming\", \"body\": \"Consider renaming this variable.\", \"confidence\": 90}]}"
					}
				}
			]
		}`

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "Bearer gsk_test" {
				t.Errorf("expected Authorization header 'Bearer gsk_test', got '%s'", auth)
			}
			contentType := r.Header.Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("expected Content-Type 'application/json', got '%s'", contentType)
			}

			// Verify request payload
			var payload struct {
				Model          string              `json:"model"`
				ResponseFormat map[string]string   `json:"response_format"`
				Messages       []map[string]string `json:"messages"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("failed to decode request body: %v", err)
				return
			}

			if payload.Model != "llama-test" {
				t.Errorf("expected model 'llama-test', got '%s'", payload.Model)
			}
			if payload.ResponseFormat["type"] != "json_object" {
				t.Errorf("expected response_format type 'json_object', got '%s'", payload.ResponseFormat["type"])
			}
			if len(payload.Messages) != 2 || payload.Messages[0]["role"] != "system" || payload.Messages[1]["role"] != "user" {
				t.Errorf("unexpected messages: %+v", payload.Messages)
			}

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(mockResponse))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second, 0, 0)

		cfg := &domain.Config{
			GroqAPIKey: "gsk_test",
			AIModel:    "llama-test",
		}

		comments, err := client.GetReviews(cfg, "diff --git a/main.go b/main.go...")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(comments) != 1 || comments[0].Path != "main.go" || comments[0].Line != 10 || comments[0].Body != "Consider renaming this variable." {
			t.Errorf("unexpected comments result: %+v", comments)
		}
		if comments[0].Severity != domain.SeverityLow || comments[0].Category != domain.CategoryReadability || comments[0].Confidence != 90 {
			t.Errorf("unexpected severity/category/confidence: %+v", comments[0])
		}
	})

	t.Run("LanguageInstructionsAndTemperature", func(t *testing.T) {
		mockResponse := `{"choices":[{"message":{"content":"{\"findings\": []}"}}]}`

		var gotSystemPrompt string
		var gotTemperature float64
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload struct {
				Temperature float64             `json:"temperature"`
				Messages    []map[string]string `json:"messages"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("failed to decode request body: %v", err)
				return
			}
			gotTemperature = payload.Temperature
			if len(payload.Messages) > 0 {
				gotSystemPrompt = payload.Messages[0]["content"]
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(mockResponse))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second, 0, 0)
		cfg := &domain.Config{
			GroqAPIKey:         "gsk_test",
			AIModel:            "llama-test",
			Language:           "id",
			ReviewInstructions: "Prioritize security issues.",
			Temperature:        0.5,
		}

		if _, err := client.GetReviews(cfg, "diff ..."); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if gotTemperature != 0.5 {
			t.Errorf("expected temperature 0.5 in payload, got %v", gotTemperature)
		}
		if !strings.Contains(gotSystemPrompt, "Indonesian") {
			t.Errorf("expected system prompt to request Indonesian, got %q", gotSystemPrompt)
		}
		if !strings.Contains(gotSystemPrompt, "Prioritize security issues.") {
			t.Errorf("expected system prompt to include review instructions, got %q", gotSystemPrompt)
		}
	})

	t.Run("APIError", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("invalid model or api key"))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second, 0, 0)

		cfg := &domain.Config{
			GroqAPIKey: "gsk_test",
			AIModel:    "llama-test",
		}

		_, err := client.GetReviews(cfg, "diff ...")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "groq api error 400: invalid model or api key") {
			t.Errorf("expected 400 status error, got: %v", err)
		}
	})
}
