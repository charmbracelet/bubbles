package filepicker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// newTestDir creates a directory containing a subdirectory with a file in it.
func newTestDir(tb testing.TB) string {
	tb.Helper()
	root := tb.TempDir()
	sub := filepath.Join(root, "subdir")
	if err := os.Mkdir(sub, 0o755); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "file.go"), []byte("package main"), 0o644); err != nil {
		tb.Fatal(err)
	}
	return root
}

// update sends msg to the model and runs the returned command, if any, feeding
// its message back into the model.
func update(tb testing.TB, m Model, msg tea.Msg) Model {
	tb.Helper()
	m, cmd := m.Update(msg)
	if cmd != nil {
		m, _ = m.Update(cmd())
	}
	return m
}

// TestNavigateWithoutWindowSize asserts that a file picker which never receives
// a tea.WindowSizeMsg still renders its entries after entering a directory.
func TestNavigateWithoutWindowSize(t *testing.T) {
	m := New()
	m.CurrentDirectory = newTestDir(t)

	m = update(t, m, m.Init()())
	if got := m.View(); !strings.Contains(got, "subdir") {
		t.Fatalf("expected view to contain %q, got %q", "subdir", got)
	}

	m = update(t, m, tea.KeyPressMsg{Code: 'l', Text: "l"})
	if !strings.HasSuffix(m.CurrentDirectory, "subdir") {
		t.Fatalf("expected to descend into subdir, got %q", m.CurrentDirectory)
	}
	if m.maxIdx < m.minIdx {
		t.Fatalf("maxIdx (%d) must not be less than minIdx (%d)", m.maxIdx, m.minIdx)
	}
	if got := m.View(); !strings.Contains(got, "file.go") {
		t.Fatalf("expected view to contain %q, got %q", "file.go", got)
	}
}

// TestDidSelectFileRequiresPath asserts that a selection is only reported once
// a path has actually been selected.
func TestDidSelectFileRequiresPath(t *testing.T) {
	m := New()
	m.CurrentDirectory = filepath.Join(newTestDir(t), "subdir")
	m.AllowedTypes = []string{".txt"}

	m = update(t, m, m.Init()())

	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	if didSelect, path := m.DidSelectFile(enter); didSelect {
		t.Fatalf("expected no selection for a disallowed type, got %q", path)
	}
	if didSelect, path := m.DidSelectDisabledFile(enter); didSelect {
		t.Fatalf("expected no disabled selection before a path is set, got %q", path)
	}

	m.AllowedTypes = []string{".go"}
	m = update(t, m, enter)
	didSelect, path := m.DidSelectFile(enter)
	if !didSelect {
		t.Fatal("expected file.go to be selected")
	}
	if !strings.HasSuffix(path, "file.go") {
		t.Fatalf("expected path to end in file.go, got %q", path)
	}
}

// TestKeysBeforeEntriesLoad asserts that navigation keys pressed while the
// directory is still being read do not leave the selection out of range once
// the entries arrive.
func TestKeysBeforeEntriesLoad(t *testing.T) {
	keys := map[string]tea.KeyPressMsg{
		"down":      {Code: tea.KeyDown},
		"last":      {Code: 'G', Text: "G"},
		"page down": {Code: tea.KeyPgDown},
	}
	for name, k := range keys {
		t.Run(name, func(t *testing.T) {
			m := New()
			m.CurrentDirectory = filepath.Join(newTestDir(t), "subdir")
			m.FileAllowed = true
			m.SetHeight(5)

			// The entries have not arrived yet.
			m = update(t, m, k)
			m = update(t, m, m.Init()())

			enter := tea.KeyPressMsg{Code: tea.KeyEnter}
			m = update(t, m, enter)
			didSelect, path := m.DidSelectFile(enter)
			if !didSelect {
				t.Fatal("expected file.go to be selected")
			}
			if !strings.HasSuffix(path, "file.go") {
				t.Fatalf("expected path to end in file.go, got %q", path)
			}
		})
	}
}

func TestLoadedPickerSelectsFile(t *testing.T) {
	t.Parallel()
	m := New()
	m.SetHeight(5)
	m.CurrentDirectory = filepath.Join(newTestDir(t), "subdir")
	m = update(t, m, m.Init()())
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m = update(t, m, enter)
	if ok, path := m.DidSelectFile(enter); !ok || !strings.HasSuffix(path, "file.go") {
		t.Fatalf("selection = %v %q", ok, path)
	}
}

func TestLoadedPickerDoesNotNavigatePastLastEntry(t *testing.T) {
	t.Parallel()
	m := New()
	m.SetHeight(5)
	m.CurrentDirectory = filepath.Join(newTestDir(t), "subdir")
	m = update(t, m, m.Init()())
	for _, k := range []tea.KeyPressMsg{{Code: tea.KeyDown}, {Code: 'G', Text: "G"}, {Code: tea.KeyPgDown}} {
		m = update(t, m, k)
		if m.selected != 0 {
			t.Fatalf("selection = %d, want 0", m.selected)
		}
	}
}

func TestOpenBeforeReadDirArrives(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a", "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	m := New()
	m.CurrentDirectory = root
	m.AutoHeight = false
	m.SetHeight(5)
	m = update(t, m, m.Init()())

	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m, read1 := m.Update(enter)
	m, read2 := m.Update(enter)
	if read2 != nil {
		t.Fatalf("expected second Open before readDirMsg to return nil cmd")
	}
	m, _ = m.Update(read1())

	wantDir := filepath.Join(root, "a")
	if m.CurrentDirectory != wantDir {
		t.Fatalf("CurrentDirectory = %q, want %q", m.CurrentDirectory, wantDir)
	}
	if got := m.View(); !strings.Contains(got, "inner") {
		t.Fatalf("expected view to contain %q, got %q", "inner", got)
	}
}

func TestStaleReadDirIgnoredAfterBack(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "a", "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	m := New()
	m.CurrentDirectory = root
	m.AutoHeight = false
	m.SetHeight(5)
	m = update(t, m, m.Init()())

	m, readA := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m, readRoot := m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})

	// Deliver the newer root listing first, then the stale listing for a/.
	m, _ = m.Update(readRoot())
	m, _ = m.Update(readA())

	if m.CurrentDirectory != root {
		t.Fatalf("CurrentDirectory = %q, want %q", m.CurrentDirectory, root)
	}
	if got := m.View(); !strings.Contains(got, "b.txt") {
		t.Fatalf("expected view to still show root listing containing %q, got %q", "b.txt", got)
	}
}
