package browser

import (
	"context"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"
)

// Browser manages a persistent headless Chrome instance with stealth mode.
type Browser struct {
	browser *rod.Browser
	mu      sync.Mutex
}

// New creates and launches a stealth headless browser.
func New() (*Browser, error) {
	path, _ := launcher.LookPath()
	u := launcher.New().
		Bin(path).
		Headless(true).
		Set("disable-gpu").
		Set("no-sandbox").
		Set("disable-dev-shm-usage").
		Set("disable-extensions").
		Set("disable-background-networking").
		Set("disable-sync").
		Set("disable-translate").
		Set("mute-audio").
		MustLaunch()

	b := rod.New().ControlURL(u)
	if err := b.Connect(); err != nil {
		return nil, err
	}

	return &Browser{browser: b}, nil
}

// GetPage navigates to a URL using stealth mode and returns the rendered HTML.
func (b *Browser) GetPage(url string, timeoutSec ...int) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	timeout := 10
	if len(timeoutSec) > 0 {
		timeout = timeoutSec[0]
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	// Use stealth to avoid bot detection
	page, err := stealth.Page(b.browser)
	if err != nil {
		return "", err
	}
	defer page.Close()

	page = page.Context(ctx)

	err = page.Navigate(url)
	if err != nil {
		return "", err
	}

	_ = page.WaitLoad()
	time.Sleep(2 * time.Second)

	html, err := page.HTML()
	if err != nil {
		return "", err
	}

	return html, nil
}

// GetPageText navigates to a URL and returns visible text content.
func (b *Browser) GetPageText(url string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	page, err := stealth.Page(b.browser)
	if err != nil {
		return "", err
	}
	defer page.Close()

	page = page.Context(ctx)

	err = page.Navigate(url)
	if err != nil {
		return "", err
	}

	_ = page.WaitLoad()
	time.Sleep(1 * time.Second)

	text, err := page.Eval(`() => {
		const remove = ['script', 'style', 'nav', 'footer', 'header', 'aside', 'iframe', 'noscript', 'svg'];
		remove.forEach(tag => {
			document.querySelectorAll(tag).forEach(el => el.remove());
		});

		const selectors = ['article', 'main', '[role="main"]', '.post-content', '.article-body', '.entry-content'];
		let content = null;
		for (const sel of selectors) {
			const el = document.querySelector(sel);
			if (el && el.innerText.trim().length > 100) {
				content = el;
				break;
			}
		}
		if (!content) {
			content = document.body;
		}

		return content ? content.innerText : '';
	}`)
	if err != nil {
		return "", err
	}

	return text.Value.Str(), nil
}

// Close shuts down the browser.
func (b *Browser) Close() {
	if b.browser != nil {
		b.browser.Close()
	}
}
