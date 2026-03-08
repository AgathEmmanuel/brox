package ui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// SearchBar is the query input component.
type SearchBar struct {
	input  textinput.Model
	label  string
	width  int
}

// NewSearchBar creates a new search bar.
func NewSearchBar() SearchBar {
	ti := textinput.New()
	ti.Placeholder = "search the web..."
	ti.CharLimit = 256
	ti.PromptStyle = lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	ti.Prompt = " brox > "
	ti.Focus()
	return SearchBar{input: ti, label: "brox"}
}

func (s *SearchBar) SetWidth(w int) {
	s.width = w
	s.input.Width = w - 10
}

func (s *SearchBar) Focus() tea.Cmd {
	return s.input.Focus()
}

func (s *SearchBar) Blur() {
	s.input.Blur()
}

func (s *SearchBar) Value() string {
	return s.input.Value()
}

func (s *SearchBar) SetValue(v string) {
	s.input.SetValue(v)
}

func (s SearchBar) Update(msg tea.Msg) (SearchBar, tea.Cmd) {
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	return s, cmd
}

func (s SearchBar) View() string {
	return HeaderStyle.Width(s.width).Render(s.input.View())
}
