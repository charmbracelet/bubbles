// Package grapheme provides grapheme-cluster helpers shared across bubbles inputs.
package grapheme

import (
	"unicode"

	"github.com/rivo/uniseg"
)

// At returns the rune range [start, end) of the grapheme cluster containing the rune at col.
// Keeping public cursor positions as rune offsets preserves existing APIs while letting
// editing and navigation avoid stopping inside a user-perceived character.
func At(runes []rune, col int) (start, end int) {
	if col < 0 || col >= len(runes) {
		return col, col
	}

	// Two ASCII characters are never joined, so segment from the last such pair
	// instead of the start of the text.
	from := col
	for from > 0 && !bothASCII(runes[from-1], runes[from]) {
		from--
	}
	to := col + 1
	for to < len(runes) && !bothASCII(runes[to-1], runes[to]) {
		to++
	}

	end = from
	for g := uniseg.NewGraphemes(string(runes[from:to])); g.Next(); {
		start, end = end, end+len(g.Runes())
		if col < end {
			return start, end
		}
	}
	return col, col + 1
}

// bothASCII reports whether a and b are printable ASCII.
func bothASCII(a, b rune) bool {
	return min(a, b) >= ' ' && max(a, b) <= '~'
}

// DeletesWhole reports whether Backspace should remove the grapheme as a unit.
// Emoji and variation sequences are deleted whole; anything else loses one code
// point at a time so Thai and Indic marks can be fixed without erasing their base consonant.
func DeletesWhole(cluster []rune) bool {
	for i, r := range cluster {
		switch {
		case r == '\u200d' && i < len(cluster)-1 && !unicode.IsLetter(cluster[i+1]), // ZWJ emoji, not an Indic half-form
			r >= 0xFE00 && r <= 0xFE0F,   // variation selectors
			r >= 0xE0100 && r <= 0xE01EF, // ideographic variation selectors
			r >= 0x1F1E6 && r <= 0x1F1FF, // regional indicators (flags)
			r >= 0x1F3FB && r <= 0x1F3FF, // skin tone modifiers
			r >= 0xE0020 && r <= 0xE007F: // tags (subdivision flags)
			return true
		}
	}
	return false
}
