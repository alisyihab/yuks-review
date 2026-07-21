package domain

// Severity classifies how serious a finding is.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// Valid reports whether s is one of the known severity levels.
func (s Severity) Valid() bool {
	switch s {
	case SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInfo:
		return true
	}
	return false
}

// Emoji returns the badge used to render this severity in GitHub markdown.
func (s Severity) Emoji() string {
	switch s {
	case SeverityCritical:
		return "🔴"
	case SeverityHigh:
		return "🟠"
	case SeverityMedium:
		return "🟡"
	case SeverityLow:
		return "🔵"
	case SeverityInfo:
		return "💡"
	default:
		return ""
	}
}

// weight is how many points this severity deducts from the health score.
func (s Severity) weight() int {
	switch s {
	case SeverityCritical:
		return 40
	case SeverityHigh:
		return 15
	case SeverityMedium:
		return 5
	case SeverityLow:
		return 2
	case SeverityInfo:
		return 1
	default:
		return 0
	}
}

// Category classifies the engineering concern a finding relates to.
type Category string

const (
	CategorySecurity        Category = "security"
	CategoryBug             Category = "bug"
	CategoryPerformance     Category = "performance"
	CategoryMaintainability Category = "maintainability"
	CategoryArchitecture    Category = "architecture"
	CategoryReadability     Category = "readability"
	CategoryTesting         Category = "testing"
	CategoryReliability     Category = "reliability"
)

// AllCategories lists every known category in a stable display order.
var AllCategories = []Category{
	CategorySecurity,
	CategoryBug,
	CategoryPerformance,
	CategoryMaintainability,
	CategoryArchitecture,
	CategoryReadability,
	CategoryTesting,
	CategoryReliability,
}

// Valid reports whether c is one of the known categories.
func (c Category) Valid() bool {
	switch c {
	case CategorySecurity, CategoryBug, CategoryPerformance, CategoryMaintainability,
		CategoryArchitecture, CategoryReadability, CategoryTesting, CategoryReliability:
		return true
	}
	return false
}

// AIComment is a single finding produced by the AI reviewer.
type AIComment struct {
	Path       string   `json:"path"`
	Line       int      `json:"line"`
	Severity   Severity `json:"severity"`
	Category   Category `json:"category"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Confidence int      `json:"confidence"`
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
