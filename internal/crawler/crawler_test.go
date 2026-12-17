package crawler

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
	"github.com/TGWTurner/MonzoWebCrawler/internal/storage"
	"github.com/TGWTurner/MonzoWebCrawler/internal/utils"
)

type mockFetcher struct {
	Response map[string]struct{}
}

func (mf *mockFetcher) FetchLinksFromUrl(url string, fetchFlag chan struct{}) (map[string]struct{}, error) {
	return mf.Response, nil
}

// Capture the print output from a given function, waiting for it to complete resetting to the default out.
func captureOutput(f func(), waitgroup *sync.WaitGroup) string {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	f()

	waitgroup.Wait()
	log.SetOutput(os.Stderr)
	return buf.String()
}

func TestCrawler_OnlyCrawlsLinkOnce(t *testing.T) {
	// Setup
	link1 := "link1"
	fetchResponse := map[string]struct{}{link1: utils.Flag}

	config := &config.Config{
		RootUrl:  link1,
		MaxDepth: 2,
	}
	store := storage.MakeStorage()
	mFetcher := &mockFetcher{Response: fetchResponse}
	fetchFlag := make(chan struct{}, 1)
	var waitgroup sync.WaitGroup

	crawler, _ := MakeCrawler(config, store, mFetcher, &waitgroup)

	// Act
	waitgroup.Add(1)
	out := captureOutput(func() {
		crawler.Crawl(link1, 0, fetchFlag)
	}, &waitgroup)

	waitgroup.Wait()

	// Assert
	// If crawler crawled both links there would be 2 in store
	if len(store.RetrieveAll()) != 1 {
		t.Errorf("Got %d link stored, Expected 1 link stored", len(store.RetrieveAll()))
	}

	expectedLog := fmt.Sprintf("Already crawling link %v, not crawling", link1)
	if !strings.Contains(out, expectedLog) {
		t.Errorf("Got incorrect logs, Expected '%s'", expectedLog)
	}
}

func TestCrawler_ExitsWhenNoLinks(t *testing.T) {
	// Setup
	link1 := "link1"
	fetchResponse := map[string]struct{}{}

	config := &config.Config{
		RootUrl:  link1,
		MaxDepth: 2,
	}
	store := storage.MakeStorage()
	mFetcher := &mockFetcher{Response: fetchResponse}
	fetchFlag := make(chan struct{}, 1)
	var waitgroup sync.WaitGroup

	crawler, _ := MakeCrawler(config, store, mFetcher, &waitgroup)

	// Act
	waitgroup.Add(1)
	out := captureOutput(func() {
		crawler.Crawl(link1, 0, fetchFlag)
	}, &waitgroup)

	waitgroup.Wait()

	// Assert
	// If crawler doenst exit when no links found, link will have been added to store
	if len(store.RetrieveAll()) != 0 {
		t.Errorf("Got %d link stored, Expected no links stored", len(store.RetrieveAll()))
	}

	expectedLog := fmt.Sprintf("Sucessfully crawled %s with no links", link1)
	if !strings.Contains(out, expectedLog) {
		t.Errorf("Got incorrect logs, Expected '%s'", expectedLog)
	}
}

func TestCrawler_DoesntCrawlNonRootDomainLinks(t *testing.T) {
	// Setup
	link1 := "http://www.firstsite.com/link1"
	link2 := "http://www.othersite.com/link2"
	fetchResponse := map[string]struct{}{link2: utils.Flag}

	config := &config.Config{
		RootUrl:  link1,
		MaxDepth: 2,
	}
	store := storage.MakeStorage()
	mFetcher := &mockFetcher{Response: fetchResponse}
	fetchFlag := make(chan struct{}, 1)
	var waitgroup sync.WaitGroup

	crawler, _ := MakeCrawler(config, store, mFetcher, &waitgroup)

	// Act
	waitgroup.Add(1)
	out := captureOutput(func() {
		crawler.Crawl(link1, 0, fetchFlag)
	}, &waitgroup)
	waitgroup.Wait()

	// Assert
	// If crawler crawled both links there would be 2 in store
	if len(store.RetrieveAll()) != 1 {
		t.Errorf("Got %d link stored, Expected 1 link stored", len(store.RetrieveAll()))
	}

	expectedLog := fmt.Sprintf("Link %v not on root domain, not crawling", link2)
	if !strings.Contains(out, expectedLog) {
		t.Errorf("Got incorrect logs, Expected '%s'", expectedLog)
	}
}

func TestCrawler_StopsAtMaxDepth(t *testing.T) {
	// Setup
	link1 := "link1"
	link2 := link1 + "link2"
	fetchResponse := map[string]struct{}{link2: utils.Flag}

	config := &config.Config{
		RootUrl:  link1,
		MaxDepth: 1,
	}
	store := storage.MakeStorage()
	mFetcher := &mockFetcher{Response: fetchResponse}
	fetchFlag := make(chan struct{}, 1)
	var waitgroup sync.WaitGroup

	crawler, _ := MakeCrawler(config, store, mFetcher, &waitgroup)

	// Act
	waitgroup.Add(1)
	out := captureOutput(func() {
		crawler.Crawl(link1, 0, fetchFlag)
	}, &waitgroup)
	waitgroup.Wait()

	// Assert
	// If crawler crawled both links there would be 2 in store
	if len(store.RetrieveAll()) != 1 {
		t.Errorf("Got %d link stored, Expected 1 link stored", len(store.RetrieveAll()))
	}

	expectedLog := "Max crawl depth reached"
	if !strings.Contains(out, expectedLog) {
		t.Errorf("Got incorrect logs, Expected '%s'", expectedLog)
	}
}
