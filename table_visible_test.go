package tview

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func drawTable(t *testing.T, table *Table, width, height int) {
	t.Helper()
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()
	sim.SetSize(width, height)
	table.SetRect(0, 0, width, height)
	table.Draw(sim)
}

func TestTableGetVisibleRows(t *testing.T) {
	table := NewTable().SetBorders(true).SetSelectable(true, false)
	for row := 0; row < 20; row++ {
		table.SetCell(row, 0, NewTableCell("row"))
	}

	// With cell borders on, each visible row needs two screen rows.
	drawTable(t, table, 20, 12)
	if got, want := table.GetVisibleRows(), 6; got != want {
		t.Errorf("GetVisibleRows() = %d, want %d", got, want)
	}

	// Without cell borders, every screen row can show one table row.
	table.SetBorders(false)
	drawTable(t, table, 20, 12)
	if got, want := table.GetVisibleRows(), 12; got != want {
		t.Errorf("without borders GetVisibleRows() = %d, want %d", got, want)
	}
}

func TestTableGetVisibleColumns(t *testing.T) {
	table := NewTable().SetBorders(true).SetSelectable(true, true)
	for column := 0; column < 10; column++ {
		table.SetCell(0, column, NewTableCell("cell").SetMaxWidth(4))
	}

	drawTable(t, table, 30, 5)

	columns := table.GetVisibleColumns()
	if len(columns) == 0 {
		t.Fatal("GetVisibleColumns() is empty, want at least the first column")
	}
	if columns[0] != 0 {
		t.Errorf("first visible column = %d, want 0", columns[0])
	}
	for i := 1; i < len(columns); i++ {
		if columns[i] <= columns[i-1] {
			t.Errorf("visible columns are not in left-to-right order: %v", columns)
		}
	}
	if last := columns[len(columns)-1]; last >= table.GetColumnCount() {
		t.Errorf("visible column index %d is out of range (%d columns)", last, table.GetColumnCount())
	}

	// The returned slice must be a copy.
	columns[0] = 99
	if got := table.GetVisibleColumns()[0]; got != 0 {
		t.Errorf("GetVisibleColumns() returned an aliased slice, first element is now %d", got)
	}
}
