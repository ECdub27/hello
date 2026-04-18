// Project: Web Scraper
// Build a concurrent web scraper with:
//   - Fan-out: send N URLs to worker goroutines simultaneously
//   - Fan-in: collect results back to a single channel
//   - Rate limiting: don't hammer servers (use time.Ticker or golang.org/x/time/rate)
//   - Parse HTML with goquery (jQuery-style selectors)
//   - Save results to JSON or CSV
//
// Suggested packages:
//   go get github.com/PuerkitoBio/goquery
//   go get golang.org/x/time
package main

import "fmt"

func main() {
	fmt.Println("Project: Scraper — build a concurrent web scraper with rate limiting")
}
