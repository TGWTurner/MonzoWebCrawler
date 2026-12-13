package config

type Config struct {
	rootUrl         string
	maxDepth        int
	retries         int
	requestTimeoutS int
}

// Function to fetch config from the config file
func FetchConfig() *Config {
	return &Config{}
}

func MakeConfig(rootUrl string, maxDepth int, retries int, requestTimeoutS int) *Config {
	return &Config{
		rootUrl:         rootUrl,
		maxDepth:        maxDepth,
		retries:         retries,
		requestTimeoutS: requestTimeoutS,
	}
}

func (c *Config) RootUrl() string {
	return c.rootUrl
}

func (c *Config) MaxDepth() int {
	return c.maxDepth
}

func (c *Config) Retries() int {
	return c.retries
}

func (c *Config) RequestTimeoutS() int {
	return c.requestTimeoutS
}
