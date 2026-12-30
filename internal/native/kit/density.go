package kit

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// The window's density, in one place: a walk is thousands of rows, and what is
// on screen without scrolling is what is compared. A control's height is the
// least it takes, its content centred in it, so that a button, a field and a
// select on one line are as tall as each other whatever each holds.
const (
	controlHeight = unit.Dp(28)
	// smallHeight is a small button's, which sits in a table's row or a card.
	smallHeight = unit.Dp(22)
	// cellPadding is above and below a table's cell, whose text makes the row
	// about 24 dp.
	cellPadding = unit.Dp(3)
	// HeadHeight and RowHeight are a table's headers and one of its rows, the
	// line under it included: what a table shown whole is given.
	HeadHeight = unit.Dp(24)
	RowHeight  = unit.Dp(25)
)

// centred lays w out in the middle of a line at least height tall. The minimum
// is not handed to w: a Flex passes it on to its children, and a label given
// one draws its text at the top of it.
func centred(gtx C, height unit.Dp, w layout.Widget) D {
	least := min(gtx.Dp(height), gtx.Constraints.Max.Y)
	gtx.Constraints.Min.Y = 0
	m := op.Record(gtx.Ops)
	dims := w(gtx)
	call := m.Stop()
	if dims.Size.Y >= least {
		call.Add(gtx.Ops)
		return dims
	}
	above := (least - dims.Size.Y) / 2
	off := op.Offset(image.Pt(0, above)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	off.Pop()
	dims.Baseline += least - dims.Size.Y - above
	dims.Size.Y = least
	return dims
}
