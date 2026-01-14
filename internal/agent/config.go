package agent

// Config holds the agent configuration
type Config struct {
	APIKey     string
	Model      string
	MaxTokens  int
	WorkingDir string
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Model:      "claude-sonnet-4-5-20250929",
		MaxTokens:  4096,
		WorkingDir: ".",
	}
}
