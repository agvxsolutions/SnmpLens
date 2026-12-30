package kit

import (
	"testing"

	"gioui.org/unit"
)

// Nothing is drawn under 12, the text is 14 and the titles 18, whatever size
// a page asks for.
func TestTheTextIsOnTheScale(t *testing.T) {
	th := NewTheme()
	for _, c := range []struct{ asked, text, code unit.Sp }{
		{10, 12, 12}, {11, 12, 12}, {12, 12, 12}, {12.5, 12, 12.5}, {13, 14, 13}, {14, 14, 14},
		{15, 14, 15}, {16, 18, 16}, {17, 18, 17}, {20, 18, 20}, {24, 24, 24},
	} {
		if got := th.Label(c.asked, th.C.Text, "x").Size; got != c.text {
			t.Errorf("a label asked at %v is %v, want %v", c.asked, got, c.text)
		}
		if got := th.Code(c.asked, th.C.Text, "x").Size; got != c.code {
			t.Errorf("code asked at %v is %v, want %v", c.asked, got, c.code)
		}
		if got := th.Rich(c.asked, th.C.Text).Size; got != c.text {
			t.Errorf("a paragraph asked at %v is %v, want %v", c.asked, got, c.text)
		}
	}
	if l, c := th.Drawn(7, th.C.Text, "x"), th.DrawnCode(7, th.C.Text, "x"); l.Size != 7 || c.Size != 7 || c.Face != Mono {
		t.Errorf("on a drawing, 7 is %v and %v in %s", l.Size, c.Size, c.Face)
	}
}
