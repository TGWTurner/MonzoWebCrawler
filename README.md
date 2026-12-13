# MonzoWebCrawler

### Rubric

We'd like you to write a simple web crawler in a programming language you're familiar with. Given a starting URL, the crawler should visit each URL it finds on the same domain. It should print each URL visited, and a list of links found on that page. **The crawler should be limited to one subdomain - so when you start with *[https://crawlme.monzo.com/*](https://crawlme.monzo.com/*), it would crawl all pages on the [crawlme.monzo.com](http://crawlme.monzo.com/) website, but not follow external links, for example to [facebook.com](http://facebook.com/), [monzo.com](http://monzo.com/) or [community.monzo.com](http://community.monzo.com/).**

We would like to see your own implementation of a web crawler. Please do *not* use frameworks like scrapy or go-colly which handle all the crawling behind the scenes or someone else's code. You are welcome to use libraries to handle things like HTML parsing.

Ideally, write it as you would a production piece of code. This exercise is not meant to show us whether you can write code – we are more interested in how you design software. This means that we care less about a fancy UI or sitemap format, and more about how your program is structured: the trade-offs you've made, what behaviour the program exhibits, and your use of concurrency, test coverage, and so on.

We'd love it if you could do this within the next week or so, but let me know if you'll need more time. Once you have submitted your task we will then schedule a 45 minute hangout with an engineer during which you'll share your screen and discuss your implementation.

---

### Plan

- Using golang write a **simple** web crawler
- Focus on unit tests and simple design
- Make commands for building and tests? or just use straight go commands?
- Command line flags for configuration (fall back on default defined in file?)
- Web fetcher with configurable retries
- Use factories to allow for testing
- Track visited urls to handle recursion
- Output log and output files?

### Application Flow

Modelled afer the Worker Pool design pattern: [gobyexample.com/worker-pools](https://gobyexample.com/worker-pools)

- Main.go controls application flags overriding those set in confic if provided
- Then creates the configured number of crawlers
- Crawlers consume from the job channel
  - Fetch the url for a given job
  - Fetch the links contained within that page
  - Add new unique links back to the job channel
- Once the job channel is empty the application has crawled the root url to the configured depth and can exit

### Installation

Requirements

- Go version 1.27.5

#### Steps:

1. Clone: `git clone https://github.com/TGWTurner/MonzoWebCrawler.git`
2. `cd MonzoWebCrawler`
3. Run?

### Future Improvements

- Testing
  - Integration tests
    - Use docker container to locally host simple HTTP server, point the crawler at it and confirming expected responses
  - Mocking
    - Introduce mocking to allow further flexability for testing
- Structure
  - Move config file to cloud storage for non code release configuration changes
  - Create consistent custom errors for ease of handling
  - Implement custom logging or log/slog for controlled verboseness of logging
- Functionality
  - Introduce retring of failing url requests
