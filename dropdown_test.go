package tview

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// readScreenRow returns the trimmed cell runes on row y across width columns.
func readScreenRow(screen tcell.SimulationScreen, width, y int) string {
	runes := make([]rune, 0, width)
	for x := 0; x < width; x++ {
		r, _, _, _ := screen.GetContent(x, y)
		if r == 0 {
			r = ' '
		}
		runes = append(runes, r)
	}
	return string(runes)
}

// assertDropDownSelection verifies the drop-down selection, underlying list
// state, and rendered closed-state text.
func assertDropDownSelection(t *testing.T, d *DropDown, wantIndex int, wantText string, wantListIndex int, wantCount int, wantRendered string) {
	t.Helper()

	if gotCount := d.GetOptionCount(); gotCount != wantCount {
		t.Fatalf("GetOptionCount() = %d, want %d", gotCount, wantCount)
	}
	if gotListCount := d.list.GetItemCount(); gotListCount != wantCount {
		t.Fatalf("list.GetItemCount() = %d, want %d", gotListCount, wantCount)
	}

	gotIndex, gotText := d.GetCurrentOption()
	if gotIndex != wantIndex || gotText != wantText {
		t.Fatalf("GetCurrentOption() = (%d, %q), want (%d, %q)", gotIndex, gotText, wantIndex, wantText)
	}

	if gotListIndex := d.list.GetCurrentItem(); gotListIndex != wantListIndex {
		t.Fatalf("list.GetCurrentItem() = %d, want %d", gotListIndex, wantListIndex)
	}
	if wantListIndex >= 0 && wantListIndex < wantCount {
		mainText, _ := d.list.GetItemText(wantListIndex)
		expectedListText := d.optionPrefix + wantText + d.optionSuffix
		if wantIndex >= 0 && mainText != expectedListText {
			t.Fatalf("list.GetItemText(%d) = %q, want %q", wantListIndex, mainText, expectedListText)
		}
	}

	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("SimulationScreen.Init() failed: %v", err)
	}
	defer screen.Fini()
	screen.SetSize(20, 5)
	d.SetRect(0, 0, 20, 1)
	d.Draw(screen)
	screen.Show()

	gotRow := readScreenRow(screen, 20, 0)
	if len(wantRendered) > 0 {
		if len(gotRow) < len(wantRendered) || gotRow[:len(wantRendered)] != wantRendered {
			t.Fatalf("rendered row = %q, want prefix %q", gotRow, wantRendered)
		}
	} else {
		for _, r := range gotRow {
			if r != ' ' {
				t.Fatalf("rendered row = %q, want all spaces", gotRow)
			}
		}
	}
}

// TestDropDownRemoveOptionSelection verifies selection index and text updates
// when options are removed before, after, or at the selected index.
func TestDropDownRemoveOptionSelection(t *testing.T) {
	t.Run("remove earlier option shifts middle selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(1)
		d.RemoveOption(0)

		assertDropDownSelection(t, d, 0, "beta", 0, 2, "beta ")
	})

	t.Run("remove earlier option shifts last selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(2)
		d.RemoveOption(0)

		assertDropDownSelection(t, d, 1, "gamma", 1, 2, "gamma ")
	})

	t.Run("remove multiple earlier options sequentially", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma", "delta"}, nil)
		d.SetCurrentOption(3)
		d.RemoveOption(0)
		assertDropDownSelection(t, d, 2, "delta", 2, 3, "delta ")
		d.RemoveOption(0)
		assertDropDownSelection(t, d, 1, "delta", 1, 2, "delta ")
		d.RemoveOption(0)
		assertDropDownSelection(t, d, 0, "delta", 0, 1, "delta ")
	})

	t.Run("remove later option preserves earlier selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(0)
		d.RemoveOption(2)

		assertDropDownSelection(t, d, 0, "alpha", 0, 2, "alpha ")
	})

	t.Run("remove middle selection clears selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetTextOptions("", "", "", "", "(none)")
		d.SetCurrentOption(1)
		d.RemoveOption(1)

		assertDropDownSelection(t, d, -1, "", 1, 2, "(none)")
	})

	t.Run("remove first option when first is selected clears selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(0)
		d.RemoveOption(0)

		assertDropDownSelection(t, d, -1, "", 0, 2, "")
	})

	t.Run("remove last option when last is selected clears selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(2)
		d.RemoveOption(2)

		assertDropDownSelection(t, d, -1, "", 1, 2, "")
	})

	t.Run("remove middle option when last is selected shifts selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(2)
		d.RemoveOption(1)

		assertDropDownSelection(t, d, 1, "gamma", 1, 2, "gamma ")
	})

	t.Run("remove last option when middle is selected preserves selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.SetCurrentOption(1)
		d.RemoveOption(2)

		assertDropDownSelection(t, d, 1, "beta", 1, 2, "beta ")
	})

	t.Run("remove sole selected option leaves empty dropdown unselected", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"only"}, nil)
		d.SetCurrentOption(0)
		d.RemoveOption(0)

		assertDropDownSelection(t, d, -1, "", 0, 0, "")
	})

	t.Run("remove option with no selection preserves unselected state", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta", "gamma"}, nil)
		d.RemoveOption(0)
		assertDropDownSelection(t, d, -1, "", 0, 2, "")

		d.SetCurrentOption(-1)
		d.RemoveOption(1)
		assertDropDownSelection(t, d, -1, "", 0, 1, "")
	})
}

// TestDropDownRemoveOptionInvalidIndex verifies documented panic behavior for
// out-of-range indices and empty option lists.
func TestDropDownRemoveOptionInvalidIndex(t *testing.T) {
	assertPanics := func(t *testing.T, name string, fn func()) {
		t.Helper()
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("%s: expected panic, got none", name)
			}
		}()
		fn()
	}

	t.Run("empty dropdown panics on index 0", func(t *testing.T) {
		d := NewDropDown()
		assertPanics(t, "empty RemoveOption(0)", func() {
			d.RemoveOption(0)
		})
		assertDropDownSelection(t, d, -1, "", 0, 0, "")
	})

	t.Run("negative index panics without mutating selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta"}, nil)
		d.SetCurrentOption(1)
		assertPanics(t, "RemoveOption(-1)", func() {
			d.RemoveOption(-1)
		})
		assertDropDownSelection(t, d, 1, "beta", 1, 2, "beta ")
	})

	t.Run("index equal to option count panics without mutating selection", func(t *testing.T) {
		d := NewDropDown().SetOptions([]string{"alpha", "beta"}, nil)
		d.SetCurrentOption(1)
		assertPanics(t, "RemoveOption(2)", func() {
			d.RemoveOption(2)
		})
		assertDropDownSelection(t, d, 1, "beta", 1, 2, "beta ")
	})
}

// TestDropDownRemoveOptionCallbacks verifies callback count, order, and
// safety when options are removed directly or from selection callbacks.
func TestDropDownRemoveOptionCallbacks(t *testing.T) {
	t.Run("direct RemoveOption does not fire selection callbacks", func(t *testing.T) {
		var selectedCalls int
		var optionCalls int

		d := NewDropDown()
		d.AddOption("alpha", func() { optionCalls++ })
		d.AddOption("beta", func() { optionCalls++ })
		d.AddOption("gamma", func() { optionCalls++ })
		d.SetSelectedFunc(func(text string, index int) {
			selectedCalls++
		})

		d.SetCurrentOption(1)
		if selectedCalls != 1 || optionCalls != 1 {
			t.Fatalf("after SetCurrentOption: selectedCalls=%d, optionCalls=%d; want 1, 1", selectedCalls, optionCalls)
		}

		d.RemoveOption(0)
		if selectedCalls != 1 || optionCalls != 1 {
			t.Fatalf("after RemoveOption(0): selectedCalls=%d, optionCalls=%d; want 1, 1", selectedCalls, optionCalls)
		}

		d.RemoveOption(0)
		if selectedCalls != 1 || optionCalls != 1 {
			t.Fatalf("after RemoveOption(0) on selected: selectedCalls=%d, optionCalls=%d; want 1, 1", selectedCalls, optionCalls)
		}
	})

	t.Run("interactive callback removing last selected option does not panic", func(t *testing.T) {
		var events []string
		var d *DropDown

		d = NewDropDown()
		options := []string{"First", "Second", "Third", "Fourth", "Fifth"}
		for _, text := range options {
			label := text
			d.AddOption(label, func() {
				events = append(events, "option:"+label)
			})
		}
		d.SetSelectedFunc(func(text string, index int) {
			events = append(events, "selected:"+text)
			d.RemoveOption(index)
		})

		handler := d.InputHandler()
		setFocus := func(p Primitive) {}

		// Open list, move to last option ("Fifth"), and select it.
		handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)

		if len(events) != 2 || events[0] != "selected:Fifth" || events[1] != "option:Fifth" {
			t.Fatalf("events = %v, want [selected:Fifth option:Fifth]", events)
		}
		assertDropDownSelection(t, d, -1, "", 3, 4, "")
	})

	t.Run("interactive callback removing earlier option shifts selected index", func(t *testing.T) {
		var events []string
		var gotIndex int
		var d *DropDown

		d = NewDropDown()
		for _, text := range []string{"alpha", "beta", "gamma"} {
			label := text
			d.AddOption(label, func() {
				events = append(events, "option:"+label)
			})
		}
		d.SetSelectedFunc(func(text string, index int) {
			gotIndex = index
			events = append(events, "selected:"+text)
			d.RemoveOption(0)
		})

		handler := d.InputHandler()
		setFocus := func(p Primitive) {}

		// Open list, move to "gamma" (index 2), and press Enter.
		handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)

		if gotIndex != 2 {
			t.Fatalf("callback index = %d, want 2", gotIndex)
		}
		if len(events) != 2 || events[0] != "selected:gamma" || events[1] != "option:gamma" {
			t.Fatalf("events = %v, want [selected:gamma option:gamma]", events)
		}
		assertDropDownSelection(t, d, 1, "gamma", 1, 2, "gamma ")
	})

	t.Run("option callback removing earlier option shifts selected index", func(t *testing.T) {
		var events []string
		var d *DropDown

		d = NewDropDown()
		d.AddOption("alpha", nil)
		d.AddOption("beta", nil)
		d.AddOption("gamma", func() {
			events = append(events, "option:gamma")
			d.RemoveOption(0)
		})
		d.SetSelectedFunc(func(text string, index int) {
			events = append(events, "selected:"+text)
		})

		handler := d.InputHandler()
		setFocus := func(p Primitive) {}

		handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)

		if len(events) != 2 || events[0] != "selected:gamma" || events[1] != "option:gamma" {
			t.Fatalf("events = %v, want [selected:gamma option:gamma]", events)
		}
		assertDropDownSelection(t, d, 1, "gamma", 1, 2, "gamma ")
	})

	t.Run("interactive callback removing selected option keeps selection cleared", func(t *testing.T) {
		var events []string
		var d *DropDown

		d = NewDropDown()
		for _, text := range []string{"alpha", "beta", "gamma"} {
			label := text
			d.AddOption(label, func() {
				events = append(events, "option:"+label)
			})
		}
		d.SetSelectedFunc(func(text string, index int) {
			events = append(events, "selected:"+text)
			d.RemoveOption(index)
		})

		handler := d.InputHandler()
		setFocus := func(p Primitive) {}

		// Open list, move to "beta" (index 1), and press Enter.
		handler(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), setFocus)
		d.list.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)

		if len(events) != 2 || events[0] != "selected:beta" || events[1] != "option:beta" {
			t.Fatalf("events = %v, want [selected:beta option:beta]", events)
		}
		assertDropDownSelection(t, d, -1, "", 1, 2, "")
	})
}
