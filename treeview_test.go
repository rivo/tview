package tview

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// treeScreen creates an in-memory terminal with room around the tree.
func treeScreen(t *testing.T) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	screen.SetSize(24, 8)
	return screen
}

// TestTreeViewHorizontalScroll checks navigation and the shared viewport.
func TestTreeViewHorizontalScroll(t *testing.T) {
	screen := treeScreen(t)
	root := NewTreeNode("abcdef")
	child := NewTreeNode("123456789").SetIndent(0)
	tree := NewTreeView().SetRoot(root.AddChild(child)).SetGraphics(false).
		SetCurrentNode(root)
	tree.SetRect(1, 1, 6, 2)
	tree.Draw(screen)

	// Draw after each key, just as the application does.
	press := func(key tcell.Key) {
		tree.InputHandler()(tcell.NewEventKey(key, 0, 0), nil)
		tree.Draw(screen)
	}
	// Check an entire six-cell row, including any vacated cells.
	check := func(y int, want string) {
		t.Helper()
		var got string
		for x := 1; x <= 6; x++ {
			r, _, _, _ := screen.GetContent(x, y)
			got += string(r)
		}
		if got != want {
			t.Fatalf("row %d: got %q, want %q", y, got, want)
		}
	}

	// The default keys still change selection even when a row overflows.
	press(tcell.KeyRight)
	if tree.GetCurrentNode() != child {
		t.Fatal("right arrow did not select the child")
	}
	press(tcell.KeyLeft)
	tree.SetHorizontalScrollStep(2)
	press(tcell.KeyRight)
	check(1, "cdef  ")
	check(2, "345678")
	press(tcell.KeyRight)
	check(2, "456789")
	press(tcell.KeyLeft)
	check(1, "bcdef ")
	if tree.GetCurrentNode() != root {
		t.Fatal("scrolling changed the selection")
	}
	press(tcell.KeyDown)
	if tree.GetCurrentNode() != child {
		t.Fatal("down arrow did not select the child")
	}

	// The longest row may disappear or fit after a resize.
	press(tcell.KeyUp)
	root.SetExpanded(false)
	tree.Draw(screen)
	check(1, "abcdef")
	root.SetExpanded(true)
	press(tcell.KeyRight)
	tree.SetRect(1, 1, 10, 2)
	tree.Draw(screen)
	check(2, "123456")
	tree.SetRect(1, 1, 6, 2)
	press(tcell.KeyRight)
	tree.SetHorizontalScrollStep(0)
	press(tcell.KeyRight)
	check(1, "abcdef")
	if tree.GetCurrentNode() != child {
		t.Fatal("disabling scrolling did not restore navigation")
	}
}

// TestTreeViewScrollClipping checks style tags and both edges of wide text.
func TestTreeViewScrollClipping(t *testing.T) {
	screen := treeScreen(t)
	root := NewTreeNode("[red]界abc界d")
	tree := NewTreeView().SetRoot(root).SetPrefixes([]string{">"}).
		SetHorizontalScrollStep(2)
	tree.SetRect(2, 1, 5, 1)
	screen.SetContent(1, 1, '|', nil, tcell.StyleDefault)
	screen.SetContent(7, 1, '|', nil, tcell.StyleDefault)
	tree.Draw(screen)
	tree.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, 0), nil)
	tree.Draw(screen)

	// Both double-width characters straddle an edge of the viewport.
	for x, want := range []rune("| abc |") {
		got, _, style, _ := screen.GetContent(x+1, 1)
		if got != want {
			t.Errorf("column %d: got %q, want %q", x, got, want)
		}
		if color, _, _ := style.Decompose(); want == 'a' && color != tcell.ColorRed {
			t.Error("lost style from the hidden part of the label")
		}
	}
}

// TestTreeViewScrollBranches compares each narrow view to the same columns
// of a wide tree. Some branch joints are entirely outside the narrow view.
func TestTreeViewScrollBranches(t *testing.T) {
	wide, narrow := treeScreen(t), treeScreen(t)
	root := NewTreeNode("A")
	child := NewTreeNode("B")
	root.AddChild(child).AddChild(NewTreeNode("C"))
	child.AddChild(NewTreeNode("D").AddChild(NewTreeNode("end").SetSelectable(false)))
	child.AddChild(NewTreeNode("E"))
	tree := NewTreeView().SetRoot(root).SetPrefixes([]string{"[blue]> "})
	tree.SetRect(0, 0, 24, 6)
	tree.Draw(wide)

	tree.SetHorizontalScrollStep(1)
	tree.SetRect(2, 0, 3, 6)
	for offset := 0; offset <= 11; offset++ {
		tree.Draw(narrow)
		for y := 0; y < 6; y++ {
			for x := 0; x < 3; x++ {
				want, _, _, _ := wide.GetContent(x+offset, y)
				got, _, _, _ := narrow.GetContent(x+2, y)
				if got != want {
					t.Fatalf("offset %d, cell (%d,%d): got %q, want %q", offset, x, y, got, want)
				}
			}
		}
		tree.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, 0), nil)
	}
}
