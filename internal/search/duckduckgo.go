package search

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/agath/brox/internal/fetch"
)

// DuckDuckGo implements Engine by scraping DDG's lite HTML version.
type DuckDuckGo struct {
	fetcher *fetch.HTTPFetcher
}

// NewDuckDuckGo creates a DuckDuckGo search engine.
func NewDuckDuckGo(f *fetch.HTTPFetcher) *DuckDuckGo {
	return &DuckDuckGo{fetcher: f}
}

func (d *DuckDuckGo) Name() string { return "DuckDuckGo" }

func (d *DuckDuckGo) Search(_ context.Context, query string, page int) ([]Result, error) {
	u := fmt.Sprintf("https://lite.duckduckgo.com/lite/?q=%s", url.QueryEscape(query))
	if page > 0 {
		u += fmt.Sprintf("&s=%d", page*10)
	}

	body, err := d.fetcher.Get(u)
	if err != nil {
		return nil, fmt.Errorf("duckduckgo fetch: %w", err)
	}

	return parseDDGLite(body)
}

func parseDDGLite(body []byte) ([]Result, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	var results []Result

	doc.Find("a.result-link").Each(func(_ int, link *goquery.Selection) {
		title := strings.TrimSpace(link.Text())
		href, _ := link.Attr("href")
		if title == "" || href == "" {
			return
		}

		realURL := extractDDGURL(href)
		if realURL == "" {
			return
		}

		snippet := ""
		tr := link.Closest("tr")
		if tr.Length() > 0 {
			nextTR := tr.Next()
			snippet = strings.TrimSpace(nextTR.Find("td.result-snippet").Text())
		}

		results = append(results, Result{
			Title:   title,
			URL:     realURL,
			Snippet: snippet,
		})
	})

	if len(results) == 0 {
		return nil, fmt.Errorf("no results found")
	}

	return results, nil
}

func extractDDGURL(href string) string {
	if strings.HasPrefix(href, "//") {
		href = "https:" + href
	}

	parsed, err := url.Parse(href)
	if err != nil {
		return href
	}

	if uddg := parsed.Query().Get("uddg"); uddg != "" {
		return uddg
	}

	if strings.HasPrefix(href, "http") {
		return href
	}

	return ""
}
