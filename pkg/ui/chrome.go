package ui

import (
	"github.com/LaPingvino/goloco/pkg/gfx8"
	"github.com/LaPingvino/goloco/pkg/paint"
	"github.com/hajimehoshi/ebiten/v2"
)

// Window chrome — ports of Ui/Widgets/FrameWidget.cpp (default style:
// background) and CaptionWidget.cpp drawSimple (whiteText).

// ImageIds::frame_background_image / _alt and PaletteIndex::black0 (from the
// compiler against OpenLoco b93e074).
const (
	imgFrameBackground    = 2322
	imgFrameBackgroundAlt = 2323
	imgWindowResizeHandle = 2305 // ImageIds::window_resize_handle
	paletteBlack0         = 10
)

// DrawWindowFrame is Frame::draw with WindowFrameStyle::background: the frame
// background image recoloured to the window colour, repeated from the right
// across the window width and clipped to the top 41 px, then a 1-px shadow
// (shade 3, or shade 1 with WindowFlags::lighterFrame) down the right edge.
// drawResizeHandle: DrawResizeHandle below, drawn by the window with its
// panel (the panel's handle covers the frame's).
// FrameStyle is Config windowFrameStyle: 0 background (the gradient image,
// default), 1 solid, 2 transparent (Options' Rendering tab sets it).
var FrameStyle int

func DrawWindowFrame(screen *ebiten.Image, x, y, w, h int, colour uint8, lighterFrame bool) {
	if globalG1Font == nil {
		return
	}
	g1 := globalG1Font.g1
	cmap, err := g1.GetPaletteMap(int(colour))
	if err != nil {
		return
	}
	id := imgFrameBackgroundAlt
	if lighterFrame {
		id = imgFrameBackground
	}
	sp, err := gfx8.Decode(&g1.Elements[id])
	if err != nil {
		return
	}
	hh := min(41, h)
	draw8(screen, x, y, w, hh, func(rt *gfx8.RenderTarget) {
		// Frame::draw by Config windowFrameStyle: the background image
		// (drawBackground), a solid inset (drawSolid) or a translucent one
		// (drawTransparent). goloco draws the frame's top 41 px here (the rest
		// is under the window's panel).
		// PARTIAL: with the transparent style upstream also makes the whole
		// window translucent (Window::isTranslucent).
		switch FrameStyle {
		case 1:
			gfx8.FillRectInset(rt, 0, 0, w-1, hh-1, gfx8.InsetColour{Map: cmap}, 0)
		case 2:
			var trans [3][]uint8
			if int(colour) < len(paint.TranslucentColour) {
				for k := range trans {
					trans[k], _ = g1.GetPaletteMap(int(paint.TranslucentColour[colour][k]))
				}
			}
			gfx8.FillRectInset(rt, 0, 0, w-1, hh-1, gfx8.InsetColour{Map: cmap, Translucent: true, Trans: trans}, 0)
		default:
			passes := (w + sp.Width - 1) / sp.Width
			for i := passes; i >= 0; i-- {
				gfx8.DrawSpriteNoise(rt, sp, i*(sp.Width-1), 0, gfx8.OpTransparent|gfx8.OpSrc, cmap, nil)
			}
		}
		shade := gfx8.Shade(cmap, 3)
		if lighterFrame {
			shade = gfx8.Shade(cmap, 1)
		}
		gfx8.FillRect(rt, w-1, 0, w-1, 40, shade)
	})
}

// DrawWindowCaption is Caption::drawSimple with Style::whiteText for a caption widget
// at x, y of width w: medium bold, clipped to (w - 4 - 14) - 8, centred on
// 2 + (w - 18) / 2, 1 px down, white text with the outline style (black0).
func DrawWindowCaption(screen *ebiten.Image, x, y, w int, text string) {
	DrawWindowCaptionColour(screen, x, y, w, text, colourWhite)
}

// DrawWindowCaptionColour is Caption::drawSimple for a given text colour:
// Style::whiteText is colourWhite, Style::colourText the window's primary
// colour (ControlCodes::windowColour1). Outline style (black0) either way.
func DrawWindowCaptionColour(screen *ebiten.Image, x, y, w int, text string, colour int) {
	if globalG1Font == nil {
		return
	}
	g1 := globalG1Font.g1
	pal := g1.GetPalette()
	wm, err := g1.GetPaletteMap(colour)
	if err != nil {
		return
	}
	width := w - 4 - 14
	f := FitFont(text, G1FontMediumBold, width-8) // a smaller font before "..." (textfit.go)
	text = ClipString(text, f, width-8)
	sw := MeasureTextFont(text, f)
	px := x + 2 + width/2 - (sw-1)/2
	DrawTextOutlinedFont(screen, text, f, px, FitY(y+1, G1FontMediumBold, f), pal[gfx8.Shade(wm, 9)], pal[paletteBlack0])
}

// DrawWindowCaptionColourText is Caption::drawSimple with Style::colourText:
// ControlCodes::windowColour1 — shade 7 of the window's primary colour,
// outlined in black0.
func DrawWindowCaptionColourText(screen *ebiten.Image, x, y, w int, text string, colour uint8) {
	if globalG1Font == nil {
		return
	}
	width := w - 4 - 14
	f := FitFont(text, G1FontMediumBold, width-8) // a smaller font before "..." (textfit.go)
	text = ClipString(text, f, width-8)
	sw := MeasureTextFont(text, f)
	body, outline := WindowColour1Text(int(colour))
	DrawTextOutlinedFont(screen, text, f, x+2+width/2-(sw-1)/2, FitY(y+1, G1FontMediumBold, f), body, outline)
}

// DrawWindowCaptionStation is Caption::drawSimple with Style::blackText (the
// Station window's): drawStationNameBackground — curved_border_left_medium
// 4 px left of the text, curved_border_right_medium after it, a shade-5 fill
// 11 high between, all in the caption's colour — then the name in black.
func DrawWindowCaptionStation(screen *ebiten.Image, x, y, w int, text string, colour uint8) {
	if globalG1Font == nil {
		return
	}
	g1 := globalG1Font.g1
	width := w - 4 - 14
	text = ClipString(text, G1FontMediumBold, width-8)
	sw, _ := MeasureTextBold(text)
	px, py := x+2+width/2-(sw-1)/2, y+1
	cm, err := g1.GetPaletteMap(int(colour))
	if err != nil {
		return
	}
	draw8(screen, px-4, py, sw+8+8, 11, func(rt *gfx8.RenderTarget) {
		gfx8.FillRect(rt, 4, 0, 4+sw-1, 10, gfx8.Shade(cm, 5))
		for _, im := range [][2]int{{2315, 0}, {2316, 4 + sw}} { // curved_border_left / right_medium
			if sp, err := gfx8.Decode(&g1.Elements[im[0]]); err == nil {
				gfx8.DrawSpriteNoise(rt, sp, im[1], 0, gfx8.OpFor(sp, true, false), cm, nil)
			}
		}
	})
	DrawWindowCaptionColour(screen, x, y, w, text, 0) // Colour::black
}

// translucentInset is a colour's translucent fillRectInset colour
// (colour.translucent(): getTranslucent shades 0–2).
func translucentInset(colour uint8) gfx8.InsetColour {
	g1 := globalG1Font.g1
	cmap, _ := g1.GetPaletteMap(int(colour))
	var trans [3][]uint8
	if int(colour) < len(paint.TranslucentColour) {
		for k := range trans {
			trans[k], _ = g1.GetPaletteMap(int(paint.TranslucentColour[colour][k]))
		}
	}
	return gfx8.InsetColour{Map: cmap, Translucent: true, Trans: trans}
}

// ClipString is TextRenderer::clipString: under 6 px nothing; text that fits
// unchanged; else the longest prefix that, with "..." appended, is narrower
// than width ("" when none is).
func ClipString(text string, font, width int) string {
	out := clipString(text, font, width)
	if clipHook != nil {
		clipHook(text, out)
	}
	return out
}

// clipHook, when set (tests), sees every ClipString: the text and what was
// drawn of it.
var clipHook func(text, out string)

func clipString(text string, font, width int) string {
	if width < 6 {
		return ""
	}
	if MeasureTextFont(text, font) <= width {
		return text
	}
	best := ""
	for i := range text {
		if i == 0 {
			continue
		}
		s := text[:i] + "..."
		if MeasureTextFont(s, font) >= width {
			break
		}
		best = s
	}
	return best
}

// drawResizeHandle is drawResizeHandle (PanelWidget.cpp; FrameWidget.cpp's
// lies under it): a resizable window whose sizes are not both fixed gets
// window_resize_handle, recoloured to the panel's colour, 18 px in from its
// bottom-right corner. rt is the window's own target.
func drawResizeHandle(rt *gfx8.RenderTarget, b *WinBase, cmap []uint8) {
	if !b.HasPanelResizeHandle() || globalG1Font == nil {
		return
	}
	g1 := globalG1Font.g1
	if sp, err := gfx8.Decode(&g1.Elements[imgWindowResizeHandle]); err == nil {
		gfx8.DrawSpriteNoise(rt, sp, b.W-ResizeHandleSize, b.H-ResizeHandleSize, gfx8.OpFor(sp, true, false), cmap, nil)
	}
}

// gripBlockedStd is GripBlocker for the usual layout: a viewport or scroll
// view from (3, 44) to (right, bottom) inclusive, and the status bar label
// (3, height − 12) to (width − 14, height − 3) — the widgets that reach into
// the resize corner, where a press is theirs and not the panel's.
func gripBlockedStd(b *WinBase, px, py, right, bottom int) bool {
	rx, ry := px-b.X, py-b.Y
	if rx >= 3 && rx <= right && ry >= 44 && ry <= bottom {
		return true
	}
	return rx >= 3 && rx <= b.W-14 && ry >= b.H-12 && ry <= b.H-3
}
