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
	conf, err := utils.GetCommandInput()

	if err != nil {
		log.Printf("Failed to fetch config, err: %v", err)
		return
	}

	store := storage.MakeStorage()
	store.Store(conf.RootUrl)

	fetcher := fetcher.MakeFetcher(conf)
	fetchFlag := make(chan struct{}, conf.MaxConcurrentRequests)

	// Waitgroup to determine when the finished crawling url and links to set depth
	var wg sync.WaitGroup

	log.Printf("Initialising crawler with settings: %+v", conf)

	// Initialise first crawler
	wg.Add(1)
	crawler, err := crawler.MakeCrawler(conf, store, fetcher, &wg)
	if err != nil {
		log.Print(err)
		return
	}

	go crawler.Crawl(conf.RootUrl, 0, fetchFlag)

	wg.Wait()

	log.Print("Finished crawling!")
	// get visited routes from store
	visited := store.RetrieveAll()
	log.Printf("Found %d links", len(visited))
}
