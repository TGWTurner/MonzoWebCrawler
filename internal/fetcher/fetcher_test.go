package fetcher

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
)

func TestFetchLinksFromUrl_FetchesLinks(t *testing.T) {
	// Setup
	conf := &config.Config{
		RootUrl: "",
		Retries: 1,
	}
	fetchFlag := make(chan struct{}, 1)
	fetcher := MakeFetcher(conf)

	link1 := "https://website.co.uk/link1"
	link2 := "https://website.co.uk/link2"
	expectedLinks := []string{link1, link2}

	expectedResponse := []byte(fmt.Sprintf(`<a href="%s" /><a href="%s" />`, link1, link2))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(expectedResponse)
	}))
	defer server.Close()

	// Act
	links, err := fetcher.FetchLinksFromUrl(server.URL, fetchFlag)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected no error", err)
	}

	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if len(links) != len(expectedLinks) {
		t.Errorf("Got %d links, Expected %d links", len(links), len(expectedLinks))
	}

	for _, expectedLink := range expectedLinks {
		if _, exists := links[expectedLink]; !exists {
			t.Errorf("Got no link, Expected to find link %s", expectedLink)
		}
	}
}

func TestFetchWithRetries_Fetches(t *testing.T) {
	// Setup
	conf := &config.Config{
		RootUrl: "",
		Retries: 1,
	}
	fetcher := MakeFetcher(conf)

	expectedResponse := []byte("success")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(expectedResponse)
	}))
	defer server.Close()

	// Act
	res, err := fetcher.fetchWithRetries(server.URL)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected no error", err)
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if string(data) != string(expectedResponse) {
		t.Errorf("Got %s, Expected %s", data, expectedResponse)
	}
}

func TestFetchWithRetries_RetriesOnFail(t *testing.T) {
	// Setup
	expectedRetries := 2
	conf := &config.Config{
		RootUrl: "",
		Retries: expectedRetries,
	}
	fetcher := MakeFetcher(conf)

	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	// Act
	res, err := fetcher.fetchWithRetries(server.URL)

	// Assert
	if res != nil {
		t.Errorf("Got %v, Expected nil response", res)
	}

	if err == nil {
		t.Errorf("Got nil, Expected failed fetch error")
	}

	if attempts != expectedRetries {
		t.Errorf("Got %d, Expected %d retries", expectedRetries, attempts)
	}
}

func TestFetchWithRetries_FailsToCreateRequest(t *testing.T) {
	// Setup
	conf := &config.Config{
		RootUrl: "",
		Retries: 1,
	}
	fetcher := MakeFetcher(conf)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Act
	// Using malformed url to force failed NewRequest call
	_, err := fetcher.fetchWithRetries("*?")

	// Assert
	if err == nil {
		t.Errorf("Got nil error, Expected failed request error")
	}
}

func TestExtractLinksFromResponse_SuccessfullyExtractsLinks(t *testing.T) {
	// Setup
	conf := &config.Config{
		RootUrl: "",
		Retries: 1,
	}
	fetcher := MakeFetcher(conf)

	link1 := "https://website.co.uk/link1"
	link2 := "https://website.co.uk/link2"
	expectedLinks := []string{link1, link2}

	// Act
	res := &http.Response{
		Body: io.NopCloser(
			bytes.NewBufferString(
				fmt.Sprintf(`<a href="%s" /><a href="%s" />`, link1, link2),
			)),
		Request: &http.Request{
			URL: &url.URL{},
		},
	}
	links, err := fetcher.extractLinksFromResponse(res)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if len(links) != len(expectedLinks) {
		t.Errorf("Got %d links, Expected %d links", len(links), len(expectedLinks))
	}

	for _, expectedLink := range expectedLinks {
		if _, exists := links[expectedLink]; !exists {
			t.Errorf("Got no link, Expected to find link %s", expectedLink)
		}
	}
}

func TestExtractLinksFromResponse_SucceedsWithDuplicateLinks(t *testing.T) {
	// Setup
	conf := &config.Config{
		RootUrl: "",
		Retries: 1,
	}
	fetcher := MakeFetcher(conf)

	link1 := "https://website.co.uk/link1"
	expectedLinks := []string{link1, link1}

	// Act
	res := &http.Response{
		Body: io.NopCloser(
			bytes.NewBufferString(
				fmt.Sprintf(`<a href="%s" /><a href="%s" />`, link1, link1),
			)),
		Request: &http.Request{
			URL: &url.URL{},
		},
	}
	links, err := fetcher.extractLinksFromResponse(res)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if len(links) != 1 {
		t.Errorf("Got %d, Expected one link", len(links))
	}

	for _, expectedLink := range expectedLinks {
		if _, exists := links[expectedLink]; !exists {
			t.Errorf("Got no link, Expected to find linke %s", expectedLink)
		}
	}
}

func TestExtractLinksFromResponse_SucceedsWithNoLinks(t *testing.T) {
	// Setup
	conf := &config.Config{
		RootUrl: "",
		Retries: 1,
	}
	fetcher := MakeFetcher(conf)

	// Act
	res := &http.Response{
		Body: io.NopCloser(bytes.NewBufferString("Nothing here but us chickens")),
	}
	links, err := fetcher.extractLinksFromResponse(res)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if len(links) != 0 {
		t.Errorf("Got %d, Expected no links", len(links))
	}
}

func TestParseLink_ParsesLink(t *testing.T) {
	// Setup
	conf := &config.Config{}
	fetcher := MakeFetcher(conf)

	parentLink := ""
	link := "https://www.example.co.uk/"

	// Act
	parsedLink, err := fetcher.parseLink(parentLink, link)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if parsedLink != link {
		t.Errorf("Got %s, Expected %s", parsedLink, link)
	}
}

func TestParseLink_ParsesRelativeLinkUsingParent(t *testing.T) {
	// Setup
	conf := &config.Config{}
	fetcher := MakeFetcher(conf)

	parentLink := "https://www.example.co.uk/"
	link := "/page/subpage"

	expectedLink := "https://www.example.co.uk/page/subpage"

	// Act
	parsedLink, err := fetcher.parseLink(parentLink, link)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if parsedLink != expectedLink {
		t.Errorf("Got %s, Expected %s", parsedLink, expectedLink)
	}
}

func TestParseLink_ParsesLinkAddingHttps(t *testing.T) {
	// Setup
	conf := &config.Config{}
	fetcher := MakeFetcher(conf)

	parentLink := "http://www.example.co.uk"
	link := "/page/subpage"

	expectedLink := "https://www.example.co.uk/page/subpage"

	// Act
	parsedLink, err := fetcher.parseLink(parentLink, link)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if parsedLink != expectedLink {
		t.Errorf("Got %s, Expected %s", parsedLink, expectedLink)
	}
}

func TestParseLink_ParsesLinkStrippingFragment(t *testing.T) {
	// Setup
	conf := &config.Config{}
	fetcher := MakeFetcher(conf)

	parentLink := ""
	expectedLink := "https://www.example.co.uk/test"
	fragment := "#fragment"

	link := expectedLink + fragment

	// Act
	parsedLink, err := fetcher.parseLink(parentLink, link)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if parsedLink != expectedLink {
		t.Errorf("Got %s, Expected %s", parsedLink, expectedLink)
	}
}

func TestParseLink_ParsesLinkStrippingQuery(t *testing.T) {
	// Setup
	conf := &config.Config{}
	fetcher := MakeFetcher(conf)

	parentLink := ""
	expectedLink := "https://www.example.co.uk/test"
	query := "?query=yes"

	link := expectedLink + query

	// Act
	parsedLink, err := fetcher.parseLink(parentLink, link)

	// Assert
	if err != nil {
		t.Errorf("Got %v, Expected nil error", err)
	}

	if parsedLink != expectedLink {
		t.Errorf("Got %s, Expected %s", parsedLink, expectedLink)
	}
}
