package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/agath/brox/internal/app"
	"github.com/agath/brox/internal/browser"
	"github.com/agath/brox/internal/fetch"
	"github.com/agath/brox/internal/search"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-h", "--help":
			printUsage()
			return
		case "-v", "--version":
			fmt.Println("brox v0.1.0")
			return
		case "-e", "--engine":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "error: -e requires an engine name (google, duckduckgo, brave)")
				os.Exit(1)
			}
			engineName := os.Args[2]
			query := strings.Join(os.Args[3:], " ")
			run(engineName, query)
			return
		}
	}

	query := strings.Join(os.Args[1:], " ")
	run("google", query)
}

func run(engineName, query string) {
	// Start headless browser (used for Google search + page viewing)
	fmt.Fprint(os.Stderr, "Starting browser...")
	b, err := browser.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nerror: failed to start browser: %v\n", err)
		fmt.Fprintln(os.Stderr, "Make sure Chromium or Google Chrome is installed.")
		os.Exit(1)
	}
	defer b.Close()
	fmt.Fprint(os.Stderr, "\r                    \r")

	// HTTP fetcher for engines that don't need JS
	httpFetcher := fetch.NewHTTPFetcher()

	var engine search.Engine
	switch strings.ToLower(engineName) {
	case "duckduckgo", "ddg":
		engine = search.NewDuckDuckGo(httpFetcher)
	case "brave":
		engine = search.NewBrave(httpFetcher)
	default:
		// Google: tries direct via stealth Chrome (AI overviews), falls back to Startpage
		engine = search.NewGoogle(b)
	}

	pageFetcher := fetch.NewPageFetcher(b)
	model := app.New(engine, pageFetcher, query)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`brox - TUI browser for searching the web

Usage:
  brox [query...]              Search immediately (default: Google)
  brox -e ENGINE [query...]    Use specific search engine
  brox                         Open interactive search

Engines:
  google       Google Search with AI overviews (default, uses headless Chrome)
  duckduckgo   DuckDuckGo Lite (fast, no browser needed for search)
  brave        Brave Search (fast, no browser needed for search)

Requires: Chromium or Google Chrome

Keybindings:
  j/k          Navigate up/down
  gg/G         Top/bottom
  Ctrl+d/u     Half-page scroll
  Enter        Open result / confirm
  s            New search
  /            Find in current view
  n/N          Next/prev match
  p/P          Next/prev results page
  o            Open in system browser
  y            Copy URL to clipboard
  ?            Help
  q/Esc        Back / quit
  Ctrl+c       Force quit
`)
}
