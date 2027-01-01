package viewport

import (
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// The terminal can tell how it measures text after the content was set.
func TestWidthMethodChange(t *testing.T) {
	defer uv.SetDefaultWidthMethod(uv.DefaultWidthMethod())
	uv.SetDefaultWidthMethod(ansi.GraphemeWidth)
	m := New(WithWidth(6), WithHeight(1))
	m.SetContent(strings.Repeat("स्त्री", 5)) // 5 cells by grapheme, 20 by rune

	uv.SetDefaultWidthMethod(ansi.WcWidth)
	m, _ = m.Update(nil)
	if got := ansi.StringWidthWc(m.View()); got != 6 {
		t.Errorf("view is %d cells wide, want 6: %q", got, m.View())
	}
}
