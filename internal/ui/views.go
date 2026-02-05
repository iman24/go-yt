package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/iman/go-yt/internal/youtube"
)

// renderBanner renders the ASCII art banner
func renderBanner() string {
	lines := []string{
		"  ____    ___   __   __  _____ ",
		" / ___|  / _ \\  \\ \\ / / |_   _|",
		"| |  _  | | | |  \\ V /    | |  ",
		"| |_| | | |_| |   | |     | |  ",
		" \\____|  \\___/    |_|     |_|  ",
	}

	var b strings.Builder
	for i, line := range lines {
		style := lipgloss.NewStyle().Bold(true).Foreground(BannerColors[i%len(BannerColors)])
		b.WriteString(style.Render(line))
		if i < len(lines)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// renderQueue renders the queue display
func renderQueue(queue []youtube.VideoItem) string {
	if len(queue) == 0 {
		return ""
	}
	title := lipgloss.NewStyle().Bold(true).Render("\nAntrean:")
	maxItems := 5
	if len(queue) < maxItems {
		maxItems = len(queue)
	}
	var b strings.Builder
	b.WriteString(title)
	for i := 0; i < maxItems; i++ {
		b.WriteString(fmt.Sprintf("\n%d. %s • %s", i+1, queue[i].Snippet.Title, queue[i].Snippet.ChannelTitle))
	}
	if len(queue) > maxItems {
		b.WriteString(fmt.Sprintf("\n... dan %d item lainnya", len(queue)-maxItems))
	}
	return b.String()
}

// renderStatus renders the status message
func renderStatus(status string) string {
	if status == "" {
		return ""
	}
	return "\n" + StatusStyle.Render(status)
}
