package domain

type AIComment struct {
	FilePath string `json:"file_path"`
	Line     int    `json:"line"`
	Comment  string `json:"comment"`
}

type GitHubComment struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Side string `json:"side"`
	Body string `json:"body"`
}

type DiffParser interface {
	ParseModifiedLines(diff string) map[string]map[int]bool
	FilterDiff(diff string, excludePaths, includePaths []string) string
	ChunkDiff(diff string, maxTokens int) []string
}

type AIClient interface {
	GetReviews(cfg *Config, diff string) ([]AIComment, error)
}

type GitHubClient interface {
	FetchPRDiff(cfg *Config) (string, error)
	SubmitPRReview(cfg *Config, comments []AIComment, summaryBody string) error
	FetchReviewThreads(cfg *Config) ([]ReviewThread, error)
	ResolveReviewThread(cfg *Config, threadID string) error
	UnresolveReviewThread(cfg *Config, threadID string) error
}

// ReviewThread represents a bot-authored review thread already on a PR.
// It is anchored to the thread's root comment (Path, Line, Body).
type ReviewThread struct {
	ThreadID   string
	Path       string
	Line       int
	Body       string
	IsResolved bool
}
