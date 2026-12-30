package kit

import (
	"image/color"
	"math"
	"testing"
)

// Half covered, an edge of dark text on the page is the grey half way between
// the two, as a browser draws it, and light text is left as Gio draws it.
func TestDarkInkIsAsHeavyAsABrowserDrawsIt(t *testing.T) {
	light, dark := coloursOf(lightTokens, false), coloursOf(darkTokens, true)
	encode := func(l float64) float64 { return 1.055*math.Pow(l, 1/2.4) - 0.055 }
	for name, ink := range map[string]color.NRGBA{"text": light.Text, "muted": light.Muted, "good": light.Good} {
		page, own := luminance(light.Bg), luminance(ink)
		left := 0.5 * (1 - 0.5*float64(InkAgain(ink).A)/255)
		got := encode(own + (page-own)*left)
		want := (encode(own) + encode(page)) / 2
		if math.Abs(got-want) > 0.04 {
			t.Errorf("%s: half an edge is drawn %.2f, want %.2f", name, got, want)
		}
	}
	for name, ink := range map[string]color.NRGBA{"text": dark.Text, "muted": dark.Muted, "good": dark.Good} {
		if a := InkAgain(ink).A; a != 0 {
			t.Errorf("%s of the dark theme is painted again, at %d", name, a)
		}
	}
}
