package textarea

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestWrapPreservesUnicodeWhitespace(t *testing.T) {
	for _, tt := range []struct {
		name, input string
		width       int
		want        []string
	}{
		{"ideographic space", "a\u3000b", 8, []string{"a\u3000b "}},
		{"space starts a wrapped row", "abc\u3000x", 4, []string{"abc", "\u3000x "}},
		{"space ends a wrapped row", "ab\u3000x", 4, []string{"ab\u3000", "x "}},
		{"consecutive spaces", "a\u3000\u3000b", 4, []string{"a\u3000", "\u3000b "}},
		{"nonbreaking space stays intact", "a\u00a0b", 8, []string{"a\u00a0b "}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := wrap([]rune(tt.input), tt.width)
			got := make([]string, len(wrapped))
			for i, line := range wrapped {
				got[i] = string(line)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("wrap(%q, %d) = %q, want %q", tt.input, tt.width, got, tt.want)
			}
		})
	}
}

func TestIdeographicSpaceCursorAndSelection(t *testing.T) {
	m := New()
	m.Prompt = ""
	m.ShowLineNumbers = false
	m.SetWidth(8)
	m.SetVirtualCursor(false)
	m.Focus()
	const value = "a\u3000b"
	m.SetValue(value)
	if rendered := ansi.Strip(m.View()); !strings.Contains(rendered, value) {
		t.Errorf("view = %q, want text %q", rendered, value)
	}
	m.SetCursorColumn(2)
	if c := m.Cursor(); c == nil || c.X != 3 {
		t.Errorf("cursor after ideographic space = %v, want x = 3", c)
	}
	m.BeginSelection(2, 0)
	m.ExtendSelection(3, 0)
	m.EndSelection()
	if selected := m.SelectedText(); selected != "\u3000" {
		t.Errorf("selection = %q, want one ideographic space", selected)
	}
	if m.Value() != value {
		t.Errorf("value = %q, want %q", m.Value(), value)
	}
}
