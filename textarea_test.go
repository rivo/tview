package tview

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

// newTestSimulationScreen initializes an in-memory UTF-8 simulation screen with
// the given dimensions for rendering tests.
func newTestSimulationScreen(t *testing.T, width, height int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatalf("failed to initialize simulation screen: %v", err)
	}
	screen.SetSize(width, height)
	t.Cleanup(screen.Fini)
	return screen
}

// readScreenRow reads the rendered text from a single row of the simulation
// screen, trimming trailing spaces.
func readScreenRow(screen tcell.SimulationScreen, row, width int) string {
	var b strings.Builder
	for col := 0; col < width; {
		mainc, combc, _, cellWidth := screen.GetContent(col, row)
		if mainc == 0 {
			mainc = ' '
		}
		b.WriteRune(mainc)
		for _, r := range combc {
			b.WriteRune(r)
		}
		if cellWidth < 1 {
			cellWidth = 1
		}
		col += cellWidth
	}
	return strings.TrimRight(b.String(), " ")
}

// TestTextAreaStepNegativeSpanEndPos verifies that stepping from a short span
// into a longer initialText span (stored with a negative length) keeps endPos
// inside that span rather than prematurely advancing to the next span.
func TestTextAreaStepNegativeSpanEndPos(t *testing.T) {
	initial := strings.Repeat("x", maxGraphemeClusterSize+5)
	ta := NewTextArea().SetText(initial, false)
	ta.Replace(0, 0, "a")

	firstSpan := ta.spans[0].next
	initialSpan := ta.spans[firstSpan].next
	pos := [3]int{firstSpan, 0, -1}

	cluster, _, _, _, newPos, newEndPos := ta.step("", pos, pos)
	if cluster != "a" {
		t.Fatalf("expected first cluster %q, got %q", "a", cluster)
	}
	if newPos[0] != initialSpan || newPos[1] != 0 {
		t.Fatalf("expected newPos in initial span %d offset 0, got %v", initialSpan, newPos)
	}
	if newEndPos[0] != initialSpan || newEndPos[1] != maxGraphemeClusterSize {
		t.Fatalf("expected newEndPos [%d %d _], got %v", initialSpan, maxGraphemeClusterSize, newEndPos)
	}
}

// TestTextAreaStepInitialSpanMultibyteAndCRLF verifies that editing before an
// initialText span longer than maxGraphemeClusterSize starting with a
// multi-byte grapheme cluster or CRLF completes without hanging and renders the
// full text intact.
func TestTextAreaStepInitialSpanMultibyteAndCRLF(t *testing.T) {
	tests := []struct {
		name         string
		initial      string
		insert       string
		expectedRows []string
	}{
		{
			name:         "utf8_two_byte_prefix",
			initial:      "é" + strings.Repeat("x", 38) + "Z",
			insert:       "a",
			expectedRows: []string{"aé" + strings.Repeat("x", 38) + "Z"},
		},
		{
			name:         "crlf_prefix",
			initial:      "\r\n" + strings.Repeat("x", 38) + "Z",
			insert:       "a",
			expectedRows: []string{"a", strings.Repeat("x", 38) + "Z"},
		},
		{
			name:         "split_emoji_at_chunk_boundary",
			initial:      "中" + strings.Repeat("x", 35) + "😀",
			insert:       "a",
			expectedRows: []string{"a中" + strings.Repeat("x", 35) + "😀"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			screen := newTestSimulationScreen(t, 80, 5)
			ta := NewTextArea().SetText(tc.initial, false)
			ta.SetRect(0, 0, 80, 5)
			ta.Replace(0, 0, tc.insert)

			wantText := tc.insert + tc.initial
			if got := ta.GetText(); got != wantText {
				t.Fatalf("GetText() = %q, want %q", got, wantText)
			}

			ta.Draw(screen)
			for row, wantRow := range tc.expectedRows {
				if gotRow := readScreenRow(screen, row, 80); gotRow != wantRow {
					t.Errorf("row %d rendered as %q, want %q", row, gotRow, wantRow)
				}
			}
		})
	}
}

// TestTextAreaStepInitialSpanWithTrailingEdit verifies that inserting both
// before and after an initialText span with a multi-byte rune straddling the
// maxGraphemeClusterSize boundary preserves all bytes and renders without
// corruption or hanging.
func TestTextAreaStepInitialSpanWithTrailingEdit(t *testing.T) {
	screen := newTestSimulationScreen(t, 80, 5)
	initial := "中" + strings.Repeat("x", 35) + "😀"
	ta := NewTextArea().SetText(initial, false)
	ta.SetRect(0, 0, 80, 5)

	ta.Replace(len(initial), len(initial), "!")
	ta.Replace(0, 0, "a")

	want := "a" + initial + "!"
	if got := ta.GetText(); got != want {
		t.Fatalf("GetText() = %q, want %q", got, want)
	}

	ta.Draw(screen)
	if got := readScreenRow(screen, 0, 80); got != want {
		t.Fatalf("row 0 rendered as %q, want %q", got, want)
	}
}

// TestTextAreaStepInputInMiddleOfInitialText verifies that typing via the
// InputHandler in the middle of initialText leaving a 41-byte multi-byte
// trailing initialText span updates the cursor and renders properly.
func TestTextAreaStepInputInMiddleOfInitialText(t *testing.T) {
	screen := newTestSimulationScreen(t, 80, 5)
	initial := "hello " + "é" + strings.Repeat("x", 38) + "Z"
	ta := NewTextArea().SetText(initial, false)
	ta.SetRect(0, 0, 80, 5)
	ta.Draw(screen)

	ta.Select(6, 6)
	ta.InputHandler()(tcell.NewEventKey(tcell.KeyRune, '!', tcell.ModNone), func(p Primitive) {})

	want := "hello !é" + strings.Repeat("x", 38) + "Z"
	if got := ta.GetText(); got != want {
		t.Fatalf("GetText() = %q, want %q", got, want)
	}

	fromRow, fromCol, toRow, toCol := ta.GetCursor()
	if fromRow != 0 || fromCol != 7 || toRow != 0 || toCol != 7 {
		t.Fatalf("GetCursor() = (%d, %d, %d, %d), want (0, 7, 0, 7)", fromRow, fromCol, toRow, toCol)
	}

	ta.Draw(screen)
	if got := readScreenRow(screen, 0, 80); got != want {
		t.Fatalf("row 0 rendered as %q, want %q", got, want)
	}
}
