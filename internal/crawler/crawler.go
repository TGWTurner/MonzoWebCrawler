package crawler

import (
	"log"
	"strings"
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/storage"
)

type Crawler struct {
	config    *config.Config
	storage   *storage.Storage
	fetcher   iFetcher
	waitgroup *sync.WaitGroup
}

type iFetcher interface {
	FetchLinksFromUrl(url string, fetchFlag chan struct{}) (map[string]struct{}, error)
}

func MakeCrawler(
	conf *config.Config,
	storage *storage.Storage,
	fetcher iFetcher,
	waitgroup *sync.WaitGroup,
) *Crawler {
	return &Crawler{
		config:    conf,
		storage:   storage,
		fetcher:   fetcher,
		waitgroup: waitgroup,
	}
}

func (c *Crawler) Crawl(url string, depth int, fetchFlag chan struct{}) {
	defer c.waitgroup.Done()

	log.Printf("Crawling link: %s", url)

	// Crawl the url for
	links, err := c.fetcher.FetchLinksFromUrl(url, fetchFlag)
	if err != nil {
		log.Printf("Crawler failed to fetch, err: %v", err)
		return
	}

	if len(links) == 0 {
		log.Printf("Sucessfully crawled %s with no links", url)
		return
	}

	log.Printf("Sucessfully crawled %s for %d links", url, len(links))

	for link := range links {
		// If link already in store, dont crawl
		if c.storage.Exists(link) {
			log.Printf("Already crawling link %v, not crawling", link)
			continue
		}

		c.storage.Store(link)

		// If link doenst have the root url, dont crawl
		if !strings.HasPrefix(link, c.config.RootUrl) {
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
