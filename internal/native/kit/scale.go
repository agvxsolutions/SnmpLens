package kit

import (
	"image/color"

	"gioui.org/unit"
)

// The window's sizes, in one place: 14 for the text, 13 for the monospace, 12
// for labels, notes and headers, 18 for titles, and what is larger is a figure.
// The pages ask for the sizes the original draws in, and Label, Code and Rich
// answer with the step beside: a page is then the original's, line for line,
// and a change made to it there comes in as it is.

// textStep is the interface's step for a size asked.
func textStep(size unit.Sp) unit.Sp {
	switch {
	case size < 13:
		return 12
	case size < 16:
		return 14
	case size <= 20:
		return 18
	}
	return size
}

// codeStep is the monospace's, which looks a step larger than the interface's
// face at the same size.
func codeStep(size unit.Sp) unit.Sp { return max(size, 12) }

// Drawn and DrawnCode are Label and Code at the very size asked: on a drawing,
// whose text follows its zoom or was given its room.
func (th *Theme) Drawn(size unit.Sp, col color.NRGBA, s string) LabelStyle {
	l := th.Label(size, col, s)
	l.Size = size
	return l
}

func (th *Theme) DrawnCode(size unit.Sp, col color.NRGBA, s string) LabelStyle {
	l := th.Code(size, col, s)
	l.Size = size
	return l
}
