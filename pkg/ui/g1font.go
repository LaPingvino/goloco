package ui

import (
	"image"
	"image/color"
	"os"

	"github.com/LaPingvino/goloco/pkg/gfx8"
	"github.com/LaPingvino/goloco/pkg/i18n"
	"github.com/LaPingvino/goloco/pkg/sim"

	"github.com/LaPingvino/goloco/pkg/assets"
	"github.com/hajimehoshi/ebiten/v2"
)

// Locomotion's own bitmap fonts, straight from g1.DAT.
//
// OpenLoco reference: src/OpenLoco/src/Graphics/Gfx.cpp
// initialiseCharacterWidths / getImageIdForCharacter:
//
//	glyph sprite = 1116 (characters_medium_normal_space) + font offset + chr-32
//	fonts: medium_normal +0, medium_bold +224, small +448, large +672
//	advance = glyph width - 1 (large: +1); chars 123-150 are unused (width 0)
const (
	g1FontBase = 1116

	G1FontMediumNormal = 0
	G1FontMediumBold   = 1
	G1FontSmall        = 2
	G1FontLarge        = 3
)

type g1Font struct {
	g1       *assets.G1File
	glyphs   map[int]*ebiten.Image // white glyph shapes, tinted at draw time
	outlines map[int]*ebiten.Image // the glyphs' textRemap1/2 pixels (outline style)
	insets   map[int]*ebiten.Image // the glyphs' textRemap2 pixels (inset style)
	widths   [4][224]int8
	baseline [4]int               // the first row below a capital's body ('A': yOffset + height - 1)
	extra    map[rune]*extraGlyph // goloco's own letters (g1extra.go)
}

var globalG1Font *g1Font

// InitG1Font enables authentic Locomotion bitmap text using the g1 sprite
// pool. Once called, DrawText/DrawTextBold render glyph sprites instead of
// TTF fallback fonts.
func InitG1Font(g1 *assets.G1File) {
	if g1 == nil || os.Getenv("GOLOCO_FONT") == "ttf" {
		return
	}
	f := &g1Font{g1: g1, glyphs: make(map[int]*ebiten.Image), outlines: make(map[int]*ebiten.Image)}
	fudge := [4]int8{-1, -1, -1, 1}
	for fi := 0; fi < 4; fi++ {
		for i := 0; i < 224; i++ {
			idx := g1FontBase + fi*224 + i
			if idx >= len(g1.Elements) {
				continue
			}
			w := int8(g1.Elements[idx].Width) + fudge[fi]
			chr := i + 32
			// Characters 123-150 are unused in vanilla
			if chr >= 123 && chr <= 150 {
				w = 0
			}
			f.widths[fi][i] = w
		}
		if a := g1FontBase + fi*224 + 'A' - 32; a < len(g1.Elements) {
			f.baseline[fi] = int(g1.Elements[a].YOffset) + int(g1.Elements[a].Height) - 1
		}
	}
	f.buildExtraGlyphs()
	globalG1Font = f
	sim.TextWidth = MeasureTextFont // the map labels' frames measured as they are drawn (LOOP.md LANGUAGES)
}

// glyphRef is the glyph a rune draws with in a font: its element, its key in
// the glyph caches and the pen's advance.
type glyphRef struct {
	e   *assets.G1Element
	key int
	adv int
}

// ref is r's glyph in a font: goloco's own letter (g1extra.go), else the Loco
// glyph of convertUnicodeToLoco(r) (i18n.LocoChar).
func (f *g1Font) ref(font int, r rune) glyphRef {
	if g := f.extraFor(font, r); g != nil {
		return glyphRef{&g.elems[font], extraKey(r, font), int(g.widths[font])}
	}
	chr := i18n.LocoChar(r)
	idx := g1FontBase + font*224 + (chr - 32)
	g := glyphRef{key: idx, adv: int(f.widths[font][chr-32])}
	if f.g1 != nil && idx < len(f.g1.Elements) { // measuring needs only the width (a test's fixed font has no g1)
		g.e = &f.g1.Elements[idx]
	}
	return g
}

// glyph returns the white-shaped glyph image (textRemap0, 0x01), or nil.
// Glyph pixels are palette-REMAP indices (the game recolours them via the
// text palette map), so they are forced to white and tinted at draw time.
// The 0x02/0x03 pixels exist for the inset/outline styles (OpenLoco
// reference: TextRenderer.cpp setTextColours).
func (f *g1Font) glyph(g glyphRef) *ebiten.Image {
	return f.plane(g, f.glyphs, true, func(p byte) bool { return p == 0x01 })
}

// plane is the pixels of g that sel picks as a white shape, cached in cache
// by g's key; nil when it has none (the body plane: only without any pixels).
func (f *g1Font) plane(g glyphRef, cache map[int]*ebiten.Image, body bool, sel func(byte) bool) *ebiten.Image {
	if img, ok := cache[g.key]; ok {
		return img
	}
	e := g.e
	if e == nil {
		return nil
	}
	w, h := int(e.Width), int(e.Height)
	indices := e.Data
	if e.Flags&assets.G1FlagIsRLECompressed != 0 && w > 0 && h > 0 {
		decoded, err := assets.DecodeRLE(e.Data, w, h)
		if err != nil {
			cache[g.key] = nil
			return nil
		}
		indices = decoded
	}
	if w <= 0 || h <= 0 || len(indices) < w*h {
		cache[g.key] = nil
		return nil
	}
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	any := false
	for i, p := range indices[:w*h] {
		if sel(p) {
			m.SetRGBA(i%w, i/w, color.RGBA{255, 255, 255, 255})
			any = true
		}
	}
	var img *ebiten.Image
	if any || body {
		img = ebiten.NewImageFromImage(m)
	}
	cache[g.key] = img
	return img
}

// supports reports whether every rune in str has a vanilla bitmap glyph.
// Chars 123-150 are unused in the game's fonts (includes {|}~), and anything
// outside Latin-1 needs the TTF fallback.
func (f *g1Font) supports(str string) bool {
	for _, r := range str { // after convertUnicodeToLoco (i18n.LocoChar)
		// (Hangul with the phonetic tiny text: the small font has it, phonetic.go)
		if fallbackGlyph(r) != nil || f.extraFor(G1FontMediumNormal, r) != nil || phoneticSmallText && isHangul(r) {
			continue
		}
		if c := i18n.LocoChar(r); c < 32 || c > 255 || (c >= 123 && c <= 150) || (c == '?' && r != '?') {
			return false
		}
	}
	return true
}

// drawString renders str at (x, y top-left) in the given font and colour and
// returns the advance in pixels. dst may be nil to only measure.
func (f *g1Font) drawString(dst *ebiten.Image, str string, font, x, y int, scale float64, clr color.Color) int {
	if dst != nil {
		y = mapTextY(y, str, font) // a stretched window's row (rowstretch.go)
	}
	penX := 0
	dy, base := f.tallShift(str, font)
	for _, r := range phoneticRunes(str, font) {
		if g := fallbackFor(r, font); g != nil {
			if dst != nil {
				gy := float64(y) + float64(base-g.baseline)*scale
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(scale, scale)
				op.GeoM.Translate(float64(x)+float64(penX)*scale, gy)
				op.ColorScale.ScaleWithColor(clr)
				dst.DrawImage(g.body, op)
				recordGlyph(-int(r), float64(x)+float64(penX)*scale, gy, clr)
			}
			penX += g.advance
			continue
		}
		gr := f.ref(font, r)
		w := gr.adv
		if dst != nil {
			if g := f.glyph(gr); g != nil {
				e, idx := gr.e, gr.key
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(scale, scale)
				op.GeoM.Translate(
					float64(x)+(float64(penX)+float64(e.XOffset))*scale,
					float64(y)+float64(int(e.YOffset)+dy)*scale)
				op.ColorScale.ScaleWithColor(clr)
				dst.DrawImage(g, op)
				recordGlyph(idx, float64(x)+(float64(penX)+float64(e.XOffset))*scale, float64(y)+float64(int(e.YOffset)+dy)*scale, clr)
			}
		}
		penX += w
	}
	if dst != nil {
		recordRun(str, font, x, y, int(float64(penX)*scale))
	}
	return int(float64(penX) * scale)
}

// The text recorder (tests): every run of text and every glyph the G1 font
// draws, to check layouts in every language (textfit_test.go). Nil in play.
var (
	textRunHook   func(str string, font, x, y, w int)
	textGlyphHook func(key int, x, y float64, clr color.Color)
)

func recordRun(str string, font, x, y, w int) {
	if textRunHook != nil {
		textRunHook(str, font, x, y, w)
	}
}

func recordGlyph(key int, x, y float64, clr color.Color) {
	if textGlyphHook != nil {
		textGlyphHook(key, x, y, clr)
	}
}

// tallShift is how far a line's Loco glyphs move down when it holds fallback
// glyphs: onto the fallback's baseline (0 without any), and that baseline's
// row in a framed fallback glyph (a glyph with a higher baseline moves down
// by the difference). With Unifont alone this is fallbackBaseline less the
// font's baseline, as it always was; a sized font's baseline
// (fallbackfont.go) can lie above the Loco font's, and then its glyphs move
// down instead of the Loco ones up.
func (f *g1Font) tallShift(str string, font int) (dy, base int) {
	ok, _, base, sized := fallbackLine(str, font)
	if !ok {
		return 0, 0
	}
	if sized {
		base = max(base, f.baseline[font])
	}
	return base - f.baseline[font], base
}

// g1FontHeight returns the nominal line height for a font index.
func g1FontHeight(font int) int {
	switch font {
	case G1FontSmall:
		return 6
	case G1FontLarge:
		return 18
	default:
		return 10
	}
}

// outline returns the glyph's textRemap1/2 pixels (0x02, 0x03) as a white
// shape: TextRenderer's outline style colours them (setTextColours pal2/pal3).
func (f *g1Font) outline(g glyphRef) *ebiten.Image {
	return f.plane(g, f.outlines, false, func(p byte) bool { return p == 0x02 || p == 0x03 })
}

// insetPlane returns the glyph's textRemap2 pixels (0x03) as a white shape:
// the inset text style colours them and leaves textRemap1 transparent.
func (f *g1Font) insetPlane(g glyphRef) *ebiten.Image {
	if f.insets == nil {
		f.insets = map[int]*ebiten.Image{}
	}
	return f.plane(g, f.insets, false, func(p byte) bool { return p == 0x03 })
}

// DrawTextInset draws str in medium bold with the inset text style of a
// window colour (colour.inset(), a disabled widget's text — TextRenderer.cpp
// setTextColour: textRemap0 the colour's shade 4, textRemap1 transparent,
// textRemap2 its shade 6). cmap is the colour's palette map. Returns the width.
func DrawTextInset(screen *ebiten.Image, str string, x, y int, cmap []uint8) int {
	return DrawTextInsetFont(screen, str, G1FontMediumBold, x, y, cmap)
}

// DrawTextInsetFont is DrawTextInset in a G1 font.
func DrawTextInsetFont(screen *ebiten.Image, str string, font, x, y int, cmap []uint8) int {
	f := globalG1Font
	if f == nil || cmap == nil {
		return 0
	}
	pal := f.g1.GetPalette()
	penX := 0
	dy, base := f.tallShift(str, font)
	y = mapTextY(y, str, font)
	for _, r := range phoneticRunes(str, font) {
		if g := fallbackFor(r, font); g != nil {
			gy := y + base - g.baseline
			drawPlanes(screen, x+penX, gy, g.inset, pal[gfx8.Shade(cmap, 6)], g.body, pal[gfx8.Shade(cmap, 4)])
			recordGlyph(-int(r), float64(x+penX), float64(gy), pal[gfx8.Shade(cmap, 4)])
			penX += g.advance
			continue
		}
		gr := f.ref(font, r)
		e, idx := gr.e, gr.key
		for _, plane := range [2]struct {
			img *ebiten.Image
			c   color.Color
		}{{f.insetPlane(gr), pal[gfx8.Shade(cmap, 6)]}, {f.glyph(gr), pal[gfx8.Shade(cmap, 4)]}} {
			if plane.img == nil {
				continue
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+penX+int(e.XOffset)), float64(y+int(e.YOffset)+dy))
			op.ColorScale.ScaleWithColor(plane.c)
			screen.DrawImage(plane.img, op)
			recordGlyph(idx, float64(x+penX+int(e.XOffset)), float64(y+int(e.YOffset)+dy), plane.c)
		}
		penX += gr.adv
	}
	recordRun(str, font, x, y, penX)
	return penX
}

// DrawTextOutlined draws str in medium bold with the outline text style
// (AdvancedColour::outline): the glyphs' outline pixels in outlineClr (upstream
// black0), then the body in clr. Returns the width.
func DrawTextOutlined(screen *ebiten.Image, str string, x, y int, clr, outlineClr color.Color) int {
	return DrawTextOutlinedFont(screen, str, G1FontMediumBold, x, y, clr, outlineClr)
}

// DrawTextOutlinedFont is DrawTextOutlined in a font (G1FontMediumNormal /
// G1FontMediumBold).
func DrawTextOutlinedFont(screen *ebiten.Image, str string, font, x, y int, clr, outlineClr color.Color) int {
	f := globalG1Font
	if f == nil {
		return 0
	}
	penX := 0
	dy, base := f.tallShift(str, font)
	y = mapTextY(y, str, font)
	for _, r := range phoneticRunes(str, font) {
		if g := fallbackFor(r, font); g != nil {
			gy := y + base - g.baseline
			drawPlanes(screen, x+penX, gy, g.outline, outlineClr, g.body, clr)
			recordGlyph(-int(r), float64(x+penX), float64(gy), clr)
			penX += g.advance
			continue
		}
		gr := f.ref(font, r)
		e, idx := gr.e, gr.key
		for _, plane := range [2]struct {
			img *ebiten.Image
			c   color.Color
		}{{f.outline(gr), outlineClr}, {f.glyph(gr), clr}} {
			if plane.img == nil {
				continue
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(x+penX+int(e.XOffset)), float64(y+int(e.YOffset)+dy))
			op.ColorScale.ScaleWithColor(plane.c)
			screen.DrawImage(plane.img, op)
			recordGlyph(idx, float64(x+penX+int(e.XOffset)), float64(y+int(e.YOffset)+dy), plane.c)
		}
		penX += gr.adv
	}
	recordRun(str, font, x, y, penX)
	return penX
}

// drawPlanes draws a fallback glyph's back plane then its body at (x, y).
func drawPlanes(dst *ebiten.Image, x, y int, back *ebiten.Image, backClr color.Color, body *ebiten.Image, bodyClr color.Color) {
	for _, p := range [2]struct {
		img *ebiten.Image
		c   color.Color
	}{{back, backClr}, {body, bodyClr}} {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x), float64(y))
		op.ColorScale.ScaleWithColor(p.c)
		dst.DrawImage(p.img, op)
	}
}

// TextColours returns the body and outline colours of the outline text style
// for a colour: getShade(colour, 9) and PaletteIndex::black0.
func TextColours(colour int) (body, outline color.Color) {
	if globalG1Font == nil {
		return color.White, color.Black
	}
	pal := globalG1Font.g1.GetPalette()
	m, err := globalG1Font.g1.GetPaletteMap(colour)
	if err != nil {
		return color.White, pal[paletteBlack0]
	}
	return pal[gfx8.Shade(m, 9)], pal[paletteBlack0]
}

// currencySignChar is the Locomotion character the currency symbol strings
// use (U+00A3 → glyph characters_*_currency_sign).
const currencySignChar = 0xA3

// LoadCurrency is Gfx::loadCurrency: the currency object's four symbol images
// (objectIcon + 0..3: small, medium normal, medium bold, large) replace the
// fonts' currency-sign glyphs, whose widths become image width - 1 (large +1).
func LoadCurrency(objectIcon uint32) {
	f := globalG1Font
	if f == nil || objectIcon == 0 {
		return
	}
	for _, c := range [4]struct{ font, img, off int }{
		{G1FontSmall, int(objectIcon), -1}, {G1FontMediumNormal, int(objectIcon) + 1, -1},
		{G1FontMediumBold, int(objectIcon) + 2, -1}, {G1FontLarge, int(objectIcon) + 3, 1},
	} {
		dst := g1FontBase + c.font*224 + (currencySignChar - 32)
		if c.img >= len(f.g1.Elements) || dst >= len(f.g1.Elements) {
			continue
		}
		f.g1.Elements[dst] = f.g1.Elements[c.img]
		f.widths[c.font][currencySignChar-32] = int8(int(f.g1.Elements[c.img].Width) + c.off)
		delete(f.glyphs, dst)
		delete(f.outlines, dst)
	}
}

// DrawTextFont draws str in a G1 font (G1FontMediumNormal, …Bold, …Small)
// in one colour; the width.
func DrawTextFont(screen *ebiten.Image, str string, font, x, y int, clr color.Color) int {
	if globalG1Font == nil {
		return 0
	}
	return globalG1Font.drawString(screen, str, font, x, y, 1.0, clr)
}

// WindowColour1Text is the {COLOUR WINDOW_1} text colours for a colour:
// getShade(colour, 7), outlined in black0.
func WindowColour1Text(colour int) (body, outline color.Color) {
	if globalG1Font == nil {
		return color.White, color.Black
	}
	pal := globalG1Font.g1.GetPalette()
	m, err := globalG1Font.g1.GetPaletteMap(colour)
	if err != nil {
		return color.White, pal[paletteBlack0]
	}
	return pal[gfx8.Shade(m, 7)], pal[paletteBlack0]
}

// DrawTextYOffsets is TextRenderer::drawStringYOffsets with the outline: each
// glyph at its own y, y + yOffsets[i] (a glyph past the offsets: none); the
// width.
func DrawTextYOffsets(screen *ebiten.Image, str string, font, x, y int, yOffsets []int8, clr, outline color.Color) int {
	if globalG1Font == nil {
		return 0
	}
	cx, i := x, 0
	for _, r := range str {
		dy := 0
		if i < len(yOffsets) {
			dy = int(yOffsets[i])
		}
		cx += DrawTextOutlinedFont(screen, string(r), font, cx, y+dy, clr, outline)
		i++
	}
	return cx - x
}

// MeasureTextFont is getStringWidth in a G1 font.
func MeasureTextFont(str string, font int) int {
	if globalG1Font == nil {
		return 0
	}
	return globalG1Font.drawString(nil, str, font, 0, 0, 1.0, nil)
}
