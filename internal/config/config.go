package config

type Config struct {
	RootUrl         string
	MaxDepth        int
	Retries         int
	RequestTimeoutS int
	Workers         int
}

// Fetch config from the config file
func FetchConfig() (*Config, error) {
	return &Config{}, nil
}
