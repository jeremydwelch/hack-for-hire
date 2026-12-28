package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jeremydwelch/hack-for-hire/internal/game"
)

// browser is the player's web browser: an address bar and one page.
type browser struct {
	address textinput.Model
	typing  bool // the address bar has the keyboard
	view    viewport.Model
	url     string
	source  string
	problem string
	back    []string
	choice  int  // selected link
	raw     bool // showing the source
}

func newBrowser() browser {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = "type an address"
	in.Focus()
	return browser{address: in, typing: true, view: viewport.New(1, 1)}
}

func (b *browser) resize(w, h int) {
	b.address.Width = max(1, w-8)
	b.view.Width = max(1, w)
	b.view.Height = max(1, h)
	b.refresh()
}

func (b *browser) refresh() {
	content := render(b.source, b.choice)
	switch {
	case b.problem != "":
		content = lineStyles[game.Bad].Render(b.problem)
	case b.raw:
		content = b.source
	}
	b.view.SetContent(lipgloss.NewStyle().Width(b.view.Width).Render(strings.TrimRight(content, "\n")))
}

// show displays the result of loading an address.
func (b *browser) show(url, source string, err error) {
	b.url, b.source, b.problem = url, source, ""
	if err != nil {
		b.problem = err.Error()
	}
	b.choice, b.raw, b.typing = 0, false, false
	b.address.SetValue(url)
	b.refresh()
	b.view.GotoTop()
}

func (b *browser) choose(step int) {
	b.choice = max(0, min(len(links(b.source))-1, b.choice+step))
	b.refresh()
}

func (b *browser) editAddress() {
	b.typing = true
	b.address.SetValue("")
}

func (b *browser) stopEditing() {
	b.typing = false
	b.address.SetValue(b.url)
}

// browserKey handles a key while the browser is open. Shortcuts are the usual ones.
func (m Model) browserKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	b := &m.browser
	switch msg.String() {
	case "ctrl+b":
		m.screen = shellScreen
		return m, nil
	case "ctrl+l":
		b.editAddress()
		return m, nil
	case "ctrl+u":
		b.raw = !b.raw
		b.refresh()
		return m, nil
	case "pgup", "pgdown":
		var cmd tea.Cmd
		b.view, cmd = b.view.Update(msg)
		return m, cmd
	}
	if b.typing {
		return m.addressKey(msg)
	}
	switch msg.String() {
	case "esc":
		m.screen = shellScreen
	case "down", "tab":
		b.choose(1)
	case "up", "shift+tab":
		b.choose(-1)
	case "enter":
		if to := links(b.source); !b.raw && len(to) > 0 {
			m.visit(follow(b.url, to[b.choice]))
		}
	case "left", "backspace":
		m.goBack()
	}
	return m, nil
}

func (m Model) addressKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "enter":
		if to := strings.TrimSpace(m.browser.address.Value()); to != "" {
			m.visit(game.WithScheme(to))
		}
	case "esc":
		if m.browser.url == "" {
			m.screen = shellScreen
			return m, nil
		}
		m.browser.stopEditing()
	default:
		m.browser.address, cmd = m.browser.address.Update(msg)
	}
	return m, cmd
}

// visit goes to a new page and remembers the old one.
func (m *Model) visit(url string) {
	if m.browser.url != "" {
		m.browser.back = append(m.browser.back, m.browser.url)
	}
	m.load(url)
}

func (m *Model) goBack() {
	last := len(m.browser.back) - 1
	if last < 0 {
		return
	}
	url := m.browser.back[last]
	m.browser.back = m.browser.back[:last]
	m.load(url)
}

func (m *Model) load(url string) {
	source, news, err := m.game.Browse(url)
	m.browser.show(url, source, err)
	m.print(news)
	m.syncPrompt()
}

func (m Model) browserView() string {
	b := m.browser
	keys := "enter open, ^U source, ^L address, ^B terminal"
	if b.typing {
		keys = "enter go, ^B terminal"
	}
	help := lipgloss.NewStyle().MaxWidth(m.logWidth()).Render(dim.Render(keys))
	return lipgloss.JoinVertical(lipgloss.Left, title.Render("WEB ")+b.address.View(), "", b.view.View(), help)
}
