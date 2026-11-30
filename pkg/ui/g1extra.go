package ui

import (
	"sort"

	"github.com/LaPingvino/goloco/pkg/assets"
	"github.com/LaPingvino/goloco/pkg/i18n"
)

// goloco's own letters for the Loco sprite fonts (LOOP.md LANGUAGES (a)): a
// deliberate deviation. Upstream draws a letter the fonts lack without its
// accent (Conversion.cpp kUnicodeTemporaryStrip: ş → s, ı → i, ə → e) or as
// "?" (Ə). Joop 2026-11-30, after trying the languages: the Azerbaijani ə
// "doesn't fit" — so the letters the language packs use are composed at run
// time from the game's own glyphs in each of the four fonts:
//
//   - a base letter and a mark: the acute, ring, dot and cedilla are cut
//     from the font's own é, å, i and ç (the accented glyph minus its base);
//     the caron, breve and the Czech/Slovak hook (ď ť ľ) are goloco's,
//     drawn to sit where the font's own marks sit;
//   - a capital (or a tall letter: ĺ) loses rows where its strokes repeat
//     until the mark fits in the line, as the fonts' own É and Í do; the
//     small font moves the letter down instead, as its É does;
//   - ə is the font's e turned 180°, Ə that turned e stretched to the
//     capitals' height; ı is the i without its dot.
//
// Nothing of the game's data is copied into goloco: every glyph is built from
// g1.DAT when it loads. The outline and inset planes (textRemap1/2) follow
// the rule the medium and small glyphs are drawn by (checked against every
// glyph: TestExtraGlyphOutlineRule): a pixel beside the body is 0x02 when
// the body is right of or below it, else 0x03 when the body is left of or
// above it. The large font has no outline.

// extraGlyph is one composed letter in the four fonts.
type extraGlyph struct {
	elems  [4]assets.G1Element
	widths [4]int8
	ok     [4]bool
}

// bm is a glyph's body as pixels in text space: x from the pen, y from the
// line's top (the element's offsets applied).
type bm map[[2]int]bool

func (b bm) bounds() (l, t, r, bt int) {
	first := true
	for p := range b {
		if first {
			l, t, r, bt = p[0], p[1], p[0], p[1]
			first = false
			continue
		}
		l, r = min(l, p[0]), max(r, p[0])
		t, bt = min(t, p[1]), max(bt, p[1])
	}
	return
}

func (b bm) shift(dx, dy int) bm {
	o := bm{}
	for p := range b {
		o[[2]int{p[0] + dx, p[1] + dy}] = true
	}
	return o
}

func (b bm) union(c bm) bm {
	o := bm{}
	for p := range b {
		o[p] = true
	}
	for p := range c {
		o[p] = true
	}
	return o
}

// rows are b's rows from top to bottom as column sets, with b's top.
func (b bm) rows() (top int, rows [][]int) {
	_, t, _, bt := b.bounds()
	rows = make([][]int, bt-t+1)
	for p := range b {
		rows[p[1]-t] = append(rows[p[1]-t], p[0])
	}
	for _, r := range rows {
		sort.Ints(r)
	}
	return t, rows
}

func fromRows(top int, rows [][]int) bm {
	o := bm{}
	for i, r := range rows {
		for _, x := range r {
			o[[2]int{x, top + i}] = true
		}
	}
	return o
}

func sameRow(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// rowDiff is how many pixels two rows differ in.
func rowDiff(a, b []int) int {
	in := map[int]bool{}
	for _, x := range a {
		in[x] = true
	}
	d := 0
	for _, x := range b {
		if in[x] {
			delete(in, x)
		} else {
			d++
		}
	}
	return d + len(in)
}

// squash takes k rows out of b, its bottom row staying put: each time the
// inner row most like a neighbour (a repeated stroke first), nearest the
// middle on a tie.
func squash(b bm, k int) bm {
	top, rows := b.rows()
	bottom := top + len(rows) - 1
	for ; k > 0 && len(rows) > 2; k-- {
		best, bestD, bestM := -1, 0, 0
		for i := 1; i < len(rows)-1; i++ {
			d, m := min(rowDiff(rows[i], rows[i-1]), rowDiff(rows[i], rows[i+1])), abs2(2*i-(len(rows)-1))
			if best < 0 || d < bestD || d == bestD && m < bestM {
				best, bestD, bestM = i, d, m
			}
		}
		rows = append(rows[:best], rows[best+1:]...)
	}
	return fromRows(bottom-len(rows)+1, rows)
}

// stretch adds rows to b until it is h rows tall, its top staying put: each
// time an inner row not yet doubled with the fewest pixels (a stem, not a
// bar), nearest the middle on a tie.
func stretch(b bm, h int) bm {
	top, rows := b.rows()
	doubled := map[int]bool{}
	for len(rows) < h {
		best := -1
		for pass := 0; pass < 2 && best < 0; pass++ {
			bestN, bestM := 0, 0
			for i := 1; i < len(rows)-1; i++ {
				if doubled[i] && pass == 0 {
					continue
				}
				n, m := len(rows[i]), abs2(2*i-(len(rows)-1))
				if best < 0 || n < bestN || n == bestN && m < bestM {
					best, bestN, bestM = i, n, m
				}
			}
		}
		if best < 0 {
			break
		}
		row := append([]int(nil), rows[best]...)
		rows = append(rows[:best+1], append([][]int{row}, rows[best+1:]...)...)
		nd := map[int]bool{best: true, best + 1: true}
		for i := range doubled {
			if i > best {
				nd[i+1] = true
			} else {
				nd[i] = true
			}
		}
		doubled = nd
	}
	return fromRows(top, rows)
}

// turn is b turned 180° within its own box.
func turn(b bm) bm {
	l, t, r, bt := b.bounds()
	o := bm{}
	for p := range b {
		o[[2]int{l + r - p[0], t + bt - p[1]}] = true
	}
	return o
}

func abs2(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// body is a glyph's body (textRemap0, 0x01; any pixel in the large font).
func (f *g1Font) body(font, chr int) (bm, bool) {
	idx := g1FontBase + font*224 + (chr - 32)
	if idx >= len(f.g1.Elements) || f.widths[font][chr-32] <= 0 {
		return nil, false
	}
	e := &f.g1.Elements[idx]
	w, h := int(e.Width), int(e.Height)
	if w <= 0 || h <= 0 {
		return nil, false
	}
	d := e.Data
	if e.Flags&assets.G1FlagIsRLECompressed != 0 {
		var err error
		if d, err = assets.DecodeRLE(e.Data, w, h); err != nil {
			return nil, false
		}
	}
	if len(d) < w*h {
		return nil, false
	}
	b := bm{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if p := d[y*w+x]; p == 0x01 || font == G1FontLarge && p != 0 {
				b[[2]int{x + int(e.XOffset), y + int(e.YOffset)}] = true
			}
		}
	}
	return b, len(b) > 0
}

// minTop is the first row a glyph's body may take: row 0 of the line is the
// outline's in the medium fonts; the large font has no outline, and the small
// font's two-row marks (its lowercase stands two rows down) take row 0 too.
func minTop(font int) int {
	if font == G1FontMediumNormal || font == G1FontMediumBold {
		return 1
	}
	return 0
}

// mark is an accent: its pixels relative to the base's box (x from twice the
// box's centre, halved at placement; y from the base's top or bottom).
type mark struct {
	px    bm // x: 2·x − (l+r) of the base; y: from the base's top (above) or bottom (below)
	below bool
}

// cutMark is the accent of src over (or under) base: src's body outside
// base's rows.
func (f *g1Font) cutMark(font, src, base int, below bool) (mark, bool) {
	s, ok1 := f.body(font, src)
	b, ok2 := f.body(font, base)
	if !ok1 || !ok2 {
		return mark{}, false
	}
	l, t, r, bt := b.bounds()
	m := mark{px: bm{}, below: below}
	for p := range s {
		switch {
		case !below && p[1] < t:
			m.px[[2]int{2*p[0] - (l + r), p[1] - t}] = true
		case below && p[1] > bt:
			m.px[[2]int{2*p[0] - (l + r), p[1] - bt}] = true
		}
	}
	return m, len(m.px) > 0
}

// drawnMark is one of goloco's marks from rows of '#', centred, its bottom
// row gap+1 rows above the base's top.
func drawnMark(gap int, rows ...string) mark {
	m := mark{px: bm{}}
	w := len(rows[0])
	for i, row := range rows {
		for x, c := range row {
			if c == '#' {
				m.px[[2]int{2*x - (w - 1), i - len(rows) - gap}] = true
			}
		}
	}
	return m
}

// place puts m on base, the base squashed (or, in the small font, moved
// down) where the mark would rise past the line's top.
func place(font int, base bm, m mark) bm {
	l, t, r, bt := base.bounds()
	if !m.below {
		_, mt, _, _ := m.px.bounds()
		if k := minTop(font) - (t + mt); k > 0 {
			if font == G1FontSmall {
				base = base.shift(0, k)
			} else {
				base = squash(base, k)
			}
			l, t, r, bt = base.bounds()
		}
	}
	out := bm{}
	for p := range base {
		out[p] = true
	}
	for p := range m.px {
		x := (p[0] + l + r)
		x = (x + 1) >> 1 // halve, rounding to the right as the fonts' acutes lean
		if m.below {
			out[[2]int{x, bt + p[1]}] = true
		} else {
			out[[2]int{x, t + p[1]}] = true
		}
	}
	return out
}

// element is a body as a raw glyph element with its outline planes, and
// the advance initialiseCharacterWidths would give it (width − 1, large + 1).
func element(font int, b bm) (assets.G1Element, int8) {
	l, t, r, bt := b.bounds()
	outlined := font != G1FontLarge
	if outlined {
		l, t, r, bt = l-1, t-1, r+1, bt+1
	}
	w, h := r-l+1, bt-t+1
	d := make([]byte, w*h)
	on := func(x, y int) bool { return b[[2]int{x, y}] }
	for y := t; y <= bt; y++ {
		for x := l; x <= r; x++ {
			var p byte
			switch {
			case on(x, y):
				p = 0x01
			case !outlined:
			case on(x+1, y) || on(x, y+1):
				p = 0x02
			case on(x-1, y) || on(x, y-1):
				p = 0x03
			}
			d[(y-t)*w+(x-l)] = p
		}
	}
	e := assets.G1Element{Width: int16(w), Height: int16(h), XOffset: int16(l), YOffset: int16(t), Data: d}
	adv := r + 1 - 1 // the pen's advance: the glyph's right edge, less the fonts' 1
	if !outlined {
		adv = r + 1 + 1
	}
	return e, int8(adv)
}

// extraSpec is how one letter is made: a base and a mark kind.
type extraSpec struct {
	base rune
	how  string // acute caron breve ring dot cedilla hook | turn turnCap dotless dash pair
}

// extraSpecs are the letters the language packs use that the fonts lack
// (LOOP.md LANGUAGES (a): az-AZ, cs-CZ, sk-SK, tr-TR), with their case pairs.
var extraSpecs = map[rune]extraSpec{
	'ə': {'e', "turn"}, 'Ə': {'e', "turnCap"},
	'ı': {'i', "dotless"}, 'İ': {'I', "dot"},
	'ğ': {'g', "breve"}, 'Ğ': {'G', "breve"},
	'ş': {'s', "cedilla"}, 'Ş': {'S', "cedilla"},
	'ý': {'y', "acute"}, 'Ý': {'Y', "acute"},
	'ĺ': {'l', "acute"}, 'Ĺ': {'L', "acute"},
	'ŕ': {'r', "acute"}, 'Ŕ': {'R', "acute"},
	'č': {'c', "caron"}, 'Č': {'C', "caron"},
	'ě': {'e', "caron"}, 'Ě': {'E', "caron"},
	'ň': {'n', "caron"}, 'Ň': {'N', "caron"},
	'ř': {'r', "caron"}, 'Ř': {'R', "caron"},
	'š': {'s', "caron"}, 'Š': {'S', "caron"},
	'ž': {'z', "caron"}, 'Ž': {'Z', "caron"},
	'Ď': {'D', "caron"}, 'Ť': {'T', "caron"},
	'ď': {'d', "hook"}, 'ť': {'t', "hook"}, 'ľ': {'l', "hook"}, 'Ľ': {'L', "hook"},
	'ů': {'u', "ring"}, 'Ů': {'U', "ring"},
	// Punctuation the packs use that has no Loco glyph either (it would be a
	// 16 px Unifont glyph in a 10 px line): sv-SE's en dash, cs-CZ's „.
	'–': {'-', "dash"}, '„': {',', "pair"},
}

func init() {
	for r := range extraSpecs {
		i18n.RegisterOwnGlyph(r)
	}
}

// buildExtraGlyphs composes every extra letter in every font.
func (f *g1Font) buildExtraGlyphs() {
	f.extra = map[rune]*extraGlyph{}
	for r, s := range extraSpecs {
		g := &extraGlyph{}
		for font := 0; font < 4; font++ {
			b, ok := f.compose(font, s)
			base, ok2 := f.body(font, int(s.base))
			if !ok || !ok2 {
				continue
			}
			g.elems[font], _ = element(font, b)
			// the base's advance, more where the letter reaches further right
			_, _, br, _ := base.bounds()
			_, _, nr, _ := b.bounds()
			g.widths[font] = f.widths[font][s.base-32] + int8(max(0, nr-br))
			g.ok[font] = true
		}
		f.extra[r] = g
	}
	f.buildJamoGlyphs()
	f.buildCyrillic()
}

// compose builds one letter's body in a font.
func (f *g1Font) compose(font int, s extraSpec) (bm, bool) {
	base, ok := f.body(font, int(s.base))
	if !ok {
		return nil, false
	}
	switch s.how {
	case "turn":
		return turn(base), true
	case "turnCap":
		e, ok := f.body(font, 'E')
		if !ok {
			return nil, false
		}
		_, et, _, eb := e.bounds()
		turned := turn(base)
		_, t, _, _ := turned.bounds()
		return stretch(turned.shift(0, et-t), eb-et+1), true
	case "dotless":
		_, stem, ok := splitDot(base)
		return stem, ok
	case "hook":
		return f.hook(font, base)
	case "dash": // the hyphen, two pixels longer
		o := bm{}
		for p := range base {
			for dx := 0; dx < 3; dx++ {
				o[[2]int{p[0] + dx, p[1]}] = true
			}
		}
		return o, true
	case "pair": // two commas, a pixel of air between
		l, _, r, _ := base.bounds()
		return base.union(base.shift(r-l+2, 0)), true
	}
	m, ok := f.markFor(font, s.how)
	if !ok {
		return nil, false
	}
	return place(font, base, m), true
}

// splitDot parts an i into its dot (the rows above its first empty row) and
// its stem.
func splitDot(i bm) (dot, stem bm, ok bool) {
	top, rows := i.rows()
	for k, r := range rows {
		if len(r) == 0 && k > 0 {
			return fromRows(top, rows[:k]), fromRows(top+k+1, rows[k+1:]), k+1 < len(rows)
		}
	}
	return nil, nil, false
}

// markFor is a font's mark of a kind.
func (f *g1Font) markFor(font int, how string) (mark, bool) {
	switch how {
	case "acute":
		return f.cutMark(font, 0xE9, 'e', false) // é
	case "ring":
		// å's ring rests on the a's top bar; over an open letter (ů) it
		// would close it into an o, so it keeps a row of air.
		m, ok := f.cutMark(font, 0xE5, 'a', false)
		if ok && font != G1FontLarge {
			m.px = m.px.shift(0, -1)
		}
		return m, ok
	case "cedilla":
		return f.cutMark(font, 0xE7, 'c', true) // ç
	case "dot":
		i, ok := f.body(font, 'i')
		if !ok {
			return mark{}, false
		}
		dot, stem, ok := splitDot(i)
		if !ok {
			return mark{}, false
		}
		l, t, r, _ := stem.bounds()
		m := mark{px: bm{}}
		for p := range dot {
			m.px[[2]int{2*p[0] - (l + r), p[1] - t}] = true
		}
		return m, true
	case "caron", "breve":
		gap := f.acuteGap(font)
		large := font == G1FontLarge
		switch {
		case how == "caron" && large:
			return drawnMark(gap, "##...##", ".##.##.", "..###.."), true
		case how == "caron":
			return drawnMark(gap, "#.#", ".#."), true
		case large:
			return drawnMark(gap, "##....##", ".##..##.", "..####.."), true
		default:
			return drawnMark(gap, "#..#", ".##."), true
		}
	}
	return mark{}, false
}

// acuteGap is the empty rows between the font's acute and its e: where
// goloco's own marks sit.
func (f *g1Font) acuteGap(font int) int {
	m, ok := f.cutMark(font, 0xE9, 'e', false)
	if !ok {
		return 0
	}
	_, _, _, b := m.px.bounds()
	return -b - 1
}

// hook is the caron of ď ť ľ Ľ: the top of the font's apostrophe, one pixel
// right of the letter's top, beside its ascender.
func (f *g1Font) hook(font int, base bm) (bm, bool) {
	ap, ok := f.body(font, '\'')
	if !ok {
		return nil, false
	}
	al, at, _, ab := ap.bounds()
	keep := (ab - at + 2) / 2 // its upper half (rounded up): a hook, not a quote
	_, t, _, _ := base.bounds()
	right := -1 << 30
	for p := range base {
		if p[1] < t+keep+1 && p[0] > right {
			right = p[0]
		}
	}
	out := bm{}
	for p := range base {
		out[p] = true
	}
	for p := range ap {
		if p[1] < at+keep {
			out[[2]int{p[0] - al + right + 2, p[1] - at + t}] = true
		}
	}
	return out, true
}

// extraFor is r's composed glyph in a font, nil without one.
func (f *g1Font) extraFor(font int, r rune) *extraGlyph {
	if f.extra == nil {
		return nil
	}
	if g := f.extra[r]; g != nil && g.ok[font] {
		return g
	}
	return nil
}

// extraKey is a composed glyph's key in the glyph caches (below the g1
// indices, which are ≥ 0, and the fallback's −rune keys' range).
func extraKey(r rune, font int) int { return -(1<<24 + int(r)*4 + font) }
