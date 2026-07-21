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
	filteredDiff := u.diffParser.FilterDiff(rawDiff)
	if strings.TrimSpace(filteredDiff) == "" {
		fmt.Println("No code changes to review. Exiting gracefully.")
		return nil
	}

	fmt.Println("Sending diff to AI Client for review...")

	// Split diff into chunks that fit within the token limit.
	// Reserve ~4000 tokens for the system prompt + response, leaving ~8000 for diff content.
	const maxDiffTokens = 8000
	diffChunks := u.diffParser.ChunkDiff(filteredDiff, maxDiffTokens)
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
		if fileLines, ok := modifiedLines[comment.FilePath]; ok {
			if fileLines[comment.Line] {
				validComments = append(validComments, comment)
			} else {
				fmt.Printf("Filtered out comment on unmodified line: %s:%d\n", comment.FilePath, comment.Line)
			}
		} else {
			fmt.Printf("Filtered out comment on unmodified file: %s:%d\n", comment.FilePath, comment.Line)
		}
	}

	// Fetch existing bot review comments for dedup and auto-resolve
	existingComments, err := u.ghClient.FetchReviewComments(cfg)
	if err != nil {
		// Non-fatal: if we can't fetch existing comments, just submit all new ones
		fmt.Printf("Warning: could not fetch existing comments: %v\n", err)
		existingComments = nil
	}

	// Auto-resolve outdated: delete bot comments on lines no longer modified
	for _, ec := range existingComments {
		fileLines, fileExists := modifiedLines[ec.Path]
		if !fileExists || !fileLines[ec.Line] {
			fmt.Printf("Auto-resolving outdated comment on %s:%d\n", ec.Path, ec.Line)
			if delErr := u.ghClient.DeleteReviewComment(cfg, ec.ID); delErr != nil {
				fmt.Printf("Warning: failed to delete outdated comment %d: %v\n", ec.ID, delErr)
			}
		}
	}

	// Deduplicate: skip new comments where an identical one already exists
	existingSet := make(map[string]bool)
	for _, ec := range existingComments {
		key := fmt.Sprintf("%s:%d:%s", ec.Path, ec.Line, ec.Body)
		existingSet[key] = true
	}

	var newComments []domain.AIComment
	for _, vc := range validComments {
		key := fmt.Sprintf("%s:%d:%s", vc.FilePath, vc.Line, vc.Comment)
		if existingSet[key] {
			fmt.Printf("Skipping duplicate comment on %s:%d\n", vc.FilePath, vc.Line)
			continue
		}
		newComments = append(newComments, vc)
	}

	fmt.Printf("New comments to submit: %d (skipped %d duplicates)\n", len(newComments), len(validComments)-len(newComments))

	fmt.Println("Submitting review comments to GitHub...")
	err = u.ghClient.SubmitPRReview(cfg, newComments)
	if err != nil {
		return fmt.Errorf("failed to submit review: %w", err)
	}

	return nil
}
