package textarea

import "charm.land/bubbles/v2/internal/grapheme"

// graphemeAt returns the rune range of the grapheme containing the rune at col.
func graphemeAt(runes []rune, col int) (int, int) {
	return grapheme.At(runes, col)
}

// deletesWhole reports whether Backspace should remove the grapheme as a unit.
func deletesWhole(cluster []rune) bool {
	return grapheme.DeletesWhole(cluster)
}
