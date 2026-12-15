package utils

import (
	"flag"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
)

var Flag struct{}

func GetCommandInput() *config.Config {
	return &config.Config{
		RootUrl:               *flag.String("root-url", "", "Root url for starting web crawler with"),
		Retries:               *flag.Int("retries", 2, "Number of times to try fetching a url"),
		RequestTimeoutS:       *flag.Int("timeout", 5, "Request timeout for fetching a url in seconds"),
		MaxDepth:              *flag.Int("max-depth", 0, "Max depth to search from the root url, set to 0 for infinite"),
		MaxConcurrentRequests: *flag.Int("max-requests", 10, "Max number of simultaneous requests"),
	}
}
