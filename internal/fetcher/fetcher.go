package fetcher

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/utils"
)

type Fetcher struct {
	conf *config.Config
}

// Returns an instance of the fetcher
func MakeFetcher(conf *config.Config) *Fetcher {
	return &Fetcher{
		conf: conf,
	}
}

func (f *Fetcher) FetchLinksFromUrl(url string) (map[string]struct{}, error) {
	res, err := f.fetchWithRetries(url)
	if err != nil {
		log.Print(err)
		return nil, err
	}

	defer res.Body.Close()
	s, _ := io.ReadAll(res.Body) // REMOVE
	log.Print(string(s))         // REMOVE

	links, err := f.extractLinksFromResponse(res)
	if err != nil {
		log.Print(err)
		return nil, err
	}
	log.Print(links)
	return links, nil
}

// Fetch a given url with retries
// Takes valid url string
// Returns http.Response
func (f *Fetcher) fetchWithRetries(url string) (*http.Response, error) {
	client := http.Client{
		Timeout: time.Duration(f.conf.RequestTimeoutS) * time.Second,
	}
	maxRetries := f.conf.Retries

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest("GET", url, nil)

		if err != nil {
			return nil, fmt.Errorf("Attempt %d/%d: Failed to create request %v", attempt, maxRetries, err)
		}

		res, err := client.Do(req)

		if res != nil && res.StatusCode == http.StatusOK {
			log.Printf("Attempt %d/%d: Sucessfully retrieved URL: %s", attempt, maxRetries, url)
			return res, nil
		}

		log.Printf("Attempt %d/%d: Failed to retrieve URL: %s", attempt, maxRetries, url)
	}

	return nil, fmt.Errorf("Attempt %d/%d Failed, not retrying", maxRetries, maxRetries)
}

// Given http response, returns unique map of strings of the links found at that url
func (f *Fetcher) extractLinksFromResponse(res *http.Response) (map[string]struct{}, error) {
	doc, err := goquery.NewDocumentFromReader(res.Body)

	if err != nil {
		log.Printf("Failed to parse request body for URL: %s, err: %v", res.Request.URL, err)
		return nil, err
	}

	// Uses map for easy uniqueness, empty struct to not require any further space
	links := make(map[string]struct{})

	doc.Find("a").Each(func(index int, element *goquery.Selection) {
		if link, exists := element.Attr("href"); exists {
			links[link] = utils.Flag
		}
	})

	return links, nil
}
