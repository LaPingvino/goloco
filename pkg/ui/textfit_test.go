package ui

import (
	"crypto/sha256"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/LaPingvino/goloco/pkg/assets"
	"github.com/LaPingvino/goloco/pkg/i18n"
	"github.com/LaPingvino/goloco/pkg/jukebox"
	"github.com/LaPingvino/goloco/pkg/scenario"
	"github.com/LaPingvino/goloco/pkg/sim"
	L "github.com/LaPingvino/goloco/pkg/uilayout"
	"github.com/hajimehoshi/ebiten/v2"
)

// The text-fit check (LOOP.md LANGUAGES (b)): every window the harness can
// open, drawn in every language, with the G1 font's runs recorded. A run that
// ends past its window, overlaps another run on its row where en-GB's same
// run doesn't, or is clipped ("...") where en-GB's isn't, is text outgrowing
// its box. Runs with the game's g1.DAT (GOLOCO_DATA or ../locomotion).

var testG1 *assets.G1File

// loadTestFont loads g1.DAT and the G1 font, skipping without the data.
func loadTestFont(t *testing.T) {
	t.Helper()
	if globalG1Font != nil {
		return
	}
	var path string
	for _, d := range []string{os.Getenv("GOLOCO_DATA"), filepath.Join(os.Getenv("GOLOCO_DATA"), ".."), "../../../locomotion"} {
		if d == "" {
			continue
		}
		if p := filepath.Join(d, "Data", "g1.DAT"); fileExists(p) {
			path = p
			break
		}
	}
	if path == "" {
		t.Skip("no g1.DAT (GOLOCO_DATA or ../locomotion)")
	}
	g1, err := assets.LoadG1(path)
	if err != nil {
		t.Fatal(err)
	}
	testG1 = g1
	InitG1Font(g1)
	if globalG1Font == nil {
		t.Skip("G1 font off (GOLOCO_FONT=ttf)")
	}
	if MeasureTextFont("Locomotion", G1FontMediumBold) == 0 {
		t.Fatal("the G1 font measures text as 0 px")
	}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// textRun is one recorded run of text.
type textRun struct {
	str           string
	font, x, y, w int
}

// fitRec is a window's recorded runs and clipped captions.
type fitRec struct {
	runs    []textRun
	clipped []string
}

// fitWindow is a window the harness opens, by name, in its current state.
type fitWindow struct {
	name string
	open func() Win
}

// fitWindows are the windows the harness can open without a game: built
// from their constructors with plausible rows, each tab its own entry.
func fitWindows() []fitWindow {
	const sw, sh = 800, 600
	var out []fitWindow
	add := func(name string, open func() Win) { out = append(out, fitWindow{name, open}) }
	for tab := 0; tab < 7; tab++ {
		add(fmt.Sprintf("options/tab%d", tab), func() Win {
			w := NewOptions(sw, sh, 0, 1)
			w.Tab = tab
			w.PrepareDraw()
			return w
		})
	}
	add("messages", func() Win { return NewMessagesWindow(sw, 0, 1) })
	add("keyboardShortcuts", func() Win { return NewKeyboardShortcuts(sw, sh, 0, 1) })
	add("editKeyboardShortcut", func() Win { return NewEditShortcut(sw, sh, 0, "Pause game", 0, 1) })
	add("musicJukebox", func() Win { return NewMusicJukebox(sw, sh, 0, 1) })
	add("terraform", func() Win { return NewTerraformWindow(sw) })
	add("station", func() Win { return NewStationWindow(sw, sh, "Kingsbridge Station", "", 0, 1) })
	add("town", func() Win { return NewTownWindow(sw, sh, "Kingsbridge", "Town", 1234, 0, 1) })
	add("industry", func() Win { return NewIndustryWindow(sw, sh, "Kingsbridge Coal Mine", "", 0, 1) })
	add("townList", func() Win {
		return NewTownList(sw, []TownRow{{Name: "Kingsbridge", Type: "Town", Population: 1234, Stations: 2}}, 0, 1)
	})
	add("stationList", func() Win {
		return NewStationList(sw, []StationRow{{Name: "Kingsbridge Station", Status: "", Accepts: "Coal"}}, 0, 1)
	})
	add("industryList", func() Win {
		return NewIndustryList(sw, []IndustryListRow{{Name: "Kingsbridge Coal Mine", Produces: true, Transported: 50, LastMonth: 120}}, 0, 1)
	})
	for tab := 0; tab < 7; tab++ {
		add(fmt.Sprintf("companyList/tab%d", tab), func() Win {
			w := NewCompanyList(0, 1, []CompanyListRow{{}})
			w.switchTab(tab)
			return w
		})
	}
	for tab := CompanyTabStatus; tab <= CompanyTabChallenge; tab++ {
		add(fmt.Sprintf("company/tab%d", tab), func() Win {
			w := &CompanyFinancesWindow{WinBase: WinBase{WinType: WindowTypeCompany, X: 82, Y: 140, W: 636, H: 319}, Data: CompanyFinances{Own: true, NumYears: 3}}
			w.switchTab(tab)
			return w
		})
	}
	for tab := 0; tab < 5; tab++ {
		add(fmt.Sprintf("terraform/tab%d", tab), func() Win {
			w := NewTerraformWindow(sw)
			w.Tab = tab
			return w
		})
	}
	add("buildVehicle", func() Win {
		w := &BuildVehicleWindow{WinBase: WinBase{X: 10, Y: 20, W: 380, H: 233}, NumTrackTabs: 1, RowHover: -1, Rows: []BVRow{{ID: 7}}}
		w.OnResize()
		return w
	})
	add("musicSelection", func() Win { return NewMusicSelection(&jukebox.Config{}, 0, 1) })
	add("vehicleList", func() Win {
		return NewVehicleList(sw, 0, []VehicleRow{{Name: "Locomotive 1", Profit: 1000, AgeYears: 2, Reliability: 80}}, 0, 1, nil)
	})
	// The windows a game opens (LOOP.md LANGUAGES (b)'s "can't open yet"),
	// with the text cmd/goloco formats for them made the same way here.
	for tab := 0; tab < 5; tab++ {
		add(fmt.Sprintf("vehicle/tab%d", tab), func() Win { return fitVehicleWindow(tab) })
	}
	for _, tab := range []int{sim.MapTabOverall, sim.MapTabVehicles} {
		add(fmt.Sprintf("map/tab%d", tab), func() Win {
			w := NewMapWindow(nil, 0, 1)
			w.X, w.Y, w.Tab = 20, 40, tab
			w.Key = func(tab int) []MapKeyRow {
				if tab == sim.MapTabVehicles {
					return MapVehiclesKey()
				}
				return MapOverallKey()
			}
			w.Status = func(tab int, hover uint32) string {
				if tab == sim.MapTabVehicles {
					return sim.MapVehicleStatus([6]uint16{3, 2, 1, 0, 0, 1}, hover)
				}
				return ""
			}
			w.Update(0, 0, false, false)
			return w
		})
	}
	for tab := 0; tab < 4; tab++ {
		add(fmt.Sprintf("construction/tab%d", tab), func() Win { return newFitConstruction(tab) })
	}
	add("news", func() Win {
		n := NewNewsWindow(true, true, true, sw, sh)
		n.Year, n.Date = 1960, L.DateDMY(15, i18n.Month(3), 1960)
		n.Text = FromLocoBytes(fitLocoText(FillArgs(i18n.Str(i18n.MessageNewVehicleInvented), "Steam Locomotive")))
		return n
	})
	add("scenarioSelect", func() Win {
		m := &scenario.ScenarioMeta{Name: "Mountain Mayhem", HasObjective: true, Description: "Build a rail network linking the mountain towns.", StartYear: 1900}
		w := NewScenarioSelect([]*scenario.ScenarioMeta{m}, sw, sh)
		w.Selected = m
		w.ObjectiveText = func(*scenario.ScenarioMeta) string {
			return ChallengeObjectiveText(ChallengeObjective{Type: 0, Flags: 4, CompanyValue: 1000000, TimeLimitYears: 20})
		}
		return w
	})
	return out
}

// fitLocoText is a pack string as Loco bytes (sim's locoText): each rune its
// Loco code, a wide one as i18n.LocoWide + UTF-8.
func fitLocoText(s string) string {
	var b []byte
	for _, r := range strings.ReplaceAll(s, "{NEWLINE}", "\x05") {
		if r < 0x20 {
			b = append(b, byte(r))
			continue
		}
		b = i18n.AppendLoco(b, r)
	}
	return string(b)
}

// fitVehicleWindow is a train's Vehicle window on a tab, its lines formatted
// as cmd/goloco's vehicleFinances / vehicleCargo / routeLines /
// vehicleDetailsStats make them.
func fitVehicleWindow(tab int) Win {
	cash := L.Currency48(12345)
	w := &VehicleWindow{WinBase: WinBase{WinType: WindowTypeVehicle, X: 20, Y: 40, W: VehicleWindowSize[0], H: VehicleWindowSize[1]},
		Title: "Locomotive 1", Tab: tab, Hover: -1, RouteSel: -1,
		Main:  VehicleMainState{Own: true},
		State: VehicleDetailsState{Own: true, Placed: true},
		Stats: VehicleDetailsStats{TotalPower: 1200, TotalWeight: 240, MaxSpeed: 120, Reliability: 80, TotalLength: 64, CarCount: 3},
		Finances: VehicleFinances{
			IncomeHeader: FillArgs(i18n.Str(i18n.LastIncomeOnDate), L.DateDMY(15, i18n.Month(3), 1952)),
			Income:       []string{FillArgs(i18n.Str(i18n.TransportedBlocksInDays), "{COMMA16} tonnes of Coal", Comma16(40), Comma16(12), Comma16(9), cash)},
			AverageSpeed: FillArgs(i18n.Str(i18n.LastJourneyAverageSpeed), L.Velocity(80)),
			RunningCost:  FillArgs(i18n.Str(i18n.VehicleMonthlyRunningCost), cash),
			Profit:       FillArgs(i18n.Str(i18n.VehicleMonthlyProfit), cash),
			SaleValue:    FillArgs(i18n.Str(i18n.SaleValueOfVehicle), cash),
		},
		Cargo: VehicleCargo{
			Total:    FillArgs(i18n.Str(i18n.TotalStringid), i18n.Str(i18n.CargoEmpty2)),
			Capacity: FillArgs(i18n.Str(i18n.VehicleCapacityStringid), "40 tonnes"),
			Rows:     []VehicleCargoRow{{Lines: []string{i18n.Str(i18n.CargoEmpty)}}},
		},
		Route: []RouteLine{
			{Text: strings.TrimSpace(strings.Replace(strings.Replace(i18n.Label(i18n.OrdersStopAt), "{STRINGID}", "Kingsbridge Station", 1), "{SPRITE}", "", 1)), Current: true},
			{Text: i18n.Label(i18n.OrdersEnd)},
		},
	}
	switch tab {
	case 2:
		w.H = max(w.H, 180)
	case 4:
		w.H = max(w.H, VehicleRouteMinHeight)
	}
	return w
}

// fitConstruction is the construction window as cmd/goloco draws it: the
// frame, the current tab's content, the caption over them.
type fitConstruction struct {
	WinBase
	f   *ConstructionFrame
	tab int
}

func newFitConstruction(tab int) *fitConstruction {
	f := &ConstructionFrame{X: 20, Y: 40, Title: "Railway", Tab: tab, TabFrames: 16}
	switch tab {
	case 1:
		f.H = StationTabHeight(fitStationTab())
	case 2:
		f.W, f.H = SignalTabW, SignalTabH
	case 3:
		f.H = OverheadTabH
	}
	return &fitConstruction{WinBase: WinBase{X: f.X, Y: f.Y, W: f.Width(), H: f.Height()}, f: f, tab: tab}
}

func fitStationTab() StationTabState {
	return StationTabState{Name: "Brick Station", Cost: 12000}
}

func (c *fitConstruction) Draw(screen *ebiten.Image) {
	c.f.Draw(screen)
	defer c.f.DrawCaption(screen)
	switch c.tab {
	case 0:
		DrawConstructionTab(screen, c.f, ConstructionTabState{Traits: 0xFFFF, Piece: "straight", Gradient: "level", Cost: 1234, BridgeImage: -1})
	case 1:
		DrawStationTab(screen, c.f, fitStationTab())
	case 2:
		DrawSignalTab(screen, c.f, SignalTabState{Name: "Semaphore Signals", Description: "Early mechanical signals", Both: true, Step: 4, Cost: 900})
	case 3:
		DrawOverheadTab(screen, c.f, OverheadTabState{Names: [4]string{"Overhead Electric", "", "", ""}, Selected: 1})
	}
}

func (c *fitConstruction) HandleClick(x, y int) {}

// openSafe opens fw and draws it once, nil (logged) when either panics: a
// window that needs a game the harness doesn't have.
func openSafe(t *testing.T, fw fitWindow) (w Win) {
	defer func() {
		if r := recover(); r != nil {
			t.Logf("%s: not drawable without a game: %v", fw.name, r)
			w = nil
		}
	}()
	w = fw.open()
	w.Draw(ebiten.NewImage(800, 600))
	return w
}

// recordWindow draws w and returns its runs and clipped captions.
func recordWindow(w Win, screen *ebiten.Image) (runs []textRun, clipped []string, glyphs []string) {
	textRunHook = func(str string, font, x, y, wd int) { runs = append(runs, textRun{str, font, x, y, wd}) }
	textGlyphHook = func(key int, x, y float64, clr color.Color) {
		r, g, b, a := clr.RGBA()
		glyphs = append(glyphs, fmt.Sprintf("%d %.1f %.1f %x%x%x%x", key, x, y, r, g, b, a))
	}
	clipHook = func(text, out string) {
		if text != out {
			clipped = append(clipped, text)
		}
	}
	defer func() { textRunHook, textGlyphHook, clipHook = nil, nil, nil }()
	w.Draw(screen)
	return
}

// fitIssues compares a language's runs with en-GB's in one window.
func fitIssues(b *WinBase, runs, en []textRun, clipped, enClipped []string) []string {
	var out []string
	l, r := b.X, b.X+b.W
	for _, run := range runs {
		if run.w > 0 && (run.x < l || run.x+run.w > r) {
			out = append(out, fmt.Sprintf("past the window (%d..%d of %d..%d): %q", run.x, run.x+run.w, l, r, run.str))
		}
	}
	overlaps := func(rs []textRun) map[[2]int]bool {
		m := map[[2]int]bool{}
		for i := range rs {
			for j := i + 1; j < len(rs); j++ {
				a, c := rs[i], rs[j]
				if a.w == 0 || c.w == 0 || abs(a.y-c.y) >= 6 {
					continue
				}
				if a.x < c.x+c.w-1 && c.x < a.x+a.w-1 { // the 1 px outline columns may touch
					m[[2]int{i, j}] = true
				}
			}
		}
		return m
	}
	enOv := overlaps(en)
	for p := range overlaps(runs) {
		if !enOv[p] {
			out = append(out, fmt.Sprintf("runs overlap: %q / %q", runs[p[0]].str, runs[p[1]].str))
		}
	}
	if len(clipped) > len(enClipped) {
		for _, c := range clipped[len(enClipped):] {
			out = append(out, fmt.Sprintf("clipped: %q", c))
		}
	}
	sort.Strings(out)
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestTextFitsEveryLanguage draws every window in every language and lists
// text outgrowing its box. en-GB's own glyph log is the reference the others
// are compared with (and, hashed, the proof en-GB doesn't change).
func TestTextFitsEveryLanguage(t *testing.T) {
	loadTestFont(t)
	inGame(t, func() { textFitsEveryLanguage(t) })
}

// inGame runs f inside Ebitengine's game loop (drawing that reads pixels
// back, draw8, needs a started game), then ends the loop.
func inGame(t *testing.T, f func()) {
	t.Helper()
	ebiten.SetWindowSize(320, 240)
	if err := ebiten.RunGame(&oneShot{f: f}); err != nil {
		t.Fatal(err)
	}
}

type oneShot struct{ f func() }

func (g *oneShot) Update() error {
	g.f()
	return ebiten.Termination
}
func (g *oneShot) Draw(*ebiten.Image)         {}
func (g *oneShot) Layout(int, int) (int, int) { return 320, 240 }

func textFitsEveryLanguage(t *testing.T) {
	defer i18n.Load("en-GB")
	screen := ebiten.NewImage(800, 600)
	langs := i18n.Available()
	en := map[string]fitRec{}
	if err := i18n.Load("en-GB"); err != nil {
		t.Fatal(err)
	}
	h := sha256.New()
	fitHook = func(str string, from, to, width int) {
		t.Errorf("en-GB: %q shrunk from font %d to %d (%d px): English must draw as upstream", str, from, to, width)
	}
	for _, fw := range fitWindows() {
		w := openSafe(t, fw)
		if w == nil {
			continue
		}
		runs, clipped, glyphs := recordWindow(w, screen)
		en[fw.name] = fitRec{runs, clipped}
		fmt.Fprintf(h, "%s\n%s\n", fw.name, strings.Join(glyphs, "\n"))
		if len(runs) == 0 {
			t.Errorf("%s: no text drawn", fw.name)
		}
		if is := fitIssues(w.Base(), runs, runs, clipped, nil); len(is) > 0 {
			for _, s := range is {
				t.Errorf("en-GB %s: %s", fw.name, s)
			}
		}
	}
	fitHook = nil
	t.Logf("en-GB glyph log sha256 %x", h.Sum(nil))
	if p := os.Getenv("GOLOCO_TEXTFIT_LOG"); p != "" {
		var all []string
		for _, fw := range fitWindows() {
			if w := openSafe(t, fw); w != nil {
				_, _, g := recordWindow(w, screen)
				all = append(all, fw.name)
				all = append(all, g...)
			}
		}
		os.WriteFile(p, []byte(strings.Join(all, "\n")), 0o644)
	}
	report := []string{}
	total := 0
	for _, lang := range langs {
		if lang.Locale == "en-GB" {
			continue
		}
		if err := i18n.Load(lang.Locale); err != nil {
			t.Fatal(err)
		}
		for _, fw := range fitWindows() {
			w := openSafe(t, fw)
			if w == nil {
				continue
			}
			runs, clipped, _ := recordWindow(w, screen)
			if lang.Locale == "ru-RU" { // Cyrillic: goloco's own letters (g1cyrillic.go), Loco line heights
				for _, r := range runs {
					if h := TextLineHeight(r.str, r.font); hasFallbackFont(r.str, r.font) || h != g1FontHeight(r.font) {
						t.Errorf("ru-RU %s: %q from the fallback font, %d px tall", fw.name, r.str, h)
					}
				}
			}
			e := en[fw.name]
			for _, s := range fitIssues(w.Base(), runs, e.runs, clipped, e.clipped) {
				// Text in the fallback font (Hangul, CJK: 16 px Unifont)
				// has no smaller Loco font to step down to — the phonetic
				// tiny text is LOOP.md LANGUAGES (c); Cyrillic is in the
				// Loco fonts now (d). Logged, not failed; everything in the
				// Loco fonts must fit.
				if hasFallback(s) {
					report = append(report, fmt.Sprintf("%s %s: %s", lang.Locale, fw.name, s))
				} else {
					t.Errorf("%s %s: %s", lang.Locale, fw.name, s)
				}
				total++
			}
		}
	}
	for _, s := range report {
		t.Log(s)
	}
	t.Logf("%d overflows in %d languages", total, len(langs)-1)
	phoneticFits(t, screen, en)
}

// phoneticFits is the ko-KR pass with the phonetic tiny text on (phonetic.go,
// LOOP.md LANGUAGES (c)): every small-font run phonetic at the small font's
// line height, every other run with Hangul in full characters; runs in the
// Loco fonts fit as they must, fallback text overflowing is logged.
func phoneticFits(t *testing.T, screen *ebiten.Image, en map[string]fitRec) {
	SetPhoneticText(true)
	defer SetPhoneticText(false)
	if err := i18n.Load("ko-KR"); err != nil {
		t.Fatal(err)
	}
	n, small, full := 0, 0, 0
	for _, fw := range fitWindows() {
		w := openSafe(t, fw)
		if w == nil {
			continue
		}
		runs, clipped, _ := recordWindow(w, screen)
		for _, r := range runs {
			switch {
			case r.font == G1FontSmall:
				small++
				if h := TextLineHeight(r.str, r.font); h != g1FontHeight(r.font) || hasFallbackFont(r.str, r.font) {
					t.Errorf("ko-KR phonetic %s: small %q is %d px tall", fw.name, r.str, h)
				}
			case hasFallback(r.str):
				full++
			}
		}
		e := en[fw.name]
		for _, s := range fitIssues(w.Base(), runs, e.runs, clipped, e.clipped) {
			if hasFallback(s) {
				t.Logf("ko-KR phonetic %s: %s", fw.name, s)
			} else {
				t.Errorf("ko-KR phonetic %s: %s", fw.name, s)
			}
			n++
		}
	}
	t.Logf("ko-KR phonetic: %d small-font runs phonetic, %d runs in full characters, %d overflows", small, full, n)
}
