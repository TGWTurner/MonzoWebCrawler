package crawler

import (
	"log"
	"sync"
	"time"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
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

func (c *Crawler) Crawl(url string) {
	defer c.waitgroup.Done()

	time.Sleep(1 * time.Second)
	log.Print("writing to storage")
	c.storage.AddVisited("a url")
}
