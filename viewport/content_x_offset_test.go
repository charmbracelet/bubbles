package viewport

import "testing"

func TestReplaceHorizontallyScrolledContent(t *testing.T) {
	m := New(WithWidth(4), WithHeight(1))
	m.SetContent("abcdefgh")
	m.SetXOffset(4)
	m.SetContent("abcdef")
	if got := m.XOffset(); got != 2 {
		t.Fatalf("offset = %d, want 2", got)
	}
	m.SetContent("abc")
	if got := m.XOffset(); got != 0 {
		t.Fatalf("offset = %d, want 0", got)
	}
}
