package fetcher

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TGWTurner/MonzoWebCrawler/internal/config"
)

func TestFetchLinksWithRetries_Succeeds(t *testing.T) {
	// Setup
	conf := config.MakeConfig(
		"", 1, 0, 5,
	)
	fetcher := MakeFetcher(conf)

	serverResponse := []byte("success")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(serverResponse)
	}))
	defer server.Close()

	// Act
	res, err := fetcher.fetchWithRetries(server.URL)
	log.Print(err)
	defer res.Body.Close()

	// Assert
	if err != nil {
		t.Errorf("Expected no error, found: %v", err)
	}

	data, err := io.ReadAll(res.Body)

	if string(data) != string(serverResponse) {
		t.Errorf("Got %s wanted %s", data, serverResponse)
	}
}

func TestFetchLinksWithRetries_RetriesOnFail(t *testing.T) {

}
