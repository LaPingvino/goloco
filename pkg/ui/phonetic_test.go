package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// TestPhoneticRunes: syllables taken apart by Unicode's arithmetic, compound
// letters written as their basic ones; nothing changes with the setting off.
func TestPhoneticRunes(t *testing.T) {
	defer SetPhoneticText(false)
	SetPhoneticText(true)
	for in, want := range map[string]string{
		"한국어":     "ㅎㅏㄴㄱㅜㄱㅇㅓ",
		"설정":      "ㅅㅓㄹㅈㅓㅇ",
		"닭":       "ㄷㅏㄹㄱ",      // ㄺ
		"꽃":       "ㄱㄱㅗㅊ",      // ㄲ
		"왜":       "ㅇㅗㅏㅣ",      // ㅙ
		"의":       "ㅇㅡㅣ",       // ㅢ
		"값":       "ㄱㅏㅂㅅ",      // ㅄ
		"Seoul 역": "Seoul ㅇㅕㄱ", // Latin kept
		"ㅐ":       "ㅏㅣ",        // a compatibility jamo
		"가힣":      "ㄱㅏㅎㅣㅎ",     // the first and last syllables
	} {
		if got := phoneticRunes(in, G1FontSmall); got != want {
			t.Errorf("phoneticRunes(%q) = %q, want %q", in, got, want)
		}
	}
	SetPhoneticText(false)
	if got := phoneticRunes("한국어", G1FontSmall); got != "한국어" {
		t.Errorf("off: %q", got)
	}
	SetPhoneticText(true)
	for _, font := range []int{G1FontMediumNormal, G1FontMediumBold, G1FontLarge} {
		if got := phoneticRunes("한국어", font); got != "한국어" {
			t.Errorf("font %d (only the small font is phonetic): %q", font, got)
		}
	}
}

// TestJamoDesigns: every basic letter in both drawn sizes, within the font's
// capital rows, every letter phoneticRunes writes among them.
func TestJamoDesigns(t *testing.T) {
	if len(jamoMedium) != 24 || len(jamoSmall) != 24 {
		t.Fatalf("%d medium, %d small letters, want 24", len(jamoMedium), len(jamoSmall))
	}
	for r := range jamoMedium {
		for font := 0; font < 4; font++ {
			d := jamoDesign(r, font)
			if len(d) == 0 {
				t.Fatalf("%c: no design in font %d", r, font)
			}
			_, top, _, bottom := fromDesign(d, font, 0).bounds()
			if top < jamoRows[font][0] || bottom != jamoRows[font][1] {
				t.Errorf("%c font %d: rows %d..%d, want within %v, on the last", r, font, top, bottom, jamoRows[font])
			}
		}
	}
	SetPhoneticText(true)
	defer SetPhoneticText(false)
	for s := rune(hangulFirst); s <= hangulLast; s++ {
		for _, j := range phoneticRunes(string(s), G1FontSmall) {
			if jamoMedium[j] == nil {
				t.Fatalf("%c writes %c, which has no glyph", s, j)
			}
		}
	}
}

// TestJamoGlyphs (with g1.DAT): the letters stand on the fonts' capital rows
// ('A'), and Korean text in phonetic mode draws no fallback glyph and keeps
// the font's line height.
func TestJamoGlyphs(t *testing.T) {
	loadTestFont(t)
	f := globalG1Font
	for font := 0; font < 4; font++ {
		a, _ := f.body(font, 'A')
		_, at, _, ab := a.bounds()
		if at != jamoRows[font][0] || ab != jamoRows[font][1] {
			t.Errorf("font %d: 'A' rows %d..%d, jamoRows %v", font, at, ab, jamoRows[font])
		}
		for r := range jamoMedium {
			if f.extraFor(font, r) == nil {
				t.Errorf("font %d: no glyph for %c", font, r)
			}
		}
	}
	defer SetPhoneticText(false)
	SetPhoneticText(true)
	const s = "설정 - 컨트롤"
	// the small font phonetic at its own line height; the others full
	// characters (the fallback's taller lines, where a fallback font is found)
	if h := TextLineHeight(s, G1FontSmall); h != g1FontHeight(G1FontSmall) || hasFallbackFont(s, G1FontSmall) {
		t.Errorf("small font: line height %d, want %d", h, g1FontHeight(G1FontSmall))
	}
	if fallbackGlyph('설') != nil {
		for _, font := range []int{G1FontMediumNormal, G1FontMediumBold, G1FontLarge} {
			if !hasFallbackFont(s, font) {
				t.Errorf("font %d: %q not in full characters", font, s)
			}
		}
	}
	if !f.supports(s) {
		t.Errorf("phonetic %q not supported", s)
	}
	if !typableWide('한') {
		t.Error("Hangul not typable in phonetic mode")
	}
}

// TestPhoneticSpecimen saves a specimen sheet (GOLOCO_PHONETIC_SHOTS=dir):
// the letters and some Korean in the four fonts beside Latin, ×4.
func TestPhoneticSpecimen(t *testing.T) {
	dir := os.Getenv("GOLOCO_PHONETIC_SHOTS")
	if dir == "" {
		t.Skip("GOLOCO_PHONETIC_SHOTS not set")
	}
	loadTestFont(t)
	defer SetPhoneticText(false)
	SetPhoneticText(true)
	inGame(t, func() {
		const w, h = 400, 150
		screen := ebiten.NewImage(w, h)
		screen.Fill(color.RGBA{0x8f, 0x9f, 0x7f, 255})
		black := color.RGBA{0, 0, 0, 255}
		y := 2
		for _, font := range []int{G1FontSmall, G1FontMediumNormal, G1FontMediumBold, G1FontLarge} {
			x := 2
			x += DrawTextFont(screen, "ㄱㄴㄷㄹㅁㅂㅅㅇㅈㅊㅋㅌㅍㅎ ㅏㅑㅓㅕㅗㅛㅜㅠㅡㅣ ", font, x, y, black)
			DrawTextFont(screen, "Hx", font, x, y, black)
			y += g1FontHeight(font) + 2
			x = 2
			x += DrawTextFont(screen, "설정 - 컨트롤: 한국어 ", font, x, y, black)
			DrawTextFont(screen, "Options", font, x, y, black)
			y += g1FontHeight(font) + 4
		}
		body, outline := color.RGBA{0xff, 0xff, 0xff, 255}, color.RGBA{0, 0, 0, 255}
		DrawTextOutlinedFont(screen, "새 회사 - Seoul 역", G1FontMediumBold, 2, y, body, outline)
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		screen.ReadPixels(img.Pix)
		big := image.NewRGBA(image.Rect(0, 0, w*4, h*4))
		for py := 0; py < h*4; py++ {
			for px := 0; px < w*4; px++ {
				big.Set(px, py, img.At(px/4, py/4))
			}
		}
		fh, err := os.Create(filepath.Join(dir, "phonetic-specimen.png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(fh, big)
		fh.Close()
	})
}
