package fetcher

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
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

// Given an url, waits for channel availability, fetches url and extracts links from the response
func (f *Fetcher) FetchLinksFromUrl(url string, fetchFlag chan struct{}) (map[string]struct{}, error) {
	fetchFlag <- utils.Flag
	res, err := f.fetchWithRetries(url)
	<-fetchFlag
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	links, err := f.extractLinksFromResponse(res)
	if err != nil {
		return nil, err
	}

	return links, nil
}

// Fetch a given url with retries
func (f *Fetcher) fetchWithRetries(url string) (*http.Response, error) {
	client := http.Client{
		Timeout: time.Duration(f.conf.RequestTimeoutS) * time.Second,
	}
	maxRetries := f.conf.Retries

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0")
		req.Header.Set("Accept", "text/html")

		if err != nil {
			return nil, fmt.Errorf("Attempt %d/%d: Failed to create request %v", attempt, maxRetries, err)
		}

		res, err := client.Do(req)

		if err != nil {
			log.Printf("Attempt %d/%d: Failed to retrieve URL: %s, err: %v", attempt, maxRetries, url, err)
			continue
		}

		if res != nil && res.StatusCode == http.StatusOK {
			log.Printf("Attempt %d/%d: Sucessfully retrieved URL: %s", attempt, maxRetries, url)
			return res, nil
		}

		if res != nil {
			log.Printf("Failed to fetch link: %s, response: %v", url, res)
		}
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

	links := make(map[string]struct{})

	doc.Find("a").Each(func(index int, element *goquery.Selection) {
		if link, exists := element.Attr("href"); exists {
			parsedLink, err := f.parseLink(res.Request.URL.String(), link)

			// Dont error if cnnot parse a given link
			if err != nil {
				log.Print(err)
				return
			}

			links[parsedLink] = utils.Flag
		}
	})

	return links, nil
}

// Given a link and its parent will return fully formed url or error
func (f *Fetcher) parseLink(parentLink string, link string) (string, error) {
	parsedLink, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("Failed to parse link %s, err: %v", link, err)
	}

	// No Scheme so link relative
	if parsedLink.Scheme == "" {
		parentUrl, err := url.Parse(parentLink)
		if err != nil {
			return "", fmt.Errorf("Failed to parse parent link %s, err: %v", parentLink, err)
		}

		parsedLink = parentUrl.ResolveReference(parsedLink)
	}

	// Force https
	parsedLink.Scheme = "https"
	// Remove possible query and fragment
	parsedLink.RawQuery = ""
	parsedLink.Fragment = ""

	return parsedLink.String(), nil
}
