package textinput

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSuggestCurrentWord(t *testing.T) {
	input := New()
	input.ShowSuggestions = true
	input.SuggestCurrentWord = true
	input.SetWidth(40)
	input.Focus()
	input.SetSuggestions([]string{"file:", "repo:", "résumé:"})
	input.SetValue("search FI archived:yes")
	input.SetCursor(len("search FI"))
	if got := input.CurrentSuggestion(); got != "file:" {
		t.Fatalf("suggestion = %q, want file:", got)
	}
	if got := input.View(); !strings.Contains(ansi.Strip(got), "search FIle: archived:yes") {
		t.Fatalf("view = %q, want inline suggestion before the next word", got)
	}

	input, _ = input.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if got := input.Value(); got != "search FIle: archived:yes" {
		t.Fatalf("value = %q, want only the active word completed", got)
	}
	if got := input.Position(); got != len("search FIle:") {
		t.Fatalf("cursor = %d, want end of completed word", got)
	}

	input.SetValue("search rés")
	input.CursorEnd()
	if got := input.CurrentSuggestion(); got != "résumé:" {
		t.Fatalf("suggestion = %q, want résumé:", got)
	}
}

func TestSuggestionsStillCompleteWholeValueByDefault(t *testing.T) {
	input := New()
	input.ShowSuggestions = true
	input.SetSuggestions([]string{"search file:", "file:"})
	input.SetValue("search fi")
	if got := input.CurrentSuggestion(); got != "search file:" {
		t.Fatalf("suggestion = %q, want completion of the whole value", got)
	}
}
