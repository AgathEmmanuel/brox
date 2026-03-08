package search

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"

	"github.com/agath/brox/internal/browser"
)

// Google implements Engine. Tries direct Google via stealth headless Chrome
// first (for AI overviews). If CAPTCHA'd, falls back to Startpage via POST.
type Google struct {
	browser     *browser.Browser
	useFallback bool
}

// NewGoogle creates a Google search engine.
func NewGoogle(b *browser.Browser) *Google {
	return &Google{browser: b}
}

func (g *Google) Name() string {
	if g.useFallback {
		return "Google*"
	}
	return "Google"
}

func (g *Google) Search(_ context.Context, query string, page int) ([]Result, error) {
	if !g.useFallback {
		results, err := g.searchDirect(query, page)
		if err == nil {
			return results, nil
		}
		if strings.Contains(err.Error(), "CAPTCHA") {
			g.useFallback = true
		} else {
			return nil, err
		}
	}

	return g.searchStartpage(query, page)
}

func (g *Google) searchDirect(query string, page int) ([]Result, error) {
	u := fmt.Sprintf(
		"https://www.google.com/search?q=%s&hl=en&start=%d&num=30",
		url.QueryEscape(query),
		page*30,
	)

	html, err := g.browser.GetPage(u, 10)
	if err != nil {
		return nil, fmt.Errorf("google fetch: %w", err)
	}

	if strings.Contains(html, "captcha") || strings.Contains(html, "unusual traffic") {
		return nil, fmt.Errorf("CAPTCHA detected")
	}

	return parseGoogleSERP(html)
}

// searchStartpage fetches 3 pages of 10 results concurrently via POST to get ~30 results.
func (g *Google) searchStartpage(query string, page int) ([]Result, error) {
	var (
		allResults [3][]Result
		allErrors  [3]error
		wg         sync.WaitGroup
	)

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			startAt := page*30 + idx*10
			allResults[idx], allErrors[idx] = fetchStartpage(query, startAt)
		}(i)
	}
	wg.Wait()

	var results []Result
	for i := 0; i < 3; i++ {
		if allErrors[i] == nil {
			results = append(results, allResults[i]...)
		}
	}

	if len(results) == 0 {
		if allErrors[0] != nil {
			return nil, allErrors[0]
		}
		return nil, fmt.Errorf("no results found")
	}

	return results, nil
}

func fetchStartpage(query string, startAt int) ([]Result, error) {
	form := url.Values{}
	form.Set("query", query)
	form.Set("language", "en")
	form.Set("t", "default")
	form.Set("lui", "english")
	form.Set("startAt", fmt.Sprintf("%d", startAt))

	req, err := http.NewRequest("POST", "https://www.startpage.com/sp/search", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseStartpage(body)
}

func parseGoogleSERP(html string) ([]Result, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	var results []Result

	aiOverview := extractAIOverview(doc)
	if aiOverview != "" {
		results = append(results, Result{
			Title:   "AI Overview",
			URL:     "",
			Snippet: aiOverview,
		})
	}

	doc.Find("div.g").Each(func(_ int, s *goquery.Selection) {
		titleEl := s.Find("h3").First()
		title := strings.TrimSpace(titleEl.Text())
		if title == "" {
			return
		}

		link := ""
		s.Find("a").Each(func(_ int, a *goquery.Selection) {
			if link != "" {
				return
			}
			href, exists := a.Attr("href")
			if exists && strings.HasPrefix(href, "http") {
				link = href
			}
		})
		if link == "" {
			return
		}

		snippet := ""
		for _, sel := range []string{
			"div.VwiC3b",
			"span.aCOpRe",
			"div.IsZvec",
			"div[data-sncf]",
			"div[style*=\"-webkit-line-clamp\"]",
		} {
			if text := strings.TrimSpace(s.Find(sel).Text()); text != "" {
				snippet = text
				break
			}
		}
		if snippet == "" {
			clone := s.Clone()
			clone.Find("h3, cite, a[href]").Remove()
			snippet = strings.TrimSpace(clone.Text())
			if len(snippet) > 300 {
				snippet = snippet[:300] + "..."
			}
		}

		results = append(results, Result{
			Title:   title,
			URL:     link,
			Snippet: snippet,
		})
	})

	if len(results) == 0 {
		return nil, fmt.Errorf("no results found (Google may have changed their HTML structure)")
	}

	return results, nil
}

func parseStartpage(body []byte) ([]Result, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	var results []Result

	doc.Find(".result").Each(func(_ int, s *goquery.Selection) {
		title := strings.TrimSpace(s.Find("h2").Text())
		if title == "" {
			return
		}

		href, exists := s.Find("a.result-link").Attr("href")
		if !exists || href == "" {
			return
		}

		snippet := strings.TrimSpace(s.Find("p.w-gl__description").Text())
		if snippet == "" {
			snippet = strings.TrimSpace(s.Find("p").First().Text())
		}

		results = append(results, Result{
			Title:   title,
			URL:     href,
			Snippet: snippet,
		})
	})

	return results, nil
}

func extractAIOverview(doc *goquery.Document) string {
	var overview string

	selectors := []string{
		"div[data-attrid=\"wa:/description\"]",
		"div.wDYxhc[data-md]",
		"div.xpdopen div.wDYxhc",
		"div[jsname=\"N760b\"]",
		"div.ai-overview-card",
		"#m-x-content",
	}

	for _, sel := range selectors {
		el := doc.Find(sel).First()
		if el.Length() > 0 {
			text := strings.TrimSpace(el.Text())
			if len(text) > 50 {
				overview = text
				break
			}
		}
	}

	if len(overview) > 1500 {
		overview = overview[:1500] + "..."
	}

	return overview
}
