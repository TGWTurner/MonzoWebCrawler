package crawler

import (
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/storage"
)

type Crawler struct {
	config        *config.Config
	storage       *storage.Storage
	fetcher       iFetcher
	waitgroup     *sync.WaitGroup
	parsedRootUrl *url.URL
}

type iFetcher interface {
	FetchLinksFromUrl(url string, fetchFlag chan struct{}) (map[string]struct{}, error)
}

func MakeCrawler(
	conf *config.Config,
	storage *storage.Storage,
	fetcher iFetcher,
	waitgroup *sync.WaitGroup,
) (*Crawler, error) {
	parsedRootUrl, err := url.Parse(conf.RootUrl)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse rootUrl, err: %v", err)
	}

	return &Crawler{
		config:        conf,
		storage:       storage,
		fetcher:       fetcher,
		waitgroup:     waitgroup,
		parsedRootUrl: parsedRootUrl,
	}, nil
}

// Given a link, fetches the link, getting contained links and creates further go routines for each relevant link
func (c *Crawler) Crawl(parentLink string, depth int, fetchFlag chan struct{}) {
	defer c.waitgroup.Done()

	log.Printf("Crawling link: %s", parentLink)

	// Crawl the url for
	links, err := c.fetcher.FetchLinksFromUrl(parentLink, fetchFlag)
	if err != nil {
		log.Printf("Crawler failed to fetch, err: %v", err)
		return
	}

	if len(links) == 0 {
		log.Printf("Sucessfully crawled %s with no links", parentLink)
		return
	}

	log.Printf("Sucessfully crawled %s for %d links", parentLink, len(links))

	for link := range links {
		// If link already in store, dont crawl
		if c.storage.Exists(link) {
			log.Printf("Already crawling link %v, not crawling", link)
			continue
		}

		// If link doenst contain the root url, dont crawl
		parsedLink, err := url.Parse(link)
		if err != nil {
			log.Printf("Failed to parse current link, err: %v", err)
			return
		}

		c.storage.Store(link)
		log.Printf("Found url: %s for the first time", link)

		if c.parsedRootUrl.Host != parsedLink.Host || !strings.Contains(parsedLink.Path, c.parsedRootUrl.Path) {
			log.Printf("Link %v not on root domain, not crawling", link)
			continue
		}

		// If at max depth do not continue
		maxDepth := c.config.MaxDepth
		if maxDepth != 0 {
			if depth+1 >= maxDepth {
				log.Printf("Max crawl depth reached")
				continue
			}
		}

		// Start new go routine to crawl link
		c.waitgroup.Add(1)
		go c.Crawl(link, depth+1, fetchFlag)
	}
}
