package crawler

import (
	"log"
	"strings"
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/fetcher"
	"github.com/TGWTurner/MonzoWebCrawler/internal/storage"
)

type Crawler struct {
	config    *config.Config
	url       string
	storage   *storage.Storage
	waitgroup *sync.WaitGroup
}

func MakeCrawler(
	conf *config.Config,
	storage *storage.Storage,
	waitgroup *sync.WaitGroup,
) *Crawler {
	return &Crawler{
		config:    conf,
		storage:   storage,
		waitgroup: waitgroup,
	}
}

func (c *Crawler) Crawl(url string, depth int, fetchFlag chan struct{}) {
	defer c.waitgroup.Done()

	log.Printf("Crawling link: %s", url)

	// Create fetcher, can we just share a fetcher? (pass in so can provide fake version)
	fetcher := fetcher.MakeFetcher(c.config)

	// Crawl the url for
	links, err := fetcher.FetchLinksFromUrl(url, fetchFlag)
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

		// Store that we have considered this link
		c.storage.Store(link)

		// If link doenst have the root url, dont crawl
		if !strings.HasPrefix(link, c.config.RootUrl) {
			log.Printf("Link %v not on root domain, not crawling", link)
			continue
		}

		if depth+1 > c.config.MaxDepth {
			log.Printf("Max crawl depth reached")
			continue
		}

		// Start new go routine to crawl link
		c.waitgroup.Add(1)
		go c.Crawl(link, depth+1, fetchFlag)
		// log.Printf("\t Would now crawl for link: %s", link)
	}
}
