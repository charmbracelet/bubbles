package viewport

import (
	"strings"
	"testing"
)

func TestEnsureVisibleShowsTheRequestedLine(t *testing.T) {
	m := New(WithWidth(10), WithHeight(3))
	m.SetContent(strings.Repeat("line\n", 20))

	for _, line := range []int{0, 2, 3, 5, 15} {
		m.GotoTop()
		m.EnsureVisible(line, 0, 5)

		top, height := m.YOffset(), m.Height()
		if line < top || line >= top+height {
			t.Errorf("EnsureVisible(%d): visible rows are %d to %d, the line is not among them", line, top, top+height-1)
		}
	}
}
