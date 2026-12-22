package tree

import "testing"

func TestReuseSubtreeAsRoot(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mount func(*Node) Model
	}{
		{"new model", func(root *Node) Model { return New(root, 40, 10) }},
		{"replacement", func(root *Node) Model {
			m := New(Root("previous"), 40, 10)
			m.SetNodes(root)
			return m
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			child := Root("child").Child("grandchild")
			_ = New(Root("parent").Child("first", child), 40, 10)

			m := tc.mount(child)
			if selected := m.NodeAtCurrentOffset(); selected != child {
				t.Fatalf("initial selection = %v, want reused root %q", selected, child.GivenValue())
			}
			if child.YOffset() != 0 || child.LineOffset() != 0 {
				t.Fatalf("root offsets = (%d, %d), want (0, 0)", child.YOffset(), child.LineOffset())
			}
			m.Down()
			if selected := m.NodeAtCurrentOffset(); selected == nil || selected.GivenValue() != "grandchild" {
				t.Fatalf("selection after moving down = %v, want grandchild", selected)
			}
		})
	}
}
