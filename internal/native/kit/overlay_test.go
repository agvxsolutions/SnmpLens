package kit

import (
	"image/color"
	"math"
	"testing"
)

// What Gio makes of the overlay, blending in linear light, is what the stylesheet's
// blend gives: a shade off the ground, and no light grey.
func TestTheHoverIsTheStylesheets(t *testing.T) {
	lin := func(v uint8) float64 { return math.Pow(float64(v)/255, 2.2) }
	for dark, tokens := range map[bool]map[string]uint32{true: darkTokens, false: lightTokens} {
		c := coloursOf(tokens, dark)
		over, f := RGB(0xffffff), 0.05
		if !dark {
			over, f = RGB(0), 0.04
		}
		for _, ground := range []color.NRGBA{c.Bg, c.Card, c.Cell} {
			h := c.HoverOver(ground)
			a := float64(h.A) / 255
			got := math.Pow(lin(h.G)*a+lin(ground.G)*(1-a), 1/2.2) * 255
			if want := float64(Mix(over, ground, f).G); math.Abs(got-want) > 4 {
				t.Errorf("dark %v, over %v: %.0f, want %.0f", dark, ground, got, want)
			}
		}
	}
}
