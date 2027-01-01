package filepicker_test

import (
	"os"
	"path/filepath"
	"testing"

	"charm.land/bubbles/v2/filepicker"
)

func TestForwardReadDirMsg(t *testing.T) {
	picker := filepicker.New()
	picker.CurrentDirectory = t.TempDir()
	want := filepath.Join(picker.CurrentDirectory, "example")
	if err := os.Mkdir(want, 0700); err != nil {
		t.Fatal(err)
	}
	msg := picker.Init()()
	result, ok := msg.(filepicker.ReadDirMsg)
	if !ok {
		t.Fatalf("Init command returned %T, want filepicker.ReadDirMsg", msg)
	}
	picker, _ = picker.Update(result)
	if got := picker.HighlightedPath(); got != want {
		t.Errorf("HighlightedPath() = %q, want %q", got, want)
	}
}
