package ui

import (
	"github.com/LaPingvino/goloco/pkg/construct"
	"github.com/LaPingvino/goloco/pkg/gfx8"
	"github.com/LaPingvino/goloco/pkg/i18n"
	L "github.com/LaPingvino/goloco/pkg/uilayout"
	"github.com/hajimehoshi/ebiten/v2"
	"strings"
)

// TrackTraitFlags (World::Track::TrackTraitFlags).
const (
	TraitLargeCurve     = 1 << 1
	TraitNormalCurve    = 1 << 2
	TraitSmallCurve     = 1 << 3
	TraitVerySmallCurve = 1 << 4
	TraitSlope          = 1 << 5
	TraitSteepSlope     = 1 << 6
	TraitOneSided       = 1 << 7
	TraitSlopedCurve    = 1 << 8 // TrackTraitFlags::slopedCurve
)

// ConstructionButton is one of the construction tab's image buttons
// (ConstructionTab.cpp widgets: position, size, image).
type ConstructionButton struct {
	Name       string
	X, Y, W, H int
	Image      int
}

// constructionButtons are the tab's piece and gradient buttons in widget
// order (widx left_hand_curve_very_small … steep_slope_up), at the positions
// activateSelectedTrackWidgets leaves for a track without very small curves.
var constructionButtons = []ConstructionButton{
	{"left_hand_curve_very_small", 3, 45, 22, 24, 2340},
	{"left_hand_curve_small", 3, 45, 22, 24, 2342},
	{"left_hand_curve", 25, 45, 22, 24, 2344},
	{"left_hand_curve_large", 47, 45, 22, 24, 2346},
	{"right_hand_curve_large", 69, 45, 22, 24, 2347},
	{"right_hand_curve", 91, 45, 22, 24, 2345},
	{"right_hand_curve_small", 113, 45, 22, 24, 2343},
	{"right_hand_curve_very_small", 113, 45, 22, 24, 2341},
	{"s_bend_dual_track_left", 9, 69, 24, 24, 2355},
	{"s_bend_left", 33, 69, 24, 24, 2353},
	{"straight", 57, 69, 24, 24, 2335},
	{"s_bend_right", 81, 69, 24, 24, 2354},
	{"s_bend_dual_track_right", 105, 69, 24, 24, 2356},
	{"steep_slope_down", 9, 96, 24, 24, 2348},
	{"slope_down", 33, 96, 24, 24, 2349},
	{"level", 57, 96, 24, 24, 2350},
	{"slope_up", 81, 96, 24, 24, 2351},
	{"steep_slope_up", 105, 96, 24, 24, 2352},
}

// RoadTraitFlags (World::Track::RoadTraitFlags).
const (
	RoadSmallCurve     = 1 << 0
	RoadVerySmallCurve = 1 << 1
	RoadSlope          = 1 << 2
	RoadSteepSlope     = 1 << 3
	RoadTurnaround     = 1 << 5
)

// RoadButtons is activateSelectedRoadWidgets' layout: only small and very
// small curves (normal and large curves and s-bends stay hidden), straight,
// the turnaround in the first s-bend slot (construction_left_turnaround when
// trafficHandedness is 0, else the right one), slopes by the road's traits.
func RoadButtons(traits uint16, trafficHandedness uint8) []ConstructionButton {
	var out []ConstructionButton
	vs := traits&RoadVerySmallCurve != 0
	for _, b := range constructionButtons {
		show := false
		switch b.Name {
		case "left_hand_curve_very_small", "right_hand_curve_very_small":
			show = vs
		case "left_hand_curve_small", "right_hand_curve_small":
			show = traits&RoadSmallCurve != 0
		case "straight", "level":
			show = true
		case "s_bend_dual_track_left":
			show = traits&RoadTurnaround != 0
			b.Name, b.Image = "turnaround", imgConstructionRightTurnaround
			if trafficHandedness == 0 {
				b.Image = imgConstructionLeftTurnaround
			}
		case "slope_down", "slope_up":
			show = traits&RoadSlope != 0
		case "steep_slope_down", "steep_slope_up":
			show = traits&RoadSteepSlope != 0
		}
		if !show {
			continue
		}
		if vs {
			switch b.Name {
			case "left_hand_curve_small":
				b.X = 25
			case "right_hand_curve_small":
				b.X = 91
			}
		}
		out = append(out, b)
	}
	return out
}

// Buttons is the visible button set for the state (track or road).
func (st ConstructionTabState) Buttons() []ConstructionButton {
	if st.IsRoad {
		return RoadButtons(st.Traits, st.TrafficHandedness)
	}
	return TrackButtons(st.Traits, st.Rotation)
}

// ConstructionTabState is what activateSelected{Track,Road}Widgets read.
type ConstructionTabState struct {
	IsRoad            bool
	TrafficHandedness uint8
	Traits            uint16 // the track object's TrackPieces or the road's RoadPieces
	Piece             string // the activated piece widget ("straight", …); "" none
	Gradient          string // the activated gradient widget ("level", …)
	Hover             bool   // constructionHover: placing the first piece
	Tool              int    // the tab's map tool: 0 construct, 1 copy, 2 paste (ToolManager's widget)
	// GhostBridge is byte_1136076 & 1: the ghost standing needs a bridge —
	// the bridge box shows while building on too.
	GhostBridge bool
	Rotation    uint8 // constructionRotation (the dual-track buttons' images)
	// Cost is trackCost/roadCost for the piece at the head (0: none drawn).
	Cost int64
	// Preview is draw's drawTrackCost / drawRoadCost: it paints the piece on
	// the construct widget's area clipped as upstream (left + 1, top + 1,
	// width × height: 4, 146, 132 × 100), which holds the window's pixels;
	// nil: no piece.
	Preview func(rt *gfx8.RenderTarget)
	// PieceUnbuildable: getTrackPieceId / getRoadPieceId finds no piece for
	// the piece, gradient and rotation chosen (the Construct button disabled).
	PieceUnbuildable bool
	// BridgeImage is lastSelectedBridge's image (BridgeObject::image), -1
	// for none; Company the player's primary colour (it is recoloured).
	BridgeImage int
	Company     uint8
}

// Disabled is ConstructionTab's setDisabledWidgets (0x0049DAA5) for the piece
// and gradient buttons: getUnusedPiecesRotation (beside a dual track's other
// track no curves, one s-bend and no plain slopes; diagonal no curves, s-bends
// or slopes); on a slope no curves or s-bends (small curves stay for a track
// with sloped curves); and the slopes by the piece chosen — a road's very
// small and small curves and its turnaround none, a track's straight and
// turnaround all, its small curves those its traits allow, any other piece
// none.
func (st ConstructionTabState) Disabled() map[string]bool {
	d := map[string]bool{}
	set := func(names ...string) {
		for _, n := range names {
			d[n] = true
		}
	}
	slopes := []string{"steep_slope_down", "slope_down", "slope_up", "steep_slope_up"}
	switch r := st.Rotation; {
	case r >= 12:
		set("left_hand_curve_very_small", "left_hand_curve_small", "left_hand_curve", "right_hand_curve", "right_hand_curve_very_small",
			"right_hand_curve_small", "s_bend_dual_track_left", "s_bend_left", "s_bend_right", "s_bend_dual_track_right")
		set(slopes...)
	case r >= 8:
		set("left_hand_curve_small", "left_hand_curve", "left_hand_curve_large", "right_hand_curve_large", "right_hand_curve",
			"right_hand_curve_small", "s_bend_right", "slope_down", "slope_up")
	case r >= 4:
		set("left_hand_curve_small", "left_hand_curve", "left_hand_curve_large", "right_hand_curve_large", "right_hand_curve",
			"right_hand_curve_small", "s_bend_left", "slope_down", "slope_up")
	}
	if st.Gradient != "level" && st.Gradient != "" { // getUnusedTrackPieces / getUnusedRoadPieces
		set("left_hand_curve_very_small", "left_hand_curve", "left_hand_curve_large", "right_hand_curve_large", "right_hand_curve",
			"right_hand_curve_very_small", "s_bend_dual_track_left", "s_bend_left", "s_bend_right", "s_bend_dual_track_right")
		if st.IsRoad || st.Traits&TraitSlopedCurve == 0 {
			set("left_hand_curve_small", "right_hand_curve_small")
		}
	}
	if st.IsRoad {
		switch st.Piece {
		case "left_hand_curve_very_small", "right_hand_curve_very_small", "left_hand_curve_small", "right_hand_curve_small", "turnaround":
			set(slopes...)
		}
	} else {
		switch st.Piece {
		case "straight", "turnaround", "":
		case "left_hand_curve_small", "right_hand_curve_small": // getUnusedTrackSlopes
			if st.Traits&(TraitSlope|TraitSlopedCurve) == 0 {
				set("slope_down", "slope_up")
			}
			if st.Traits&(TraitSteepSlope|TraitSlopedCurve) == 0 {
				set("steep_slope_down", "steep_slope_up")
			}
		default:
			set(slopes...)
		}
	}
	return d
}

// TrackButtons is activateSelectedTrackWidgets' layout for a track: the
// visible piece and gradient buttons with their positions.
func TrackButtons(traits uint16, rotation uint8) []ConstructionButton {
	dl, dr, _, _ := construct.DualTrackButtons(rotation)
	var out []ConstructionButton
	vs := traits&TraitVerySmallCurve != 0
	for _, b := range constructionButtons {
		show := true
		switch b.Name {
		case "left_hand_curve_very_small", "right_hand_curve_very_small":
			show = vs
		case "left_hand_curve_large", "right_hand_curve_large":
			show = traits&TraitLargeCurve != 0
		case "left_hand_curve", "right_hand_curve":
			show = traits&TraitNormalCurve != 0
		case "left_hand_curve_small", "right_hand_curve_small":
			show = traits&TraitSmallCurve != 0
		case "s_bend_dual_track_left", "s_bend_dual_track_right":
			show = traits&TraitOneSided != 0
			// Their images follow the heading (activateSelectedTrackWidgets).
			if b.Name == "s_bend_dual_track_left" {
				b.Image = dl
			} else {
				b.Image = dr
			}
		case "slope_down", "slope_up":
			show = traits&TraitSlope != 0
		case "steep_slope_down", "steep_slope_up":
			show = traits&TraitSteepSlope != 0
		}
		if !show {
			continue
		}
		if vs { // very small curves take the outer slots, the others move in
			switch b.Name {
			case "left_hand_curve_small":
				b.X = 25
			case "right_hand_curve_small":
				b.X = 91
			case "left_hand_curve":
				b.X = 47
			case "right_hand_curve":
				b.X = 69
			}
		}
		out = append(out, b)
	}
	return out
}

// DrawConstructionTab draws the construction tab's buttons inside the frame f
// (ImageButton::draw: an activated button gets an inset background in the
// secondary colour, every visible button its image recoloured to that colour).
// PARTIAL: the bridge dropdown, the construct/preview area (Wt3Widget with the
// track piece drawn by the paint code), remove/rotate, hover.
func DrawConstructionTab(screen *ebiten.Image, f *ConstructionFrame, st ConstructionTabState) {
	if globalG1Font == nil {
		return
	}
	g1 := globalG1Font.g1
	sec, err := g1.GetPaletteMap(int(f.SkinColour))
	if err != nil {
		return
	}
	draw8(screen, f.X, f.Y, ConstructionW, ConstructionH, func(rt *gfx8.RenderTarget) {
		// The construct area (Wt3Widget 3,145 132×100): a raised inset in the
		// window colour — while hovering it is the tool's widget
		// (toolSet(self, construct): Window::draw's tool_widget), activated:
		// the border inset; the piece preview is drawn into it.
		var constructFlags int
		if st.Hover && st.Tool == 0 {
			constructFlags = gfx8.InsetBorderInset
		}
		gfx8.FillRectInset(rt, 3, 145, 3+132-1, 145+100-1, gfx8.InsetColour{Map: sec}, constructFlags)
		if st.Preview != nil {
			drawClipped(rt, 4, 146, 132, 100, st.Preview)
		}
		// Bottom row: Copy, Paste (Buttons), Remove (only while extending),
		// Rotate (rotate_object while placing the first piece, else
		// construction_new_position).
		// Copy and Paste are drawn activated while they are the tool
		// (ButtonWidget::draw: borderInset; paste's activated too).
		copyFlags, pasteFlags := 0, 0
		if st.Hover && st.Tool == 1 {
			copyFlags = gfx8.InsetBorderInset
		}
		if st.Hover && st.Tool == 2 {
			pasteFlags = gfx8.InsetBorderInset
		}
		gfx8.FillRectInset(rt, 3, 248, 3+33-1, 248+24-1, gfx8.InsetColour{Map: sec}, copyFlags)
		gfx8.FillRectInset(rt, 36, 248, 36+37-1, 248+24-1, gfx8.InsetColour{Map: sec}, pasteFlags)
		icons := [][3]int{{111, 248, imgConstructionNewPosition}}
		if st.Hover {
			icons[0][2] = imgRotateObject
		} else {
			icons = append(icons, [3]int{72, 248, imgConstructionRemove})
		}
		for _, ic := range icons {
			if sp, err := gfx8.Decode(&g1.Elements[ic[2]]); err == nil {
				gfx8.DrawSpriteNoise(rt, sp, ic[0], ic[1], gfx8.OpFor(sp, true, false), sec, nil)
			}
		}
		// The bridge box (dropdownWidgets 40,123 58×20), shown when a bridge
		// is available while placing the first piece or while the ghost needs
		// a bridge (activateSelectedTrackWidgets), with the bridge's image at
		// (left + 2, top + 1) in the company colour.
		if st.bridgeBox() {
			gfx8.FillRectInset(rt, 40, 123, 40+58-1, 123+20-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
			gfx8.FillRectInset(rt, 40+58-12, 124, 40+58-12+11-1, 124+10-1, gfx8.InsetColour{Map: sec}, 0)
			if st.BridgeImage < len(g1.Elements) {
				if sp, err := gfx8.Decode(&g1.Elements[st.BridgeImage]); err == nil {
					prim, _ := g1.GetPaletteMap(int(st.Company))
					gfx8.DrawSpriteNoise(rt, sp, 40+2, 123+1, gfx8.OpFor(sp, prim != nil, false), prim, nil)
				}
			}
		}
		disabled := st.Disabled()
		for _, b := range st.Buttons() {
			if b.Name == st.Piece || b.Name == st.Gradient {
				gfx8.FillRectInset(rt, b.X, b.Y, b.X+b.W-1, b.Y+b.H-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset)
			}
			if sp, err := gfx8.Decode(&g1.Elements[b.Image]); err == nil {
				if disabled[b.Name] { // ImageButton's disabled image: solid, shade 6 at (1, 1) under shade 4
					drawDisabledImage(rt, sp, b.X, b.Y, sec)
				} else {
					gfx8.DrawSpriteNoise(rt, sp, b.X, b.Y, gfx8.OpFor(sp, true, false), sec, nil)
				}
			}
		}
	})
	// Button labels (Label::draw centred, opaque window colour).
	pal := g1.GetPalette()
	text := pal[gfx8.Shade(sec, 9)]
	// drawCostString: "Build this..." centred at the construct widget's midX,
	// its bottom - 23, while extending (not while placing the first piece);
	// 11 px below, build_cost "{COLOUR WINDOW_2}Cost: {COLOUR BLACK}{CURRENCY32}"
	// when there is a cost. PARTIAL: the cost is the piece's own
	// (construct.TrackPieceCost); CreateTrack's clearing, bridges, tunnels
	// and mods aren't added yet.
	const midX, y = (3 + 3 + 132 - 1) / 2, 145 + 100 - 1 - 23
	if !st.Hover {
		build := i18n.Label(i18n.BuildThis)
		bw, _ := MeasureTextBold(build)
		DrawTextBold(screen, build, f.X+midX-bw/2, f.Y+y, text)
	}
	if st.Cost != 0 {
		label, amount := buildCostLabel(), L.Currency48(st.Cost)
		lw, _ := MeasureTextBold(label)
		aw, _ := MeasureTextBold(amount)
		x := f.X + midX - (lw+aw)/2
		DrawTextBold(screen, label, x, f.Y+y+11, text)
		DrawTextBold(screen, amount, x+lw, f.Y+y+11, pal[paletteBlack0])
	}
	if st.bridgeBox() { // the bridge box's ▼
		arrow := string(rune(170))
		aw, _ := MeasureTextBold(arrow)
		DrawTextBold(screen, arrow, f.X+40+58-12+(11-1)/2-aw/2, f.Y+124, pal[paletteBlack0])
	}
	for _, l := range []struct {
		x, w int
		s    string
	}{{3, 33, i18n.Label(i18n.ConstructionCopy)}, {36, 37, i18n.Label(i18n.ConstructionPaste)}} {
		fnt := FitFont(l.s, G1FontMediumBold, l.w-2) // a longer translation steps down a font (textfit.go)
		tw := MeasureTextFont(l.s, fnt)
		DrawTextFit(screen, l.s, G1FontMediumBold, f.X+l.x+(l.w-1)/2-tw/2, f.Y+248+6, l.w-2, text)
	}
}

// Construction tab image ids (ImageIds.h).
const (
	imgConstructionRemove      = 2361
	imgConstructionNewPosition = 2362
	imgRotateObject            = 2365

	imgConstructionRightTurnaround = 2359
	imgConstructionLeftTurnaround  = 2360
)

// ConstructionHit returns the construction tab widget under (rx, ry) relative
// to the window: a piece/gradient button name, "remove", "rotate", "construct",
// "copy", "paste", or "" (tabs and the close button are the caller's).
func ConstructionHit(rx, ry int, st ConstructionTabState) string {
	in := func(x, y, w, h int) bool { return rx >= x && rx < x+w && ry >= y && ry < y+h }
	for _, b := range st.Buttons() {
		if in(b.X, b.Y, b.W, b.H) {
			return b.Name
		}
	}
	switch {
	case st.bridgeBox() && in(40, 123, 58, 20):
		return "bridge" // the bridge box (bridge_dropdown opens the list)
	case in(3, 145, 132, 100):
		return "construct"
	case in(111, 248, 24, 24):
		return "rotate"
	case !st.Hover && in(72, 248, 39, 24):
		return "remove"
	case in(3, 248, 33, 24):
		return "copy"
	case in(36, 248, 37, 24):
		return "paste"
	}
	return ""
}

// drawClipped is Gfx::clipRenderTarget(rt, (x, y, w × h)): draw paints on a
// target of its own holding that part of rt (what lies outside rt stays 0),
// copied back into rt afterwards.
func drawClipped(rt *gfx8.RenderTarget, x, y, w, h int, draw func(*gfx8.RenderTarget)) {
	sub := gfx8.NewRenderTarget(w, h)
	each := func(f func(src, dst int)) {
		for j := 0; j < h; j++ {
			if y+j < 0 || y+j >= rt.Height {
				continue
			}
			for i := 0; i < w; i++ {
				if x+i >= 0 && x+i < rt.Width {
					f((y+j)*rt.Width+x+i, j*w+i)
				}
			}
		}
	}
	each(func(src, dst int) { sub.Bits[dst] = rt.Bits[src] })
	draw(sub)
	each(func(src, dst int) { rt.Bits[src] = sub.Bits[dst] })
}

// bridgeBox is activateSelectedTrackWidgets' bridge / bridge_dropdown shown:
// a bridge selected, and hovering or the ghost on a bridge (byte_1136076 & 1).
func (st ConstructionTabState) bridgeBox() bool {
	return st.BridgeImage >= 0 && (st.Hover || st.GhostBridge)
}

// buildCostLabel is build_cost's label: the string up to its {COLOUR BLACK}
// ("Cost: "), in the current language.
func buildCostLabel() string {
	return stripCodes(strings.SplitN(i18n.Str(i18n.BuildCost), "{COLOUR BLACK}", 2)[0])
}
