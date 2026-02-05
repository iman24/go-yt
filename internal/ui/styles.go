package ui

import "github.com/charmbracelet/lipgloss"

var (
	// TitleStyle for titles
	TitleStyle = lipgloss.NewStyle().Bold(true)

	// HelpStyle for help text
	HelpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))

	// StatusStyle for status messages
	StatusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

	// BannerColors for the ASCII art banner
	BannerColors = []lipgloss.Color{
		lipgloss.Color("#3B82F6"),
		lipgloss.Color("#22C55E"),
		lipgloss.Color("#F59E0B"),
		lipgloss.Color("#F97316"),
		lipgloss.Color("#EF4444"),
	}
)
