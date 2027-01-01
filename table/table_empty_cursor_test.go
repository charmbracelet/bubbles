package table

import "testing"

func TestSetRowsAfterEmptyNavigation(t *testing.T) {
	m := New(WithColumns([]Column{{Title: "Name", Width: 8}}))
	m.MoveDown(1)
	m.SetRows([]Row{{"Alice"}})
	if m.Cursor() != 0 || m.SelectedRow() == nil {
		t.Fatal("first row should be selected after loading data")
	}
}
