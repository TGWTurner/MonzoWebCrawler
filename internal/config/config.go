package config

type Config struct {
	RootUrl               string
	Retries               int
	RequestTimeoutS       int
	MaxDepth              int
	MaxConcurrentRequests int
}

// Fetch config from the config file
func FetchConfig() (*Config, error) {
	return &Config{}, nil
}
