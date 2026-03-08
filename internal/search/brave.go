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

// Brave implements Engine by scraping Brave Search.
type Brave struct {
	fetcher *fetch.HTTPFetcher
}

// NewBrave creates a Brave search engine.
func NewBrave(f *fetch.HTTPFetcher) *Brave {
	return &Brave{fetcher: f}
}

func (b *Brave) Name() string { return "Brave" }

func (b *Brave) Search(_ context.Context, query string, page int) ([]Result, error) {
	u := fmt.Sprintf("https://search.brave.com/search?q=%s", url.QueryEscape(query))
	if page > 0 {
		u += fmt.Sprintf("&offset=%d", page)
	}

	body, err := b.fetcher.Get(u)
	if err != nil {
		return nil, fmt.Errorf("brave fetch: %w", err)
	}

	return parseBrave(body)
}

func parseBrave(body []byte) ([]Result, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	var results []Result

	doc.Find("[data-type=\"web\"]").Each(func(_ int, s *goquery.Selection) {
		link := s.Find("a[href^=\"http\"]").First()
		href, _ := link.Attr("href")
		if href == "" {
			return
		}

		title := ""
		s.Find(".heading-serpresult, .title").Each(func(_ int, t *goquery.Selection) {
			if title == "" {
				title = strings.TrimSpace(t.Text())
			}
		})
		if title == "" {
			title = strings.TrimSpace(link.Text())
		}
		if title == "" {
			return
		}

		snippet := strings.TrimSpace(s.Find(".snippet-description").Text())
		if snippet == "" {
			snippet = strings.TrimSpace(s.Find("[class*=\"description\"]").Text())
		}

		results = append(results, Result{
			Title:   title,
			URL:     href,
			Snippet: snippet,
		})
	})

	if len(results) == 0 {
		return nil, fmt.Errorf("no results found")
	}

	return results, nil
}
