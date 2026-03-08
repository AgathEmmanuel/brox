package fetch

import (
	"github.com/agath/brox/internal/browser"
)

// PageFetcher fetches page content using a headless browser.
type PageFetcher struct {
	browser *browser.Browser
}

// NewPageFetcher creates a page fetcher backed by headless Chrome.
func NewPageFetcher(b *browser.Browser) *PageFetcher {
	return &PageFetcher{browser: b}
}

// FetchPage navigates to a URL and returns readable text content.
func (f *PageFetcher) FetchPage(url string) (string, error) {
	return f.browser.GetPageText(url)
}
