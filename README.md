# brox

A lightweight TUI tool for searching the web directly from your terminal. Skip the heavy browser — search, browse results, and read pages without leaving the command line.

Uses a headless Chrome instance (via [rod](https://github.com/go-rod/rod)) for reliable page rendering and [stealth mode](https://github.com/go-rod/stealth) to bypass bot detection.

## Requirements

- Go 1.24+
- Chromium or Google Chrome (for page content viewing)

## Install

```bash
go install github.com/agath/brox@latest
```

Or build from source:

```bash
git clone https://github.com/agath/brox.git
cd brox
make build
```

## Usage

```bash
brox                              # Open interactive search
brox rust programming             # Search immediately
brox -e ddg what is golang        # Use DuckDuckGo
brox -e brave linux kernel        # Use Brave Search
```

## Search Engines

| Engine | Flag | Method |
|---|---|---|
| Google | default | Stealth headless Chrome, falls back to Startpage |
| DuckDuckGo | `-e ddg` | HTTP scraping (lite.duckduckgo.com) |
| Brave | `-e brave` | HTTP scraping |

Google search fetches ~30 results per page. Press `n` to load the next page.

## Keybindings

Vi-native keybindings throughout. Press `?` in-app for the full reference.

### Navigation

| Key | Action |
|---|---|
| `j` / `k` | Move down / up |
| `gg` / `G` | Jump to top / bottom |
| `Ctrl+d` / `Ctrl+u` | Half-page down / up |

### Actions

| Key | Action |
|---|---|
| `o` | Open result in terminal (detail view) |
| `O` | Open URL in system browser |
| `s` | New search |
| `/` | Find within current view |
| `n` / `N` | Next / prev find match, or next / prev results page |
| `y` | Copy URL to clipboard |
| `?` | Help overlay |
| `q` / `Esc` | Back / quit |
| `Ctrl+c` | Force quit |

### Modes

- **SEARCH** — type query, press Enter
- **LIST** — browse results, `o` to read, `O` to open in browser
- **DETAIL** — read page content, scroll with vi keys
- **FIND** — `/` search within current view

## Architecture

```
brox
├── main.go                     Entry point, CLI flags
├── internal/
│   ├── app/app.go              Root Bubble Tea model, mode management, keybindings
│   ├── browser/browser.go      Persistent headless Chrome via rod + stealth
│   ├── search/
│   │   ├── engine.go           Search engine interface
│   │   ├── google.go           Google (direct + Startpage fallback)
│   │   ├── duckduckgo.go       DuckDuckGo Lite scraper
│   │   └── brave.go            Brave Search scraper
│   ├── fetch/
│   │   ├── fetcher.go          HTTP client with UA rotation
│   │   └── page.go             Page content extraction via rod
│   ├── ui/                     TUI components (searchbar, statusbar, help, theme)
│   └── keys/keys.go            Vi keybinding definitions
```

## License

MIT
