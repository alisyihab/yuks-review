package usecase

import (
	"errors"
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

func (m *mockDiffParser) FilterDiff(diff string) string {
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
	diff              string
	fetchErr          error
	submittedComments []domain.AIComment
	submitErr         error
	submitCalled      bool
	existingComments  []domain.ExistingComment
	fetchCommentsErr  error
	deletedCommentIDs []int64
}

func (m *mockGitHubClient) FetchPRDiff(cfg *domain.Config) (string, error) {
	return m.diff, m.fetchErr
}

func (m *mockGitHubClient) SubmitPRReview(cfg *domain.Config, comments []domain.AIComment) error {
	m.submitCalled = true
	m.submittedComments = comments
	return m.submitErr
}

func (m *mockGitHubClient) FetchReviewComments(cfg *domain.Config) ([]domain.ExistingComment, error) {
	return m.existingComments, m.fetchCommentsErr
}

func (m *mockGitHubClient) DeleteReviewComment(cfg *domain.Config, commentID int64) error {
	m.deletedCommentIDs = append(m.deletedCommentIDs, commentID)
	return nil
}

func TestReviewUseCase_Execute(t *testing.T) {
	defaultCfg := &domain.Config{
		PRNumber: 42,
		RepoName: "org/repo",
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
				{FilePath: "main.go", Line: 10, Comment: "Valid comment"},
				{FilePath: "main.go", Line: 12, Comment: "Hallucinated comment on unmodified line"},
				{FilePath: "other.go", Line: 5, Comment: "Hallucinated comment on unmodified file"},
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
		if gh.submittedComments[0].FilePath != "main.go" || gh.submittedComments[0].Line != 10 {
			t.Errorf("unexpected submitted comment: %+v", gh.submittedComments[0])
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
				{FilePath: "main.go", Line: 10, Comment: "Valid comment"},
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
				{FilePath: "main.go", Line: 10, Comment: "Fix this bug"},
				{FilePath: "main.go", Line: 20, Comment: "New issue found"},
			},
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingComments: []domain.ExistingComment{
				{ID: 100, Path: "main.go", Line: 10, Body: "Fix this bug"},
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
	})

	t.Run("Auto-resolve deletes outdated bot comments", func(t *testing.T) {
		cl := &mockConfigLoader{cfg: defaultCfg}
		dp := &mockDiffParser{
			filteredDiff: "some filtered diff",
			modifiedLines: map[string]map[int]bool{
				"main.go": {10: true},
			},
		}
		ai := &mockAIClient{
			comments: []domain.AIComment{
				{FilePath: "main.go", Line: 10, Comment: "Still an issue"},
			},
		}
		gh := &mockGitHubClient{
			diff: "raw diff content",
			existingComments: []domain.ExistingComment{
				{ID: 200, Path: "main.go", Line: 10, Body: "Still an issue"},
				{ID: 201, Path: "helper.go", Line: 5, Body: "Old comment on fixed file"},
				{ID: 202, Path: "main.go", Line: 99, Body: "Old comment on fixed line"},
			},
		}

		u := NewReviewUseCase(cl, dp, ai, gh)
		err := u.Execute()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Comments 201 and 202 should be deleted (outdated)
		if len(gh.deletedCommentIDs) != 2 {
			t.Fatalf("expected 2 deleted comments, got %d", len(gh.deletedCommentIDs))
		}
		// Comment 200 is still valid (main.go:10 is still modified) but is a duplicate
		if len(gh.submittedComments) != 0 {
			t.Fatalf("expected 0 submitted comments (all duplicates), got %d", len(gh.submittedComments))
		}
	})
}
