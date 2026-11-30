package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Text that outgrows its box (LOOP.md LANGUAGES (b)) — a deliberate
// deviation. Upstream's layouts are sized for English; a longer translation
// runs past its widget, into the next one, or off the window. Joop
// (2026-11-30): "smaller versions of the characters could work" — so a label
// that doesn't fit its box is drawn in the game's own smaller fonts first:
// medium bold → medium normal → small, on the same baseline. Text that fits
// is drawn as before, so English (whose layouts upstream sized) never
// changes; only where even the small font is too wide does the label clip
// or run on as upstream's would.

// FitFont is the font str is drawn in to fit width px: font itself when it
// fits, else the next smaller (medium bold → medium normal → small), the
// small font when none fits.
func FitFont(str string, font, width int) int {
	if globalG1Font == nil || !globalG1Font.supports(str) || MeasureTextFont(str, font) <= width {
		return font
	}
	for _, f := range [...]int{G1FontMediumNormal, G1FontSmall} {
		if f == font || f == G1FontMediumNormal && font != G1FontMediumBold {
			continue
		}
		if fitHook != nil {
			fitHook(str, font, f, width)
		}
		if MeasureTextFont(str, f) <= width || f == G1FontSmall {
			return f
		}
	}
	return font
}

// fitHook, when set (tests), sees every label FitFont shrinks.
var fitHook func(str string, from, to, width int)

// FitY is the top y of text in font to that stands on the baseline of text
// in font from drawn at y.
func FitY(y, from, to int) int {
	if globalG1Font == nil || from == to {
		return y
	}
	return y + globalG1Font.baseline[from] - globalG1Font.baseline[to]
}

// DrawTextFit draws str at (x, y) in font, or a smaller font where it would
// be wider than width (FitFont); the width drawn.
func DrawTextFit(screen *ebiten.Image, str string, font, x, y, width int, clr color.Color) int {
	f := FitFont(str, font, width)
	if f == font {
		switch font {
		case G1FontMediumBold:
			DrawTextBold(screen, str, x, y, clr)
			w, _ := MeasureTextBold(str)
			return w
		case G1FontMediumNormal:
			DrawText(screen, str, x, y, clr)
			w, _ := MeasureText(str)
			return w
		}
	}
	return DrawTextFont(screen, str, f, x, FitY(y, font, f), clr)
}

// DrawTextBoldFit is DrawTextBold within width px (DrawTextFit).
func DrawTextBoldFit(screen *ebiten.Image, str string, x, y, width int, clr color.Color) int {
	return DrawTextFit(screen, str, G1FontMediumBold, x, y, width, clr)
}

// DrawTextBoldCentredFit is DrawTextBoldFit centred on cx: drawn from
// cx − (width of the text − 1)/2, as drawStringCentred.
func DrawTextBoldCentredFit(screen *ebiten.Image, str string, cx, y, width int, clr color.Color) int {
	f := FitFont(str, G1FontMediumBold, width)
	w := MeasureTextFont(str, f)
	return DrawTextFit(screen, str, G1FontMediumBold, cx-(w-1)/2, y, width, clr)
}
