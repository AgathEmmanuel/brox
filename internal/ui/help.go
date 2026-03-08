package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type helpEntry struct {
	key  string
	desc string
}

// RenderHelp renders the help overlay.
func RenderHelp(width, height int) string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Render("Brox Keybindings")

	sections := []struct {
		name    string
		entries []helpEntry
	}{
		{
			name: "Navigation",
			entries: []helpEntry{
				{"j / ↓", "Move down"},
				{"k / ↑", "Move up"},
				{"gg", "Go to top"},
				{"G", "Go to bottom"},
				{"Ctrl+d", "Half page down"},
				{"Ctrl+u", "Half page up"},
			},
		},
		{
			name: "Actions",
			entries: []helpEntry{
				{"o", "Open result in terminal"},
				{"O (shift)", "Open URL in system browser"},
				{"s", "New search"},
				{"/", "Find in current view"},
				{"n / N", "Next/prev match or results page"},
				{"y", "Copy URL to clipboard"},
			},
		},
		{
			name: "General",
			entries: []helpEntry{
				{"?", "Toggle this help"},
				{"q / Esc", "Back / quit"},
				{"Ctrl+c", "Force quit"},
			},
		},
	}

	var b strings.Builder
	b.WriteString(title + "\n\n")

	for _, sec := range sections {
		secTitle := lipgloss.NewStyle().Bold(true).Foreground(ColorSecondary).Render(sec.name)
		b.WriteString(secTitle + "\n")
		for _, e := range sec.entries {
			key := HelpKeyStyle.Width(12).Render(e.key)
			desc := HelpDescStyle.Render(e.desc)
			b.WriteString(fmt.Sprintf("  %s  %s\n", key, desc))
		}
		b.WriteString("\n")
	}

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 2).
		Width(50)

	box := boxStyle.Render(b.String())

	// Center the box
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
