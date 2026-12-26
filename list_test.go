package tview

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// TestListMouseClickIgnoresHorizontalDecoration verifies that a click on a
// vertical border or its padding does not activate the item beside it.
func TestListMouseClickIgnoresHorizontalDecoration(t *testing.T) {
	list := NewList().AddItem("Open", "", 0, nil)
	list.SetBorder(true)
	list.SetBorderPadding(0, 0, 1, 1)
	list.SetRect(0, 0, 12, 5)

	selected := 0
	list.SetSelectedFunc(func(int, string, string, rune) {
		selected++
	})
	handle := list.MouseHandler()
	for _, x := range []int{0, 1, 10, 11} {
		handle(MouseLeftClick, tcell.NewEventMouse(x, 1, tcell.Button1, tcell.ModNone), func(Primitive) {})
	}
	if selected != 0 {
		t.Errorf("clicking the border or padding activated the item %d times", selected)
	}

	handle(MouseLeftClick, tcell.NewEventMouse(2, 1, tcell.Button1, tcell.ModNone), func(Primitive) {})
	if selected != 1 {
		t.Errorf("after clicking the item, got %d activations, want 1", selected)
	}
}
