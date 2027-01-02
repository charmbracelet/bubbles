package viewport

import (
	"strings"
	"testing"
)

func TestScrollPositionPredicates(t *testing.T) {
	m := New(WithWidth(10), WithHeight(3))
	m.SetContent(strings.Repeat("line\n", 20))

	m.GotoTop()
	if !m.AtTop() {
		t.Errorf("at the top: AtTop = false, want true")
	}
	if m.AtBottom() {
		t.Errorf("at the top: AtBottom = true, want false")
	}

	m.GotoBottom()
	if m.AtTop() {
		t.Errorf("at the bottom: AtTop = true, want false")
	}
	if !m.AtBottom() {
		t.Errorf("at the bottom: AtBottom = false, want true")
	}
	if m.PastBottom() {
		t.Errorf("at the bottom: PastBottom = true, want false")
	}
}
