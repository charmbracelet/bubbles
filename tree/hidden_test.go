package tree

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func cursorLineInViewport(t *testing.T, m *Model) int {
	t.Helper()
	view := ansi.Strip(m.viewport.View())
	for i, line := range strings.Split(view, "\n") {
		if strings.Contains(line, m.cursorCharacter) {
			return i
		}
	}
	return -1
}

func TestTreeHiddenLeadingChild(t *testing.T) {
	t.Parallel()

	hidden := Root("hidden").Child("nested")
	hidden.SetHidden(true)

	root := Root("root").Child(hidden, "visible")
	m := New(root, 40, 10)
	m.SetShowHelp(false)

	if got := m.Root().Size(); got != 2 {
		t.Fatalf("Root().Size() = %d, want 2", got)
	}
	if got := len(m.AllNodes()); got != 2 {
		t.Fatalf("len(AllNodes()) = %d, want 2", got)
	}

	m.Down()
	node := m.NodeAtCurrentOffset()
	if node == nil || node.GivenValue() != "visible" {
		t.Fatalf("NodeAtCurrentOffset() = %v, want \"visible\"", node)
	}
	if got := node.LineOffset(); got != 1 {
		t.Fatalf("node.LineOffset() = %d, want 1", got)
	}
	if got := cursorLineInViewport(t, &m); got != 1 {
		t.Fatalf("cursor line = %d, want 1", got)
	}

	// Further downward navigation should clamp cleanly to the last visible node.
	m.Down()
	m.GoToBottom()
	if got := m.NodeAtCurrentOffset(); got == nil || got.GivenValue() != "visible" {
		t.Fatalf("after GoToBottom(), NodeAtCurrentOffset() = %v, want \"visible\"", got)
	}
}

func TestTreeHiddenTrailingChild(t *testing.T) {
	t.Parallel()

	root := Root("root").Child("visible", "hidden")
	root.ChildNodes()[1].SetHidden(true)

	m := New(root, 40, 10)
	m.SetShowHelp(false)

	if got := m.Root().Size(); got != 2 {
		t.Fatalf("Root().Size() = %d, want 2", got)
	}

	view := ansi.Strip(m.View())
	if !strings.Contains(view, "visible") || strings.Contains(view, "hidden") {
		t.Fatalf("View() = %q, want visible child without hidden child", view)
	}

	m.Down()
	if got := m.NodeAtCurrentOffset(); got == nil || got.GivenValue() != "visible" {
		t.Fatalf("NodeAtCurrentOffset() = %v, want \"visible\"", got)
	}
	if got := cursorLineInViewport(t, &m); got != 1 {
		t.Fatalf("cursor line = %d, want 1", got)
	}

	m.Down()
	if got := m.YOffset(); got != 1 {
		t.Fatalf("YOffset() = %d, want 1", got)
	}
}

func TestTreeHiddenMultipleAndMultiline(t *testing.T) {
	t.Parallel()

	root := Root("root").Child("h1", "h2", "two\nlines", "h3", "tail")
	children := root.ChildNodes()
	children[0].SetHidden(true)
	children[1].SetHidden(true)
	children[3].SetHidden(true)

	m := New(root, 40, 15)
	m.SetShowHelp(false)

	if got := m.Root().Size(); got != 3 {
		t.Fatalf("Root().Size() = %d, want 3", got)
	}

	wantNodes := []struct {
		value      string
		lineOffset int
	}{
		{value: "two\nlines", lineOffset: 1},
		{value: "tail", lineOffset: 3},
	}

	for step, want := range wantNodes {
		m.Down()
		node := m.NodeAtCurrentOffset()
		if node == nil {
			t.Fatalf("step %d: NodeAtCurrentOffset() = nil, want %q", step, want.value)
		}
		if node.GivenValue() != want.value {
			t.Fatalf("step %d: GivenValue() = %v, want %q", step, node.GivenValue(), want.value)
		}
		if node.LineOffset() != want.lineOffset {
			t.Fatalf("step %d: LineOffset() = %d, want %d", step, node.LineOffset(), want.lineOffset)
		}
		if got := cursorLineInViewport(t, &m); got != want.lineOffset {
			t.Fatalf("step %d: cursor line = %d, want %d", step, got, want.lineOffset)
		}
	}
}

func TestTreeHiddenRoot(t *testing.T) {
	t.Parallel()

	root := Root("root").Child("a", "b")
	root.SetHidden(true)

	m := New(root, 40, 10)
	m.SetShowHelp(false)

	if got := m.Root().Size(); got != 0 {
		t.Fatalf("Root().Size() = %d, want 0", got)
	}
	if got := m.Root().Height(); got != 0 {
		t.Fatalf("Root().Height() = %d, want 0", got)
	}
	if got := len(m.AllNodes()); got != 0 {
		t.Fatalf("len(AllNodes()) = %d, want 0", got)
	}
	if got := m.NodeAtCurrentOffset(); got != nil {
		t.Fatalf("NodeAtCurrentOffset() = %v, want nil", got)
	}

	m.Down()
	m.Up()
	m.GoToBottom()
	m.ToggleCurrentNode()
	if got := strings.TrimSpace(ansi.Strip(m.View())); got != "" {
		t.Fatalf("View() = %q, want empty", got)
	}
}

func TestTreeToggleHiddenWithSetNodes(t *testing.T) {
	t.Parallel()

	root := Root("root").Child("a", "b")
	m := New(root, 40, 10)
	m.SetShowHelp(false)
	m.GoToBottom()

	if got := m.NodeAtCurrentOffset(); got == nil || got.GivenValue() != "b" {
		t.Fatalf("initial NodeAtCurrentOffset() = %v, want \"b\"", got)
	}

	// Hide "a" and reload: selection should clamp to "b" without panicking.
	root.ChildNodes()[0].SetHidden(true)
	m.SetNodes(root)
	if got := m.Root().Size(); got != 2 {
		t.Fatalf("after hiding a, Root().Size() = %d, want 2", got)
	}
	if got := m.YOffset(); got != 1 {
		t.Fatalf("after hiding a, YOffset() = %d, want 1", got)
	}
	if got := m.NodeAtCurrentOffset(); got == nil || got.GivenValue() != "b" {
		t.Fatalf("after hiding a, NodeAtCurrentOffset() = %v, want \"b\"", got)
	}

	// Unhide "a" and reload: all three nodes should be reachable again.
	root.ChildNodes()[0].SetHidden(false)
	m.SetNodes(root)
	if got := m.Root().Size(); got != 3 {
		t.Fatalf("after unhiding a, Root().Size() = %d, want 3", got)
	}
	if got := m.NodeAtCurrentOffset(); got == nil || got.GivenValue() != "a" {
		t.Fatalf("after unhiding a, NodeAtCurrentOffset() = %v, want \"a\"", got)
	}
	m.Down()
	if got := m.NodeAtCurrentOffset(); got == nil || got.GivenValue() != "b" {
		t.Fatalf("after Down(), NodeAtCurrentOffset() = %v, want \"b\"", got)
	}
}

func TestNodesAtOutOfBounds(t *testing.T) {
	t.Parallel()

	n := Root("only")
	nodes := Nodes{n}
	if got := nodes.At(-1); got != nil {
		t.Fatalf("At(-1) = %v, want nil", got)
	}
	if got := nodes.At(1); got != nil {
		t.Fatalf("At(1) = %v, want nil", got)
	}
	if got := nodes.At(0); got != n {
		t.Fatalf("At(0) = %v, want %v", got, n)
	}
}

func TestTreeVisibleRootAllChildrenHidden(t *testing.T) {
	t.Parallel()

	root := Root("root").Child("a", "b")
	for _, child := range root.ChildNodes() {
		child.SetHidden(true)
	}

	m := New(root, 40, 10)
	m.SetShowHelp(false)

	if got := m.Root().Size(); got != 1 {
		t.Fatalf("Root().Size() = %d, want 1", got)
	}
	if got := len(m.AllNodes()); got != 1 {
		t.Fatalf("len(AllNodes()) = %d, want 1", got)
	}
	if !m.Root().IsSelected() {
		t.Fatal("visible root should be selected")
	}
	for _, child := range root.ChildNodes() {
		if child.IsSelected() {
			t.Fatalf("hidden child %v should not report IsSelected() == true", child.GivenValue())
		}
	}

	m.Down()
	m.GoToBottom()
	if got := m.YOffset(); got != 0 {
		t.Fatalf("YOffset() = %d, want 0", got)
	}
	if got := m.NodeAtCurrentOffset(); got != root {
		t.Fatalf("NodeAtCurrentOffset() = %v, want root", got)
	}
	if got := cursorLineInViewport(t, &m); got != 0 {
		t.Fatalf("cursor line = %d, want 0", got)
	}

	view := ansi.Strip(m.View())
	if !strings.Contains(view, "root") || strings.Contains(view, "a") || strings.Contains(view, "b") {
		t.Fatalf("View() = %q, want only root", view)
	}
}

func TestTreeHiddenIsSelected(t *testing.T) {
	t.Parallel()

	t.Run("hidden root", func(t *testing.T) {
		t.Parallel()

		root := Root("root").Child("child")
		root.SetHidden(true)
		m := New(root, 40, 10)

		if m.Root().IsSelected() {
			t.Fatal("hidden root must not report IsSelected() == true")
		}
	})

	t.Run("initially hidden child", func(t *testing.T) {
		t.Parallel()

		root := Root("root").Child("hidden", "visible")
		hidden := root.ChildNodes()[0]
		hidden.SetHidden(true)
		m := New(root, 40, 10)

		// At root (yOffset 0), hidden child has zero-value yOffset 0 and treeYOffset 0.
		if hidden.IsSelected() {
			t.Fatal("initially hidden child must not report IsSelected() == true")
		}
		if !m.Root().IsSelected() {
			t.Fatal("visible root should be selected")
		}
	})

	t.Run("previously selected child hidden", func(t *testing.T) {
		t.Parallel()

		root := Root("root").Child("first", "second")
		m := New(root, 40, 10)
		m.Down() // select "first" (yOffset 1)

		first := root.ChildNodes()[0]
		if !first.IsSelected() {
			t.Fatal("expected first child to be selected before hiding")
		}

		// Hide "first" and reload while m.yOffset remains 1 (now selecting "second").
		first.SetHidden(true)
		m.SetNodes(root)

		if first.IsSelected() {
			t.Fatal("hidden child with stale yOffset must not report IsSelected() == true")
		}
		if !root.ChildNodes()[1].IsSelected() {
			t.Fatal("visible sibling at yOffset 1 should be selected")
		}

		// Moving back to root leaves first with stale yOffset == treeYOffset == 1.
		m.Up()
		if first.IsSelected() {
			t.Fatal("hidden child must remain unselected after moving to root")
		}
	})
}

func TestTreeHiddenNodeStylesAndIndentation(t *testing.T) {
	t.Parallel()

	newCheckedStyles := func(t *testing.T) Styles {
		t.Helper()
		styles := DefaultDarkStyles()
		// Extra padding on the selected enumerator makes any accidental
		// invocation on a hidden node visibly shift sibling indentation.
		wideSelectedEnum := lipgloss.NewStyle().PaddingRight(5)
		styles.SelectedEnumeratorStyleFunc = func(nodes Nodes, i int) lipgloss.Style {
			if n := nodes.At(i); n != nil && n.Hidden() {
				t.Errorf("SelectedEnumeratorStyleFunc invoked for hidden node %v", n.GivenValue())
			}
			return wideSelectedEnum
		}
		styles.EnumeratorStyleFunc = func(nodes Nodes, i int) lipgloss.Style {
			if n := nodes.At(i); n != nil && n.Hidden() {
				t.Errorf("EnumeratorStyleFunc invoked for hidden node %v", n.GivenValue())
			}
			return lipgloss.NewStyle().PaddingRight(1)
		}
		styles.IndenterStyleFunc = func(nodes Nodes, i int) lipgloss.Style {
			if n := nodes.At(i); n != nil && n.Hidden() {
				t.Errorf("IndenterStyleFunc invoked for hidden node %v", n.GivenValue())
			}
			return lipgloss.NewStyle().PaddingRight(1)
		}
		styles.NodeStyleFunc = func(nodes Nodes, i int) lipgloss.Style {
			if n := nodes.At(i); n != nil && n.Hidden() {
				t.Errorf("NodeStyleFunc invoked for hidden node %v", n.GivenValue())
			}
			return lipgloss.NewStyle()
		}
		styles.SelectedNodeStyleFunc = func(nodes Nodes, i int) lipgloss.Style {
			if n := nodes.At(i); n != nil && n.Hidden() {
				t.Errorf("SelectedNodeStyleFunc invoked for hidden node %v", n.GivenValue())
			}
			return lipgloss.NewStyle()
		}
		return styles
	}

	// Baseline: tree with only the visible children ["v0", "v3"] and root selected.
	baseline := New(Root("root").Child("v0", "v3"), 40, 10)
	baseline.SetShowHelp(false)
	baseline.SetStyles(newCheckedStyles(t))
	wantAtRoot := ansi.Strip(baseline.View())

	t.Run("leading hidden previously selected", func(t *testing.T) {
		t.Parallel()

		root := Root("root").Child("h0", "v0", "v3")
		m := New(root, 40, 10)
		m.SetShowHelp(false)
		m.SetStyles(newCheckedStyles(t))

		// Select "h0" (yOffset 1), hide it, reload, and move back to root.
		m.Down()
		root.ChildNodes()[0].SetHidden(true)
		m.SetNodes(root)
		m.Up()

		if got := ansi.Strip(m.View()); got != wantAtRoot {
			t.Fatalf("View() indentation shifted after hiding leading child:\ngot:\n%s\nwant:\n%s", got, wantAtRoot)
		}
	})

	t.Run("consecutive middle hidden previously selected", func(t *testing.T) {
		t.Parallel()

		root := Root("root").Child("v0", "h1", "h2", "v3")
		m := New(root, 40, 10)
		m.SetShowHelp(false)
		m.SetStyles(newCheckedStyles(t))

		// Select "h2" (yOffset 3), then hide both "h1" and "h2".
		m.Down()
		m.Down()
		m.Down()
		children := root.ChildNodes()
		children[1].SetHidden(true)
		children[2].SetHidden(true)
		m.SetNodes(root)
		m.GoToTop()

		if got := ansi.Strip(m.View()); got != wantAtRoot {
			t.Fatalf("View() indentation shifted with consecutive middle hidden children:\ngot:\n%s\nwant:\n%s", got, wantAtRoot)
		}
	})

	t.Run("trailing hidden previously selected", func(t *testing.T) {
		t.Parallel()

		root := Root("root").Child("v0", "v3", "h4")
		m := New(root, 40, 10)
		m.SetShowHelp(false)
		m.SetStyles(newCheckedStyles(t))

		// Select "h4" (last child), hide it, reload, and move back to root.
		m.GoToBottom()
		root.ChildNodes()[2].SetHidden(true)
		m.SetNodes(root)
		m.GoToTop()

		if got := ansi.Strip(m.View()); got != wantAtRoot {
			t.Fatalf("View() indentation shifted after hiding trailing child:\ngot:\n%s\nwant:\n%s", got, wantAtRoot)
		}
	})
}
