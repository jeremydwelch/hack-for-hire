package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jeremydwelch/hack-for-hire/internal/game"
)

func TestEnterOnALockedContractSaysWhy(t *testing.T) {
	var m tea.Model = New(game.Base{}, []game.Contract{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}, false)
	press := func(k tea.KeyType) string {
		m, _ = m.Update(tea.KeyMsg{Type: k})
		return m.View()
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	const locked = "Locked: finish First first."
	if view := press(tea.KeyDown); strings.Contains(view, locked) {
		t.Fatalf("refused before Enter was pressed:\n%s", view)
	}
	if view := press(tea.KeyEnter); !strings.Contains(view, locked) {
		t.Fatalf("Enter on a locked contract gave no reason:\n%s", view)
	}
	if view := press(tea.KeyUp); strings.Contains(view, locked) {
		t.Fatalf("the message stayed after moving away:\n%s", view)
	}
}
