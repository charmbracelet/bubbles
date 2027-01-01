package textinput

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Scrolling must not cut a character made of several runes in two, or the input
// ends up wider than it was asked to be.
func TestScrollKeepsCharactersWhole(t *testing.T) {
	const text = "1️⃣ ❤️ 👨‍👩‍👧‍👦 स्त्री ab 👍🏽 世界 शक्ति c 🏳️‍🌈 é"
	m := New()
	m.Prompt = ""
	m.SetWidth(12)
	m.Focus()
	m.SetValue(text)

	for i := range len([]rune(text)) + 1 {
		view := m.View()
		if w := lipgloss.Width(view); w > m.Width()+1 {
			t.Errorf("%d to the left: %d cells wide, want at most %d: %q", i, w, m.Width()+1, view)
		}
		if got := strings.TrimRight(ansi.Strip(view), " "); !strings.Contains(text, got) {
			t.Errorf("%d to the left: %q isn't part of the value", i, got)
		}
		m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	}
}
