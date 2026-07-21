package domain

type Config struct {
	GroqAPIKey         string
	GitHubToken        string
	PRNumber           int
	RepoName           string
	CommitSHA          string
	AIModel            string
	Language           string
	ReviewInstructions string
	Temperature        float64
	ExcludePaths       []string
	IncludePaths       []string
	MaxDiffTokens      int
	MinConfidence      int
}

type ConfigLoader interface {
	Load() (*Config, error)
}
