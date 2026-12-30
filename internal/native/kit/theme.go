// Package kit is the native window's components: the theme and the controls
// every page is built from, drawn in the look both windows wear
// (design/visual-identity.md). A page asks for a button, a field or a tree,
// never draws one itself, so that the look is decided once.
package kit

import (
	"image"
	"image/color"
	"math"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/widget/material"
)

// The colours are the webview's: the variables of frontend/src/style.css, one
// set per theme, by the names that file gives them. theme_test.go reads the
// file and holds these to it, so the two windows cannot drift apart.
var (
	darkTokens = map[string]uint32{
		"--bg-color":           0x1b1e24,
		"--bg-light-color":     0x23272f,
		"--bg-lighter-color":   0x2d323c,
		"--bg-disabled":        0x3f4653,
		"--bg-disabled-hover":  0x4b5362,
		"--border-color":       0x3a404c,
		"--border-hover":       0x5b6474,
		"--text-color":         0xd8dce3,
		"--text-light":         0xc6cbd5,
		"--text-muted":         0x9aa2b0,
		"--accent-color":       0x7faad6,
		"--accent-hover-color": 0xa3c3e4,
		"--accent-fill":        0x7faad6,
		"--accent-fill-hover":  0x98bbdf,
		"--text-on-accent":     0x1b1e24,
		"--success-color":      0x8dbb8f,
		"--error-color":        0xe08a84,
		"--error-dark":         0xe08a84,
		"--error-hover":        0xe9a39e,
		"--warning-color":      0xd9b36c,
		"--text-on-status":     0x1b1e24,
		"--oid-color":          0xb9c7da,
		"--name-color":         0xeceff4,
		"--text-dimmed":        0xaab1be,
		"--favorites-color":    0xe6c35c,
	}
	lightTokens = map[string]uint32{
		"--bg-color":           0xf5f3ee,
		"--bg-light-color":     0xfbfaf7,
		"--bg-lighter-color":   0xebe8e1,
		"--bg-disabled":        0xd9d5cb,
		"--bg-disabled-hover":  0xcbc6ba,
		"--border-color":       0xddd9d0,
		"--border-hover":       0xaca699,
		"--text-color":         0x2e3440,
		"--text-light":         0x414857,
		"--text-muted":         0x5b6270,
		"--accent-color":       0x396ba1,
		"--accent-hover-color": 0x2c5686,
		"--accent-fill":        0x396ba1,
		"--accent-fill-hover":  0x315f91,
		"--text-on-accent":     0xffffff,
		"--success-color":      0x3a7448,
		"--error-color":        0xb0443f,
		"--error-dark":         0xb0443f,
		"--error-hover":        0x9a3833,
		"--warning-color":      0x8c6012,
		"--text-on-status":     0xffffff,
		"--oid-color":          0x3d4f68,
		"--name-color":         0x1f242e,
		"--text-dimmed":        0x505766,
		"--favorites-color":    0xb8860b,
	}
)

// Colours are one theme's, under the names the components use.
type Colours struct {
	Bg, Card, Cell         color.NRGBA // --bg-color, --bg-light-color, --bg-lighter-color
	Control, ControlHover  color.NRGBA // --bg-disabled and its hover: a secondary button
	Border, BorderHover    color.NRGBA
	Text, TextLight, Muted color.NRGBA
	Accent, AccentHover    color.NRGBA // links, borders, indicators: never a fill under text
	Fill, FillHover        color.NRGBA // a filled control, which carries OnFill
	OnFill                 color.NRGBA
	Good, Bad, Warn        color.NRGBA
	BadFill, BadFillHover  color.NRGBA // --error-dark and --error-hover: a danger button
	OnStatus               color.NRGBA // text on Good, Bad or Warn
	OID, Name              color.NRGBA
	// Dimmed is --text-dimmed, a comment's colour; Favourite is
	// --favorites-color, the star's and the MIB editor's ::=.
	Dimmed, Favourite color.NRGBA
	// Backdrop is --backdrop-color, under a modal dialog.
	Backdrop color.NRGBA
	Dark     bool
}

func coloursOf(tokens map[string]uint32, dark bool) Colours {
	c := func(name string) color.NRGBA {
		v, ok := tokens[name]
		if !ok {
			panic("kit: no colour " + name)
		}
		return RGB(v)
	}
	return Colours{
		Bg: c("--bg-color"), Card: c("--bg-light-color"), Cell: c("--bg-lighter-color"),
		Control: c("--bg-disabled"), ControlHover: c("--bg-disabled-hover"),
		Border: c("--border-color"), BorderHover: c("--border-hover"),
		Text: c("--text-color"), TextLight: c("--text-light"), Muted: c("--text-muted"),
		Accent: c("--accent-color"), AccentHover: c("--accent-hover-color"),
		Fill: c("--accent-fill"), FillHover: c("--accent-fill-hover"), OnFill: c("--text-on-accent"),
		Good: c("--success-color"), Bad: c("--error-color"), Warn: c("--warning-color"),
		BadFill: c("--error-dark"), BadFillHover: c("--error-hover"),
		OnStatus: c("--text-on-status"),
		OID:      c("--oid-color"), Name: c("--name-color"),
		Dimmed: c("--text-dimmed"), Favourite: c("--favorites-color"),
		Backdrop: backdrop(dark),
		Dark:     dark,
	}
}

// backdrop is style.css's --backdrop-color, black at 0.6 over the dark theme
// and 0.4 over the light: an alpha the hexadecimal tokens above cannot carry.
func backdrop(dark bool) color.NRGBA {
	if dark {
		return Wash(RGB(0), 0.6)
	}
	return Wash(RGB(0), 0.4)
}

// Hover is --hover-overlay: white at 5% over the dark theme, black at 4% over
// the light, on a card.
func (c Colours) Hover() color.NRGBA { return c.HoverOver(c.Card) }

// HoverOver is Hover on ground.
func (c Colours) HoverOver(ground color.NRGBA) color.NRGBA {
	if c.Dark {
		return overlay(RGB(0xffffff), ground, 0.05)
	}
	return overlay(RGB(0), ground, 0.04)
}

// overlay is over, translucent, giving on ground what a stylesheet's blend at f
// gives. Gio blends in linear light, where 5% of white over a dark ground is a
// light grey.
func overlay(over, ground color.NRGBA, f float64) color.NRGBA {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	a := (lin(Mix(over, ground, f).G) - lin(ground.G)) / (lin(over.G) - lin(ground.G))
	return Wash(over, min(max(a, 0), 1))
}

// Selected is a selected row's background, over ground: a little of the accent,
// mixed rather than washed, since a translucent accent is blended in linear
// light and comes out too light to read the muted text on.
func (c Colours) Selected(ground color.NRGBA) color.NRGBA {
	return Mix(c.Accent, ground, 0.14)
}

// Wash is a colour washed into a background, as the stylesheet's -subtle
// variables do: an accent row selected, an error cell.
func Wash(c color.NRGBA, f float64) color.NRGBA {
	c.A = uint8(f*255 + 0.5)
	return c
}

// State is what a mark's colour says.
type State int

const (
	StateUnknown State = iota
	StateValue
	StateGood
	StateWarn
	StateBad
	StateFailed
)

// Kind is the colour a state is drawn in.
func (c Colours) Kind(k State) color.NRGBA {
	switch k {
	case StateGood:
		return c.Good
	case StateBad, StateFailed:
		return c.Bad
	case StateWarn:
		return c.Warn
	case StateValue:
		return c.Accent
	}
	return c.Muted
}

// RGB is an opaque colour from its hexadecimal value.
func RGB(c uint32) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 0xff}
}

// Mix is a over b by the fraction f of a.
func Mix(a, b color.NRGBA, f float64) color.NRGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x)*f + float64(y)*(1-f) + 0.5) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: 0xff}
}

// Theme is what every component draws with: the shaper and the faces, and the
// colours of the theme in use.
type Theme struct {
	Shaper *text.Shaper
	C      Colours
	stacks map[font.Typeface]stack
	// TextSize is the body's, in sp.
	TextSize float32
	// mat is Gio's material theme, for the parts of Gio drawn through it: an
	// editor's selection, a list's scrollbar.
	mat *material.Theme
	// window is the window's size, pressAt where the pointer last pressed
	// in it and pointerAt where it last was, all from Root: what an overlay
	// needs to open where there is room.
	window image.Point
	// dialogs are those drawn in this frame.
	dialogs   []*Dialog
	pressAt   image.Point
	pointerAt image.Point
	root      int
	used      *use
}

// Root is the window's first layout, under everything else: it gives the
// theme the window's size, and registers a handler over the whole window,
// which every press reaches — Gio delivers a press to the handlers of the
// areas enclosing the one it hit — so that a select knows where it is.
// What it returns is popped once the window is laid out.
func (th *Theme) Root(gtx C) clip.Stack {
	th.dialogs = th.dialogs[:0]
	th.window = gtx.Constraints.Max
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &th.root, Kinds: pointer.Press | pointer.Move | pointer.Enter | pointer.Drag})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			th.pointerAt = e.Position.Round()
			th.Use(gtx.Now)
			if e.Kind == pointer.Press {
				th.pressAt = th.pointerAt
			}
		}
	}
	st := clip.Rect{Max: th.window}.Push(gtx.Ops)
	event.Op(gtx.Ops, &th.root)
	return st
}

// Dialogs are those drawn since the frame began, the one on top last.
func (th *Theme) Dialogs() []*Dialog { return th.dialogs }

// NewTheme is the theme in its dark colours; SetDark switches them.
func NewTheme() *Theme {
	faces, err := Fonts()
	if err != nil {
		// Built into the executable: this is a broken build, not a machine.
		panic("kit: " + err.Error())
	}
	return newTheme(text.NewShaper(text.WithCollection(faces)), newStacks(faces))
}

// Twin is a theme for a second window, whose text is shaped by the first one's shaper:
// the two are never laid out at once, and the shapes kept are the same.
func (th *Theme) Twin() *Theme {
	twin := newTheme(th.Shaper, th.stacks)
	twin.used = th.used
	return twin
}

func newTheme(shaper *text.Shaper, s map[font.Typeface]stack) *Theme {
	th := &Theme{Shaper: shaper, stacks: s, TextSize: 14, used: &use{}}
	th.mat = material.NewTheme()
	th.mat.Shaper = th.Shaper
	th.mat.Face = Typeface
	th.SetDark(true)
	return th
}

// SetDark takes the dark theme's colours or the light one's.
func (th *Theme) SetDark(dark bool) {
	if dark {
		th.C = coloursOf(darkTokens, true)
	} else {
		th.C = coloursOf(lightTokens, false)
	}
	th.mat.Palette = material.Palette{Bg: th.C.Bg, Fg: th.C.Text, ContrastBg: th.C.Fill, ContrastFg: th.C.OnFill}
	th.mat.TextSize = 14
}

// Material is Gio's material theme in the kit's colours and faces, for what
// is drawn through Gio's own styles.
func (th *Theme) Material() *material.Theme { return th.mat }
