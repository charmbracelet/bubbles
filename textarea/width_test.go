package textarea

import (
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Lines wrapped with one width method must not be reused with another.
func TestWidthMethodChange(t *testing.T) {
	defer uv.SetDefaultWidthMethod(uv.DefaultWidthMethod())
	uv.SetDefaultWidthMethod(ansi.GraphemeWidth)
	m := New()
	m.SetWidth(20)
	m.SetHeight(6)
	m.SetValue(strings.TrimSpace(strings.Repeat("स्त्री ", 6)))
	_ = m.View()

	uv.SetDefaultWidthMethod(ansi.WcWidth)
	for line := range strings.SplitSeq(m.View(), "\n") {
		if got := ansi.StringWidthWc(line); got != 20 {
			t.Errorf("line is %d cells wide, want 20: %q", got, line)
		}
	}
}

// The room left for the last character has to be measured like the rest.
func TestWrapFitsEveryWidthMethod(t *testing.T) {
	defer uv.SetDefaultWidthMethod(uv.DefaultWidthMethod())
	for _, m := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth, ansi.CappedWidth, ansi.NoMarksWidth} {
		uv.SetDefaultWidthMethod(m)
		for width := 9; width < 20; width++ {
			for _, line := range wrap([]rune("ab👨‍👩‍👧‍👦स्त्री👍🏽cस्त्रीस्त्री❤️ शक्ति"), width) {
				if got := m.StringWidth(strings.TrimRight(string(line), " ")); got > width {
					t.Errorf("method %d: line is %d cells wide, want at most %d: %q", m, got, width, string(line))
				}
			}
		}
	}
}
