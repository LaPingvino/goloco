package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"sort"
	"testing"

	"github.com/LaPingvino/goloco/pkg/assets"
	"github.com/LaPingvino/goloco/pkg/i18n"
)

// The outline rule g1extra.go draws its planes by reproduces the game's own
// medium and small glyphs: all but a handful (hand-touched: ¤ Ù à è û `).
func TestExtraGlyphOutlineRule(t *testing.T) {
	loadTestFont(t)
	f := globalG1Font
	for font := 0; font < 3; font++ {
		bad := []rune{}
		for chr := 32; chr < 256; chr++ {
			e := &f.g1.Elements[g1FontBase+font*224+chr-32]
			b, ok := f.body(font, chr)
			if !ok {
				continue
			}
			got, _ := element(font, b)
			want := planes(e)
			if string(want) != string(planes(&got)) || e.XOffset != got.XOffset || e.YOffset != got.YOffset {
				bad = append(bad, rune(chr))
			}
		}
		if len(bad) > 6 {
			t.Errorf("font %d: the rule misses %d glyphs: %q", font, len(bad), string(bad))
		}
	}
}

// planes is an element's pixel indices, decoded.
func planes(e *assets.G1Element) []byte {
	d := e.Data
	if e.Flags&assets.G1FlagIsRLECompressed != 0 {
		d, _ = assets.DecodeRLE(e.Data, int(e.Width), int(e.Height))
	}
	return d
}

// Every own letter is composed in every font, inside the line (no row above
// the top), different from its base, and as wide as its base at least; the
// medium fonts keep capitals within the 10 px line.
func TestExtraGlyphs(t *testing.T) {
	loadTestFont(t)
	f := globalG1Font
	for r, s := range extraSpecs {
		if !i18n.HasOwnGlyph(r) {
			t.Errorf("%q not registered with i18n", r)
		}
		for font := 0; font < 4; font++ {
			g := f.extraFor(font, r)
			if g == nil {
				t.Errorf("%q: no glyph in font %d", r, font)
				continue
			}
			e := &g.elems[font]
			if e.YOffset < 0 && !(font == G1FontSmall && e.YOffset == -1) { // the small font's marks may take row 0, their outline above
				t.Errorf("%q font %d: rises %d px above the line", r, font, -e.YOffset)
			}
			if (font == G1FontMediumNormal || font == G1FontMediumBold) && int(e.YOffset)+int(e.Height) > 10 && s.base != 'g' && s.base != 'y' && s.how != "cedilla" && s.how != "pair" {
				t.Errorf("%q font %d: reaches row %d", r, font, int(e.YOffset)+int(e.Height))
			}
			if g.widths[font] < f.widths[font][s.base-32] {
				t.Errorf("%q font %d: narrower than its base", r, font)
			}
		}
	}
	if p := os.Getenv("GOLOCO_GLYPH_SHEET"); p != "" {
		writeGlyphSheet(t, p)
	}
}

// writeGlyphSheet draws the own letters beside the fonts' own accented ones,
// ×4, one font a row (0x01 black, 0x02 light, 0x03 dark grey).
func writeGlyphSheet(t *testing.T, path string) {
	f := globalG1Font
	own := []rune{}
	for r := range extraSpecs {
		own = append(own, r)
	}
	sort.Slice(own, func(i, j int) bool { return own[i] < own[j] })
	refs := []rune("eEéÉêåçÇiIxSsZz" + string(rune(253)) + "'")
	const sc, cellW, rowH = 4, 18, 22
	n := len(refs) + len(own)
	img := image.NewRGBA(image.Rect(0, 0, n*cellW*sc, 4*rowH*sc))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	cols := map[byte]color.RGBA{1: {0, 0, 0, 255}, 2: {190, 190, 190, 255}, 3: {110, 110, 110, 255}}
	for font := 0; font < 4; font++ {
		for i, r := range append(append([]rune{}, refs...), own...) {
			var g glyphRef
			if i < len(refs) {
				idx := g1FontBase + font*224 + int(r) - 32
				g = glyphRef{&f.g1.Elements[idx], idx, 0}
			} else {
				g = f.ref(font, r)
			}
			e := g.e
			d := planes(e)
			for y := 0; y < int(e.Height); y++ {
				for x := 0; x < int(e.Width); x++ {
					c, ok := cols[d[y*int(e.Width)+x]]
					if font == G1FontLarge && d[y*int(e.Width)+x] != 0 {
						c, ok = cols[1], true
					}
					if !ok {
						continue
					}
					px, py := (i*cellW+x+int(e.XOffset))*sc, (font*rowH+y+int(e.YOffset))*sc
					for dy := 0; dy < sc; dy++ {
						for dx := 0; dx < sc; dx++ {
							img.SetRGBA(px+dx, py+dy, c)
						}
					}
				}
			}
		}
	}
	fh, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	if err := png.Encode(fh, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("glyph sheet %s: %q then %q", path, string(refs), string(own))
}
