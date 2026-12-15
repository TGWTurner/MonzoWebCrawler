package main

import (
	"log"
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/crawler"
	"github.com/TGWTurner/MonzoWebCrawler/internal/storage"
)

func main() {
	// Get config
	conf := &config.Config{
		RootUrl:               "https://en.wikipedia.org",
		Retries:               2,
		RequestTimeoutS:       10,
		MaxDepth:              2,
		MaxConcurrentRequests: 10,
	}

	store := storage.MakeStorage()
	fetchFlag := make(chan struct{}, conf.MaxConcurrentRequests)

	// waitgroup to determine when the work has been done
	var wg sync.WaitGroup

	log.Printf("Initialising crawler with settings: %+v", conf)

	// Initialise first crawler
	wg.Add(1)
	crawler := crawler.MakeCrawler(conf, store, &wg)
	go crawler.Crawl(conf.RootUrl, 0, fetchFlag)

	wg.Wait()

	log.Print("Finished crawling!")
	// get visited routes from store
	visited := store.RetrieveAll()
	log.Printf("Found %d links", len(visited))
	// for visit := range visited {
	// 	log.Printf("visited %s", visit)
	// }
}
