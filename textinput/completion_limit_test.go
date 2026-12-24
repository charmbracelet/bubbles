package textinput

import (
	"charm.land/bubbletea/v2"
	"testing"
)

func TestSuggestionRespectsCharLimit(t *testing.T) {
	m := New()
	m.CharLimit = 3
	m.ShowSuggestions = true
	m.SetSuggestions([]string{"café"})
	m.SetValue("C")
	m.Focus()
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if got := m.Value(); got != "Caf" {
		t.Fatalf("value = %q, want Caf", got)
	}
}
