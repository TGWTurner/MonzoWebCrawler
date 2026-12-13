package main

import (
	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/fetcher"
)

func main() {
	// Get config
	// fetch config from file
	// take flags from input
	conf := config.MakeConfig("https://www.reddit.com/r/algorithms/comments/835s3a/designing_a_crawler_to_extract_all_the_links_from/", 2, 2, 10)

	fetcher := fetcher.MakeFetcher(conf)
	fetcher.FetchLinksFromUrl(conf.RootUrl())

	// Structure
	// start crawl
	// until at number of crawlers
	//   if url waiting to be parsed
	//    create new crawler
	//
	// when crawler finishes
	//   put new (unique) urls on a chan
	//   report that done (ie. free up a crawler)
	//   callback to create new crawler?
}
