package app

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/agath/brox/internal/keys"
	"github.com/agath/brox/internal/search"
	"github.com/agath/brox/internal/ui"
)

// PageFetcher is the interface for fetching page content.
type PageFetcher interface {
	FetchPage(url string) (string, error)
}

// Messages
type searchResultMsg struct {
	results []search.Result
	err     error
}

type pageContentMsg struct {
	content string
	err     error
}

// Model is the root application model.
type Model struct {
	mode     ui.Mode
	prevMode ui.Mode

	searchbar ui.SearchBar
	statusbar ui.StatusBar
	findInput textinput.Model
	spinner   spinner.Model

	engine  search.Engine
	fetcher PageFetcher
	keys    keys.KeyMap

	results    []search.Result
	cursor     int
	query      string
	searchPage int
	loading    bool

	// Detail view
	detailContent string
	detailScroll  int
	detailLines   []string

	// Find (/) search
	findQuery   string
	findMatches []int
	findIndex   int

	// gg detection
	pendingG bool

	// Dimensions
	width  int
	height int

	// Initial query from CLI args
	initialQuery string
}

// New creates a new app model.
func New(engine search.Engine, fetcher PageFetcher, initialQuery string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ui.ColorPrimary)

	fi := textinput.New()
	fi.Placeholder = "search..."
	fi.Prompt = "/"
	fi.CharLimit = 128

	m := Model{
		mode:         ui.ModeSearch,
		searchbar:    ui.NewSearchBar(),
		statusbar:    ui.NewStatusBar(engine.Name()),
		findInput:    fi,
		spinner:      s,
		engine:       engine,
		fetcher:      fetcher,
		keys:         keys.DefaultKeyMap(),
		initialQuery: initialQuery,
	}
	m.statusbar.SetMode(ui.ModeSearch)

	if initialQuery != "" {
		m.searchbar.SetValue(initialQuery)
		m.query = initialQuery
		m.loading = true
	}

	return m
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		m.searchbar.Focus(),
		m.spinner.Tick,
	}
	if m.initialQuery != "" {
		cmds = append(cmds, m.doSearch())
	}
	return tea.Batch(cmds...)
}



func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.searchbar.SetWidth(msg.Width)
		m.statusbar.SetWidth(msg.Width)
		return m, nil

	case searchResultMsg:
		m.loading = false
		if msg.err != nil {
			m.statusbar.SetError(msg.err.Error())
			return m, nil
		}
		m.results = msg.results
		m.cursor = 0
		m.mode = ui.ModeList
		m.statusbar.SetMode(ui.ModeList)
		m.statusbar.ClearError()
		m.statusbar.SetInfo(fmt.Sprintf("%d results (pg %d)", len(m.results), m.searchPage+1))
		m.searchbar.Blur()
		m.clearFind()
		return m, nil

	case pageContentMsg:
		m.loading = false
		if msg.err != nil {
			m.statusbar.SetError(msg.err.Error())
			return m, nil
		}
		m.detailContent = msg.content
		m.detailLines = strings.Split(msg.content, "\n")
		m.detailScroll = 0
		m.mode = ui.ModeDetail
		m.statusbar.SetMode(ui.ModeDetail)
		m.statusbar.ClearError()
		if m.cursor < len(m.results) {
			m.statusbar.SetInfo(m.results[m.cursor].Title)
		}
		m.clearFind()
		return m, nil

	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.mode {
	case ui.ModeSearch:
		return m.updateSearch(msg)
	case ui.ModeList:
		return m.updateList(msg)
	case ui.ModeDetail:
		return m.updateDetail(msg)
	case ui.ModeFind:
		return m.updateFind(msg)
	case ui.ModeHelp:
		return m.updateHelp(msg)
	}
	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		query := m.searchbar.Value()
		if query == "" {
			return m, nil
		}
		m.query = query
		m.searchPage = 0
		m.loading = true
		m.statusbar.SetInfo("Searching...")
		return m, tea.Batch(m.doSearch(), m.spinner.Tick)

	case tea.KeyEsc:
		if len(m.results) > 0 {
			m.mode = ui.ModeList
			m.statusbar.SetMode(ui.ModeList)
			m.searchbar.Blur()
			return m, nil
		}
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.searchbar, cmd = m.searchbar.Update(msg)
	return m, cmd
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.pendingG {
		m.pendingG = false
		if key == "g" {
			m.cursor = 0
			return m, nil
		}
	}

	switch key {
	case "j", "down":
		if m.cursor < len(m.results)-1 {
			m.cursor++
		}
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "g":
		m.pendingG = true
	case "G":
		m.cursor = len(m.results) - 1
	case "ctrl+d":
		viewH := m.contentHeight()
		m.cursor += viewH / 2
		if m.cursor >= len(m.results) {
			m.cursor = len(m.results) - 1
		}
	case "ctrl+u":
		viewH := m.contentHeight()
		m.cursor -= viewH / 2
		if m.cursor < 0 {
			m.cursor = 0
		}
	case "o":
		// Open in terminal (detail view)
		if m.cursor < len(m.results) && m.results[m.cursor].URL != "" {
			m.loading = true
			m.statusbar.SetInfo("Loading page...")
			return m, tea.Batch(m.doFetchPage(m.results[m.cursor].URL), m.spinner.Tick)
		}
	case "O":
		// Open in system browser
		if m.cursor < len(m.results) {
			openBrowser(m.results[m.cursor].URL)
			m.statusbar.SetInfo("Opened in browser")
		}
	case "s":
		m.mode = ui.ModeSearch
		m.statusbar.SetMode(ui.ModeSearch)
		m.searchbar.SetValue("")
		return m, m.searchbar.Focus()
	case "/":
		m.prevMode = ui.ModeList
		m.mode = ui.ModeFind
		m.statusbar.SetMode(ui.ModeFind)
		m.findInput.SetValue("")
		return m, m.findInput.Focus()
	case "n":
		if m.findQuery != "" {
			m.nextFindMatch()
		} else {
			// Next results page
			m.searchPage++
			m.loading = true
			m.statusbar.SetInfo(fmt.Sprintf("Loading page %d...", m.searchPage+1))
			return m, tea.Batch(m.doSearch(), m.spinner.Tick)
		}
	case "N":
		if m.findQuery != "" {
			m.prevFindMatch()
		} else {
			// Prev results page
			if m.searchPage > 0 {
				m.searchPage--
				m.loading = true
				m.statusbar.SetInfo(fmt.Sprintf("Loading page %d...", m.searchPage+1))
				return m, tea.Batch(m.doSearch(), m.spinner.Tick)
			}
		}
	case "y":
		if m.cursor < len(m.results) {
			_ = clipboard.WriteAll(m.results[m.cursor].URL)
			m.statusbar.SetInfo("URL copied!")
		}
	case "?":
		m.prevMode = ui.ModeList
		m.mode = ui.ModeHelp
		m.statusbar.SetMode(ui.ModeHelp)
	case "q", "esc":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.pendingG {
		m.pendingG = false
		if key == "g" {
			m.detailScroll = 0
			return m, nil
		}
	}

	switch key {
	case "j", "down":
		if m.detailScroll < len(m.detailLines)-1 {
			m.detailScroll++
		}
	case "k", "up":
		if m.detailScroll > 0 {
			m.detailScroll--
		}
	case "g":
		m.pendingG = true
	case "G":
		m.detailScroll = max(0, len(m.detailLines)-m.contentHeight())
	case "ctrl+d":
		m.detailScroll += m.contentHeight() / 2
		if m.detailScroll > len(m.detailLines)-m.contentHeight() {
			m.detailScroll = max(0, len(m.detailLines)-m.contentHeight())
		}
	case "ctrl+u":
		m.detailScroll -= m.contentHeight() / 2
		if m.detailScroll < 0 {
			m.detailScroll = 0
		}
	case "s":
		m.mode = ui.ModeSearch
		m.statusbar.SetMode(ui.ModeSearch)
		m.searchbar.SetValue("")
		return m, m.searchbar.Focus()
	case "/":
		m.prevMode = ui.ModeDetail
		m.mode = ui.ModeFind
		m.statusbar.SetMode(ui.ModeFind)
		m.findInput.SetValue("")
		return m, m.findInput.Focus()
	case "n":
		if m.findQuery != "" {
			m.nextFindMatch()
		}
	case "N":
		if m.findQuery != "" {
			m.prevFindMatch()
		}
	case "O":
		if m.cursor < len(m.results) {
			openBrowser(m.results[m.cursor].URL)
			m.statusbar.SetInfo("Opened in browser")
		}
	case "y":
		if m.cursor < len(m.results) {
			_ = clipboard.WriteAll(m.results[m.cursor].URL)
			m.statusbar.SetInfo("URL copied!")
		}
	case "?":
		m.prevMode = ui.ModeDetail
		m.mode = ui.ModeHelp
		m.statusbar.SetMode(ui.ModeHelp)
	case "q", "esc":
		m.mode = ui.ModeList
		m.statusbar.SetMode(ui.ModeList)
		m.statusbar.SetInfo(fmt.Sprintf("%d results (pg %d)", len(m.results), m.searchPage+1))
		m.clearFind()
	}
	return m, nil
}

func (m Model) updateFind(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		m.findQuery = m.findInput.Value()
		m.computeFindMatches()
		m.mode = m.prevMode
		m.statusbar.SetMode(m.prevMode)
		if len(m.findMatches) > 0 {
			m.findIndex = 0
			m.jumpToFindMatch()
			m.statusbar.SetInfo(fmt.Sprintf("/%s [%d/%d]", m.findQuery, m.findIndex+1, len(m.findMatches)))
		} else if m.findQuery != "" {
			m.statusbar.SetInfo(fmt.Sprintf("/%s [no matches]", m.findQuery))
		}
		return m, nil
	case tea.KeyEsc:
		m.mode = m.prevMode
		m.statusbar.SetMode(m.prevMode)
		return m, nil
	}

	var cmd tea.Cmd
	m.findInput, cmd = m.findInput.Update(msg)
	return m, cmd
}

func (m Model) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "?":
		m.mode = m.prevMode
		m.statusbar.SetMode(m.prevMode)
	}
	return m, nil
}

// View renders the entire UI.
// Total output must be exactly m.height lines.
// Layout: contentLines (height-2 lines) + searchbar (1 line) + statusbar (1 line)
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	if m.mode == ui.ModeHelp {
		return ui.RenderHelp(m.width, m.height)
	}

	searchbar := m.searchbar.View()
	status := m.statusbar.View()

	// Content gets all lines except 2 (searchbar + statusbar)
	contentHeight := m.height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}

	// Build content as exactly contentHeight lines joined by \n (no trailing \n)
	var contentLines []string

	if m.loading {
		contentLines = m.buildLoading(contentHeight)
	} else {
		switch m.mode {
		case ui.ModeSearch:
			contentLines = m.buildWelcome(contentHeight)
		case ui.ModeList:
			contentLines = m.buildList(contentHeight)
		case ui.ModeDetail:
			contentLines = m.buildDetail(contentHeight)
		case ui.ModeFind:
			if m.prevMode == ui.ModeList {
				contentLines = m.buildList(contentHeight)
			} else {
				contentLines = m.buildDetail(contentHeight)
			}
			searchbar = m.findInput.View()
		}
	}

	// Pad or trim to exactly contentHeight lines
	for len(contentLines) < contentHeight {
		contentLines = append(contentLines, "")
	}
	contentLines = contentLines[:contentHeight]

	content := strings.Join(contentLines, "\n")
	return content + "\n" + searchbar + "\n" + status
}

func (m Model) contentHeight() int {
	h := m.height - 2
	if h < 1 {
		h = 1
	}
	return h
}

func (m Model) buildLoading(height int) []string {
	lines := []string{
		"",
		fmt.Sprintf("  %s Searching...", m.spinner.View()),
	}
	return lines
}

func (m Model) buildWelcome(height int) []string {
	return []string{
		"",
		lipgloss.NewStyle().Foreground(ui.ColorMuted).Render("  Type your search query and press Enter."),
		lipgloss.NewStyle().Foreground(ui.ColorMuted).Render("  Press ? for keybinding help."),
	}
}

func (m Model) buildList(height int) []string {
	if len(m.results) == 0 {
		return nil
	}

	var lines []string

	// Each result = 3 lines (title, url, snippet) + 1 blank = 4 lines
	itemHeight := 4
	visibleItems := height / itemHeight
	if visibleItems < 1 {
		visibleItems = 1
	}

	startIdx := 0
	if m.cursor >= visibleItems {
		startIdx = m.cursor - visibleItems + 1
	}
	endIdx := startIdx + visibleItems
	if endIdx > len(m.results) {
		endIdx = len(m.results)
	}

	for i := startIdx; i < endIdx && len(lines) < height; i++ {
		r := m.results[i]
		isSelected := i == m.cursor

		num := fmt.Sprintf("%d. ", i+1)
		title := num + r.Title
		url := r.URL
		snippet := r.Snippet

		if m.findQuery != "" {
			title = highlightText(title, m.findQuery)
			snippet = highlightText(snippet, m.findQuery)
		}

		if m.width > 4 && len(snippet) > m.width-4 {
			snippet = snippet[:m.width-4] + "..."
		}

		titleLine := ui.TitleStyle.Render(title)
		urlLine := ui.URLStyle.Render("  " + url)
		snippetLine := ui.SnippetStyle.Render("  " + snippet)

		block := titleLine + "\n" + urlLine + "\n" + snippetLine

		if isSelected {
			block = ui.SelectedStyle.Render(block)
		} else {
			block = ui.NormalStyle.Render(block)
		}

		// Split the rendered block into individual lines
		for _, l := range strings.Split(block, "\n") {
			if len(lines) < height {
				lines = append(lines, l)
			}
		}
		// Add blank separator line
		if len(lines) < height {
			lines = append(lines, "")
		}
	}

	return lines
}

func (m Model) buildDetail(height int) []string {
	if len(m.detailLines) == 0 {
		return nil
	}

	var lines []string
	end := m.detailScroll + height
	if end > len(m.detailLines) {
		end = len(m.detailLines)
	}

	for i := m.detailScroll; i < end; i++ {
		line := m.detailLines[i]
		if m.findQuery != "" {
			line = highlightText(line, m.findQuery)
		}
		lines = append(lines, "  "+line)
	}

	// Fill remaining with ~ (like vim)
	for len(lines) < height {
		lines = append(lines, "~")
	}

	return lines
}

// Search commands
func (m Model) doSearch() tea.Cmd {
	query := m.query
	page := m.searchPage
	engine := m.engine
	return func() tea.Msg {
		results, err := engine.Search(context.Background(), query, page)
		return searchResultMsg{results: results, err: err}
	}
}

func (m Model) doFetchPage(url string) tea.Cmd {
	fetcher := m.fetcher
	return func() tea.Msg {
		content, err := fetcher.FetchPage(url)
		return pageContentMsg{content: content, err: err}
	}
}

// Find helpers
func (m *Model) clearFind() {
	m.findQuery = ""
	m.findMatches = nil
	m.findIndex = 0
}

func (m *Model) computeFindMatches() {
	m.findMatches = nil
	if m.findQuery == "" {
		return
	}
	q := strings.ToLower(m.findQuery)

	if m.prevMode == ui.ModeList {
		for i, r := range m.results {
			if strings.Contains(strings.ToLower(r.Title), q) ||
				strings.Contains(strings.ToLower(r.Snippet), q) ||
				strings.Contains(strings.ToLower(r.URL), q) {
				m.findMatches = append(m.findMatches, i)
			}
		}
	} else {
		for i, line := range m.detailLines {
			if strings.Contains(strings.ToLower(line), q) {
				m.findMatches = append(m.findMatches, i)
			}
		}
	}
}

func (m *Model) jumpToFindMatch() {
	if len(m.findMatches) == 0 {
		return
	}
	target := m.findMatches[m.findIndex]
	if m.prevMode == ui.ModeList || m.mode == ui.ModeList {
		m.cursor = target
	} else {
		m.detailScroll = target
	}
}

func (m *Model) nextFindMatch() {
	if len(m.findMatches) == 0 {
		return
	}
	m.findIndex = (m.findIndex + 1) % len(m.findMatches)
	m.jumpToFindMatch()
	m.statusbar.SetInfo(fmt.Sprintf("/%s [%d/%d]", m.findQuery, m.findIndex+1, len(m.findMatches)))
}

func (m *Model) prevFindMatch() {
	if len(m.findMatches) == 0 {
		return
	}
	m.findIndex--
	if m.findIndex < 0 {
		m.findIndex = len(m.findMatches) - 1
	}
	m.jumpToFindMatch()
	m.statusbar.SetInfo(fmt.Sprintf("/%s [%d/%d]", m.findQuery, m.findIndex+1, len(m.findMatches)))
}

func highlightText(text, query string) string {
	if query == "" {
		return text
	}
	lower := strings.ToLower(text)
	q := strings.ToLower(query)
	idx := strings.Index(lower, q)
	if idx < 0 {
		return text
	}
	before := text[:idx]
	match := text[idx : idx+len(query)]
	after := text[idx+len(query):]
	return before + ui.MatchHighlightStyle.Render(match) + after
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		_ = cmd.Start()
	}
}
