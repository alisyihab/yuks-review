package usecase

import (
	"fmt"
	"strings"

	"github.com/senvia/senvia-reviewer/internal/domain"
)

type ReviewUseCase struct {
	configLoader domain.ConfigLoader
	diffParser   domain.DiffParser
	aiClient     domain.AIClient
	ghClient     domain.GitHubClient
}

func NewReviewUseCase(cl domain.ConfigLoader, dp domain.DiffParser, ai domain.AIClient, gh domain.GitHubClient) *ReviewUseCase {
	return &ReviewUseCase{
		configLoader: cl,
		diffParser:   dp,
		aiClient:     ai,
		ghClient:     gh,
	}
}

func (u *ReviewUseCase) Execute() error {
	cfg, err := u.configLoader.Load()
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	fmt.Printf("Fetching diff for PR #%d in repository %s...\n", cfg.PRNumber, cfg.RepoName)
	rawDiff, err := u.ghClient.FetchPRDiff(cfg)
	if err != nil {
		return fmt.Errorf("failed to fetch diff: %w", err)
	}

	// Filter diff (large diff mitigation)
	filteredDiff := u.diffParser.FilterDiff(rawDiff, cfg.ExcludePaths, cfg.IncludePaths)
	if strings.TrimSpace(filteredDiff) == "" {
		fmt.Println("No code changes to review. Exiting gracefully.")
		return nil
	}

	fmt.Println("Sending diff to AI Client for review...")

	// Split diff into chunks that fit within the configured token budget.
	diffChunks := u.diffParser.ChunkDiff(filteredDiff, cfg.MaxDiffTokens)
	fmt.Printf("Diff split into %d chunk(s) for review.\n", len(diffChunks))

	var aiComments []domain.AIComment
	for i, chunk := range diffChunks {
		fmt.Printf("Reviewing chunk %d/%d...\n", i+1, len(diffChunks))
		comments, err := u.aiClient.GetReviews(cfg, chunk)
		if err != nil {
			return fmt.Errorf("failed to get review for chunk %d: %w", i+1, err)
		}
		aiComments = append(aiComments, comments...)
	}

	// Filter out comments that are on unmodified lines (mitigate AI hallucinations)
	modifiedLines := u.diffParser.ParseModifiedLines(rawDiff)
	var validComments []domain.AIComment
	for _, comment := range aiComments {
		if fileLines, ok := modifiedLines[comment.Path]; ok {
			if fileLines[comment.Line] {
				validComments = append(validComments, comment)
			} else {
				fmt.Printf("Filtered out comment on unmodified line: %s:%d\n", comment.Path, comment.Line)
			}
		} else {
			fmt.Printf("Filtered out comment on unmodified file: %s:%d\n", comment.Path, comment.Line)
		}
	}

	// Drop findings with an unrecognized severity/category (AI schema drift)
	// or below the configured confidence threshold, before they factor into
	// the PR summary or get posted.
	var acceptedComments []domain.AIComment
	for _, vc := range validComments {
		if !vc.Severity.Valid() || !vc.Category.Valid() {
			fmt.Printf("Filtered out finding with invalid severity/category on %s:%d\n", vc.Path, vc.Line)
			continue
		}
		if vc.Confidence < cfg.MinConfidence {
			fmt.Printf("Filtered out low-confidence finding (%d%%) on %s:%d\n", vc.Confidence, vc.Path, vc.Line)
			continue
		}
		acceptedComments = append(acceptedComments, vc)
	}
	validComments = acceptedComments

	// Fetch existing bot review threads for dedup and auto-resolve
	threads, err := u.ghClient.FetchReviewThreads(cfg)
	if err != nil {
		// Non-fatal: if we can't fetch existing threads, just submit all new ones
		fmt.Printf("Warning: could not fetch existing review threads: %v\n", err)
		threads = nil
	}

	// Build the set of comments the current review reproduces (path:line:body).
	// A bot comment is considered "still valid" only if the fresh AI review
	// reproduces it verbatim. Otherwise the underlying issue was fixed, moved,
	// or changed, so the old comment is outdated.
	currentSet := make(map[string]bool)
	for _, vc := range validComments {
		key := fmt.Sprintf("%s:%d:%s", vc.Path, vc.Line, vc.Body)
		currentSet[key] = true
	}

	// Reconcile each existing bot thread against the fresh review:
	//   - reproduced but currently resolved  -> unresolve (the issue regressed)
	//   - not reproduced but still unresolved -> resolve (fixed or outdated)
	// This covers both threads whose line is no longer modified (the AI cannot
	// produce a valid comment there) and threads on lines that are still
	// modified but whose issue has since been fixed. Resolving instead of
	// deleting preserves the review history and lets GitHub collapse the thread.
	for _, th := range threads {
		key := fmt.Sprintf("%s:%d:%s", th.Path, th.Line, th.Body)
		reproduced := currentSet[key]
		switch {
		case reproduced && th.IsResolved:
			fmt.Printf("Reopening regressed comment on %s:%d\n", th.Path, th.Line)
			if uErr := u.ghClient.UnresolveReviewThread(cfg, th.ThreadID); uErr != nil {
				fmt.Printf("Warning: failed to unresolve thread %s: %v\n", th.ThreadID, uErr)
			}
		case !reproduced && !th.IsResolved:
			fmt.Printf("Auto-resolving outdated comment on %s:%d\n", th.Path, th.Line)
			if rErr := u.ghClient.ResolveReviewThread(cfg, th.ThreadID); rErr != nil {
				fmt.Printf("Warning: failed to resolve thread %s: %v\n", th.ThreadID, rErr)
			}
		}
	}

	// Deduplicate: skip new comments where an identical one already exists
	existingSet := make(map[string]bool)
	for _, th := range threads {
		key := fmt.Sprintf("%s:%d:%s", th.Path, th.Line, th.Body)
		existingSet[key] = true
	}

	var newComments []domain.AIComment
	for _, vc := range validComments {
		key := fmt.Sprintf("%s:%d:%s", vc.Path, vc.Line, vc.Body)
		if existingSet[key] {
			fmt.Printf("Skipping duplicate comment on %s:%d\n", vc.Path, vc.Line)
			continue
		}
		newComments = append(newComments, vc)
	}

	fmt.Printf("New comments to submit: %d (skipped %d duplicates)\n", len(newComments), len(validComments)-len(newComments))

	// The summary reflects every currently-valid finding (not just the new
	// ones), so it always describes the PR's current health rather than just
	// this run's delta.
	summary := domain.BuildSummary(validComments)
	summaryBody := formatSummaryBody(summary)

	fmt.Println("Submitting review comments to GitHub...")
	err = u.ghClient.SubmitPRReview(cfg, newComments, summaryBody)
	if err != nil {
		return fmt.Errorf("failed to submit review: %w", err)
	}

	return nil
}

// formatSummaryBody renders a ReviewSummary as the top-level GitHub review
// comment body.
func formatSummaryBody(s domain.ReviewSummary) string {
	stars := s.Score / 20
	starLine := strings.Repeat("★", stars) + strings.Repeat("☆", 5-stars)

	var b strings.Builder
	b.WriteString("## 🤖 Senvia AI Review Summary\n\n")
	fmt.Fprintf(&b, "**Score:** %s (%d/100)\n\n", starLine, s.Score)
	fmt.Fprintf(&b, "**Overall:** %s\n\n", capitalizeWords(s.Overall))
	fmt.Fprintf(&b, "**Recommendation:** %s\n\n", recommendationLabel(s.Recommendation))

	b.WriteString("**Findings**\n\n")
	fmt.Fprintf(&b, "- 🔴 Critical: %d\n", s.Critical)
	fmt.Fprintf(&b, "- 🟠 High: %d\n", s.High)
	fmt.Fprintf(&b, "- 🟡 Medium: %d\n", s.Medium)
	fmt.Fprintf(&b, "- 🔵 Low: %d\n", s.Low)
	fmt.Fprintf(&b, "- 💡 Info: %d\n\n", s.Info)

	if len(s.Categories) > 0 {
		b.WriteString("**Categories**\n\n")
		for _, cat := range domain.AllCategories {
			if n := s.Categories[cat]; n > 0 {
				fmt.Fprintf(&b, "- %s (%d)\n", capitalizeWords(string(cat)), n)
			}
		}
		b.WriteString("\n")
	}

	fmt.Fprintf(&b, "**Overall Assessment**\n\n%s\n", s.OverallComment)
	return b.String()
}

func recommendationLabel(r string) string {
	switch r {
	case domain.RecommendationApprove:
		return "✅ Approve"
	case domain.RecommendationRequestChanges:
		return "🚫 Request Changes"
	default:
		return "💬 Comment"
	}
}

func capitalizeWords(s string) string {
	words := strings.Split(strings.ReplaceAll(s, "_", " "), " ")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
