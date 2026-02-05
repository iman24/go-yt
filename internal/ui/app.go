package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/iman/go-yt/internal/player"
	"github.com/iman/go-yt/internal/youtube"
)

type appState int

const (
	stateSearch appState = iota
	stateResults
	stateQueueInput
)

type playDoneMsg struct {
	title string
	err   error
}

type searchDoneMsg struct {
	query   string
	results []youtube.VideoItem
	err     error
}

// AppModel is the main Bubble Tea model
type AppModel struct {
	state     appState
	input     textinput.Model
	queueIn   textinput.Model
	table     table.Model
	results   []youtube.VideoItem
	lastQuery string
	status    string
	playing   bool
	width     int
	loading   bool
	spinner   spinner.Model
	queue     []youtube.VideoItem

	// Dependencies
	youtubeClient youtube.Client
	player        player.Player
}

// NewAppModel creates a new application model
func NewAppModel(youtubeClient youtube.Client, audioPlayer player.Player) *AppModel {
	input := textinput.New()
	input.Placeholder = "Cari video YouTube..."
	input.Focus()
	input.CharLimit = 100
	input.Width = 50

	queueIn := textinput.New()
	queueIn.Placeholder = "Contoh: 1,2,3-5"
	queueIn.CharLimit = 200
	queueIn.Width = 50

	spin := spinner.New()
	spin.Spinner = spinner.Line

	return &AppModel{
		state:         stateSearch,
		input:         input,
		queueIn:       queueIn,
		spinner:       spin,
		youtubeClient: youtubeClient,
		player:        audioPlayer,
	}
}

// Init initializes the model
func (m *AppModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)
	case searchDoneMsg:
		return m.handleSearchDone(msg)
	case playDoneMsg:
		return m.handlePlayDone(msg)
	case tea.WindowSizeMsg:
		return m.handleWindowResize(msg)
	case spinner.TickMsg:
		if m.loading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
	}

	// Delegate to appropriate input handler
	switch m.state {
	case stateSearch:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if m.loading {
			return m, tea.Batch(cmd, m.spinner.Tick)
		}
		return m, cmd
	case stateResults:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	case stateQueueInput:
		var cmd tea.Cmd
		m.queueIn, cmd = m.queueIn.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *AppModel) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateSearch:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			query := strings.TrimSpace(m.input.Value())
			if query == "" {
				m.status = "Query tidak boleh kosong."
				return m, nil
			}
			m.status = fmt.Sprintf("Mencari: %s ...", query)
			m.lastQuery = query
			m.loading = true
			return m, tea.Batch(
				m.searchYouTubeCmd(query),
				m.spinner.Tick,
			)
		}
	case stateResults:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "b":
			m.state = stateSearch
			m.input.SetValue(m.lastQuery)
			m.input.Focus()
			return m, nil
		case "a":
			m.state = stateQueueInput
			m.queueIn.SetValue("")
			m.queueIn.Focus()
			return m, nil
		case "n":
			if m.playing {
				return m, nil
			}
			return m.playNextFromQueue()
		case "enter", "p":
			if m.playing {
				return m, nil
			}
			index := m.table.Cursor()
			if index >= 0 && index < len(m.results) {
				videoID := m.results[index].ID.VideoID
				title := m.results[index].Snippet.Title
				m.playing = true
				m.status = fmt.Sprintf("Memutar: %s", title)
				return m, m.playAudioCmd(videoID, title)
			}
		}
	case stateQueueInput:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.state = stateResults
			return m, nil
		case "enter":
			raw := strings.TrimSpace(m.queueIn.Value())
			if raw == "" {
				m.status = "Input kosong. Contoh: 1,2,3-5"
				m.state = stateResults
				return m, nil
			}
			indexes, err := parseSelectionInput(raw, len(m.results))
			if err != nil {
				m.status = fmt.Sprintf("Format salah: %v", err)
				m.state = stateResults
				return m, nil
			}
			added := 0
			for _, idx := range indexes {
				m.queue = append(m.queue, m.results[idx])
				added++
			}
			m.status = fmt.Sprintf("Masuk antrean: %d item", added)
			m.state = stateResults
			return m, nil
		case "n":
			if m.playing {
				return m, nil
			}
			return m.playNextFromQueue()
		}
	}
	return m, nil
}

func (m *AppModel) handleSearchDone(msg searchDoneMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.status = fmt.Sprintf("Gagal mencari: %v", msg.err)
		m.loading = false
		m.state = stateSearch
		return m, nil
	}
	m.results = msg.results
	m.table = buildResultsTable(msg.results, m.width)
	m.state = stateResults
	m.loading = false
	if len(msg.results) == 0 {
		m.status = "Tidak ada hasil."
	} else {
		m.status = fmt.Sprintf("%d hasil untuk: %s", len(msg.results), msg.query)
	}
	return m, nil
}

func (m *AppModel) handlePlayDone(msg playDoneMsg) (tea.Model, tea.Cmd) {
	m.playing = false
	if msg.err != nil {
		m.status = fmt.Sprintf("Gagal memutar: %v", msg.err)
	} else {
		m.status = fmt.Sprintf("Selesai: %s", msg.title)
	}
	return m, nil
}

func (m *AppModel) handleWindowResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.width = msg.Width
	if m.state == stateResults {
		cursor := m.table.Cursor()
		m.table = buildResultsTable(m.results, m.width)
		m.table.SetCursor(cursor)
	}
	return m, nil
}

// View renders the UI
func (m *AppModel) View() string {
	status := renderStatus(m.status)

	switch m.state {
	case stateSearch:
		banner := renderBanner()
		title := TitleStyle.Render("Cari YouTube")
		help := HelpStyle.Render("Enter: cari • q: keluar")
		sp := ""
		if m.loading {
			sp = " " + m.spinner.View()
		}
		return banner + "\n" + title + "\n" + m.input.View() + sp + "\n" + help + status
	case stateResults:
		title := TitleStyle.Render(fmt.Sprintf("Hasil pencarian: %s", m.lastQuery))
		help := HelpStyle.Render("Enter/p: putar • n: putar antrean • a: tambah antrean • b: kembali • q: keluar")
		queue := renderQueue(m.queue)
		return title + "\n" + m.table.View() + "\n" + help + status + queue
	case stateQueueInput:
		title := TitleStyle.Render("Tambah ke antrean")
		help := HelpStyle.Render("Masukkan: 1,2,3-5 • Enter: tambah • n: putar antrean • esc: batal")
		queue := renderQueue(m.queue)
		return title + "\n" + m.table.View() + "\n" + m.queueIn.View() + "\n" + help + status + queue
	default:
		return ""
	}
}

func (m *AppModel) searchYouTubeCmd(query string) tea.Cmd {
	return func() tea.Msg {
		results, err := m.youtubeClient.Search(context.Background(), query)
		return searchDoneMsg{
			query:   query,
			results: results,
			err:     err,
		}
	}
}

func (m *AppModel) playAudioCmd(videoID, title string) tea.Cmd {
	return func() tea.Msg {
		err := m.player.Play(context.Background(), videoID, title)
		return playDoneMsg{
			title: title,
			err:   err,
		}
	}
}

func (m *AppModel) playNextFromQueue() (*AppModel, tea.Cmd) {
	if len(m.queue) == 0 {
		m.status = "Antrean kosong."
		return m, nil
	}
	item := m.queue[0]
	m.queue = m.queue[1:]
	m.playing = true
	m.status = fmt.Sprintf("Memutar antrean: %s", item.Snippet.Title)
	return m, m.playAudioCmd(item.ID.VideoID, item.Snippet.Title)
}
