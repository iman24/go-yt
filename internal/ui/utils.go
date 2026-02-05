package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"

	"github.com/iman/go-yt/internal/youtube"
)

// parseSelectionInput parses user input like "1,2,3-5" into slice of indices
func parseSelectionInput(input string, max int) ([]int, error) {
	clean := strings.ReplaceAll(input, " ", "")
	if clean == "" {
		return nil, fmt.Errorf("kosong")
	}

	parts := strings.Split(clean, ",")
	seen := make(map[int]bool)
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		if part == "" {
			return nil, fmt.Errorf("ada koma ganda")
		}
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return nil, fmt.Errorf("range tidak valid: %s", part)
			}
			start, err := strconv.Atoi(rangeParts[0])
			if err != nil {
				return nil, fmt.Errorf("angka tidak valid: %s", rangeParts[0])
			}
			end, err := strconv.Atoi(rangeParts[1])
			if err != nil {
				return nil, fmt.Errorf("angka tidak valid: %s", rangeParts[1])
			}
			if start < 1 || end < 1 || start > max || end > max {
				return nil, fmt.Errorf("range di luar 1-%d", max)
			}
			if start > end {
				start, end = end, start
			}
			for i := start; i <= end; i++ {
				idx := i - 1
				if !seen[idx] {
					seen[idx] = true
					result = append(result, idx)
				}
			}
			continue
		}

		num, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("angka tidak valid: %s", part)
		}
		if num < 1 || num > max {
			return nil, fmt.Errorf("angka di luar 1-%d: %d", max, num)
		}
		idx := num - 1
		if !seen[idx] {
			seen[idx] = true
			result = append(result, idx)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("tidak ada pilihan")
	}
	return result, nil
}

// buildResultsTable creates a table from search results
func buildResultsTable(results []youtube.VideoItem, width int) table.Model {
	rows := make([]table.Row, 0, len(results))
	for i, item := range results {
		rows = append(rows, table.Row{
			fmt.Sprintf("%d", i+1),
			item.Snippet.Title,
			item.Snippet.ChannelTitle,
		})
	}

	colNo := 4
	colChannel := 30
	minTitle := 20
	if width > 0 {
		available := width - colNo - colChannel - 6
		if available < minTitle {
			colChannel = maxInt(18, width-colNo-minTitle-6)
		} else if available > 80 {
			colChannel = minInt(36, colChannel+10)
		}
	}
	colTitle := maxInt(minTitle, width-colNo-colChannel-6)

	columns := []table.Column{
		{Title: "No", Width: colNo},
		{Title: "Judul", Width: colTitle},
		{Title: "Channel", Width: colChannel},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(minInt(len(rows), 12)),
	)

	styles := table.DefaultStyles()
	styles.Header = styles.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	styles.Selected = styles.Selected.
		Foreground(lipgloss.Color("230")).
		Background(lipgloss.Color("62")).
		Bold(true)
	t.SetStyles(styles)

	return t
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
