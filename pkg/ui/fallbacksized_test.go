package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/LaPingvino/goloco/pkg/i18n"
	L "github.com/LaPingvino/goloco/pkg/uilayout"
	"github.com/hajimehoshi/ebiten/v2"
)

// A sized fallback font in miniature: 日 as Ark Pixel 10 px draws it (BBX
// 7 9 1 -1, 8 rows above the baseline, 1 below) and a taller glyph (BBX 3
// 11 0 -1) that gets a cell of its own.
const testSizedBDF = `STARTFONT 2.1
FONTBOUNDINGBOX 10 14 0 -3
CHARS 3
STARTCHAR u65E5
ENCODING 26085
DWIDTH 10 0
BBX 7 9 1 -1
BITMAP
FE
82
82
82
FE
82
82
82
FE
ENDCHAR
STARTCHAR u6708
ENCODING 26376
DWIDTH 10 0
BBX 7 9 1 -1
BITMAP
FE
82
82
FE
82
82
FE
82
86
ENDCHAR
STARTCHAR u4E28
ENCODING 20008
DWIDTH 4 0
BBX 3 11 0 -1
BITMAP
40
40
40
40
40
40
40
40
40
40
40
ENDCHAR
ENDFONT
`

// TestSizedFallbackFont: a sized font's cell is its CJK ink box (9 rows, 8
// above the baseline), its lines 11 px; a glyph past the box keeps all its
// rows; a rune it lacks comes from Unifont; large never uses it.
func TestSizedFallbackFont(t *testing.T) {
	sized := newSizedFace(parseBDF(strings.NewReader(testSizedBDF)))
	if sized.ascent != 8 || sized.cell != 9 {
		t.Fatalf("sized metrics: ascent %d cell %d, want 8 9", sized.ascent, sized.cell)
	}
	defer setFallbackSource(nil)
	uni := parseBDF(strings.NewReader(testBDF))
	uni['あ'] = uni['日'] // a rune the sized font lacks
	setFallbackFonts(uni, sized, nil)
	ri := fallbackFor('日', G1FontMediumNormal)
	if ri == nil || ri.lineH != 11 || ri.baseline != 9 || ri.advance != 10 {
		t.Fatalf("medium 日: %+v", ri)
	}
	if b, _ := sized.src.glyphIn('日', 9, 8); !strings.HasPrefix(bitsString(b), ".#######..\n.#.....#..\n") || len(b.rows) != 9 {
		t.Errorf("medium 日 rows:\n%s", bitsString(b))
	}
	if g := fallbackFor('丨', G1FontMediumBold); g == nil || g.lineH != 13 || g.baseline != 11 {
		t.Errorf("tall glyph: %+v, want its own 11-row cell", g)
	}
	if g := fallbackFor('日', G1FontLarge); g == nil || g.lineH != fallbackLineH || g.baseline != fallbackBaseline {
		t.Errorf("large 日: %+v, want Unifont's", g)
	}
	if g := fallbackFor('あ', G1FontMediumNormal); g == nil || g.lineH != fallbackLineH {
		t.Errorf("あ (not in the sized font): %+v, want Unifont's", g)
	}
	if g := fallbackFor('日', G1FontSmall); g == nil || g.lineH != fallbackLineH {
		t.Errorf("small 日 without a small sized font: %+v, want Unifont's", g)
	}
	if h := TextLineHeight("日月", G1FontMediumNormal); h != 11 {
		t.Errorf("TextLineHeight 日月 medium = %d, want 11", h)
	}
	if h := TextLineHeight("日あ", G1FontMediumNormal); h != fallbackLineH {
		t.Errorf("TextLineHeight 日あ medium = %d, want Unifont's %d (the tallest glyph)", h, fallbackLineH)
	}
}

// cjkCandidate is a sized font set to compare: medium and small paths, ""
// for Unifont.
type cjkCandidate struct{ name, medium, small string }

// TestCJKFontSheets draws the same windows in ja-JP, zh-CN and ko-KR with
// several fallback fonts and saves comparison sheets at 2× (LOOP.md
// LANGUAGES (e)): GOLOCO_CJK_SHEETS=dir, GOLOCO_CJK_FONTS=
// "name=medium.bdf[+small.bdf];…" ("Unifont" with no path is the reference;
// a candidate without +small serves small too). Per candidate and language:
// TestTextFitsEveryLanguage's overflow count and the line heights drawn, in
// dir/stats.txt. Run alone (one game loop per test binary).
func TestCJKFontSheets(t *testing.T) {
	dir := os.Getenv("GOLOCO_CJK_SHEETS")
	if dir == "" {
		t.Skip("GOLOCO_CJK_SHEETS not set")
	}
	loadTestFont(t)
	var cands []cjkCandidate
	for _, spec := range strings.Split(os.Getenv("GOLOCO_CJK_FONTS"), ";") {
		name, paths, _ := strings.Cut(strings.TrimSpace(spec), "=")
		if name == "" {
			continue
		}
		med, small, ok := strings.Cut(paths, "+")
		if !ok {
			small = med
		}
		cands = append(cands, cjkCandidate{name, med, small})
	}
	if len(cands) == 0 {
		t.Fatal("GOLOCO_CJK_FONTS: no candidates")
	}
	langs := strings.Split(os.Getenv("GOLOCO_CJK_LANGS"), ",")
	if langs[0] == "" {
		langs = []string{"ja-JP", "zh-CN", "ko-KR"}
	}
	unifont := findFallbackSource()
	if unifont == nil {
		t.Fatal("no Unifont: the reference and the fallback for missing runes")
	}
	defer setFallbackSource(nil)
	defer i18n.Load("en-GB")
	faces := map[string]*sizedFace{}
	face := func(p string) *sizedFace {
		if p == "" {
			return nil
		}
		if f, ok := faces[p]; ok {
			return f
		}
		f := loadSizedFace(p)
		if f == nil {
			t.Fatalf("%s: not loaded", p)
		}
		faces[p] = f
		return f
	}
	os.MkdirAll(dir, 0o755)
	var stats strings.Builder
	inGame(t, func() {
		screen := ebiten.NewImage(800, 600)
		setFallbackSource(unifont)
		i18n.Load("en-GB")
		en := map[string]fitRec{}
		for _, fw := range fitWindows() {
			if w := openSafe(t, fw); w != nil {
				runs, clipped, _ := recordWindow(w, screen)
				en[fw.name] = fitRec{runs, clipped}
			}
		}
		for _, lang := range langs {
			// shots[window][candidate]
			shots := map[string][]*image.RGBA{}
			var order []string
			for _, c := range cands {
				setFallbackFonts(unifont, face(c.medium), face(c.small))
				if err := i18n.Load(lang); err != nil {
					t.Fatal(err)
				}
				for _, s := range cjkShots(t, lang) {
					if _, ok := shots[s.name]; !ok {
						order = append(order, s.name)
					}
					shots[s.name] = append(shots[s.name], s.img)
				}
				fmt.Fprintf(&stats, "%s %-24s %s\n", lang, c.name, cjkFitStats(t, screen, en))
			}
			var opts, other []string
			for _, n := range order {
				if strings.HasPrefix(n, "options") {
					opts = append(opts, n)
				} else {
					other = append(other, n)
				}
			}
			for part, names := range map[string][]string{"options": opts, "other": other} {
				p := filepath.Join(dir, fmt.Sprintf("sheet-%s-%s.png", lang, part))
				saveSheet(t, p, cands, names, shots)
			}
		}
	})
	os.WriteFile(filepath.Join(dir, "stats.txt"), []byte(stats.String()), 0o644)
	t.Log("\n" + stats.String())
}

type cjkShot struct {
	name string
	img  *image.RGBA
}

// cjkShots draws the compared windows in the loaded language: the Options
// tabs, the town list and window with a renamed town, the time panel, a
// newspaper item (large: the fixed reference, always Unifont).
func cjkShots(t *testing.T, lang string) []cjkShot {
	town := map[string]string{"ja-JP": "東京", "zh-CN": "北京", "ko-KR": "서울"}[lang]
	headline := map[string]string{
		"ja-JP": "新型車両が発明されました - 「蒸気機関車」!",
		"zh-CN": "新载具发明 - “蒸汽机车”!",
		"ko-KR": "새로운 차량이 개발되었습니다 - “증기 기관차”!",
	}[lang]
	var out []cjkShot
	grab := func(name string, draw func(*ebiten.Image) image.Rectangle) {
		screen := ebiten.NewImage(800, 600)
		screen.Fill(color.RGBA{0x40, 0x50, 0x40, 255})
		r := draw(screen)
		img := image.NewRGBA(image.Rect(0, 0, 800, 600))
		screen.ReadPixels(img.Pix)
		r = r.Intersect(img.Bounds())
		sub := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
		draw2(sub, img, r.Min)
		out = append(out, cjkShot{name, sub})
	}
	win := func(name string, w Win) {
		grab(name, func(s *ebiten.Image) image.Rectangle {
			w.Draw(s) // the second draw: a stretched window's rows (rowstretch.go)
			w.Draw(s)
			b := w.Base()
			ww, wh := b.W, b.H
			if o, ok := w.(*OptionsWindow); ok { // its stretched size
				ww, wh = o.size()
			}
			return image.Rect(b.X, b.Y, b.X+ww, b.Y+wh)
		})
	}
	for _, fw := range fitWindows() {
		if strings.HasPrefix(fw.name, "options/") {
			if w := openSafe(t, fw); w != nil {
				win(fw.name, w)
			}
		}
	}
	size := i18n.Label(i18n.TownSizeTown)
	win("townList", NewTownList(800, []TownRow{
		{Name: town, Type: size, Population: 1234, Stations: 2},
		{Name: "Kingsbridge", Type: i18n.Label(i18n.TownSizeCity), Population: 23456, Stations: 5},
	}, 0, 1))
	win("town", NewTownWindow(800, 600, town, size, 1234, 0, 1))
	grab("timePanel", func(s *ebiten.Image) image.Rectangle {
		DrawTimePanel(s, TimePanelState{Date: L.DateDMY(15, i18n.Month(3), 1952), Speed: 1, Hover: -1, SkinColour: colourMutedR})
		x, y := L.TimePanelPos(800, 600)
		return image.Rect(x, y, x+L.TimePanelW, y+L.TimePanelH)
	})
	n := NewNewsWindow(true, true, true, 800, 600)
	n.Year, n.Text, n.Date = 1960, headline, L.DateDMY(15, i18n.Month(3), 1960)
	win("news", n)
	return out
}

func draw2(dst *image.RGBA, src image.Image, at image.Point) {
	draw.Draw(dst, dst.Bounds(), src, at, draw.Src)
}

// cjkFitStats is TestTextFitsEveryLanguage's count for the loaded language
// and the line heights its fallback runs draw at, per font.
func cjkFitStats(t *testing.T, screen *ebiten.Image, en map[string]fitRec) string {
	n := 0
	heights := map[string]map[int]int{}
	names := []string{G1FontMediumNormal: "medium", G1FontMediumBold: "bold", G1FontSmall: "small", G1FontLarge: "large"}
	for _, fw := range fitWindows() {
		w := openSafe(t, fw)
		if w == nil {
			continue
		}
		w.Draw(screen) // the stretched rows settle
		runs, clipped, _ := recordWindow(w, screen)
		e := en[fw.name]
		n += len(fitIssues(w.Base(), runs, e.runs, clipped, e.clipped))
		for _, r := range runs {
			if hasFallbackFont(r.str, r.font) {
				k := names[r.font]
				if heights[k] == nil {
					heights[k] = map[int]int{}
				}
				heights[k][TextLineHeight(r.str, r.font)]++
			}
		}
	}
	var hs []string
	for _, k := range []string{"medium", "bold", "small", "large"} {
		var parts []string
		for h, c := range heights[k] {
			parts = append(parts, fmt.Sprintf("%dpx×%d", h, c))
		}
		sort.Strings(parts)
		if len(parts) > 0 {
			hs = append(hs, k+" "+strings.Join(parts, ","))
		}
	}
	return fmt.Sprintf("overflows %2d  lines: %s", n, strings.Join(hs, "; "))
}

// saveSheet lays the shots out at 2×: a column per candidate (its name on
// top), a row per window.
func saveSheet(t *testing.T, path string, cands []cjkCandidate, names []string, shots map[string][]*image.RGBA) {
	const gap, head = 8, 14
	colW := make([]int, len(cands))
	rowH := make([]int, len(names))
	for i, n := range names {
		for c, img := range shots[n] {
			colW[c] = max(colW[c], img.Bounds().Dx())
			rowH[i] = max(rowH[i], img.Bounds().Dy())
		}
	}
	w, h := gap, head+gap
	for _, cw := range colW {
		w += cw + gap
	}
	for _, rh := range rowH {
		h += rh + gap
	}
	sheet := ebiten.NewImage(w, h)
	sheet.Fill(color.RGBA{0x20, 0x20, 0x20, 255})
	x := gap
	for c, cand := range cands {
		DrawTextFont(sheet, cand.name, G1FontMediumBold, x, 2, color.RGBA{0xff, 0xff, 0xff, 255})
		y := head + gap
		for i, n := range names {
			if c < len(shots[n]) {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(x), float64(y))
				sheet.DrawImage(ebiten.NewImageFromImage(shots[n][c]), op)
			}
			y += rowH[i] + gap
		}
		x += colW[c] + gap
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sheet.ReadPixels(img.Pix)
	big := image.NewRGBA(image.Rect(0, 0, w*2, h*2))
	for py := 0; py < h*2; py++ {
		for px := 0; px < w*2; px++ {
			big.SetRGBA(px, py, img.RGBAAt(px/2, py/2))
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, big); err != nil {
		t.Fatal(err)
	}
}
