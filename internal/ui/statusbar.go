package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type Mode int

const (
	ModeSearch Mode = iota
	ModeList
	ModeDetail
	ModeHelp
	ModeFind
)

func (m Mode) String() string {
	switch m {
	case ModeSearch:
		return "SEARCH"
	case ModeList:
		return "LIST"
	case ModeDetail:
		return "DETAIL"
	case ModeHelp:
		return "HELP"
	case ModeFind:
		return "FIND"
	default:
		return "?"
	}
}

// StatusBar renders the bottom status line.
type StatusBar struct {
	width   int
	mode    Mode
	engine  string
	info    string
	err     string
}

func NewStatusBar(engine string) StatusBar {
	return StatusBar{engine: engine}
}

func (s *StatusBar) SetWidth(w int)      { s.width = w }
func (s *StatusBar) SetMode(m Mode)      { s.mode = m }
func (s *StatusBar) SetInfo(info string)  { s.info = info }
func (s *StatusBar) SetError(err string)  { s.err = err }
func (s *StatusBar) ClearError()          { s.err = "" }

func (s StatusBar) View() string {
	modeStyle := lipgloss.NewStyle().
		Background(ColorPrimary).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1)

	mode := modeStyle.Render(s.mode.String())

	var right string
	if s.err != "" {
		right = lipgloss.NewStyle().Foreground(ColorError).Render(s.err)
	} else if s.info != "" {
		right = s.info
	}

	hints := s.hints()
	engineLabel := lipgloss.NewStyle().Foreground(ColorMuted).Render(fmt.Sprintf("[%s]", s.engine))

	middle := fmt.Sprintf(" %s %s", engineLabel, hints)

	// Fill remaining space
	used := lipgloss.Width(mode) + lipgloss.Width(middle) + lipgloss.Width(right)
	gap := s.width - used
	if gap < 0 {
		gap = 0
	}
	padding := lipgloss.NewStyle().Width(gap).Render("")

	bar := mode + middle + padding + right
	return StatusBarStyle.Width(s.width).Render(bar)
}

func (s StatusBar) hints() string {
	style := lipgloss.NewStyle().Foreground(ColorMuted)
	switch s.mode {
	case ModeSearch:
		return style.Render("enter:search  esc:cancel")
	case ModeList:
		return style.Render("j/k:nav  o:open  O:browser  n/N:page  s:search  /:find  ?:help  q:quit")
	case ModeDetail:
		return style.Render("j/k:scroll  O:browser  s:search  /:find  q:back")
	case ModeFind:
		return style.Render("enter:confirm  esc:cancel  n/N:next/prev")
	case ModeHelp:
		return style.Render("q/esc:close")
	}
	return ""
}
