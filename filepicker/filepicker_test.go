package filepicker

import (
	"os"
	"path/filepath"
	"strconv"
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

// TestStaleSelectionAfterEntriesShrink asserts that a selection index left
// beyond the end of a shorter directory listing is clamped instead of causing
// an index-out-of-range panic.
func TestStaleSelectionAfterEntriesShrink(t *testing.T) {
	m := New()
	m.CurrentDirectory = filepath.Join(newTestDir(t), "subdir")
	m = update(t, m, m.Init()())
	m.selected = 99
	m.minIdx = 99
	m.maxIdx = 99

	entries, err := os.ReadDir(m.CurrentDirectory)
	if err != nil {
		t.Fatal(err)
	}
	m = update(t, m, readDirMsg{id: m.id, path: m.CurrentDirectory, entries: entries[:1]})
	if m.selected != 0 || m.minIdx != 0 || m.maxIdx != 0 {
		t.Fatalf("expected selection to be clamped, got selected=%d min=%d max=%d", m.selected, m.minIdx, m.maxIdx)
	}

	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m = update(t, m, enter)
	m.DidSelectFile(enter) // must not panic with a stale selection index
}

func TestStaleSelectionPreservesViewportHeight(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 10; i++ {
		name := filepath.Join(dir, "file"+strconv.Itoa(i)+".txt")
		if err := os.WriteFile(name, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m := New()
	m.CurrentDirectory = dir
	m.SetHeight(5)
	m = update(t, m, m.Init()())
	m.selected = 99
	m.minIdx = 95
	m.maxIdx = 99

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	m = update(t, m, readDirMsg{id: m.id, path: m.CurrentDirectory, entries: entries})
	if m.selected != 9 || m.minIdx != 5 || m.maxIdx != 9 {
		t.Fatalf("expected viewport 5..9 with selected 9, got selected=%d min=%d max=%d", m.selected, m.minIdx, m.maxIdx)
	}
}

func TestObsoleteReadDirResultIsIgnored(t *testing.T) {
	m := New()
	m.CurrentDirectory = filepath.Join(newTestDir(t), "subdir")
	m = update(t, m, m.Init()())
	m.selected = 1
	m.minIdx = 0
	m.maxIdx = 1

	entries, err := os.ReadDir(m.CurrentDirectory)
	if err != nil {
		t.Fatal(err)
	}
	m = update(t, m, readDirMsg{id: m.id, path: "some/other/path", entries: entries})
	if m.selected != 1 || m.minIdx != 0 || m.maxIdx != 1 {
		t.Fatalf("obsolete result changed indices: selected=%d min=%d max=%d", m.selected, m.minIdx, m.maxIdx)
	}
}
