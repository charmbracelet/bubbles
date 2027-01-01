package grapheme

import (
	"testing"

	"github.com/rivo/uniseg"
)

// At only looks at the text around col, which must not change the answer.
func TestAt(t *testing.T) {
	for _, text := range []string{
		"", "abc", "กน้ำ", "a👩‍💻b", "ab1️⃣cd", "🇺🇸🇯🇵🇺🇸", "x e\u0301y", "ab\u06001c", "a\r\nb", "स्त्री शक्ति",
	} {
		runes := []rune(text)
		start := 0
		for g := uniseg.NewGraphemes(text); g.Next(); {
			end := start + len(g.Runes())
			for col := start; col < end; col++ {
				if s, e := At(runes, col); s != start || e != end {
					t.Errorf("At(%q, %d) = %d, %d, want %d, %d", text, col, s, e, start, end)
				}
			}
			start = end
		}
		if s, e := At(runes, len(runes)); s != len(runes) || e != len(runes) {
			t.Errorf("At(%q, %d) = %d, %d, want the end", text, len(runes), s, e)
		}
	}
}
