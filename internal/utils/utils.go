package utils

import (
	"flag"
	"fmt"
	"log"
	"net/url"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
)

var Flag struct{}

// Extract from flag package provided user inputs, validating url provided
func GetCommandInput() (*config.Config, error) {
	rootUrl := flag.String("url", "", "Root url for starting web crawler with")
	retries := flag.Int("retries", 2, "Number of times to try fetching a url")
	requestTimeoutS := flag.Int("timeout", 5, "Request timeout for fetching a url in seconds")
	maxDepth := flag.Int("max-depth", 0, "Max depth to search from the root url, set to 0 for infinite")
	maxConcurrentrequests := flag.Int("max-requests", 10, "Max number of simultaneous requests")

	flag.Parse()

	if *rootUrl == "" {
		return nil, fmt.Errorf("Setting root-url required for crawler to function")
	}

	parsedUrl, err := url.Parse(*rootUrl)
	if err != nil {
		return nil, fmt.Errorf("Failed to parse provided url, err: %v", err)
	}

	parsedUrl.Scheme = "https"

	log.Println(parsedUrl.Host)

	return &config.Config{
		RootUrl:               parsedUrl.String(),
		Retries:               *retries,
		RequestTimeoutS:       *requestTimeoutS,
		MaxDepth:              *maxDepth,
		MaxConcurrentRequests: *maxConcurrentrequests,
	}, nil
}
