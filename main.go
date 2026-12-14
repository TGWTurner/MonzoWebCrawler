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
	// fetch config from file
	// take flags from input
	conf := &config.Config{
		RootUrl:         "https://www.reddit.com/r/algorithms/comments/835s3a/designing_a_crawler_to_extract_all_the_links_from/",
		Retries:         2,
		RequestTimeoutS: 10,
		Workers:         5,
	}

	store := storage.MakeStorage()

	// waitgroup to determine when the work has been done
	var wg sync.WaitGroup

	// Initialise first crawler
	wg.Add(1)
	crawler := crawler.MakeCrawler(conf, store, &wg)
	go crawler.Crawl(conf.RootUrl)

	wg.Wait()

	// get visited routes from store
	visited := store.GetVisited()
	for visit := range visited {
		log.Printf("visited %s", visit)
	}
}
