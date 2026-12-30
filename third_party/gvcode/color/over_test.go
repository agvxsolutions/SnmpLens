package color

import (
	"image/color"
	"reflect"
	"testing"

	"gioui.org/op"
)

func TestAColourOverAnotherPaintsBoth(t *testing.T) {
	ink := color.NRGBA{R: 20, G: 20, B: 20, A: 255}
	plain, coated := MakeColor(ink), MakeColor(ink).Over(color.NRGBA{A: 200})
	if coated.NRGBA() != ink {
		t.Fatalf("the colour became %v", coated.NRGBA())
	}
	var once, twice op.Ops
	plain.Op(&once)
	coated.Op(&twice)
	recorded := func(o *op.Ops) int { return reflect.ValueOf(&o.Internal).Elem().FieldByName("data").Len() }
	if recorded(&twice) <= recorded(&once) {
		t.Error("the first coat is not painted")
	}
}
