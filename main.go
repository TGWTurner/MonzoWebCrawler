package main

import (
	"log"
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/crawler"
	"github.com/TGWTurner/MonzoWebCrawler/internal/fetcher"
	"github.com/TGWTurner/MonzoWebCrawler/internal/storage"
	"github.com/TGWTurner/MonzoWebCrawler/internal/utils"
)

func main() {
	// Get config
	conf := utils.GetCommandInput()

	if conf.RootUrl == "" {
		log.Print("Setting root-url required for crawler to function")
		return
	}

	store := storage.MakeStorage()
	store.Store(conf.RootUrl)

	fetcher := fetcher.MakeFetcher(conf)
	fetchFlag := make(chan struct{}, conf.MaxConcurrentRequests)

	// waitgroup to determine when the work has been done
	var wg sync.WaitGroup

	log.Printf("Initialising crawler with settings: %+v", conf)

	// Initialise first crawler
	wg.Add(1)
	crawler := crawler.MakeCrawler(conf, store, fetcher, &wg)
	go crawler.Crawl(conf.RootUrl, 0, fetchFlag)

	wg.Wait()

	log.Print("Finished crawling!")
	// get visited routes from store
	visited := store.RetrieveAll()
	log.Printf("Found %d links", len(visited))
}
