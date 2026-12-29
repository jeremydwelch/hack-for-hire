// Package ui draws the game in a terminal: a contract board, a shell and a map.
package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jeremydwelch/hack-for-hire/internal/game"
)

const (
	panelW   = 32
	minWidth = 76 // narrower than this, the side panel is hidden
)

type screen int

const (
	boardScreen screen = iota
	shellScreen
	browserScreen
)

type Model struct {
	base      game.Base
	contracts []game.Contract
	progress  *game.Progress
	openAll   bool // ignore the unlock order, for demos
	screen    screen
	choice    int  // selected contract
	refused   bool // the player just tried to open a locked contract

	game      *game.Game
	input     textinput.Model
	view      viewport.Model
	lines     []string
	history   history
	mapFocus  bool
	mapChoice int
	browser   browser

	width, height int
}

func New(b game.Base, contracts []game.Contract, openAll bool) Model {
	in := textinput.New()
	in.Focus()
	return Model{browser: newBrowser(), base: b, contracts: contracts, progress: game.NewProgress(), openAll: openAll, input: in, view: viewport.New(0, 0)}
}

func (m Model) Init() tea.Cmd { return textinput.Blink }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+q" {
			return m, tea.Quit
		}
		switch {
		case m.screen == boardScreen:
			return m.boardKey(msg)
		case m.screen == browserScreen:
			return m.browserKey(msg)
		case m.mapFocus:
			return m.mapKey(msg)
		}
		return m.shellKey(msg)
	}
	var cmd tea.Cmd
	if m.screen == browserScreen {
		m.browser.address, cmd = m.browser.address.Update(msg)
		return m, cmd
	}
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) boardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	m.refused = false
	switch msg.String() {
	case "up", "k":
		m.choice = max(0, m.choice-1)
	case "down", "j":
		m.choice = min(len(m.contracts)-1, m.choice+1)
	case "enter":
		if !m.unlocked(m.choice) {
			m.refused = true
			return m, nil
		}
		m.accept()
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) unlocked(i int) bool { return m.openAll || m.progress.Unlocked(m.contracts, i) }

// toBoard shows the contracts, moving on from one that was just finished.
func (m *Model) toBoard() {
	m.screen = boardScreen
	if m.game.Status == game.Won {
		m.choice = min(len(m.contracts)-1, m.choice+1)
	}
}

// accept starts the selected contract from the beginning.
func (m *Model) accept() {
	m.screen = shellScreen
	m.game = game.New(m.base, m.contracts[m.choice])
	m.lines, m.history, m.mapChoice = nil, history{}, 0
	m.input.Reset()
	m.browser = newBrowser()
	m.resizeBrowser()
	m.print(m.game.Intro())
	m.syncPrompt()
}

func (m Model) shellKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "ctrl+c":
		m.game.Cancel()
		m.input.Reset()
		m.syncPrompt()
	case "ctrl+b":
		m.screen = browserScreen
	case "ctrl+t":
		m.mapFocus = m.showPanel() && !m.game.Masked() && len(m.game.Known()) > 0
	case "enter":
		return m.submit()
	case "tab":
		if !m.game.Masked() {
			m.setInput(m.game.Complete(m.input.Value()))
		}
	case "up":
		if !m.game.Masked() {
			m.setInput(m.history.prev())
		}
	case "down":
		if !m.game.Masked() {
			m.setInput(m.history.next())
		}
	case "pgup", "pgdown":
		m.view, cmd = m.view.Update(msg)
	default:
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

// mapKey moves around the map; Enter types the chosen address into the prompt.
func (m Model) mapKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	hosts := m.game.Known()
	switch msg.String() {
	case "up", "k":
		m.mapChoice = max(0, m.mapChoice-1)
	case "down", "j":
		m.mapChoice = min(len(hosts)-1, m.mapChoice+1)
	case "enter":
		m.setInput(m.input.Value() + hosts[m.mapChoice].IP)
		m.mapFocus = false
	case "esc", "ctrl+t", "ctrl+c":
		m.mapFocus = false
	}
	return m, nil
}

func (m *Model) setInput(line string) {
	m.input.SetValue(line)
	m.input.CursorEnd()
}

func (m Model) submit() (tea.Model, tea.Cmd) {
	line := m.input.Value()
	m.input.Reset()
	if m.game.Masked() {
		m.echo("")
		m.exec(line)
		return m, nil
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return m, nil
	}
	m.history.add(line)
	if to, ok := strings.CutPrefix(line, "browser "); ok {
		m.screen = browserScreen
		m.visit(game.WithScheme(strings.TrimSpace(to)))
		return m, nil
	}
	switch line {
	case "quit":
		return m, tea.Quit
	case "browser":
		m.screen = browserScreen
	case "contracts":
		m.toBoard()
	case "retry":
		m.accept()
	case "clear":
		m.lines = nil
		m.refresh()
	default:
		m.echo(line)
		m.exec(line)
	}
	return m, nil
}

func (m *Model) echo(line string) {
	m.print([]game.Line{{Text: m.game.Prompt() + line, Kind: game.Dim}})
}

func (m *Model) exec(line string) {
	m.print(m.game.Exec(line))
	if m.game.Status == game.Won {
		m.progress.Complete(m.game.Contract)
	}
	m.syncPrompt()
}

func (m *Model) syncPrompt() {
	m.input.EchoMode = textinput.EchoNormal
	if m.game == nil {
		return
	}
	if m.game.Masked() {
		m.input.EchoMode = textinput.EchoNone
	}
	m.input.Prompt = m.game.Prompt()
	m.input.Width = max(1, m.logWidth()-len(m.input.Prompt)-1)
}

func (m *Model) print(lines []game.Line) {
	if len(lines) == 0 {
		return
	}
	for _, l := range lines {
		m.lines = append(m.lines, lineStyles[l.Kind].Render(l.Text))
	}
	m.refresh()
}

// refresh rewraps the log to the current width and scrolls to the end.
func (m *Model) refresh() {
	w := max(1, m.view.Width)
	m.view.SetContent(lipgloss.NewStyle().Width(w).Render(strings.Join(m.lines, "\n")))
	m.view.GotoBottom()
}

func (m Model) showPanel() bool { return m.width >= minWidth }

func (m Model) logWidth() int {
	if m.showPanel() {
		return m.width - panelW - 1
	}
	return m.width
}

func (m *Model) resize(w, h int) {
	m.width, m.height = w, h
	m.mapFocus = m.mapFocus && m.showPanel()
	m.view.Width = max(1, m.logWidth())
	m.view.Height = max(1, h-3) // header, blank line, input
	m.resizeBrowser()
	m.syncPrompt()
	m.refresh()
}

// resizeBrowser leaves room for the header, address bar, a gap and the key help.
func (m *Model) resizeBrowser() { m.browser.resize(m.logWidth()-1, m.height-4) }
