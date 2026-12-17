# MonzoWebCrawler

### Rubric

We'd like you to write a simple web crawler in a programming language you're familiar with. Given a starting URL, the crawler should visit each URL it finds on the same domain. It should print each URL visited, and a list of links found on that page. **The crawler should be limited to one subdomain - so when you start with *[https://crawlme.monzo.com/*](https://crawlme.monzo.com/*), it would crawl all pages on the [crawlme.monzo.com](http://crawlme.monzo.com/) website, but not follow external links, for example to [facebook.com](http://facebook.com/), [monzo.com](http://monzo.com/) or [community.monzo.com](http://community.monzo.com/).**

We would like to see your own implementation of a web crawler. Please do *not* use frameworks like scrapy or go-colly which handle all the crawling behind the scenes or someone else's code. You are welcome to use libraries to handle things like HTML parsing.

Ideally, write it as you would a production piece of code. This exercise is not meant to show us whether you can write code – we are more interested in how you design software. This means that we care less about a fancy UI or sitemap format, and more about how your program is structured: the trade-offs you've made, what behaviour the program exhibits, and your use of concurrency, test coverage, and so on.

---

### Application Flow

- Main.go controls application flags overriding those set in config if provided
- Kicks off first crawler with the root url
- Crawlers fetch a url and the links in the response starting a new crawler for each new link
  - References concurrent safe storage to only crawl links once
  - Uses a limited number of flags to limit concurrent fetch requests
- Program exits once work group is done, indicating there are no more links to be crawled
- Prints a summary of number of links visited

### Installation

#### Requirements

- Go version 1.27.5

#### Steps:

1. Clone: `git clone https://github.com/TGWTurner/MonzoWebCrawler.git` / extract zip
2. `cd MonzoWebCrawler`
3. Run `go run main.go -url="https://crawlme.monzo.com"`

#### Tests:

- `go test ./...`

#### Usage

Crawler has the following flags:

- url - Root url for starting web crawler with
- retries - Number of times to try fetching a url
- timeout - Request timeout for fetching a url in seconds
- max-depth - Max depth to search from the root url, set to 0 for infinite
- max-requests - Max number of simultaneous requests

#### Assumptions

- "The crawler should be limited to one subdomain" - indicates that the crawler should only search from the provided url down ie. provided with `https://crawlme.monzo.com/page1/` only crawl pages from page1 onwards

### Limitations

- Spins up a new go routine for each new link, will get computationally heavy for well linked pages
  - Introduce limits on number of go routines running waiting eg. worker-pool
- Pure html implementation so cannot deal with complex javascript pages
- Simple retry mechanism may lead to crawler being blocked or missing following up on temporary failed fetches

### Future Improvements

- Testing
  - Integration tests
    - Use docker container to locally host simple HTTP server, point the crawler at it and confirming expected responses
  - Mocking
    - Introduce mocking to allow further flexability for testing
  - Benchmarking
    - Add benchmark tests to the crawler to enable performance comparisons
- Structure
  - Consider change to worker pool pattern to improve control of number of go routines running at once and to introduce auto scaling as needed
  - Move config file to cloud storage for non code release configuration changes
  - Create consistent custom errors for ease of handling & testing
  - Implement custom logging or log/slog package for controlled verboseness of logging
    - And for providing to tests to capture log output rather than wrapper function in crawler_test
- Functionality
  - Headless web browser (eg. github.com/go-rod/rod) to combat javascript
  - Add link output to file/cloud storage directory for easy reference
