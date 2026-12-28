package tree

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"charm.land/bubbles/v2/key"
)

func TestTree(t *testing.T) {
	m := New(Root("~/charm").
		Child(
			"ayman",
			Root("bash").
				Child(
					Root("tools").
						Child("zsh",
							"doom-emacs",
						),
				),
			Root("carlos").
				Child(
					Root("emotes").
						Child(
							"chefkiss.png",
							"kekw.png",
						),
				),
			"maas",
		), 70, 13)

	t.Run("default tree", func(t *testing.T) {
		s := m.View()
		s = ansi.Strip(s)
		golden.RequireEqual(t, []byte(s))
	})
}

func TestTreeMultiLineNodes(t *testing.T) {
	m := New(Root("~/charm").
		Child(
			"ayman",
			"two\nlines",
			Root("bash").
				Child(
					"zsh",
					"doom\nemacs",
				),
			"maas",
		), 70, 20)

	// walk down node by node and assert the cursor row matches the
	// selected node's line offset, even when nodes span multiple lines
	for i := 0; i < m.Root().Size()-1; i++ {
		m.Down()
		node := m.NodeAtCurrentOffset()
		if node == nil {
			t.Fatalf("no node at yOffset %d", m.YOffset())
		}

		view := ansi.Strip(m.viewport.View())
		lines := strings.Split(view, "\n")
		cursorLine := -1
		for j, line := range lines {
			if strings.Contains(line, "→") {
				cursorLine = j
				break
			}
		}

		want := node.LineOffset() - m.viewport.YOffset()
		if cursorLine != want {
			t.Errorf("step %d: cursor on line %d, want %d (node %q, lineOffset %d)",
				i, cursorLine, want, node.GivenValue(), node.LineOffset())
		}
	}
}

func TestTreeAdditionalHelp(t *testing.T) {
	m := New(Root("~/charm").
		Child(
			"ayman",
			Root("bash").
				Child(
					Root("tools").
						Child("zsh",
							"doom-emacs",
						),
				),
			Root("carlos").
				Child(
					Root("emotes").
						Child(
							"chefkiss.png",
							"kekw.png",
						),
				),
			"maas",
		), 70, 13)
	m.SetAdditionalShortHelpKeys(func() []key.Binding {
		return []key.Binding{
			key.NewBinding(
				key.WithKeys("v"),
				key.WithHelp("v", "select"),
			),
		}
	})

	t.Run("additional help", func(t *testing.T) {
		s := m.View()
		s = ansi.Strip(s)
		golden.RequireEqual(t, []byte(s))
	})
}

func TestSetNodesNil(t *testing.T) {
	m := New(Root("~/charm").Child("ayman", "maas"), 40, 10)
	m.SetNodes(nil)

	expected := ansi.Strip(New(nil, 40, 10).View())
	if got := ansi.Strip(m.View()); got != expected {
		t.Fatalf("expected the view of an empty tree\n%q\ngot\n%q", expected, got)
	}
}

func TestSetNodesRendersReplacement(t *testing.T) {
	t.Parallel()
	m := New(Root("old"), 40, 10)
	m.SetNodes(Root("replacement"))
	if got := ansi.Strip(m.View()); !strings.Contains(got, "replacement") || strings.Contains(got, "old") {
		t.Fatalf("replacement view = %q", got)
	}
}

func TestSetNodesPreservesSuppliedNode(t *testing.T) {
	t.Parallel()
	node := Root("replacement").Child("child")
	m := New(Root("old"), 40, 10)
	m.SetNodes(node)
	if m.root != node {
		t.Fatal("SetNodes replaced the supplied non-nil node")
	}
}

func TestTreeHelpToggleKeepsHeight(t *testing.T) {
	const height = 8
	m := New(Root("root").Child("one", "two", "three", "four", "five", "six", "seven", "eight"), 80, height)

	for _, state := range []string{"full", "short"} {
		m, _ = m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
		if got := lipgloss.Height(m.View()); got != height {
			t.Errorf("%s help: view height = %d, want %d", state, got, height)
		}
	}
}
