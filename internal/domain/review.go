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
	FilterDiff(diff string) string
	ChunkDiff(diff string, maxTokens int) []string
}

type AIClient interface {
	GetReviews(cfg *Config, diff string) ([]AIComment, error)
}

type GitHubClient interface {
	FetchPRDiff(cfg *Config) (string, error)
	SubmitPRReview(cfg *Config, comments []AIComment) error
}
