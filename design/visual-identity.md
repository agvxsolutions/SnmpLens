# The look: Lagune

What it is for: a visual identity for SnmpLens, chosen as the interface moves to Gio (`design/native-ui.md`), and worn
by both windows from now on so that moving a page from one to the other changes nothing anybody sees. The interface
used to be what its frameworks drew by default — Nunito, VS Code's blue on neutral greys — and read as generic. The
point is not decoration: it is a professional tool for SNMP, and it should be recognisable, calm and plain.

Chosen on 2026-12-15 among four directions drawn on the same screen (an Operations walk of `ifTable`): Cobalt (the
logo's blue on blue-slate), Signal (graphite and orange, an instrument's look), Atlas (ink on paper, teal), and
Lagune, which the user picked: Cobalt's structure and type with Atlas's tints.

## What does not change

Where everything is. The header keeps the target on the left, the trap listener, the simulator and the SNMP version
in the middle and the settings on the right; the eight tabs keep their order and their Ctrl+1 to Ctrl+8; the MIB tree
stays on the left with its filter, and the operations keep their sub-tabs. Somebody who knows SnmpLens finds every
button where it was.

## The palette

This branch wears a soft palette of its own in place of Lagune's petrol: blue-slate greys in the dark theme, cream in
the light one, and one muted blue for what is filled, chosen or a link, so that green, amber and red are left to say a
state. Controls are 28 dp tall and a table's row about 24 (`internal/native/kit/density.go`). The tokens are
`frontend/src/style.css`'s; the values, per theme:

| Token | Dark | Light |
| --- | --- | --- |
| `--bg-color` | `#1b1e24` | `#f5f3ee` |
| `--bg-light-color` | `#23272f` | `#fbfaf7` |
| `--bg-lighter-color` | `#2d323c` | `#ebe8e1` |
| `--border-color` | `#3a404c` | `#ddd9d0` |
| `--text-color` | `#d8dce3` | `#2e3440` |
| `--text-muted` | `#9aa2b0` | `#5b6270` |
| `--accent-color` | `#7faad6` | `#396ba1` |
| `--accent-fill` | `#7faad6` | `#396ba1` |
| `--success-color` | `#8dbb8f` | `#3a7448` |
| `--error-color` | `#e08a84` | `#b0443f` |
| `--warning-color` | `#d9b36c` | `#8c6012` |

Two pairs are new, and both exist because the dark theme's colours are light. `--accent-color` is what a link, a
border or an underline is drawn in, light enough to read on the dark background; a filled control is
`--accent-fill`, which carries `--text-on-accent`: dark in the dark theme, white in the light one. And what is written on a filled success, error
or warning colour is `--text-on-status`: dark in the dark theme, white in the light one. White on the dark theme's
green is 2:1. `frontend/tests/contrast.test.mjs` holds both: what each fill may carry, and every pair the theme
declares at 4.5:1 or more in both themes.

**The MIB tree's icons are coloured** (`kit/hue.go`, the native window's alone), since its kinds are told apart at a
glance: a module violet, a folder yellow, a table and its row blue, an index column red, an object a SET writes green,
a notification orange, and what is only read grey. The shape says each too.

## The type

Inter for the interface and Geist Mono for every OID, value and identifier (`--font-mono`), both variable fonts
embedded in Latin and Latin Extended, under the OFL beside the files: the application runs offline and draws the same
on the three systems. There used to be four monospace stacks (`Courier New` among them); there is one token.

Chinese is drawn by the system's fonts in the webview. The native window carries the characters its interface is
written in, Noto Sans SC cut to some 900 of them (474 KB, where its three weights whole are 25 MB): left to the
system's, they were drawn with holes on macOS (#345), in two faces a word on Windows, and not at all in the browser,
which has none. What else is written in Chinese, or in any script past Latin, is a device's or a person's, and the
system's fonts draw it.

The native window's sizes are 14 for the text, 13 for the monospace, 12 for labels, notes and headers and 18 for titles,
kept in one place: a page asks for a size and the kit answers with its step (`internal/native/kit/scale.go`). Only the
drawings, the network map and the dependency diagram, draw at the size they ask for (`Drawn`).

Gio blends in linear light, which thins dark text on a light ground, so the window covers a dark ink's edges twice
(`InkAgain`, `kit/text.go`): the light theme then reads at the weight a browser gives it.

## What comes with the native window

Drawn in Gio, the window does what a webview could not, and these are part of the identity rather than extras:

- **The header is the title bar.** GNOME gives Gio no decorations, so the window draws its own: the header's buttons
  move into it, where they were, and the window gains a row.
- **States are square marks**, like the LEDs on a switch's front panel, beside a word: up, down, dormant, running,
  stopped. Never colour alone.
- **An OID is typeset**: the prefix the tree already names dimmed, the object in the text colour, the instance in the
  accent, figures tabular.
- **A status bar** under everything: the target being asked, its version, the last response time, the MIBs loaded,
  the trap listener.

## Narrow windows

The layout follows the window's width, in dp, in whatever theme:

- 1200 and more: everything, as today.
- 900 to 1200: the MIB tree folds to a rail, as the panel already folds by hand.
- Under 900: the tree is a drawer behind a button, the title bar's buttons keep their icon and their mark, the last
  tabs go into "More", and a wide table scrolls.

In Gio these are layout code, tested with the headless renderer.

## Order

- [x] **The webview wears it** (2026-12-15): the palette in both themes, Inter and JetBrains Mono, `--accent-fill`,
  `--text-on-status`, `--font-mono`, and the contrast test.
- [x] **The native window wears it** (2026-12-15): the same tokens in `internal/native/kit/theme.go`, held to
  `style.css` by `theme_test.go`; Inter and JetBrains Mono embedded as TrueType, which Gio reads; the theme the
  settings name, else the desktop's (the portal, on Linux; dark elsewhere until Windows' and macOS' preference is
  read); the header as the title bar, the square marks, a reading's MIB name typeset and the status bar. What it
  does not have yet: the narrow layouts below, and tabular figures (Gio's text API offers no OpenType feature).
- [ ] **The site's captures and the demo** taken again (`tools/screenshots.mjs`, `tools/record.mjs`,
  `tools/demo.mjs`), with the release that ships it.
- [ ] **The logo** in petrol blue, if the cobalt beside it looks wrong.
