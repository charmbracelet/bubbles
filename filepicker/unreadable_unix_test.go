//go:build unix

package filepicker

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestOpenUnreadableDirectoryKeepsListingConsistent asserts that a directory
// which fails to load leaves the picker on its previous directory, so a later
// selection cannot be built from a directory that was never read.
func TestOpenUnreadableDirectoryKeepsListingConsistent(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a directory regardless of its mode")
	}

	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if err := os.WriteFile(filepath.Join(root, "ok.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	m := New()
	m.CurrentDirectory = root
	m.AutoHeight = false
	m.SetHeight(5)
	m = update(t, m, m.Init()())

	// Enter "locked". Its read fails, so its entries never arrive.
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("expected opening a directory to return a read command")
	}
	msg := cmd()
	if _, ok := msg.(errorMsg); !ok {
		t.Fatalf("expected reading the locked directory to fail, got %T", msg)
	}
	m, _ = m.Update(msg)

	if m.CurrentDirectory != root {
		t.Fatalf("CurrentDirectory = %q, want %q", m.CurrentDirectory, root)
	}
	if got := len(m.files); got != 2 {
		t.Fatalf("expected the readable directory's 2 entries to stay loaded, got %d", got)
	}

	// Highlight the regular file and select it.
	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m = update(t, m, enter)
	ok, path := m.DidSelectFile(enter)
	if !ok {
		t.Fatal("expected ok.txt to be selectable")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("selected a path that does not exist: %q: %v", path, err)
	}
}
