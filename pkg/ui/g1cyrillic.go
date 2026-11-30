package ui

import (
	"github.com/LaPingvino/goloco/pkg/i18n"
)

// Cyrillic in the Loco fonts (LOOP.md LANGUAGES (d)) — a deliberate
// deviation, as g1extra.go's letters. Joop 2026-11-30: "Russian letters are
// way too big … that font needs to be drawn smaller": the 16 px Unifont
// fallback is for CJK; an alphabet gets letters at the fonts' own sizes. Only
// ru-RU uses a non-Latin alphabet (no pack uses Greek or another script), so
// this is the Russian alphabet, both cases, built at load from the font's own
// glyphs in each of the four fonts, nothing of the game's data copied:
//
//   - the letters Latin shares: А В Е К М Н О Р С Т Х, а е о р с у х, Ё ё (Ë ë);
//   - turned or mirrored Latin: Я (R mirrored), И (N mirrored), Г (L flipped),
//     Л (V turned: Λ, the form many typefaces give Л), Ч (h turned), Э (C
//     mirrored, a bar added), Ш (m turned, stretched to the capitals);
//   - combined: Б (b and a top bar), Ж (K and K mirrored, one stem), Ф (o
//     and a stem), Ю (I, a bar and O), П (H's stems, the bar on top), Ц Щ (a
//     tail on turned П and Ш), Д (Λ on a base with feet), Ъ Ы (b with a bar,
//     with I), Й (И and the breve), З (3), У (y raised onto the baseline);
//   - the lowercase that are small capitals (в к л м н п т и й я ж з д ч ш
//     щ ц ъ ы ь э ю г) are their capitals squashed to the x-height as the
//     fonts' É is (squash), б is 6.
//
// Strokes added follow each font: stems 1 px (bold 2, large 3), bars 1 row
// (bold 2). Outline/inset planes by the fonts' rule (element).

// cyrSame are the letters drawn as a Latin glyph (a Loco code).
var cyrSame = map[rune]rune{
	'А': 'A', 'В': 'B', 'Е': 'E', 'К': 'K', 'М': 'M', 'Н': 'H', 'О': 'O', 'Р': 'P', 'С': 'C', 'Т': 'T', 'Х': 'X',
	'а': 'a', 'е': 'e', 'о': 'o', 'р': 'p', 'с': 'c', 'у': 'y', 'х': 'x', 'Ё': 'Ë', 'ё': 'ë', 'З': '3', 'б': '6', 'Ь': 'b',
}

// cyrLower are the lowercase letters drawn as their capital squashed to the
// x-height.
var cyrLower = map[rune]rune{
	'в': 'В', 'к': 'К', 'л': 'Л', 'м': 'М', 'н': 'Н', 'п': 'П', 'т': 'Т', 'и': 'И', 'я': 'Я', 'ж': 'Ж',
	'з': 'З', 'д': 'Д', 'ч': 'Ч', 'ш': 'Ш', 'щ': 'Щ', 'ц': 'Ц', 'ъ': 'Ъ', 'ы': 'Ы', 'ь': 'Ь', 'э': 'Э', 'ю': 'Ю', 'г': 'Г',
}

// cyrComposed are the letters composed (cyrCompose), the capitals the
// lowercase ones squash, and ф and й.
var cyrComposed = []rune("ЯИГЛЧЭШБЖФЮПЦЩДЪЫЙУфй")

func init() {
	for r := range cyrSame {
		i18n.RegisterOwnGlyph(r)
	}
	for r := range cyrLower {
		i18n.RegisterOwnGlyph(r)
	}
	for _, r := range cyrComposed {
		i18n.RegisterOwnGlyph(r)
	}
}

// strokes are a font's stem width and bar height (its 'H').
func strokes(font int) (stem, bar int) {
	switch font {
	case G1FontMediumBold:
		return 2, 2
	case G1FontLarge:
		return 3, 1
	}
	return 1, 1
}

// mirror is b mirrored left–right within its box; flipV top–bottom.
func mirror(b bm) bm {
	l, _, r, _ := b.bounds()
	o := bm{}
	for p := range b {
		o[[2]int{l + r - p[0], p[1]}] = true
	}
	return o
}

func flipV(b bm) bm {
	_, t, _, bt := b.bounds()
	o := bm{}
	for p := range b {
		o[[2]int{p[0], t + bt - p[1]}] = true
	}
	return o
}

// rect is a filled rectangle of pixels.
func rect(x0, y0, w, h int) bm {
	o := bm{}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			o[[2]int{x, y}] = true
		}
	}
	return o
}

// stemsOf is H's stem columns (the row between the top and the bar) and its
// bar rows (rows with pixels outside the stems, top and bottom rows aside).
func stemsOf(h bm) (cols map[int]bool, bars map[int]bool) {
	top, rows := h.rows()
	cols, bars = map[int]bool{}, map[int]bool{}
	probe := rows[len(rows)/4]
	if len(rows) > 6 {
		probe = rows[2]
	}
	for _, x := range probe {
		cols[x] = true
	}
	for i := 1; i < len(rows)-1; i++ {
		for _, x := range rows[i] {
			if !cols[x] {
				bars[top+i] = true
			}
		}
	}
	return
}

// cyrCompose builds one composed letter (a capital, ф or й) in a font.
func (f *g1Font) cyrCompose(font int, r rune, got map[rune]bm) (bm, bool) {
	body := func(c rune) bm {
		b, _ := f.body(font, i18n.LocoChar(c))
		return b
	}
	stem, bar := strokes(font)
	topBar := bar // Б and Ъ's top bar: the large font's hairline is too thin to read there
	if font == G1FontLarge {
		topBar = 2
	}
	H := body('H')
	_, capTop, _, base := H.bounds()
	x, _ := f.body(font, 'x')
	_, xTop, _, _ := x.bounds()
	tail := func(b bm) bm { // a descender at the right stem's foot
		_, _, r, bt := b.bounds()
		return b.union(rect(r-stem+1, bt+1, stem, max(1, (base-capTop)/7)))
	}
	switch r {
	case 'Я':
		return mirror(body('R')), true
	case 'И':
		return mirror(body('N')), true
	case 'Г':
		return flipV(body('L')), true
	case 'Л':
		return turn(body('V')), true
	case 'Ч':
		return turn(body('h')), true
	case 'Э':
		c := mirror(body('C'))
		l, t, rr, bt := c.bounds()
		return c.union(rect((l+rr)/2, (t+bt)/2-(bar-1)/2, rr-stem-(l+rr)/2+1, bar)), true
	case 'Ш':
		m := turn(body('m'))
		s := stretch(m, base-capTop+1)
		_, _, _, bt := s.bounds()
		return s.shift(0, base-bt), true
	case 'Б':
		b := body('b')
		l, t, _, _ := b.bounds()
		_, _, br, _ := b.bounds()
		return b.union(rect(l, t, br-l+1, topBar)), true
	case 'Ж':
		k := body('K')
		mk := mirror(k)
		l, _, _, _ := k.bounds()
		_, _, mr, _ := mk.bounds()
		return mk.union(k.shift(mr-stem+1-l, 0)), true
	case 'Ф', 'ф':
		o := body('o')
		l, _, rr, bt := o.bounds()
		if (rr-l+1)%2 != stem%2 { // a centre column for the stem
			mid := (l + rr) / 2
			wide := bm{}
			for p := range o {
				if p[0] > mid {
					wide[[2]int{p[0] + 1, p[1]}] = true
				} else {
					wide[p] = true
					if p[0] == mid {
						wide[[2]int{p[0] + 1, p[1]}] = true
					}
				}
			}
			o = wide
			l, _, rr, bt = o.bounds()
		}
		cx := (l+rr)/2 - (stem-1)/2
		if r == 'Ф' {
			o = o.shift(0, -(base-bt)-(xTop-capTop)/2)
			return o.union(rect(cx, capTop, stem, base-capTop+1)), true
		}
		g := body('g')
		_, _, _, gb := g.bounds()
		return o.union(rect(cx, capTop, stem, gb-capTop+1)), true
	case 'Ю':
		i := body('I')
		_, _, ir, _ := i.bounds()
		o := body('O')
		ol, _, _, _ := o.bounds()
		gap := 1
		if font == G1FontLarge {
			gap = 2
		}
		mid := (capTop+base)/2 - (bar-1)/2
		return i.union(rect(ir+1, mid, gap, bar)).union(o.shift(ir+1+gap-ol, 0)), true
	case 'П':
		cols, bars := stemsOf(H)
		p := bm{}
		for q := range H {
			if !bars[q[1]] || cols[q[0]] {
				p[q] = true
			}
		}
		minC, maxC := 1<<30, -1<<30
		for c := range cols {
			minC, maxC = min(minC, c), max(maxC, c)
		}
		return p.union(rect(minC, capTop, maxC-minC+1, bar)), true
	case 'Ц':
		pp, _ := f.cyrCompose(font, 'П', got)
		return tail(turn(pp)), true
	case 'Щ':
		sh, _ := f.cyrCompose(font, 'Ш', got)
		return tail(sh), true
	case 'Д':
		lam := turn(body('V'))
		l, _, rr, bt := lam.bounds()
		foot := max(1, (base-capTop)/7)
		d := lam.union(rect(l-stem, bt-bar+1, rr-l+1+2*stem, bar))
		return d.union(rect(l-stem, bt+1, stem, foot)).union(rect(rr+1, bt+1, stem, foot)), true
	case 'Ъ':
		b := body('b')
		l, t, _, _ := b.bounds()
		w := 2 * stem
		return b.shift(w, 0).union(rect(l, t, w, topBar)), true
	case 'Ы':
		b := body('b')
		_, _, br, _ := b.bounds()
		i := body('I')
		il, _, _, _ := i.bounds()
		return b.union(i.shift(br+2-il, 0)), true
	case 'Й', 'й':
		base := got['И']
		if r == 'й' {
			base = got['и']
		}
		m, ok := f.markFor(font, "breve")
		if base == nil || !ok {
			return nil, false
		}
		return place(font, base, m), true
	case 'У':
		y := body('y')
		_, _, _, yb := y.bounds()
		return y.shift(0, base-yb), true
	}
	return nil, false
}

// buildCyrillic adds the Russian alphabet to the font's own glyphs.
func (f *g1Font) buildCyrillic() {
	for font := 0; font < 4; font++ {
		_, capTop, _, _ := mustBounds(f, font, 'H')
		_, xTop, _, _ := mustBounds(f, font, 'x')
		got := map[rune]bm{}
		add := func(r rune, b bm, adv int) {
			if len(b) == 0 {
				return
			}
			got[r] = b
			g := f.extra[r]
			if g == nil {
				g = &extraGlyph{}
				f.extra[r] = g
			}
			g.elems[font], _ = element(font, b)
			g.widths[font], g.ok[font] = int8(adv), true
		}
		edgeAdv := func(b bm) int { // the right edge + 1 (large + 2), as 'H'
			_, _, r, _ := b.bounds()
			if font == G1FontLarge {
				return r + 2
			}
			return r + 1
		}
		for r, c := range cyrSame {
			lc := i18n.LocoChar(c)
			if b, ok := f.body(font, lc); ok {
				add(r, b, int(f.widths[font][lc-32]))
			}
		}
		for _, r := range cyrComposed {
			if r == 'й' {
				continue // after и
			}
			if b, ok := f.cyrCompose(font, r, got); ok {
				add(r, b, edgeAdv(b))
			}
		}
		for r, c := range cyrLower {
			if b := got[c]; b != nil {
				// squash keeps the bottom row: the baseline's, or a
				// descender's (д ц щ)
				s := squash(b, xTop-capTop)
				add(r, s, edgeAdv(s))
			}
		}
		if b, ok := f.cyrCompose(font, 'й', got); ok {
			add('й', b, edgeAdv(b))
		}
	}
}

func mustBounds(f *g1Font, font int, c rune) (l, t, r, b int) {
	g, _ := f.body(font, int(c))
	return g.bounds()
}
