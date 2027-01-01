package textinput

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestThaiGraphemeNavigationAndDeletion(t *testing.T) {
	// Stepping left from the end of "กน้ำ" must jump before "น้ำ" (pos 1)
	// so Backspace deletes "ก" rather than corrupting the cluster.
	m := New()
	m.Focus()
	m.SetValue("กน้ำ")
	if got, want := m.Position(), 4; got != want {
		t.Fatalf("initial cursor = %d; want %d", got, want)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got, want := m.Position(), 1; got != want {
		t.Fatalf("left from end of %q stopped at rune %d; want %d", "กน้ำ", got, want)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if got, want := m.Value(), "น้ำ"; got != want {
		t.Fatalf("backspace after left on %q = %q; want %q", "กน้ำ", got, want)
	}

	// Forward delete at the start of "น้ำก" must delete the full "น้ำ" cluster.
	m.SetValue("น้ำก")
	m.CursorStart()
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDelete})
	if got, want := m.Value(), "ก"; got != want {
		t.Fatalf("delete at start of %q = %q; want %q", "น้ำก", got, want)
	}

	for _, value := range []string{"นำ", "น้ำ"} {
		t.Run(value, func(t *testing.T) {
			m := New()
			m.Focus()
			m.SetValue(value)
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
			if m.Position() != 0 {
				t.Fatalf("left from end stopped inside %q at rune %d", value, m.Position())
			}

			m.SetValue(value)
			m.CursorStart()
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
			if want := len([]rune(value)); m.Position() != want {
				t.Fatalf("right from start stopped inside %q at rune %d; want %d", value, m.Position(), want)
			}

			m.SetValue(value)
			m.CursorStart()
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDelete})
			if got := m.Value(); got != "" {
				t.Fatalf("forward delete left an orphaned part of %q: %q", value, got)
			}

			// Backspace at the end removes a single code point so marks can be fixed.
			m.SetValue(value)
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
			if got, want := m.Value(), string([]rune(value)[:len([]rune(value))-1]); got != want {
				t.Fatalf("backspace on %q = %q; want %q", value, got, want)
			}
		})
	}
}

func TestGraphemeNavigationKeepsASCIIStepsAndHandlesEmojiAndWords(t *testing.T) {
	m := New()
	m.Focus()
	m.SetValue("ab")
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if m.Position() != 1 {
		t.Fatalf("ASCII navigation moved to rune %d; want 1", m.Position())
	}

	// Emoji ZWJ cluster navigation and unit Backspace deletion.
	value := "A👩‍💻B"
	m.SetValue(value)
	m.CursorEnd()
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if want := len([]rune(value)) - 1; m.Position() != want {
		t.Fatalf("left from after emoji stopped at rune %d; want %d", m.Position(), want)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	if m.Position() != 1 {
		t.Fatalf("left stopped inside emoji cluster at rune %d; want 1", m.Position())
	}

	// Backspace right after the ZWJ emoji removes the entire emoji cluster.
	m.SetValue(value)
	m.CursorEnd()
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if got, want := m.Value(), "AB"; got != want {
		t.Fatalf("backspace after emoji on %q = %q; want %q", value, got, want)
	}

	// SetCursor snaps inside a cluster to the cluster start.
	m.SetValue("กน้ำ")
	m.SetCursor(3)
	if got := m.Position(); got != 1 {
		t.Fatalf("SetCursor(3) on %q = %d; want 1", "กน้ำ", got)
	}

	// Word forward/backward and word deletion never slice inside grapheme clusters.
	m.SetValue("ก น้ำ")
	m.CursorStart()
	m.wordForward()
	if got := m.Position(); got != 1 {
		t.Fatalf("wordForward from start = %d; want 1", got)
	}
	m.wordForward()
	if got := m.Position(); got != 5 {
		t.Fatalf("second wordForward = %d; want 5", got)
	}
	m.wordBackward()
	if got := m.Position(); got != 2 {
		t.Fatalf("wordBackward from end = %d; want 2", got)
	}
	m.deleteWordForward()
	if got, want := m.Value(), "ก "; got != want {
		t.Fatalf("deleteWordForward on Thai word = %q; want %q", got, want)
	}
}

func TestDeleteWordBackwardKeepsLeadingSpace(t *testing.T) {
	m := New()
	m.Focus()
	m.SetValue(" foo")
	m.deleteWordBackward()
	if got := m.Value(); got != " " {
		t.Fatalf("deleting the word in %q left %q; want %q", " foo", got, " ")
	}
}
