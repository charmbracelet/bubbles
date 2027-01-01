package list

import "testing"

func TestNegativeFilteredIndex(t *testing.T) {
	m := Model{filteredItems: filteredItems{{index: 2}}}
	m.Paginator.PerPage = 3
	m.Select(-1)
	if got := m.GlobalIndex(); got != -1 {
		t.Fatalf("GlobalIndex() = %d, want -1", got)
	}
	if m.MatchesForItem(-1) != nil {
		t.Fatal("unexpected matches for negative index")
	}
}
