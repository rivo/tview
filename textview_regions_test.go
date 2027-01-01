package tview

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// drawRegionView creates a text view using an in-memory screen.
func drawRegionView(t testing.TB, text string, width, height int) (*TextView, tcell.SimulationScreen) {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	screen.SetSize(width, height)
	view := NewTextView().SetRegions(true).SetText(text).ScrollToBeginning()
	view.SetRect(0, 0, width, height)
	view.Draw(screen)
	return view, screen
}

// checkRegionIDs compares the returned regions in document order.
func checkRegionIDs(t *testing.T, view *TextView, startRow int, tail bool, want ...string) {
	t.Helper()
	var got []string
	for _, region := range view.GetRegions(startRow, tail) {
		got = append(got, region.ID)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetRegions(%d, %v) = %v, want %v", startRow, tail, got, want)
	}
}

// TestGetRegionsWindow checks the bounds with both partial and full indexes.
func TestGetRegionsWindow(t *testing.T) {
	view, screen := drawRegionView(t, `["a"]A[""]
["b"]B[""]
["c"]C[""]
["d"]D[""]
["e"]E[""]`, 20, 2)
	checkRegionIDs(t, view, 1, false, "b")
	checkRegionIDs(t, view, 3, true, "d", "e")
	checkRegionIDs(t, view, 0, false, "a", "b")
	checkRegionIDs(t, view, 2, false)
	checkRegionIDs(t, view, 5, true)
	view.ScrollTo(2, 0).Draw(screen)
	checkRegionIDs(t, view, 2, false, "c", "d")
	checkRegionIDs(t, view, 1, false, "b", "c", "d")
	checkRegionIDs(t, view, 2, true, "c", "d", "e")
}

// TestGetRegionsSpanningRows checks that a region crossing a boundary is
// returned once, with its complete extent. A new region below the window is
// excluded even when its first row also contains the end of the first region.
func TestGetRegionsSpanningRows(t *testing.T) {
	view, _ := drawRegionView(t, `["a"]start
middle
finish[""] ["b"]next[""]
["c"]last[""]`, 20, 2)
	checkRegionIDs(t, view, 1, false, "a")
	regions := view.GetRegions(1, false)
	if len(regions) != 1 || regions[0].StartRow != 0 || regions[0].EndRow != 2 || regions[0].EndColumn != 6 {
		t.Fatalf("Unexpected region extent: %+v", regions)
	}
	checkRegionIDs(t, view, 2, true, "a", "b", "c")
}

// TestGetRegionsAppendedText follows the chat demo's use of a row offset to
// fetch new messages after appending to a previously indexed buffer.
func TestGetRegionsAppendedText(t *testing.T) {
	view, _ := drawRegionView(t, `["a"]one[""]
["b"]two[""]`, 20, 1)
	checkRegionIDs(t, view, 0, true, "a", "b")
	if _, err := fmt.Fprint(view, "\n"+`["c"]three[""]`); err != nil {
		t.Fatal(err)
	}
	checkRegionIDs(t, view, 2, true, "c")
	checkRegionIDs(t, view, 0, true, "a", "b", "c")
}

// TestGetRegionsWrappedBoundary checks regions that start at a hard wrap or
// move to the next row along with a word.
func TestGetRegionsWrappedBoundary(t *testing.T) {
	for _, test := range []struct {
		name      string
		text      string
		content   string
		width     int
		endRow    int
		endColumn int
	}{
		{"hard", `abc["r"]def[""]`, "def", 3, 1, 3},
		{"word", `aa ["r"]bcdef[""]`, "bcdef", 4, 2, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			view, _ := drawRegionView(t, test.text, test.width, 1)
			checkRegionIDs(t, view, 0, false)
			regions := view.GetRegions(1, true)
			if len(regions) != 1 {
				t.Fatalf("Expected one region, got %d", len(regions))
			}
			region := regions[0]
			if region.ID != "r" || region.StartRow != 1 || region.StartColumn != 0 ||
				region.EndRow != test.endRow || region.EndColumn != test.endColumn {
				t.Fatalf("Unexpected region: %+v", *region)
			}
			if got := view.GetRegionText("r"); got != test.content {
				t.Errorf("Unexpected text: %q", got)
			}
		})
	}
}

// TestGetRegionsRepeatedID checks that distinct occurrences of the same ID
// stay separate, even when an earlier occurrence ends at a line boundary.
func TestGetRegionsRepeatedID(t *testing.T) {
	view, screen := drawRegionView(t, `["r"]first
[""]plain
["r"]second[""]
["r"]third[""]`, 20, 2)
	checkRegionIDs(t, view, 1, false)
	checkRegionIDs(t, view, 0, true, "r", "r", "r")
	checkRegionIDs(t, view, 2, true, "r", "r")
	view.SetRegions(false).Draw(screen)
	checkRegionIDs(t, view, 0, true)
	view.SetRegions(true).SetWrap(false).SetSize(1, 0).Draw(screen)
	checkRegionIDs(t, view, 0, false, "r")
}

// TestGetRegionsAppendWithinRow checks that a previously indexed final row
// can acquire another region without leaving a stale copy of the first one.
func TestGetRegionsAppendWithinRow(t *testing.T) {
	view, _ := drawRegionView(t, `plain ["a"]A[""]`, 30, 1)
	checkRegionIDs(t, view, 0, false, "a")
	if _, err := fmt.Fprint(view, ` ["b"]B[""]`); err != nil {
		t.Fatal(err)
	}
	checkRegionIDs(t, view, 0, false, "a", "b")
	checkRegionIDs(t, view, 0, true, "a", "b")
}

// TestGetRegionsChat checks the row coordinates used to align the users
// column in the chat demo as messages wrap and the view scrolls.
func TestGetRegionsChat(t *testing.T) {
	view, screen := drawRegionView(t, `["1"]hello

["2"]world

`, 8, 2)
	view.ScrollToEnd().Draw(screen)
	if _, err := fmt.Fprint(view, `["3"]long message

`); err != nil {
		t.Fatal(err)
	}
	regions := view.GetRegions(4, true)
	if len(regions) != 1 || regions[0].ID != "3" || regions[0].StartRow != 4 ||
		regions[0].EndRow != 6 {
		t.Fatalf("Unexpected message rows: %+v", regions)
	}
	view.Draw(screen)
	row, _ := view.GetScrollOffset()
	checkRegionIDs(t, view, row, false, "3")
}

// TestGetRegionsBatchWriter reads an appended row before closing the writer.
func TestGetRegionsBatchWriter(t *testing.T) {
	view, _ := drawRegionView(t, `["a"]first[""]`, 20, 1)
	writer := view.BatchWriter()
	defer writer.Close()
	if _, err := fmt.Fprint(writer, "\n"+`["b"]second[""]`); err != nil {
		t.Fatal(err)
	}
	regions := writer.GetRegions(1, true)
	if len(regions) != 1 || regions[0].ID != "b" {
		t.Fatalf("Unexpected batch regions: %+v", regions)
	}
}

// TestGetRegionsConcurrentWrites exercises the writer's locking while the
// main goroutine reads region windows.
func TestGetRegionsConcurrentWrites(t *testing.T) {
	view, _ := drawRegionView(t, `["a"]first[""]`, 20, 2)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			_, _ = fmt.Fprintf(view, "\n[\"%d\"]message", i)
		}
	}()
	for i := 0; i < 100; i++ {
		view.GetRegions(0, true)
	}
	<-done
	if got := len(view.GetRegions(0, true)); got != 101 {
		t.Fatalf("Got %d messages, want 101", got)
	}
}

// BenchmarkGetRegions measures reading the final 24 rows of a chat log after
// the text view has indexed the buffer.
func BenchmarkGetRegions(b *testing.B) {
	for _, size := range []int{100, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			var text strings.Builder
			for row := 0; row < size; row++ {
				fmt.Fprintf(&text, "[\"%d\"]message from user %d[\"\"]\n", row, row)
			}
			view, screen := drawRegionView(b, text.String(), 64, 24)
			view.ScrollToEnd().Draw(screen)
			startRow, _ := view.GetScrollOffset()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				view.GetRegions(startRow, true)
			}
		})
	}
}
