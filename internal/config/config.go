package config

type Config struct {
	RootUrl               string
	Retries               int
	RequestTimeoutS       int
	MaxDepth              int
	MaxConcurrentRequests int
}

func FetchConfig() (*Config, error) {
	return &Config{}, nil
}
