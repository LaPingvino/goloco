package ui

import (
	"testing"

	"github.com/LaPingvino/goloco/pkg/i18n"
	"github.com/LaPingvino/goloco/pkg/sim"
)

// The map labels' frames (sim labels.go) are measured with the glyphs the
// labels are drawn with: goloco's own letters, Cyrillic, the phonetic small
// text and the fallback font, not only the game's (LOOP.md LANGUAGES).
// ASCII names measure as the game's glyph widths did.
func TestLabelWidthMatchesDrawing(t *testing.T) {
	loadTestFont(t)
	names := []string{"Kingsbridge", "Şəki", "Brýně", "Ýstad", "Москва", "서울역", "東京", "Łódź " + string(rune(177)), "Ærøskøbing"}
	for _, font := range []int{G1FontMediumNormal, G1FontMediumBold, G1FontSmall} {
		for _, n := range names {
			if got, want := sim.LabelWidth(testG1, font, n), MeasureTextFont(n, font); got != want {
				t.Errorf("font %d %q: label %d px, drawn %d", font, n, got, want)
			}
		}
	}
	// Without the interface's measure (headless) ASCII is as before, and a
	// renamed town with letters the game lacks was measured short.
	tw := sim.TextWidth
	sim.TextWidth = nil
	defer func() { sim.TextWidth = tw }()
	if a, b := sim.LabelWidth(testG1, G1FontMediumBold, "Kingsbridge"), MeasureTextFont("Kingsbridge", G1FontMediumBold); a != b {
		t.Errorf("ASCII headless %d, drawn %d", a, b)
	}
	if a, b := sim.LabelWidth(testG1, G1FontMediumBold, "Шахты Şəki"), MeasureTextFont("Шахты Şəki", G1FontMediumBold); a == b {
		t.Errorf("headless Cyrillic and ş ə %d px, drawn %d: expected the g1-only measure to differ", a, b)
	}
	// The phonetic small text measures as it draws.
	SetPhoneticText(true)
	defer SetPhoneticText(false)
	sim.TextWidth = tw
	if got, want := sim.LabelWidth(testG1, G1FontSmall, "서울역"), MeasureTextFont("서울역", G1FontSmall); got != want {
		t.Errorf("phonetic small: label %d, drawn %d", got, want)
	}
}

// A Loco ż / ą read from a save (bytes 253 / 221) draws Loco's glyph; a
// typed or translated ý / Ý (the same code points in Unicode) goloco's own
// letter.
func TestLatin1CodePointsDraw(t *testing.T) {
	loadTestFont(t)
	for _, c := range []struct {
		s   string
		key int
	}{
		{FromLocoBytes("\xfd"), g1FontBase + 253 - 32},
		{FromLocoBytes("\xdd"), g1FontBase + 221 - 32},
		{"ż", g1FontBase + 253 - 32},
		{"ý", extraKey('ý', G1FontMediumNormal)},
		{"Ý", extraKey('Ý', G1FontMediumNormal)},
		{FromLocoBytes(i18n.NameLoco("ý")), extraKey('ý', G1FontMediumNormal)},
	} {
		r := []rune(c.s)[0]
		if got := globalG1Font.ref(G1FontMediumNormal, r).key; got != c.key {
			t.Errorf("%q (%U): glyph %d, want %d", c.s, r, got, c.key)
		}
		if w := charWidth(G1FontMediumNormal, r); w != MeasureTextFont(c.s, G1FontMediumNormal) {
			t.Errorf("%q: charWidth %d, drawn %d", c.s, w, MeasureTextFont(c.s, G1FontMediumNormal))
		}
	}
}

// wrapFormatted breaks at the spaces between words, not inside a colour
// code, and the next line keeps the colour.
func TestWrapFormatted(t *testing.T) {
	loadTestFont(t)
	got := wrapFormatted("{COLOUR WINDOW_2}Compagnies concurrentes : {COLOUR BLACK}Aucune", 170)
	if len(got) != 2 || got[0] != "{COLOUR WINDOW_2}Compagnies concurrentes :" || got[1] != "{COLOUR WINDOW_2}{COLOUR BLACK}Aucune" {
		t.Errorf("%q", got)
	}
	if got := wrapFormatted("{COLOUR WINDOW_2}Competing companies: {COLOUR BLACK}None", 170); len(got) != 1 {
		t.Errorf("English wrapped: %q", got)
	}
	if got := wrapFormatted("{COLOUR BLACK}one two three four five six seven eight nine ten", 60); len(got) < 2 || got[1][:14] != "{COLOUR BLACK}" {
		t.Errorf("colour not carried: %q", got)
	}
}
