package fetcher

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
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
		Timeout: time.Duration(f.conf.RequestTimeoutS()) * time.Second,
	}

	for attempt := 1; attempt <= f.conf.Retries(); attempt++ {
		log.Printf("Attempting %d/%d request for URL: %s", attempt, f.conf.Retries(), url)
		req, err := http.NewRequest("GET", url, nil)

		if err != nil {
			return nil, fmt.Errorf("Failed to request for URL: %s, err: %v", url, err)
		}

		res, err := client.Do(req)

		if res != nil && res.StatusCode == http.StatusOK {
			log.Printf("Sucessfully retrieved URL: %s", url)

			byteBody, _ := io.ReadAll(res.Body)
			log.Print(string(byteBody))

			return res, nil
		}

		// if url not found return immediatetly
		if res != nil && res.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("Url %s not found", url)
		}

		if err != nil {
			log.Printf("Failed to fetch URL: %s, with error: %v", url, err)
		}

		log.Printf("Attempt %d/%d failed, retrying for URL: %s", attempt, f.conf.Retries(), url)
	}

	return nil, fmt.Errorf("Failed to fetch url: %s", url)
}

var Flag struct{}

// Given http response, returns unique map of strings of the links found at that url
func (f *Fetcher) extractLinksFromResponse(res *http.Response) (map[string]struct{}, error) {
	doc, err := goquery.NewDocumentFromReader(res.Body)

	if err != nil {
		log.Printf("Failed to parse request body for URL: %s, err: %v", res.Request.URL, err)
		return nil, err
	}

	log.Print(doc)

	// Uses map for easy uniqueness, empty struct to not require any further space
	links := make(map[string]struct{})

	doc.Find("a").Each(func(index int, element *goquery.Selection) {
		log.Print("here")
		if link, exists := element.Attr("href"); exists {
			log.Printf("Found link %s", link)
			links[link] = Flag
		}
	})

	return links, nil
}
