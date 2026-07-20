package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

func TestCleanJSONResponse(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "No markdown",
			input:    `{"comments":[]}`,
			expected: `{"comments":[]}`,
		},
		{
			name:     "Markdown with json",
			input:    "```json\n{\"comments\":[]}\n```",
			expected: `{"comments":[]}`,
		},
		{
			name:     "Markdown without json",
			input:    "```\n{\"comments\":[]}\n```",
			expected: `{"comments":[]}`,
		},
		{
			name:     "Whitespace",
			input:    "   \n```json\n{\"comments\":[]}\n``` \n  ",
			expected: `{"comments":[]}`,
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
						"content": "{\"comments\": [{\"file_path\": \"main.go\", \"line\": 10, \"comment\": \"Consider renaming this variable.\"}]}"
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

		client := NewGroqClient(server.URL, 5*time.Second)

		cfg := &domain.Config{
			GroqAPIKey: "gsk_test",
			AIModel:    "llama-test",
		}

		comments, err := client.GetReviews(cfg, "diff --git a/main.go b/main.go...")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(comments) != 1 || comments[0].FilePath != "main.go" || comments[0].Line != 10 || comments[0].Comment != "Consider renaming this variable." {
			t.Errorf("unexpected comments result: %+v", comments)
		}
	})

	t.Run("APIError", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("invalid model or api key"))
		}))
		defer server.Close()

		client := NewGroqClient(server.URL, 5*time.Second)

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
