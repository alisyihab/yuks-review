package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

func TestFetchPRDiff(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "Bearer gh_test" {
				t.Errorf("expected Authorization header 'Bearer gh_test', got '%s'", auth)
			}
			accept := r.Header.Get("Accept")
			if accept != "application/vnd.github.diff" {
				t.Errorf("expected Accept header 'application/vnd.github.diff', got '%s'", accept)
			}
			userAgent := r.Header.Get("User-Agent")
			if userAgent != "senvia-reviewer-action" {
				t.Errorf("expected User-Agent header 'senvia-reviewer-action', got '%s'", userAgent)
			}

			expectedPath := "/repos/org/repo/pulls/42"
			if r.URL.Path != expectedPath {
				t.Errorf("expected path '%s', got '%s'", expectedPath, r.URL.Path)
			}

			w.WriteHeader(http.StatusOK)
			w.Write([]byte("diff --git a/main.go b/main.go..."))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		cfg := &domain.Config{
			GitHubToken: "gh_test",
			RepoName:    "org/repo",
			PRNumber:    42,
		}

		diff, err := client.FetchPRDiff(cfg)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		expectedDiff := "diff --git a/main.go b/main.go..."
		if diff != expectedDiff {
			t.Errorf("expected diff '%s', got '%s'", expectedDiff, diff)
		}
	})

	t.Run("APIError", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("Not Found"))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		cfg := &domain.Config{
			GitHubToken: "gh_test",
			RepoName:    "org/repo",
			PRNumber:    42,
		}

		_, err := client.FetchPRDiff(cfg)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "github api returned status 404") {
			t.Errorf("expected 404 status error message, got: %v", err)
		}
	})
}

func TestSubmitPRReview(t *testing.T) {
	t.Run("EmptyComments", func(t *testing.T) {
		client := NewClient("https://api.github.com", 5*time.Second)
		cfg := &domain.Config{
			GitHubToken: "gh_test",
			RepoName:    "org/repo",
			PRNumber:    42,
		}
		err := client.SubmitPRReview(cfg, nil, "")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("Success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "Bearer gh_test" {
				t.Errorf("expected Authorization header 'Bearer gh_test', got '%s'", auth)
			}
			accept := r.Header.Get("Accept")
			if accept != "application/vnd.github+json" {
				t.Errorf("expected Accept header 'application/vnd.github+json', got '%s'", accept)
			}
			userAgent := r.Header.Get("User-Agent")
			if userAgent != "senvia-reviewer-action" {
				t.Errorf("expected User-Agent header 'senvia-reviewer-action', got '%s'", userAgent)
			}

			expectedPath := "/repos/org/repo/pulls/42/reviews"
			if r.URL.Path != expectedPath {
				t.Errorf("expected path '%s', got '%s'", expectedPath, r.URL.Path)
			}

			var reqPayload struct {
				CommitSHA string                 `json:"commit_id"`
				Event     string                 `json:"event"`
				Comments  []domain.GitHubComment `json:"comments"`
				Body      string                 `json:"body"`
			}
			if err := json.NewDecoder(r.Body).Decode(&reqPayload); err != nil {
				t.Errorf("failed to decode request body: %v", err)
			} else {
				expectedBody := "Automated summary banner."
				if reqPayload.Body != expectedBody {
					t.Errorf("expected Body '%s', got '%s'", expectedBody, reqPayload.Body)
				}
				if reqPayload.CommitSHA != "abcdef" {
					t.Errorf("expected CommitSHA 'abcdef', got '%s'", reqPayload.CommitSHA)
				}
				if reqPayload.Event != "COMMENT" {
					t.Errorf("expected Event 'COMMENT', got '%s'", reqPayload.Event)
				}
				if len(reqPayload.Comments) != 1 {
					t.Errorf("expected 1 comment, got %d", len(reqPayload.Comments))
				} else {
					c := reqPayload.Comments[0]
					if c.Path != "main.go" {
						t.Errorf("expected comment path 'main.go', got '%s'", c.Path)
					}
					if c.Line != 10 {
						t.Errorf("expected comment line 10, got %d", c.Line)
					}
					if c.Side != "RIGHT" {
						t.Errorf("expected comment side 'RIGHT', got '%s'", c.Side)
					}
					if !strings.Contains(c.Body, "Fix this bug") {
						t.Errorf("expected comment body to contain 'Fix this bug', got '%s'", c.Body)
					}
					if !strings.Contains(c.Body, "High") || !strings.Contains(c.Body, "Bug") {
						t.Errorf("expected comment body to include severity/category badge, got '%s'", c.Body)
					}
				}
			}

			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"id":123}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		cfg := &domain.Config{
			GitHubToken: "gh_test",
			RepoName:    "org/repo",
			PRNumber:    42,
			CommitSHA:   "abcdef",
		}

		comments := []domain.AIComment{
			{Path: "main.go", Line: 10, Severity: domain.SeverityHigh, Category: domain.CategoryBug, Title: "Bug", Body: "Fix this bug", Confidence: 90},
		}

		err := client.SubmitPRReview(cfg, comments, "Automated summary banner.")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("APIError", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Bad Request"))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		cfg := &domain.Config{
			GitHubToken: "gh_test",
			RepoName:    "org/repo",
			PRNumber:    42,
			CommitSHA:   "abcdef",
		}

		comments := []domain.AIComment{
			{Path: "main.go", Line: 10, Severity: domain.SeverityHigh, Category: domain.CategoryBug, Title: "Bug", Body: "Fix this bug", Confidence: 90},
		}

		err := client.SubmitPRReview(cfg, comments, "")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "github api reviews error 400") {
			t.Errorf("expected 400 status error message, got: %v", err)
		}
	})
}

func TestFetchReviewThreads(t *testing.T) {
	cfg := &domain.Config{GitHubToken: "gh_test", RepoName: "org/repo", PRNumber: 42}

	t.Run("PaginatesAndFiltersBots", func(t *testing.T) {
		page := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/graphql" {
				t.Errorf("expected path /graphql, got %s", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if auth := r.Header.Get("Authorization"); auth != "Bearer gh_test" {
				t.Errorf("expected Bearer gh_test, got %s", auth)
			}

			var body struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode request: %v", err)
			}

			w.WriteHeader(http.StatusOK)
			if page == 0 {
				// First page: one bot thread + one human thread (filtered out), more pages follow.
				if body.Variables["cursor"] != nil {
					t.Errorf("expected nil cursor on first page, got %v", body.Variables["cursor"])
				}
				w.Write([]byte(`{"data":{"repository":{"pullRequest":{"reviewThreads":{
					"pageInfo":{"hasNextPage":true,"endCursor":"CURSOR1"},
					"nodes":[
						{"id":"T1","isResolved":false,"comments":{"nodes":[{"body":"bot bug","path":"main.go","line":10,"author":{"login":"github-actions[bot]"}}]}},
						{"id":"T2","isResolved":false,"comments":{"nodes":[{"body":"human note","path":"main.go","line":11,"author":{"login":"alice"}}]}}
					]
				}}}}}`))
			} else {
				// Second page: one resolved bot thread with a null line, no more pages.
				if body.Variables["cursor"] != "CURSOR1" {
					t.Errorf("expected cursor CURSOR1 on second page, got %v", body.Variables["cursor"])
				}
				w.Write([]byte(`{"data":{"repository":{"pullRequest":{"reviewThreads":{
					"pageInfo":{"hasNextPage":false,"endCursor":""},
					"nodes":[
						{"id":"T3","isResolved":true,"comments":{"nodes":[{"body":"outdated","path":"main.go","line":null,"author":{"login":"github-actions[bot]"}}]}}
					]
				}}}}}`))
			}
			page++
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		threads, err := client.FetchReviewThreads(cfg)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if page != 2 {
			t.Errorf("expected 2 pages fetched, got %d", page)
		}
		if len(threads) != 2 {
			t.Fatalf("expected 2 bot threads, got %d: %+v", len(threads), threads)
		}
		if threads[0].ThreadID != "T1" || threads[0].Line != 10 || threads[0].Body != "bot bug" {
			t.Errorf("unexpected first thread: %+v", threads[0])
		}
		if threads[1].ThreadID != "T3" || threads[1].Line != 0 || !threads[1].IsResolved {
			t.Errorf("unexpected second thread (null line -> 0, resolved): %+v", threads[1])
		}
	})

	t.Run("GraphQLError", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"errors":[{"message":"Could not resolve to a Repository"}]}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		_, err := client.FetchReviewThreads(cfg)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "Could not resolve to a Repository") {
			t.Errorf("expected graphql error message, got: %v", err)
		}
	})

	t.Run("InvalidRepoName", func(t *testing.T) {
		client := NewClient("https://api.github.com", 5*time.Second)
		_, err := client.FetchReviewThreads(&domain.Config{RepoName: "no-slash"})
		if err == nil || !strings.Contains(err.Error(), "invalid repository name") {
			t.Fatalf("expected invalid repo name error, got: %v", err)
		}
	})
}

func TestResolveUnresolveReviewThread(t *testing.T) {
	cfg := &domain.Config{GitHubToken: "gh_test", RepoName: "org/repo", PRNumber: 42}

	t.Run("ResolveSuccess", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if !strings.Contains(body.Query, "resolveReviewThread") {
				t.Errorf("expected resolveReviewThread mutation, got %s", body.Query)
			}
			if body.Variables["threadId"] != "T9" {
				t.Errorf("expected threadId T9, got %v", body.Variables["threadId"])
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data":{"resolveReviewThread":{"thread":{"id":"T9"}}}}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		if err := client.ResolveReviewThread(cfg, "T9"); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("UnresolveSuccess", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if !strings.Contains(body.Query, "unresolveReviewThread") {
				t.Errorf("expected unresolveReviewThread mutation, got %s", body.Query)
			}
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data":{"unresolveReviewThread":{"thread":{"id":"T9"}}}}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		if err := client.UnresolveReviewThread(cfg, "T9"); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("MutationError", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"errors":[{"message":"Resource not accessible by integration"}]}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, 5*time.Second)
		err := client.ResolveReviewThread(cfg, "T9")
		if err == nil || !strings.Contains(err.Error(), "Resource not accessible") {
			t.Fatalf("expected mutation error, got: %v", err)
		}
	})
}
