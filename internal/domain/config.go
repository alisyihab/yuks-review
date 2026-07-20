package domain

type Config struct {
	GroqAPIKey  string
	GitHubToken string
	PRNumber    int
	RepoName    string
	CommitSHA   string
	AIModel     string
}

type ConfigLoader interface {
	Load() (*Config, error)
}
