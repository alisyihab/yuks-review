package usecase

import (
	"errors"
	"strings"
	"testing"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

type mockConfigLoader struct {
	cfg *domain.Config
	err error
}

func (m *mockConfigLoader) Load() (*domain.Config, error) {
	return m.cfg, m.err
}

type mockDiffParser struct {
	modifiedLines map[string]map[int]bool
	filteredDiff  string
}

func (m *mockDiffParser) ParseModifiedLines(diff string) map[string]map[int]bool {
	return m.modifiedLines
}

func (m *mockDiffParser) FilterDiff(diff string, excludePaths, includePaths []string) string {
	return m.filteredDiff
}

func (m *mockDiffParser) ChunkDiff(diff string, maxTokens int) []string {
	if diff == "" {
		return nil
	}
	return []string{diff}
}

type mockAIClient struct {
	comments []domain.AIComment
	err      error
	called   bool
}

func (m *mockAIClient) GetReviews(cfg *domain.Config, diff string) ([]domain.AIComment, error) {
	m.called = true
	return m.comments, m.err
}

type mockGitHubClient struct {
	diff               string
	fetchErr           error
	submittedComments  []domain.AIComment
	submittedSummary   string
	submitErr          error
	submitCalled       bool
	existingThreads    []domain.ReviewThread
	fetchThreadsErr    error
	resolvedThreadIDs  []string
	unresolvedThreadID []string
}

func (m *mockGitHubClient) FetchPRDiff(cfg *domain.Config) (string, error) {
	return m.diff, m.fetchErr
}

func (m *mockGitHubClient) SubmitPRReview(cfg *domain.Config, comments []domain.AIComment, summaryBody string) error {
	m.submitCalled = true
	m.submittedComments = comments
	m.submittedSummary = summaryBody
	return m.submitErr
}

func (m *mockGitHubClient) FetchReviewThreads(cfg *domain.Config) ([]domain.ReviewThread, error) {
	return m.existingThreads, m.fetchThreadsErr
}

func (m *mockGitHubClient) ResolveReviewThread(cfg *domain.Config, threadID string) error {
	m.resolvedThreadIDs = append(m.resolvedThreadIDs, threadID)
	return nil
}

func (m *mockGitHubClient) UnresolveReviewThread(cfg *domain.Config, threadID string) error {
	m.unresolvedThreadID = append(m.unresolvedThreadID, threadID)
	return nil
}

func TestReviewUseCase_Execute(t *testing.T) {
	defaultCfg := &domain.Config{
		PRNumber:      42,
		RepoName:      "org/repo",
		MaxDiffTokens: 8000,
	}

	t.Run("Success with comment filtering", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {
					10: true,
					11: true,
				},
				"helper.go": {
					5: true,
				},
			},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{Path: "main.go", Line: 10, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Valid comment", Confidence: 90},
				{Path: "main.go", Line: 12, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Hallucinated comment on unmodified line", Confidence: 90},
				{Path: "other.go", Line: 5, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Hallucinated comment on unmodified file", Confidence: 90},
			},
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if !ai.called {
			t.Error("expected AI client to be called")
		}
		if !gh.submitCalled {
			t.Error("expected SubmitPRReview to be called")
		}

		if len(gh.submittedComments) != 1 {
			t.Fatalf("expected 1 submitted comment, got %d", len(gh.submittedComments))
		}
		if gh.submittedComments[0].Path != "main.go" || gh.submittedComments[0].Line != 10 {
			t.Errorf("unexpected submitted comment: %+v", gh.submittedComments[0])
		}
		// The summary body always reflects the current findings.
		if !strings.Contains(gh.submittedSummary, "Senvia AI Review Summary") {
			t.Errorf("expected summary body to be generated, got %q", gh.submittedSummary)
		}
		if !strings.Contains(gh.submittedSummary, "Medium: 1") {
			t.Errorf("expected summary to count the 1 valid medium finding, got %q", gh.submittedSummary)
		}
	})

	t.Run("Config Error", func(t *testing.T) {
		cl := &mockConfigLoader{err: errors.New("config error")}
		dp := &mockDiffParser{}
		ai := &mockAIClient{}
		gh := &mockGitHubClient{}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("Fetch Diff Error", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{}
		ai := &mockAIClient{}
		gh := &mockGitHubClient{fetchErr: errors.New("fetch diff error")}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("Empty Diff Graceful Exit", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "   \n\t  ",
		}
		ai := &mockAIClient{}
		gh := &mockGitHubClient{
			diff: "raw empty diff",
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if ai.called {
			t.Error("expected AI client NOT to be called")
		}
		if gh.submitCalled {
			t.Error("expected SubmitPRReview NOT to be called")
		}
	})

	t.Run("AI Client Error", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
		}
		ai := &mockAIClient{err: errors.New("ai error")}
		gh := &mockGitHubClient{
			diff: "raw diff content",
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("Submit Review Error", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {10: true},
			},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{Path: "main.go", Line: 10, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Valid comment", Confidence: 90},
			},
		}
		gh := &mockGitHubClient{
			diff:      "raw diff content",
			submitErr: errors.New("submit error"),
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("Deduplication skips identical existing comments", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {10: true, 20: true},
			},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{Path: "main.go", Line: 10, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Fix this bug", Confidence: 90},
				{Path: "main.go", Line: 20, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "New issue found", Confidence: 90},
			},
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingThreads: []domain.ReviewThread{
				{ThreadID: "T100", Path: "main.go", Line: 10, Body: "Fix this bug"},
			},
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Only the new comment should be submitted, duplicate skipped
		if len(gh.submittedComments) != 1 {
			t.Fatalf("expected 1 submitted comment, got %d", len(gh.submittedComments))
		}
		if gh.submittedComments[0].Line != 20 {
			t.Errorf("expected submitted comment on line 20, got %d", gh.submittedComments[0].Line)
		}
		// The summary body is generated on every run, reflecting current findings.
		if !strings.Contains(gh.submittedSummary, "Medium: 2") {
			t.Errorf("expected summary to count both valid medium findings, got %q", gh.submittedSummary)
		}
	})

	t.Run("Auto-resolve resolves outdated bot threads", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {10: true},
			},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{Path: "main.go", Line: 10, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Still an issue", Confidence: 90},
			},
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingThreads: []domain.ReviewThread{
				{ThreadID: "T200", Path: "main.go", Line: 10, Body: "Still an issue"},
				{ThreadID: "T201", Path: "helper.go", Line: 5, Body: "Old comment on fixed file"},
				{ThreadID: "T202", Path: "main.go", Line: 99, Body: "Old comment on fixed line"},
			},
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Threads 201 and 202 should be resolved (outdated)
		if len(gh.resolvedThreadIDs) != 2 {
			t.Fatalf("expected 2 resolved threads, got %d: %v", len(gh.resolvedThreadIDs), gh.resolvedThreadIDs)
		}
		// Thread 200 is still valid (main.go:10 is still reproduced) but is a duplicate
		if len(gh.submittedComments) != 0 {
			t.Fatalf("expected 0 submitted comments (all duplicates), got %d", len(gh.submittedComments))
		}
	})

	t.Run("Auto-resolve resolves fixed comment on still-modified line", func(t *testing.T) {
		// A user commits a fix for a bot comment. The line stays part of the PR
		// diff (still modified), but the fresh AI review no longer flags it.
		// The stale thread must be auto-resolved.
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {10: true},
			},
		}
		ai := &mockAIClient{
			// AI no longer reports any issue: the bug on line 10 was fixed.
			comments: nil,
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingThreads: []domain.ReviewThread{
				{ThreadID: "T300", Path: "main.go", Line: 10, Body: "Fix this bug"},
			},
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(gh.resolvedThreadIDs) != 1 || gh.resolvedThreadIDs[0] != "T300" {
			t.Fatalf("expected thread T300 resolved, got %v", gh.resolvedThreadIDs)
		}
		if len(gh.submittedComments) != 0 {
			t.Fatalf("expected 0 submitted comments, got %d", len(gh.submittedComments))
		}
	})

	t.Run("Already-resolved thread is not re-resolved", func(t *testing.T) {
		// An outdated thread already marked resolved must be left alone.
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff:  "some filtered diff",
			modifiedLines: map[string]map[int]bool{"main.go": {10: true}},
		}
		ai := &mockAIClient{comments: nil}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingThreads: []domain.ReviewThread{
				{ThreadID: "T400", Path: "main.go", Line: 10, Body: "Fix this bug", IsResolved: true},
			},
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		if err := u.Execute(); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(gh.resolvedThreadIDs) != 0 {
			t.Fatalf("expected no resolve calls, got %v", gh.resolvedThreadIDs)
		}
		if len(gh.unresolvedThreadID) != 0 {
			t.Fatalf("expected no unresolve calls, got %v", gh.unresolvedThreadID)
		}
	})

	t.Run("Regressed issue reopens a resolved thread", func(t *testing.T) {
		// A previously resolved thread whose issue the AI flags again must be
		// reopened (unresolved) rather than posted as a brand-new comment.
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff:  "some filtered diff",
			modifiedLines: map[string]map[int]bool{"main.go": {10: true}},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{Path: "main.go", Line: 10, Severity: domain.SeverityMedium, Category: domain.CategoryBug, Title: "Finding", Body: "Fix this bug", Confidence: 90},
			},
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingThreads: []domain.ReviewThread{
				{ThreadID: "T500", Path: "main.go", Line: 10, Body: "Fix this bug", IsResolved: true},
			},
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		if err := u.Execute(); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(gh.unresolvedThreadID) != 1 || gh.unresolvedThreadID[0] != "T500" {
			t.Fatalf("expected thread T500 reopened, got %v", gh.unresolvedThreadID)
		}
		// The comment already exists (reopened), so nothing new is submitted.
		if len(gh.submittedComments) != 0 {
			t.Fatalf("expected 0 submitted comments, got %d", len(gh.submittedComments))
		}
	})

	t.Run("Filters low-confidence and invalid severity/category findings", func(t *testing.T) {
		cfg := &domain.Config{
			PRNumber:      42,
			RepoName:      "org/repo",
			MaxDiffTokens: 8000,
			MinConfidence: 80,
		}
		cl := &mockConfigLoader{cfg: cfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {10: true, 20: true, 30: true},
			},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{Path: "main.go", Line: 10, Severity: domain.SeverityHigh, Category: domain.CategoryBug, Body: "Confident finding", Confidence: 95},
				{Path: "main.go", Line: 20, Severity: domain.SeverityHigh, Category: domain.CategoryBug, Body: "Low confidence finding", Confidence: 50},
				{Path: "main.go", Line: 30, Severity: domain.Severity("made_up"), Category: domain.CategoryBug, Body: "Invalid severity", Confidence: 95},
			},
		}
		gh := &mockGitHubClient{diff: "raw diff content"}

		u := NewReviewUseCase(cl, dp, ai, gh)
		if err := u.Execute(); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(gh.submittedComments) != 1 {
			t.Fatalf("expected 1 submitted comment, got %d: %+v", len(gh.submittedComments), gh.submittedComments)
		}
		if gh.submittedComments[0].Line != 10 {
			t.Errorf("expected only the confident, valid finding on line 10, got %+v", gh.submittedComments[0])
		}
	})
}
