package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/jeremydwelch/hack-for-hire/internal/game"
)

var (
	green = lipgloss.Color("42")
	amber = lipgloss.Color("214")
	red   = lipgloss.Color("203")
	gray  = lipgloss.Color("244")

	dim      = lipgloss.NewStyle().Foreground(gray)
	title    = lipgloss.NewStyle().Foreground(green).Bold(true)
	selected = lipgloss.NewStyle().Reverse(true)

	lineStyles = map[game.Kind]lipgloss.Style{
		game.Plain: lipgloss.NewStyle(),
		game.Dim:   dim,
		game.Good:  lipgloss.NewStyle().Foreground(green),
		game.Warn:  lipgloss.NewStyle().Foreground(amber),
		game.Bad:   lipgloss.NewStyle().Foreground(red),
	}
	alertStyles = map[game.Alert]lipgloss.Style{
		game.Quiet:      lineStyles[game.Good],
		game.Suspicious: lineStyles[game.Warn],
		game.Hunting:    lineStyles[game.Bad],
	}
)

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}
	if m.screen == boardScreen {
		return m.board()
	}
	left := lipgloss.JoinVertical(lipgloss.Left, m.view.View(), "", m.input.View())
	if m.screen == browserScreen {
		left = m.browserView()
	}
	if !m.showPanel() {
		return m.header() + "\n" + left
	}
	panel := lipgloss.NewStyle().Width(panelW).Height(m.height-1).MaxHeight(m.height-1).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(gray).PaddingLeft(1).Render(m.panel())
	left = lipgloss.NewStyle().Width(m.logWidth()).Render(left)
	return m.header() + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, left, panel)
}

func (m Model) board() string {
	out := []string{title.Render("HACK FOR HIRE") + dim.Render("  open contracts"), ""}
	for i := range m.contracts {
		out = append(out, m.boardRow(i))
	}
	out = append(out, "", m.boardDetail(), "")
	if m.progress.AllDone(m.contracts) {
		out = append(out, title.Render("That's the whole demo. Thanks for playing."), "")
	}
	out = append(out, dim.Render("up/down choose, enter accept, q quit"))
	return lipgloss.NewStyle().Width(m.width).Render(strings.Join(out, "\n"))
}

func (m Model) boardRow(i int) string {
	c, mark, style := m.contracts[i], "      ", lineStyles[game.Plain]
	switch {
	case m.progress.Done[c.ID]:
		mark, style = "done  ", lineStyles[game.Good]
	case !m.unlocked(i):
		mark, style = "locked", dim
	}
	cursor := "  "
	if i == m.choice {
		cursor, style = "> ", style.Reverse(true)
	}
	return style.Render(fmt.Sprintf("%s%s  %-14s %-9s $%-5d %s ", cursor, mark, c.Title, c.Level, c.Pay, game.Span(c.Deadline)))
}

func (m Model) boardDetail() string {
	if !m.unlocked(m.choice) {
		before := m.contracts[m.choice-1].Title
		if m.refused {
			return lineStyles[game.Warn].Render("Locked: finish " + before + " first.")
		}
		return dim.Render("Finish " + before + " to unlock this contract.")
	}
	c := m.contracts[m.choice]
	return title.Render("Client  ") + c.Client + "\n" + title.Render("Teaches ") + c.Teaches
}

func (m Model) header() string {
	g := m.game
	due := dim.Render("  " + g.Clock() + ", " + game.Span(g.Remaining()) + " left  ")
	alert := alertStyles[g.Alert()].Render(fmt.Sprintf("noise %.0f %s", g.Noise, g.Alert()))
	return title.Render(g.Contract.Title) + due + alert
}

func (m Model) panel() string {
	sections := []string{m.mapSection(), m.noiseSection(), m.goalSection()}
	if step, ok := m.game.NextStep(); ok && m.game.Status == game.Playing {
		sections = append(sections, title.Render("NEXT")+"\n"+step.Text)
	}
	return strings.Join(sections, "\n\n")
}

func (m Model) mapSection() string {
	help := " ctrl+t"
	if m.mapFocus {
		help = " enter picks"
	}
	out := []string{title.Render("NETWORK") + dim.Render(help), m.mapRow("you", "", m.game.Host().Name == "home")}
	for i, h := range m.game.Known() {
		indent := "└ "
		if h.Behind != "" {
			indent = "  └ "
		}
		row := m.mapRow(indent+h.Name, h.IP, h == m.game.Host())
		if m.mapFocus && i == m.mapChoice {
			row = selected.Render(indent + h.Name + " " + h.IP)
		} else if h.Access {
			row = lineStyles[game.Good].Render(row)
		}
		out = append(out, row)
		if h.Scanned {
			out = append(out, dim.Render("     "+services(h)))
		}
	}
	return strings.Join(out, "\n")
}

func (m Model) mapRow(name, ip string, here bool) string {
	row := strings.TrimSpace(name + " " + ip)
	if strings.HasPrefix(name, " ") {
		row = name + " " + ip
	}
	if here {
		row += " *"
	}
	return row
}

func services(h *game.Host) string {
	var out []string
	for _, p := range h.Ports {
		out = append(out, fmt.Sprintf("%d %s", p.Number, p.Service))
	}
	return strings.Join(out, ", ")
}

func (m Model) noiseSection() string {
	g := m.game
	return title.Render("NOISE") + " " + g.Alert().String() + "\n" +
		alertStyles[g.Alert()].Render(bar(g.Noise/game.MaxNoise, panelW-4))
}

func (m Model) goalSection() string {
	out := []string{title.Render("GOALS")}
	for _, g := range m.game.Contract.Goals {
		mark, style := "[ ] ", lineStyles[game.Plain]
		if m.game.GoalDone(g) {
			mark, style = "[x] ", lineStyles[game.Good]
		}
		out = append(out, style.Render(mark+g.Text))
	}
	return strings.Join(out, "\n")
}

// bar draws a value from 0 to 1 as a row of blocks.
func bar(value float64, width int) string {
	full := int(min(1, max(0, value))*float64(width) + 0.5)
	return strings.Repeat("█", full) + strings.Repeat("░", width-full)
}
