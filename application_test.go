package tview

import (
	"slices"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// TestMouseDoubleClick checks that a double-click uses the same button and
// terminal cell for both clicks.
func TestMouseDoubleClick(t *testing.T) {
	interval := DoubleClickInterval
	DoubleClickInterval = 5 * time.Second
	t.Cleanup(func() { DoubleClickInterval = interval })

	for _, tt := range []struct {
		name   string
		x, y   int
		button tcell.ButtonMask
		want   MouseAction
	}{
		{"same cell", 2, 3, tcell.ButtonPrimary, MouseLeftDoubleClick},
		{"different column", 3, 3, tcell.ButtonPrimary, MouseLeftClick},
		{"different row", 2, 4, tcell.ButtonPrimary, MouseLeftClick},
		{"different button", 2, 3, tcell.ButtonSecondary, MouseRightClick},
	} {
		t.Run(tt.name, func(t *testing.T) {
			screen := tcell.NewSimulationScreen("")
			app := NewApplication().SetScreen(screen)
			var got []MouseAction
			app.SetMouseCapture(func(event *tcell.EventMouse, action MouseAction) (*tcell.EventMouse, MouseAction) {
				switch action {
				case MouseLeftClick, MouseLeftDoubleClick, MouseRightClick, MouseRightDoubleClick:
					got = append(got, action)
				}
				return event, action
			})
			app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
				app.Stop()
				return nil
			})
			app.QueueEvent(tcell.NewEventMouse(2, 3, tcell.ButtonPrimary, 0))
			app.QueueEvent(tcell.NewEventMouse(2, 3, tcell.ButtonNone, 0))
			app.QueueEvent(tcell.NewEventMouse(tt.x, tt.y, tt.button, 0))
			app.QueueEvent(tcell.NewEventMouse(tt.x, tt.y, tcell.ButtonNone, 0))
			app.QueueEvent(tcell.NewEventKey(tcell.KeyEscape, 0, 0))

			if err := app.Run(); err != nil {
				t.Fatal(err)
			}
			want := []MouseAction{MouseLeftClick, tt.want}
			if !slices.Equal(got, want) {
				t.Errorf("click actions = %v, want %v", got, want)
			}
		})
	}
}
