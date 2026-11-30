package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/LaPingvino/goloco/pkg/i18n"
	"github.com/hajimehoshi/ebiten/v2"
)

const russianAlphabet = "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюя"

// TestCyrillicGlyphs (with g1.DAT): every Russian letter in all four fonts,
// within the line (the body from the font's first row, minTop), Russian text at the
// fonts' own line heights and kept as itself in memory.
func TestCyrillicGlyphs(t *testing.T) {
	loadTestFont(t)
	f := globalG1Font
	for _, r := range russianAlphabet {
		if !i18n.HasOwnGlyph(r) {
			t.Errorf("%c: not one of goloco's own letters", r)
		}
		for font := 0; font < 4; font++ {
			g := f.extraFor(font, r)
			if g == nil {
				t.Errorf("%c: no glyph in font %d", r, font)
				continue
			}
			top := int(g.elems[font].YOffset)
			if font != G1FontLarge {
				top++ // the outline's row
			}
			if top < minTop(font) {
				t.Errorf("%c font %d: body's top row %d above the line's first (%d)", r, font, top, minTop(font))
			}
			if g.widths[font] <= 0 {
				t.Errorf("%c font %d: advance %d", r, font, g.widths[font])
			}
		}
	}
	for font := 0; font < 4; font++ {
		if h := TextLineHeight("Съешь же ещё этих мягких французских булок", font); h != g1FontHeight(font) {
			t.Errorf("font %d: Russian line %d px, want %d", font, h, g1FontHeight(font))
		}
	}
}

// TestCyrillicSpecimen saves the letters in the four fonts beside Latin, ×4
// (GOLOCO_CYRILLIC_SHOTS=dir).
func TestCyrillicSpecimen(t *testing.T) {
	dir := os.Getenv("GOLOCO_CYRILLIC_SHOTS")
	if dir == "" {
		t.Skip("GOLOCO_CYRILLIC_SHOTS not set")
	}
	loadTestFont(t)
	inGame(t, func() {
		const w, h = 560, 200
		screen := ebiten.NewImage(w, h)
		screen.Fill(color.RGBA{0x8f, 0x9f, 0x7f, 255})
		black := color.RGBA{0, 0, 0, 255}
		y := 2
		for _, font := range []int{G1FontSmall, G1FontMediumNormal, G1FontMediumBold, G1FontLarge} {
			for _, s := range []string{"АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ", "абвгдеёжзийклмнопрстуфхцчшщъыьэюя",
				"Съешь же ещё этих мягких французских булок - Options"} {
				if font == G1FontLarge && s[0] != 'S' && len(s) > 0 && []rune(s)[0] == 'а' {
					continue
				}
				DrawTextFont(screen, s, font, 2, y, black)
				y += g1FontHeight(font) + 1
			}
			y += 3
		}
		body, outline := color.RGBA{0xff, 0xff, 0xff, 255}, color.RGBA{0, 0, 0, 255}
		DrawTextOutlinedFont(screen, "Новая компания - Москва", G1FontMediumBold, 2, y, body, outline)
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		screen.ReadPixels(img.Pix)
		big := image.NewRGBA(image.Rect(0, 0, w*4, h*4))
		for py := 0; py < h*4; py++ {
			for px := 0; px < w*4; px++ {
				big.Set(px, py, img.At(px/4, py/4))
			}
		}
		fh, err := os.Create(filepath.Join(dir, "cyrillic-specimen.png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(fh, big)
		fh.Close()
	})
}
