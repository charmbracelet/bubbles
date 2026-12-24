package spinner

import "testing"

func TestSpinnerDuplicateInitialTick(t *testing.T) {
	m := New()
	msg := m.Tick()
	m, _ = m.Update(msg)
	frame := m.frame
	m, cmd := m.Update(msg)
	if m.frame != frame || cmd != nil {
		t.Fatal("duplicate initial tick advanced the spinner")
	}
	m, _ = m.Update(TickMsg{})
	if m.frame == frame {
		t.Fatal("untagged manual tick was ignored")
	}
}
