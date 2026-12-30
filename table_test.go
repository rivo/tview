package tview

import "testing"

// TestTableRemoveRowColumnCount checks that the column count follows the
// widest remaining row.
func TestTableRemoveRowColumnCount(t *testing.T) {
	table := NewTable().
		SetCellSimple(0, 1, "A").
		SetCellSimple(1, 2, "B").
		SetCellSimple(2, 2, "C")

	table.RemoveRow(1)
	if got := table.GetColumnCount(); got != 3 {
		t.Errorf("after removing one of two widest rows, got %d columns, want 3", got)
	}

	table.RemoveRow(1)
	if got := table.GetColumnCount(); got != 2 {
		t.Errorf("after removing the widest row, got %d columns, want 2", got)
	}

	table.RemoveRow(0).SetCellSimple(0, 0, "D")
	if got := table.GetColumnCount(); got != 1 {
		t.Errorf("after refilling the table, got %d columns, want 1", got)
	}
}
