package kit

import (
	"image"
	"testing"

	"gioui.org/widget"
)

// A button, a field, a select and a segmented control are put on one line all
// over the window: each is as tall as the others, whatever it holds.
func TestTheControlsOfALineAreAsTall(t *testing.T) {
	h := newHarness(400)
	var click widget.Clickable
	var ed widget.Editor
	var sel Select
	var ch Choice
	for name, w := range map[string]func(C) D{
		"button":           h.th.Button(&click, Primary, "Walk").Layout,
		"button with icon": h.th.Button(&click, Primary, "Walk").WithIcon("play").Layout,
		"icon alone":       h.th.Button(&click, Ghost, "").WithIcon("play").Layout,
		"field":            h.th.Field(&ed, "OID").Layout,
		"select":           h.th.Select(&sel, "v2c").Layout,
		"segmented":        h.th.Segmented(&ch, "v1", "v2c").Layout,
	} {
		var size image.Point
		h.frame(func(gtx C) D {
			gtx.Constraints.Min = image.Point{}
			d := w(gtx)
			size = d.Size
			return d
		})
		if size.Y != int(controlHeight) {
			t.Errorf("%s: %d px tall, want %d", name, size.Y, int(controlHeight))
		}
	}
}
