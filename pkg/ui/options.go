package ui

import (
	"fmt"
	"github.com/LaPingvino/goloco/pkg/gfx8"
	"github.com/LaPingvino/goloco/pkg/i18n"
	"github.com/LaPingvino/goloco/pkg/objects"
	L "github.com/LaPingvino/goloco/pkg/uilayout"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"strconv"
	"strings"
)

// Options — a port of Ui/Windows/Options.cpp: the common frame (caption,
// close button, panel, seven 31 px tabs, each tab with upstream's size and
// caption) and all seven tabs' widgets. Colours: the skin's
// windowTitlebarColour and windowOptionsColour.
// Working: the tabs, Audio's music group (title music, game music, the
// jukebox button) and music volume, Controls' edge scrolling.
// clickable(Options.cpp): play_title_music play_game_music open_jukebox Display only (at Config's defaults, goloco has no such
// settings yet): Display, Rendering, Regional (dropdowns don't open), Company,
// Misc, and Controls' other two checkboxes.
// PARTIAL: tab icon animation; Customize Keys opens nothing; the audio device
// dropdown (shows "Default"); goloco has only a music channel, so the
// master/effects/vehicles/interface/ambient sliders are drawn at 100% and
// inert; slider dragging (a click sets the music volume).

const (
	optW           = 366
	optSoundOff    = 49
	optSoundH      = 14 + 14 + 4 // kDeviceRowOffset + kNormalTextRowOffset + 4
	optVolOff      = optSoundOff + optSoundH + 4
	optVolH        = 16 + 3*26
	optMusicOff    = optVolOff + optVolH + 4 // kMusicGroupOffset
	optMusicH      = 14 + 14 + 14 + 4        // kPlayGameMusicRowOffset + kNormalTextRowOffset + 4
	optH           = optMusicOff + optMusicH + 4
	imgTab         = 2387
	imgTabDisplay  = 2391
	imgTabControl  = 2392
	imgTabSound    = 2393
	imgTabMisc     = 2394
	imgTabGlobe    = 2395
	imgSliderTrack = 3543
	imgSliderThumb = 3544
	optSliderRange = 80
	optThumbHalf   = 10
)

var optTabImages = [7]int{imgTabDisplay, imgTab, imgTabSound, imgTabGlobe, imgTabControl, imgTab, imgTabMisc}

// Options tabs (Common::tab).
const (
	OptTabDisplay = iota
	OptTabRendering
	OptTabAudio
	OptTabRegional
	OptTabControls
	OptTabCompany
	OptTabMisc
)

// optTabSize is each tab namespace's kWindowSize; optTabCaption() its caption
// (en-GB).
var (
	optTabSize = [7][2]int{{400, 151}, {400, 218}, {optW, optH}, {366, 167 + optSmallTextH}, {366, 144}, {420, 187}, {420, optMiscH}}

	// Controls tab checkboxes (Controls::_widgets) and the Customize Keys button.

)

// The Miscellaneous tab's goloco group, "Competing companies" (below
// upstream's autosave group, which ends at 261; the tab grows by the group
// and upstream's 4 px gap and 5 px margin): the AI the competitors run (a
// dropdown) and two steppers in ScenarioOptions' style — maximum competing
// companies and the delay before they start (StringIds 1682–1685) — each
// "Scenario's" below 0; then two dropdowns for the OpenLoco AI companies a
// loaded game brings: the setting (keep them / take them over on load) and
// the open game's own choice (as the setting / keep / take over now).
// goloco's own settings (cmd/goloco companyai.go).
const (
	optCompY    = 265
	optCompRow0 = optCompY + 15
	optCompH    = 95
	optMiscH    = optCompY + optCompH + 5
)

// optCompRows are the group's rows' y: AI, competitors, delay, loaded
// games, this game.
var optCompRows = [5]int{optCompRow0, optCompRow0 + 15, optCompRow0 + 30, optCompRow0 + 45, optCompRow0 + 60}

// The open game's choice for its OpenLoco AI companies (OnGameAIs).
const (
	GameAIsAsSetting = iota // follow the loaded-games setting at its next load
	GameAIsKeep             // keep them, whatever the setting (saved with the game)
	GameAIsTakeOver         // take them over now
)

// OptionsWindow is the window state.
type OptionsWindow struct {
	sw, sh int // the screen (NewOptions): Dropdown::show keeps lists on it
	// rows stretches the tab's rows for fallback text (rowstretch.go, N56):
	// the gaps the last frame's text needed; none for Loco-only text.
	rows rowStretch
	WinBase
	TitleColour  uint8
	Colour       uint8
	TitleMusic   bool
	MusicVolume  float64 // 0..1
	OnTitleMusic func(bool)
	// GameMusic is Config audio.playJukeboxMusic (play_game_music; the
	// jukebox button is disabled without it); OnGameMusic is its click
	// (playGameMusicOnMouseUp), OnOpenJukebox the button's.
	GameMusic     bool
	OnGameMusic   func()
	OnOpenJukebox func()
	// ShowFPS is Config::showFPS (the Display tab's show_fps checkbox);
	// OnShowFPS toggles it (Config::write).
	ShowFPS   bool
	OnShowFPS func(bool)
	// Scale is Config::scaleFactor (ScaleFactorMin … ScaleFactorMax); OnScale
	// is told the new one (displayScaleMouseDown → setWindowScaling).
	Scale      float64
	OnScale    func(float64)
	OnMusicVol func(float64)

	// Tab is the current tab (Common::tab); the window takes that tab's size.
	Tab int
	// Controls holds edgeScrolling, zoomToCursor, invertRightMouseViewPan,
	// toolbarAutoMenu (10c1e49) and toolbarButtonsCentred (2da9f6f);
	// OnControl is called with the index and new value when one is toggled.
	Controls  [5]bool
	OnControl func(i int, v bool)
	// AutosaveFrequency (months, 0 never) and AutosaveAmount (1–24) are the
	// Miscellaneous tab's Config::autosaveFrequency / autosaveAmount; their
	// On… callbacks follow a change (Config::write).
	AutosaveFrequency, AutosaveAmount int
	// MiscChecks are the Miscellaneous tab's seven checkboxes, in their order
	// (cheats menu, AI off, town growth off, breakdowns off, load penalty off,
	// station size limit off, trains reverse at signals); OnMiscCheck their toggle.
	MiscChecks                            [7]bool
	OnMiscCheck                           func(i int, v bool)
	OnAutosaveFrequency, OnAutosaveAmount func(int)
	// CompetitorAIs are goloco's AIs and CompetitorAI the competitors' ("":
	// none); Competitors and StartDelay the maximum and the delay in months
	// for a new game, -1 the scenario's. OnCompetitors follows a change.
	CompetitorAIs           []string
	CompetitorAI            string
	Competitors, StartDelay int
	OnCompetitors           func()
	// TakeOverLoaded is the loaded-games setting (told by OnCompetitors):
	// a loaded game's OpenLoco AI companies taken over by CompetitorAI.
	// GameKeepAIs is the open game's own "keep", GameOpenLocoAIs how many
	// OpenLoco AI companies it still has; OnGameAIs is told a GameAIs*
	// choice. The game row is disabled in TitleMode.
	TakeOverLoaded  bool
	GameKeepAIs     bool
	GameOpenLocoAIs int
	OnGameAIs       func(choice int)
	// OnCustomiseKeys is the Customise Keys button (openKeyboardShortcuts).
	OnCustomiseKeys func()
	// RenderChecks are the Rendering tab's checkboxes — landscapeSmoothing,
	// gridlinesOnLandscape, cashPopupRendering, showAiPlanningAsGhosts —
	// and OnRenderCheck their toggle.
	RenderChecks  [4]bool
	OnRenderCheck func(i int, v bool)

	// Regional tab: the current game's currency name and the preferred one;
	// TitleMode disables the current-currency dropdown (prepareDraw).
	CurrencyName, PreferredCurrencyName string
	// Currencies are the installed currency objects (sorted by name);
	// OnPreferredCurrency is told the DAT name chosen as preferred.
	Currencies          []objects.CurrencyChoice
	OnPreferredCurrency func(dat string)
	// Languages are the available packs (native names, sorted) and Language
	// the current one's index; OnLanguage loads the chosen one.
	// PreferredCurrency are Config's usePreferredCurrencyForNewGames and
	// usePreferredCurrencyAlways (the two checkboxes); OnPreferredToggle runs
	// after a click (preferredCurrency*MouseUp).
	PreferredCurrency [2]bool
	OnPreferredToggle func(i int, v bool)
	// OnCurrency switches the current currency object (currencyDropdown).
	OnCurrency func(dat string)
	Languages  []string
	Language   int
	OnLanguage func(i int)
	// PhoneticText is goloco's "Small text" row (phonetic.go): false full
	// characters, true phonetic; OnPhoneticText is told a choice.
	PhoneticText   bool
	OnPhoneticText func(bool)
	// OpenDropdown shows a dropdown for the window (the game's single
	// dropdown); nil: the Regional dropdowns don't open.
	OpenDropdown func(*DropdownMenu)
	// ScreenMode is Config display.mode (0 windowed, 1 fullscreen, 2
	// fullscreen window); OnScreenMode is told a new one (setDisplayMode).
	ScreenMode   int
	OnScreenMode func(int)
	// Resolution is Config display.fullscreenResolution (default 1920×1080);
	// Resolutions are getFullscreenResolutions; OnResolution is
	// resolutionDropdown (setDisplayMode fullscreen at that size).
	Resolution   [2]int
	Resolutions  [][2]int
	OnResolution func(i int)
	// FrameLimit is 0 internal speed, 1 vertical sync, 2 unrestricted
	// (uncapFPS / display.vsync); OnFrameLimit is told a new one.
	FrameLimit   int
	OnFrameLimit func(int)
	// The Rendering tab's Config (vehiclesMinScale, stationNamesMinScale:
	// 0 full … 3 eighth, default 2; constructionMarker: 0 white, 1
	// translucent). PARTIAL: goloco's renderer doesn't read them yet.
	VehiclesMinScale, StationNamesMinScale, ConstructionMarker int
	TitleMode                                                  bool
}

// Regional tab rows (Regional::_widgets): label at x 10, dropdown at x 183,
// both 173×12.
// optScreenModes() are options_mode_windowed / _fullscreen / _fullscreen_window.
func optScreenModes() []string {
	return []string{i18n.Label(i18n.OptionsModeWindowed), i18n.Label(i18n.OptionsModeFullscreen), i18n.Label(i18n.OptionsModeFullscreenWindow)}
}

// optFrameLimits are frameRateLimitInternal / Vsync / Unrestricted.
var optFrameLimits = []string{"Internal speed (default)", "Vertical sync", "Unrestricted"}

// optScales() are full_scale … eighth_scale; optMarkers() white / translucent.
var (
	// optFrameStyles are windowFrameStyleGradient / Solid / Translucent.
	optFrameStyles = []string{"Gradient (default)", "Solid colour", "Translucent colour"}
)

// The Regional tab's "Small text" row (goloco's: phonetic.go, LOOP.md N56
// option 2) under the currency checkboxes: a label and a dropdown as the
// rows above, the window taller by optSmallTextH.
const (
	optSmallTextY = 163
	optSmallTextH = 15
)

// optSmallTextItems are the row's choices: full characters, phonetic.
func optSmallTextItems() [2]string {
	return [2]string{i18n.T("options.small_text_full"), i18n.T("options.small_text_phonetic")}
}

// optRegionalRows are the Regional tab's labelled rows (Options.cpp Regional
// widgets): their y and their StringIds label (drawn in the active language).
var optRegionalRows = [5]struct {
	y     int
	label int
}{{49, i18n.OptionsLanguage}, {69, i18n.DistanceAndSpeed}, {84, i18n.Heights}, {104, i18n.CurrentGameCurrency}, {119, i18n.NewGameCurrency}}

// optDropdown draws dropdownWidgets: the ComboBox (inset, fillDarker) and the
// 11×10 Button at (x + w - 12, y + 1). The Button is drawn activated
// (borderInset) while the dropdown its press opened is up — Window::draw's
// pressedWidget in State::dropdownActive (Window.cpp, ButtonWidget.cpp);
// b is the window (nil: a window whose presses don't go through
// dropdownPress, never drawn pressed).
func optDropdown(rt *gfx8.RenderTarget, b *WinBase, x, y, w int, sec []uint8) {
	gfx8.FillRectInset(rt, x, y, x+w-1, y+12-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
	btn := dropdownButton([4]int{x, y, w, 12})
	flags := 0
	if b != nil && b.dropdownPressed(btn) {
		flags = gfx8.InsetBorderInset
	}
	gfx8.FillRectInset(rt, btn[0], btn[1], btn[0]+btn[2]-1, btn[1]+btn[3]-1, gfx8.InsetColour{Map: sec}, flags)
}

// dropdownButton is dropdownWidgets' Button for the ComboBox r: 11 × 10 at
// (x + w − 12, y + 1).
func dropdownButton(r [4]int) [4]int { return [4]int{r[0] + r[2] - 12, r[1] + 1, 11, 10} }

// The Audio tab's music group (AudioTab::_widgets): the two checkboxes and
// the jukebox button.
var (
	optTitleMusic  = [4]int{10, optMusicOff + 14, 346, 12}
	optGameMusic   = [4]int{10, optMusicOff + 28, 173, 12}
	optOpenJukebox = [4]int{236, optMusicOff + 28, 120, 12}
)

func (w *OptionsWindow) size() (int, int) {
	s := optTabSize[w.Tab]
	return s[0], s[1] + w.rows.total()
}

// NewOptions is Options::open's window: centred at the Display tab's size
// (createWindowCentred), on the Display tab.
func NewOptions(sw, sh int, titleColour, colour uint8) *OptionsWindow {
	dw, dh := optTabSize[OptTabDisplay][0], optTabSize[OptTabDisplay][1]
	return &OptionsWindow{WinBase: WinBase{WinType: WindowTypeOptions, X: (sw - dw) / 2, Y: (sh - dh) / 2, W: dw, H: dh}, TitleColour: titleColour, Colour: colour, Tab: OptTabDisplay,
		VehiclesMinScale: 2, StationNamesMinScale: 2, sw: sw, sh: sh}
}

// screenW / screenH are the screen Dropdown::show keeps its list on (Ui::width
// / height): the one the window opened on; unbounded without one.
func (w *OptionsWindow) screenW() int {
	if w.sw <= 0 {
		return 1 << 20
	}
	return w.sw
}

func (w *OptionsWindow) screenH() int {
	if w.sh <= 0 {
		return 1 << 20
	}
	return w.sh
}

func (w *OptionsWindow) in(r [4]int, px, py int) bool {
	return px >= w.X+r[0] && px < w.X+r[0]+r[2] && py >= w.Y+r[1] && py < w.Y+r[1]+r[3]
}

// dropdownPress is WinBase.Button for dropdownWidgets (r the combo box): a
// press on the button or on the combo box is the button's — findWidgetAt
// turns a combobox into the widget after it (Window.cpp). The button is then
// the pressed widget, drawn pressed while the dropdown it opens is up.
func dropdownPress(b *WinBase, r [4]int, px, py int) bool {
	rx, ry := px-b.X, py-b.Y
	if rx < r[0] || ry < r[1] || rx >= r[0]+r[2] || ry >= r[1]+r[3] {
		btn := dropdownButton(r)
		if rx < btn[0] || ry < btn[1] || rx >= btn[0]+btn[2] || ry >= btn[1]+btn[3] {
			return false
		}
	}
	btn := dropdownButton(r)
	b.PressWidget(btn)
	b.pressedHit = image.Rect(b.X+r[0], b.Y+r[1], b.X+r[0]+r[2], b.Y+r[1]+r[3])
	if b.stack != nil {
		b.stack.dropdownBtn = stackDropdownBtn{owner: b.self, r: btn, state: dropdownPending}
	}
	return true
}

// PrepareDraw is each tab's onResize: setSize(kWindowSize).
func (w *OptionsWindow) PrepareDraw() { w.W, w.H = w.size() }

func optSliderRow(i int) (lx, sx, y int) {
	y = optVolOff + 16 + 26*(i/2)
	if i%2 == 0 {
		return 12, 82, y
	}
	return 190, 260, y
}

// HandleClick is the press on the stretched layout (rowstretch.go) taken
// back to upstream's: the y mapped back, and what the press opens or
// presses moved down with its row.
func (w *OptionsWindow) HandleClick(px, py int) {
	if len(w.rows) == 0 {
		w.handleClick(px, py)
		return
	}
	up := w.rows.inv(py - w.Y)
	dy := w.rows.m(up) - up
	open := w.OpenDropdown
	if open != nil {
		w.OpenDropdown = func(d *DropdownMenu) { d.Y += dy; open(d) }
		defer func() { w.OpenDropdown = open }()
	}
	tab := w.Tab
	w.hasPressed = false
	w.handleClick(px, w.Y+up)
	if w.hasPressed {
		w.pressed = w.pressed.Add(image.Pt(0, dy))
		if !w.pressedHit.Empty() {
			w.pressedHit = w.pressedHit.Add(image.Pt(0, dy))
		}
	}
	if w.Tab != tab {
		w.rows = nil // the new tab's rows come with its first frame
	}
}

// handleClick: close, the title-music checkbox, the music slider.
func (w *OptionsWindow) handleClick(px, py int) {
	ww, _ := w.size()
	if w.Button([4]int{ww - 15, 2, 13, 13}, px, py) {
		w.Close()
		return
	}
	for i := range 7 {
		if w.Button([4]int{3 + 31*i, 15, 31, 27}, px, py) {
			w.Tab = i // switchTab: the window keeps its position and takes the tab's size
			return
		}
	}
	if w.Tab == OptTabControls {
		if w.Button([4]int{26, 124, 160, 12}, px, py) && w.OnCustomiseKeys != nil {
			w.OnCustomiseKeys()
			return
		}
		for i := range w.Controls {
			if w.Button([4]int{10, 49 + 15*i, 346, 12}, px, py) {
				w.Controls[i] = !w.Controls[i]
				if w.OnControl != nil {
					w.OnControl(i, w.Controls[i])
				}
				return
			}
		}
		return
	}
	if w.Tab == OptTabMisc {
		for i, y := range []int{64, 79, 94, 130, 145, 160, 175} { // the Checkboxes, 400 × 12
			if w.Button([4]int{10, y, 400, 12}, px, py) {
				w.MiscChecks[i] = !w.MiscChecks[i]
				if w.OnMiscCheck != nil {
					w.OnMiscCheck(i, w.MiscChecks[i])
				}
				return
			}
		}
		if w.competitorsClick(px, py) || w.loadedClick(px, py) {
			return
		}
		// autosave_frequency_btn: Dropdown::show at the widget, width() − 4 —
		// never, every month, every 3 / 6 / 12 months; the stepper's − / + (1–24).
		if dropdownPress(&w.WinBase, [4]int{250, 211, 156, 12}, px, py) && w.OpenDropdown != nil {
			months := []int{0, 1, 3, 6, 12}
			items := make([]DropdownItem, len(months))
			for i, m := range months {
				items[i] = DropdownItem{Text: autosaveFrequencyText(m), Selected: m == w.AutosaveFrequency, MoveX10: true}
			}
			d := NewDropdownShow(w.X+250, w.Y+211, 156-4, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i >= 0 && i < len(months) && months[i] != w.AutosaveFrequency {
					w.AutosaveFrequency = months[i]
					if w.OnAutosaveFrequency != nil {
						w.OnAutosaveFrequency(months[i])
					}
				}
			}
			w.OpenDropdown(d)
			return
		}
		step := 0
		if w.Button([4]int{250 + 156 - 26, 227, 13, 10}, px, py) { // stepperWidgets
			step = -1
		} else if w.Button([4]int{250 + 156 - 13, 227, 12, 10}, px, py) {
			step = 1
		}
		if n := min(max(w.AutosaveAmount+step, 1), 24); step != 0 && n != w.AutosaveAmount { // changeAutosaveAmount
			w.AutosaveAmount = n
			if w.OnAutosaveAmount != nil {
				w.OnAutosaveAmount(n)
			}
			return
		}
	}
	if w.Tab == OptTabRendering {
		for i := range w.RenderChecks { // the checkboxes at (10, 110 + 16i), 346 × 12
			if w.Button([4]int{10, 110 + 16*i, 346, 12}, px, py) {
				w.RenderChecks[i] = !w.RenderChecks[i]
				if w.OnRenderCheck != nil {
					w.OnRenderCheck(i, w.RenderChecks[i])
				}
				return
			}
		}
		// vehicleZoomMouseDown, stationNamesScaleMouseDown,
		// constructionMarkerMouseDown: Dropdown::show at the combobox, width() − 4.
		for _, c := range []struct {
			y     int
			items []string
			v     *int
		}{{63, optScales(), &w.VehiclesMinScale}, {79, optScales(), &w.StationNamesMinScale}, {95, optMarkers(), &w.ConstructionMarker},
			{194, optFrameStyles, &FrameStyle}} { // windowFrameStyleMouseDown too
			if dropdownPress(&w.WinBase, [4]int{235, c.y, 154, 12}, px, py) && w.OpenDropdown != nil {
				v := c.v
				items := make([]DropdownItem, len(c.items))
				for i, t := range c.items {
					items[i] = DropdownItem{Text: t, Selected: i == *v, MoveX10: true}
				}
				d := NewDropdownShow(w.X+235, w.Y+c.y, 154-1-4, 11, w.Colour, items, w.screenW(), w.screenH())
				d.OnSelect = func(i int) {
					if i >= 0 {
						*v = i // (PARTIAL: Config::write)
					}
				}
				w.OpenDropdown(d)
			}
		}
		return
	}
	if w.Tab == OptTabDisplay {
		// displayScaleMouseDown(∓ScaleFactor::step): Ui::adjustWindowScale.
		for _, b := range []struct {
			x, w int
			by   float64
		}{{235 + 154 - 26, 13, -ScaleFactorStep}, {235 + 154 - 13, 12, ScaleFactorStep}} {
			if w.in([4]int{b.x, 95, b.w, 12}, px, py) {
				if s := w.scale(); b.by < 0 && s > ScaleFactorMin || b.by > 0 && s < ScaleFactorMax { // disabled at the limit
					w.Button([4]int{b.x, 96, b.w, 10}, px, py) // stepperWidgets: y + 1, height − 2
				}
				if s := min(max(w.scale()+b.by, ScaleFactorMin), ScaleFactorMax); s != w.scale() {
					w.Scale = s
					if w.OnScale != nil {
						w.OnScale(s)
					}
				}
				return
			}
		}
		if w.Button([4]int{10, 127, 380, 12}, px, py) { // Widx::show_fps: cfg.showFPS ^= 1, Config::write
			w.ShowFPS = !w.ShowFPS
			if w.OnShowFPS != nil {
				w.OnShowFPS(w.ShowFPS)
			}
			return
		}
		// screenModeMouseDown: the three modes (dropdown_stringid), the current
		// one selected; screenModeDropdown sets it when it changes.
		if dropdownPress(&w.WinBase, [4]int{235, 63, 154, 12}, px, py) && w.OpenDropdown != nil {
			items := make([]DropdownItem, len(optScreenModes()))
			for i, m := range optScreenModes() {
				items[i] = DropdownItem{Text: m, Selected: i == w.ScreenMode, MoveX10: true}
			}
			d := NewDropdownShow(w.X+235, w.Y+63, 154-1-4, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i >= 0 && i != w.ScreenMode {
					w.ScreenMode = i
					if w.OnScreenMode != nil {
						w.OnScreenMode(i)
					}
				}
			}
			w.OpenDropdown(d)
		}
		// resolutionMouseDown: Dropdown::showText2 at the combobox, width();
		// "W x H" (display_resolution_dropdown_format), the configured one
		// selected. Enabled only in fullscreen mode (screenModeToggleEnabled).
		if w.ScreenMode == 1 && dropdownPress(&w.WinBase, [4]int{235, 79, 154, 12}, px, py) && w.OpenDropdown != nil && len(w.Resolutions) > 0 {
			items := make([]DropdownItem, len(w.Resolutions))
			for i, r := range w.Resolutions {
				items[i] = DropdownItem{Text: resolutionText(r), Selected: r == w.Resolution, MoveX10: true}
			}
			d := NewDropdownShow(w.X+235, w.Y+79, 154, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i >= 0 && i < len(w.Resolutions) {
					w.Resolution = w.Resolutions[i]
					w.ScreenMode = 1
					if w.OnResolution != nil {
						w.OnResolution(i)
					}
				}
			}
			w.OpenDropdown(d)
		}
		// frameLimitMouseDown: Dropdown::show at the combobox, width() (no −4).
		if dropdownPress(&w.WinBase, [4]int{235, 111, 154, 12}, px, py) && w.OpenDropdown != nil {
			items := make([]DropdownItem, len(optFrameLimits))
			for i, m := range optFrameLimits {
				items[i] = DropdownItem{Text: m, Selected: i == w.FrameLimit, MoveX10: true}
			}
			d := NewDropdownShow(w.X+235, w.Y+111, 154-1, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i >= 0 {
					w.FrameLimit = i
					if w.OnFrameLimit != nil {
						w.OnFrameLimit(i)
					}
				}
			}
			w.OpenDropdown(d)
		}
		return
	}
	if w.Tab == OptTabRegional {
		// distanceSpeedMouseDown: Dropdown::show at the combobox (183, 69),
		// width() − 4, Imperial / Metric, the current one ticked.
		if r := optRegionalRows[1]; dropdownPress(&w.WinBase, [4]int{183, r.y, 173, 12}, px, py) && w.OpenDropdown != nil {
			d := NewDropdownShow(w.X+183, w.Y+r.y, 173-1-4, 11, w.Colour,
				[]DropdownItem{{Text: i18n.Label(i18n.Imperial), Selected: !L.Metric, MoveX10: true}, {Text: i18n.Label(i18n.Metric), Selected: L.Metric, MoveX10: true}}, w.screenW(), w.screenH())
			d.OnSelect = func(i int) { L.Metric = i == 1 } // distanceSpeedDropdown (PARTIAL: Config::write)
			w.OpenDropdown(d)
		}
		// languageMouseDown: the available languages (dropdown_stringptr), the
		// current one selected.
		if r := optRegionalRows[0]; dropdownPress(&w.WinBase, [4]int{183, r.y, 173, 12}, px, py) && w.OpenDropdown != nil && len(w.Languages) > 0 {
			items := make([]DropdownItem, len(w.Languages))
			for i, n := range w.Languages {
				items[i] = DropdownItem{Text: n, Selected: i == w.Language, MoveX10: true}
			}
			d := NewDropdownShow(w.X+183, w.Y+r.y, 173-1-4, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i >= 0 && i < len(w.Languages) {
					w.Language = i
					if w.OnLanguage != nil {
						w.OnLanguage(i)
					}
				}
			}
			w.OpenDropdown(d)
		}
		// preferredCurrencyNewGameMouseUp / preferredCurrencyAlwaysMouseUp.
		for i := range 2 {
			if w.Button([4]int{10, 134 + 14*i, 346, 12}, px, py) {
				w.PreferredCurrency[i] = !w.PreferredCurrency[i]
				if w.OnPreferredToggle != nil {
					w.OnPreferredToggle(i, w.PreferredCurrency[i])
				}
				return
			}
		}
		// currencyMouseDown: every installed currency, the loaded one selected;
		// the widget is disabled in title mode or with 'always' (prepareDraw).
		if r := optRegionalRows[3]; !w.currencyDisabled() && dropdownPress(&w.WinBase, [4]int{183, r.y, 173, 12}, px, py) && w.OpenDropdown != nil && len(w.Currencies) > 0 {
			items := make([]DropdownItem, len(w.Currencies))
			for i, c := range w.Currencies {
				items[i] = DropdownItem{Text: c.Name, Selected: c.Name == w.CurrencyName, MoveX10: true}
			}
			d := NewDropdownShow(w.X+183, w.Y+r.y, 173-1-4, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i >= 0 && i < len(w.Currencies) {
					w.CurrencyName = w.Currencies[i].Name
					if w.OnCurrency != nil {
						w.OnCurrency(w.Currencies[i].DAT)
					}
				}
			}
			w.OpenDropdown(d)
		}
		// preferredCurrencyMouseDown: every installed currency (dropdown_stringptr
		// "{MOVE_X 10}{STRING}"), the preferred one selected ("»").
		if r := optRegionalRows[4]; dropdownPress(&w.WinBase, [4]int{183, r.y, 173, 12}, px, py) && w.OpenDropdown != nil && len(w.Currencies) > 0 {
			items := make([]DropdownItem, len(w.Currencies))
			for i, c := range w.Currencies {
				items[i] = DropdownItem{Text: c.Name, Selected: c.Name == w.PreferredCurrencyName, MoveX10: true}
			}
			d := NewDropdownShow(w.X+183, w.Y+r.y, 173-1-4, 11, w.Colour, items, w.screenW(), w.screenH())
			d.OnSelect = func(i int) { // preferredCurrencyDropdown (PARTIAL: Config::write, loadPreferredCurrencyAlways)
				if i >= 0 && i < len(w.Currencies) {
					w.PreferredCurrencyName = w.Currencies[i].Name
					if w.OnPreferredCurrency != nil {
						w.OnPreferredCurrency(w.Currencies[i].DAT)
					}
				}
			}
			w.OpenDropdown(d)
		}
		// The Small text row (goloco's): full characters / phonetic.
		if dropdownPress(&w.WinBase, [4]int{183, optSmallTextY, 173, 12}, px, py) && w.OpenDropdown != nil {
			it := optSmallTextItems()
			d := NewDropdownShow(w.X+183, w.Y+optSmallTextY, 173-1-4, 11, w.Colour,
				[]DropdownItem{{Text: it[0], Selected: !w.PhoneticText, MoveX10: true}, {Text: it[1], Selected: w.PhoneticText, MoveX10: true}}, w.screenW(), w.screenH())
			d.OnSelect = func(i int) {
				if i < 0 || i > 1 {
					return
				}
				w.PhoneticText = i == 1
				if w.OnPhoneticText != nil {
					w.OnPhoneticText(w.PhoneticText)
				}
			}
			w.OpenDropdown(d)
		}
		// heightsLabelsMouseDown: Units / Real Values, the current one selected.
		if r := optRegionalRows[2]; dropdownPress(&w.WinBase, [4]int{183, r.y, 173, 12}, px, py) && w.OpenDropdown != nil {
			d := NewDropdownShow(w.X+183, w.Y+r.y, 173-1-4, 11, w.Colour,
				[]DropdownItem{{Text: i18n.Label(i18n.HeightUnits), Selected: L.HeightUnits, MoveX10: true}, {Text: i18n.Label(i18n.HeightRealValues), Selected: !L.HeightUnits, MoveX10: true}}, w.screenW(), w.screenH())
			d.OnSelect = func(i int) { L.HeightUnits = i == 0 } // heightsLabelsDropdown (PARTIAL: Config::write)
			w.OpenDropdown(d)
		}
		return
	}
	if w.Tab != OptTabAudio {
		return
	}
	if w.Button(optTitleMusic, px, py) {
		w.TitleMusic = !w.TitleMusic
		if w.OnTitleMusic != nil {
			w.OnTitleMusic(w.TitleMusic)
		}
		return
	}
	if w.Button(optGameMusic, px, py) {
		if w.OnGameMusic != nil {
			w.OnGameMusic()
		}
		return
	}
	if w.in(optOpenJukebox, px, py) {
		if w.GameMusic { // prepareDraw disables it without game music
			w.PressWidget(optOpenJukebox)
		}
		if w.GameMusic && w.OnOpenJukebox != nil {
			w.OnOpenJukebox()
		}
		return
	}
	_, sx, y := optSliderRow(1) // the music slider
	if w.in([4]int{sx, y - 3, 196, 18}, px, py) {
		w.Button([4]int{sx, y - 3, 100, 24}, px, py) // the Slider widget: kSliderSize 100 × 24
		v := float64(px-(w.X+sx)-optThumbHalf) / optSliderRange
		w.MusicVolume = min(max(v, 0), 1)
		if w.OnMusicVol != nil {
			w.OnMusicVol(w.MusicVolume)
		}
	}
}

// Draw draws the window.
func (w *OptionsWindow) Draw(screen *ebiten.Image) {
	if globalG1Font == nil {
		return
	}
	g1 := globalG1Font.g1
	pal := g1.GetPalette()
	prim, _ := g1.GetPaletteMap(int(w.TitleColour))
	sec, err := g1.GetPaletteMap(int(w.Colour))
	if err != nil {
		return
	}
	text := pal[gfx8.Shade(sec, 9)] // opaque window colour → shade 9
	black := pal[paletteBlack0]
	ww, wh := w.size()
	wh0 := optTabSize[w.Tab][1]
	rows := w.rows
	beginTextRows(w.Y, rows)
	defer func() { w.rows = endTextRows(42, wh0) }() // below the tabs
	DrawWindowFrame(screen, w.X, w.Y, ww, wh, w.TitleColour, false)
	vols := [6]float64{1, w.MusicVolume, 1, 1, 1, 1}
	draw8(screen, w.X, w.Y, ww, wh, func(rt8 *gfx8.RenderTarget) {
		rows.draw8(rt8, wh0, func(rt *gfx8.RenderTarget) {
			ww, wh := ww, wh0                                                        // the upstream layout
			gfx8.FillRectInset(rt, 0, 41, ww-1, wh-1, gfx8.InsetColour{Map: sec}, 0) // panel (to the window bottom)
			if sp, err := gfx8.Decode(&g1.Elements[imgCloseButton]); err == nil {
				gfx8.DrawSpriteNoise(rt, sp, ww-15, 2, gfx8.OpTransparent|gfx8.OpSrc, prim, nil)
			}
			for i, img := range optTabImages {
				icon := img
				if img == imgTab { // Rendering/Company: skin icons drawn by drawTabs (PARTIAL: not yet)
					icon = tabNoIcon
				}
				drawTab(rt, 3+31*i, 15, i == w.Tab, sec, icon, nil)
			}
			if w.Tab == OptTabControls {
				for i := range w.Controls { // Checkbox boxes at (10, 49 + 15i)
					y := 49 + 15*i
					gfx8.FillRectInset(rt, 10, y, 10+10-1, y+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				}
				// Button({26, 124}, {160, 12}): fillRectInset with the window colour, raised.
				gfx8.FillRectInset(rt, 26, 124, 26+160-1, 124+12-1, gfx8.InsetColour{Map: sec}, 0)
				return
			}
			if w.Tab == OptTabMisc {
				groupBox(rt, 4, 49, 412, 62, sec, i18n.Label(i18n.GameplayTweaks))
				groupBox(rt, 4, 115, 412, 77, sec, i18n.Label(i18n.VehicleTrackBehaviour))
				groupBox(rt, 4, 196, 412, 65, sec, i18n.Label(i18n.AutosavePreferences))
				for _, y := range []int{64, 79, 94, 130, 145, 160, 175} {
					gfx8.FillRectInset(rt, 10, y, 10+10-1, y+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				}
				optDropdown(rt, &w.WinBase, 250, 211, 156, sec)
				optStepper(rt, 250, 226, 156, sec)
				groupBox(rt, 4, optCompY, 412, optCompH, sec, optCompGroup)
				optDropdown(rt, &w.WinBase, 250, optCompRows[0], 156, sec)
				optStepper(rt, 250, optCompRows[1], 156, sec)
				optStepper(rt, 250, optCompRows[2], 156, sec)
				optDropdown(rt, &w.WinBase, 250, optCompRows[3], 156, sec)
				optDropdown(rt, &w.WinBase, 250, optCompRows[4], 156, sec)
				return
			}
			if w.Tab == OptTabRendering {
				groupBox(rt, 4, 49, 392, 128, sec, i18n.Label(i18n.FrameMapRendering))
				groupBox(rt, 4, 180, 392, 32, sec, i18n.Label(i18n.UserInterfaceGroup))
				for _, y := range []int{63, 79, 95, 194} {
					optDropdown(rt, &w.WinBase, 235, y, 154, sec)
				}
				for _, y := range []int{110, 126, 142, 158} {
					gfx8.FillRectInset(rt, 10, y, 10+10-1, y+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				}
				return
			}
			if w.Tab == OptTabCompany {
				groupBox(rt, 4, 50, 412, 80, sec, i18n.Label(i18n.PreferredOwnerName))
				groupBox(rt, 4, 135, 412, 47, sec, "Preferred company")
				for _, y := range []int{64, 97, 149} { // Checkboxes
					gfx8.FillRectInset(rt, 10, y, 10+10-1, y+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				}
				for _, y := range []int{79, 112, 164} { // i18n.Label(i18n.Change) Buttons (265, y, 75×12)
					gfx8.FillRectInset(rt, 265, y, 265+75-1, y+12-1, gfx8.InsetColour{Map: sec}, 0)
				}
				// The face preview (ImageButton 345,59 66×66) has no image while
				// usePreferredOwnerFace is off, and then draws nothing.
				return
			}
			if w.Tab == OptTabDisplay {
				groupBox(rt, 4, 49, 392, 97, sec, i18n.Label(i18n.FrameHardware))
				for _, y := range []int{63, 79, 111} {
					optDropdown(rt, &w.WinBase, 235, y, 154, sec)
				}
				// stepperWidgets({235, 95}, {154, 12}): TextBox + "-" (x+w-26, 13 wide) and
				// "+" (x+w-13, 12 wide) Buttons, both y+1 and h-2 high.
				gfx8.FillRectInset(rt, 235, 95, 235+154-1, 95+12-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				gfx8.FillRectInset(rt, 235+154-26, 96, 235+154-26+13-1, 96+10-1, gfx8.InsetColour{Map: sec}, 0)
				gfx8.FillRectInset(rt, 235+154-13, 96, 235+154-13+12-1, 96+10-1, gfx8.InsetColour{Map: sec}, 0)
				gfx8.FillRectInset(rt, 10, 127, 10+10-1, 127+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				return
			}
			if w.Tab == OptTabRegional {
				for _, r := range optRegionalRows {
					optDropdown(rt, &w.WinBase, 183, r.y, 173, sec)
				}
				// goloco's Small text row
				optDropdown(rt, &w.WinBase, 183, optSmallTextY, 173, sec)
				for i := range 2 { // Checkboxes at (10, 134) and (10, 148)
					y := 134 + 14*i
					gfx8.FillRectInset(rt, 10, y, 10+10-1, y+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
				}
				return
			}
			if w.Tab != OptTabAudio {
				return
			}
			groupBox(rt, 4, optSoundOff, optW-8, optSoundH, sec, i18n.Label(i18n.FrameSound))
			groupBox(rt, 4, optVolOff, optW-8, optVolH, sec, i18n.Label(i18n.FrameVolume))
			// Device row: dropdownWidgets (audio_device, audio_device_btn)
			optDropdown(rt, &w.WinBase, 10, optSoundOff+14, 346, sec)
			// The music group: two checkboxes and the jukebox Button
			groupBox(rt, 4, optMusicOff, optW-8, optMusicH, sec, i18n.Label(i18n.FrameMusic))
			for _, c := range [][4]int{optTitleMusic, optGameMusic} {
				gfx8.FillRectInset(rt, c[0], c[1], c[0]+10-1, c[1]+10-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
			}
			b := optOpenJukebox
			gfx8.FillRectInset(rt, b[0], b[1], b[0]+b[2]-1, b[1]+b[3]-1, gfx8.InsetColour{Map: sec}, 0)
			track, terr := gfx8.Decode(&g1.Elements[imgSliderTrack])
			thumb, herr := gfx8.Decode(&g1.Elements[imgSliderThumb])
			for i := range 6 {
				_, sx, y := optSliderRow(i)
				if terr == nil {
					gfx8.DrawSpriteNoise(rt, track, sx, y-3, gfx8.OpTransparent|gfx8.OpSrc, sec, nil)
				}
				if herr == nil {
					tx := optThumbHalf + int(vols[i]*100)*optSliderRange/100
					gfx8.DrawSpriteNoise(rt, thumb, sx+tx, y-3, gfx8.OpTransparent|gfx8.OpSrc, sec, nil)
				}
			}
		})
	})
	DrawWindowCaption(screen, w.X+1, w.Y+1, ww-2, optTabCaption()[w.Tab])
	if w.Tab == OptTabControls {
		for i, l := range optControlLabels() {
			y := 49 + 15*i
			if w.Controls[i] {
				DrawTextBold(screen, string(rune(0xAC)), w.X+10, w.Y+y, text)
			}
			DrawTextBoldFit(screen, l, w.X+10+10+4, w.Y+y, w.W-10-10-4-4, text)
		}
		// Label::draw centred: x + (w - 1) / 2, y + max(0, (12 - 10) / 2 - 1).
		label := i18n.Label(i18n.CustomiseKeys)
		lw, _ := MeasureTextBold(label)
		DrawTextBold(screen, label, w.X+26+(160-1)/2-lw/2, w.Y+124, text)
		return
	}
	inset := func(t string, x, y int) { DrawTextInset(screen, t, x, y, sec) } // colour.inset()
	if w.Tab == OptTabMisc {
		// Config defaults: every tweak off, autosave every month, 12 autosaves.
		// i18n.Label(i18n.ExportPluginObjects) is hidden: it shows only when
		// the object index holds custom objects.
		DrawTextBold(screen, i18n.Label(i18n.GameplayTweaks), w.X+4+5, w.Y+49, text)
		DrawTextBold(screen, i18n.Label(i18n.VehicleTrackBehaviour), w.X+4+5, w.Y+115, text)
		DrawTextBold(screen, i18n.Label(i18n.AutosavePreferences), w.X+4+5, w.Y+196, text)
		for _, c := range []struct {
			y     int
			label string
		}{{64, i18n.Label(i18n.OptionCheatMenuEnable)}, {79, i18n.Label(i18n.DisableAICompanies)}, {94, i18n.Label(i18n.DisableTownExpansion)},
			{130, i18n.Label(i18n.DisableVehicleBreakdowns)}, {145, i18n.Label(i18n.DisableVehicleLoadingPenalty)},
			{160, i18n.Label(i18n.DisableStationSizeLimitLabel)}, {175, i18n.Label(i18n.TrainsReverseAtSignals)}} {
			DrawTextBoldFit(screen, c.label, w.X+10+10+4, w.Y+c.y, w.W-10-10-4-4, text)
		}
		for i, y := range []int{64, 79, 94, 130, 145, 160, 175} {
			if w.MiscChecks[i] {
				DrawTextBold(screen, string(rune(0xAC)), w.X+10, w.Y+y, text)
			}
		}
		DrawTextBoldFit(screen, i18n.Label(i18n.AutosaveFrequency), w.X+10, w.Y+211, 250-10-4, text)
		DrawTextBoldFit(screen, i18n.Label(i18n.AutosaveAmount), w.X+10, w.Y+226, 250-10-4, text)
		DrawTextBoldFit(screen, autosaveFrequencyText(w.AutosaveFrequency), w.X+250+1, w.Y+211+1, 156-12-2, black) // drawDropdownContent
		DrawTextBold(screen, strconv.Itoa(w.AutosaveAmount), w.X+250+1, w.Y+226+1, black)
		arrow := string(rune(170))
		aw, _ := MeasureTextBold(arrow)
		DrawTextBold(screen, arrow, w.X+250+156-12+(11-1)/2-aw/2, w.Y+211+1, black)
		mw, _ := MeasureTextBold("-")
		pw, _ := MeasureTextBold("+")
		DrawTextBold(screen, "-", w.X+250+156-26+(13-1)/2-mw/2, w.Y+227, black)
		DrawTextBold(screen, "+", w.X+250+156-13+(12-1)/2-pw/2, w.Y+227, black)
		DrawTextBold(screen, optCompGroup, w.X+4+5, w.Y+optCompY, text)
		labels := [5]string{"Company AI:", i18n.Label(i18n.MaxCompetingCompanies), i18n.Label(i18n.DelayBeforeCompetingCompaniesStart),
			optLoadedLabel, optGameAIsLabel}
		values := [5]string{w.competitorAIText(w.CompetitorAI), w.competitorsText(), w.startDelayText(),
			optLoadedText(w.TakeOverLoaded), w.gameAIsText()}
		for i, y := range optCompRows {
			if i == 4 && w.TitleMode { // no game open: disabled, colour.inset()
				inset(labels[i], w.X+10, w.Y+y)
				inset(values[i], w.X+250+1, w.Y+y+1)
				inset(arrow, w.X+250+156-12+(11-1)/2-aw/2, w.Y+y+1)
				continue
			}
			DrawTextBoldFit(screen, labels[i], w.X+10, w.Y+y, 250-10-4, text)
			DrawTextBoldFit(screen, values[i], w.X+250+1, w.Y+y+1, 156-12-2, black)
			if i == 0 || i >= 3 {
				DrawTextBold(screen, arrow, w.X+250+156-12+(11-1)/2-aw/2, w.Y+y+1, black)
				continue
			}
			DrawTextBold(screen, "-", w.X+250+156-26+(13-1)/2-mw/2, w.Y+y+1, black)
			DrawTextBold(screen, "+", w.X+250+156-13+(12-1)/2-pw/2, w.Y+y+1, black)
		}
		return
	}
	if w.Tab == OptTabRendering {
		// Config defaults: vehicles/station names min. scale 2 (Quarter-scale),
		// construction marker 0 (White), landscape smoothing and cash popups on,
		// gridlines and AI ghosts off, window frame style background (Gradient).
		DrawTextBold(screen, i18n.Label(i18n.FrameMapRendering), w.X+4+5, w.Y+49, text)
		DrawTextBold(screen, i18n.Label(i18n.UserInterfaceGroup), w.X+4+5, w.Y+180, text)
		arrow := string(rune(170))
		aw, _ := MeasureTextBold(arrow)
		for _, r := range []struct {
			ly, y        int
			label, value string
		}{{63, 63, i18n.Label(i18n.VehiclesMinScale), optScales()[w.VehiclesMinScale]}, {79, 79, i18n.Label(i18n.StationNamesMinScale), optScales()[w.StationNamesMinScale]},
			{95, 95, i18n.Label(i18n.ConstructionMarker), optMarkers()[w.ConstructionMarker]}, {195, 194, "Window frame style:", optFrameStyles[FrameStyle]}} {
			DrawTextBoldFit(screen, r.label, w.X+10, w.Y+r.ly, 235-10-4, text)
			DrawTextBoldFit(screen, r.value, w.X+235+1, w.Y+r.y+1, 154-12-2, black)
			DrawTextBold(screen, arrow, w.X+235+154-12+(11-1)/2-aw/2, w.Y+r.y+1, black)
		}
		tick := string(rune(0xAC))
		for _, c := range []struct {
			y     int
			label string
			on    bool
		}{{110, i18n.Label(i18n.LandscapeSmoothing), w.RenderChecks[0]}, {126, i18n.Label(i18n.GridlinesOnLandscape), w.RenderChecks[1]},
			{142, i18n.Label(i18n.CashPopupRendering), w.RenderChecks[2]}, {158, i18n.Label(i18n.ShowCompanyAiPlanning), w.RenderChecks[3]}} {
			if c.on {
				DrawTextBold(screen, tick, w.X+10, w.Y+c.y, text)
			}
			DrawTextBoldFit(screen, c.label, w.X+10+10+4, w.Y+c.y, w.W-10-10-4-4, text)
		}
		return
	}
	if w.Tab == OptTabCompany {
		// Config defaults: every "use preferred …" off, so the Change... buttons are
		// disabled (inset labels), the face label is empty and the names are "".
		DrawTextBold(screen, i18n.Label(i18n.PreferredOwnerName), w.X+4+5, w.Y+50, text)
		DrawTextBold(screen, "Preferred company", w.X+4+5, w.Y+135, text)
		for _, c := range []struct {
			y     int
			label string
		}{{64, i18n.Label(i18n.UsePreferredCompanyFace)}, {97, i18n.Label(i18n.UsePreferredOwnerName)},
			{149, i18n.Label(i18n.UsePreferredCompanyName)}} {
			DrawTextBoldFit(screen, c.label, w.X+10+10+4, w.Y+c.y, w.W-10-10-4-4, text)
		}
		cw, _ := MeasureTextBold(i18n.Label(i18n.Change))
		for _, y := range []int{79, 112, 164} {
			inset(i18n.Label(i18n.Change), w.X+265+(75-1)/2-cw/2, w.Y+y)
		}
		DrawTextBold(screen, "Preferred owner name: ", w.X+24, w.Y+112, text)
		DrawTextBold(screen, "Preferred company name: ", w.X+24, w.Y+164, text)
		return
	}
	if w.Tab == OptTabDisplay {
		// prepareDraw's values, at Config's defaults: window mode, fullscreen
		// resolution 1920×1080 (disabled outside fullscreen), scale 1.00 (its "-"
		// disabled at ScaleFactor::min), the internal frame rate, no fps counter.
		DrawTextBold(screen, i18n.Label(i18n.FrameHardware), w.X+4+5, w.Y+49, text)
		arrow := string(rune(170))
		aw, _ := MeasureTextBold(arrow)
		rows := []struct {
			y            int
			label, value string
			disabled     bool
		}{{63, i18n.Label(i18n.OptionsScreenMode), optScreenModes()[w.ScreenMode], false}, {79, i18n.Label(i18n.DisplayResolution), resolutionText(w.Resolution), w.ScreenMode != 1},
			{95, i18n.Label(i18n.WindowScaleFactor), fmt.Sprintf("%.2f", w.scale()), false}, {111, "Frame rate limit:", optFrameLimits[w.FrameLimit], false}}
		for _, r := range rows {
			DrawTextBoldFit(screen, r.label, w.X+10, w.Y+r.y, 235-10-4, text)
			if r.disabled {
				inset(r.value, w.X+235+1, w.Y+r.y+1)
				inset(arrow, w.X+235+154-12+(11-1)/2-aw/2, w.Y+r.y+1)
				continue
			}
			DrawTextBoldFit(screen, r.value, w.X+235+1, w.Y+r.y+1, 154-12-2, black)
			if r.y != 95 {
				DrawTextBold(screen, arrow, w.X+235+154-12+(11-1)/2-aw/2, w.Y+r.y+1, black)
			}
		}
		mw, _ := MeasureTextBold("-")
		pw, _ := MeasureTextBold("+")
		// display_scale_down / _up: disabled at ScaleFactor::min / max (prepareDraw).
		if w.scale() <= ScaleFactorMin {
			inset("-", w.X+235+154-26+(13-1)/2-mw/2, w.Y+96)
		} else {
			DrawTextBold(screen, "-", w.X+235+154-26+(13-1)/2-mw/2, w.Y+96, black)
		}
		if w.scale() >= ScaleFactorMax {
			inset("+", w.X+235+154-13+(12-1)/2-pw/2, w.Y+96)
		} else {
			DrawTextBold(screen, "+", w.X+235+154-13+(12-1)/2-pw/2, w.Y+96, black)
		}
		if w.ShowFPS { // activatedWidgets: the checkbox's tick
			DrawTextBold(screen, string(rune(0xAC)), w.X+10, w.Y+127, text)
		}
		DrawTextBoldFit(screen, i18n.Label(i18n.OptionShowFpsCounter), w.X+10+10+4, w.Y+127, w.W-10-10-4-4, text)
		return
	}
	if w.Tab == OptTabRegional {
		// prepareDraw's values: Config defaults (language en-GB "English (UK)",
		// measurementFormat imperial, showHeightAsUnits false) and the currencies.
		measure := i18n.Label(i18n.Imperial)
		if L.Metric {
			measure = i18n.Label(i18n.Metric)
		}
		heights := i18n.Label(i18n.HeightRealValues)
		if L.HeightUnits {
			heights = i18n.Label(i18n.HeightUnits)
		}
		lang := "English (UK)"
		if w.Language >= 0 && w.Language < len(w.Languages) {
			lang = w.Languages[w.Language]
		}
		values := [5]string{lang, measure, heights, w.CurrencyName, w.PreferredCurrencyName}
		arrow := string(rune(170)) // LocoChar::down, StringIds::dropdown "{COLOUR BLACK}▼"
		aw, _ := MeasureTextBold(arrow)
		for i, r := range optRegionalRows {
			DrawTextBoldFit(screen, i18n.Label(r.label), w.X+10, w.Y+r.y, 183-10-4, text) // Label, left, {COLOUR WINDOW_2}
			v := values[i]
			for len(v) > 0 {
				if tw, _ := MeasureTextBold(v); tw <= 173-2 {
					break
				}
				v = v[:len(v)-1]
			}
			if i == 3 && w.currencyDisabled() { // disabled: colour.inset()
				inset(v, w.X+183+1, w.Y+r.y+1)
			} else {
				DrawTextBold(screen, v, w.X+183+1, w.Y+r.y+1, black) // ComboBox text, FD = colour 0
			}
			bx := 183 + 173 - 12
			DrawTextBold(screen, arrow, w.X+bx+(11-1)/2-aw/2, w.Y+r.y+1, black)
		}
		for i, l := range [2]string{i18n.Label(i18n.UsePreferredCurrencyNewGame), i18n.Label(i18n.UsePreferredCurrencyAlways)} {
			y := 134 + 14*i
			if w.PreferredCurrency[i] { // activatedWidgets: the checkbox's tick
				DrawTextBold(screen, string(rune(0xAC)), w.X+10, w.Y+y, text)
			}
			DrawTextBoldFit(screen, l, w.X+10+10+4, w.Y+y, w.W-10-10-4-4, text)
		}
		// The Small text row (goloco's), drawn as the rows above.
		DrawTextBoldFit(screen, i18n.T("options.small_text"), w.X+10, w.Y+optSmallTextY, 183-10-4, text)
		v := optSmallTextItems()[0]
		if w.PhoneticText {
			v = optSmallTextItems()[1]
		}
		DrawTextBoldFit(screen, v, w.X+183+1, w.Y+optSmallTextY+1, 173-2-12, black)
		DrawTextBold(screen, arrow, w.X+183+173-12+(11-1)/2-aw/2, w.Y+optSmallTextY+1, black)
		return
	}
	if w.Tab != OptTabAudio {
		return
	}
	// GroupBox labels: drawn at (x+5, y) in the opaque window colour.
	DrawTextBold(screen, i18n.Label(i18n.FrameSound), w.X+4+5, w.Y+optSoundOff, text)
	DrawTextBold(screen, i18n.Label(i18n.FrameVolume), w.X+4+5, w.Y+optVolOff, text)
	DrawTextBold(screen, "Default", w.X+10+2, w.Y+optSoundOff+14+1, black)
	// audio_device_btn's label, StringIds::dropdown "▼", centred as Label::draw.
	arrow := string(rune(170))
	aw, _ := MeasureTextBold(arrow)
	DrawTextBold(screen, arrow, w.X+10+346-12+(11-1)/2-aw/2, w.Y+optSoundOff+14+1, black)
	DrawTextBold(screen, i18n.Label(i18n.FrameMusic), w.X+4+5, w.Y+optMusicOff, text)
	for _, c := range []struct {
		r     [4]int
		on    bool
		label int
	}{{optTitleMusic, w.TitleMusic, i18n.PlayTitleMusic}, {optGameMusic, w.GameMusic, i18n.PlayGameMusic}} {
		if c.on {
			DrawTextBold(screen, string(rune(0xAC)), w.X+c.r[0], w.Y+c.r[1], text)
		}
		DrawTextBoldFit(screen, i18n.Label(c.label), w.X+c.r[0]+10+4, w.Y+c.r[1], w.W-c.r[0]-10-4-4, text)
	}
	jl := i18n.Label(i18n.OptionsOpenJukebox) // Button, centred; disabled without game music
	jf := FitFont(jl, G1FontMediumBold, optOpenJukebox[2]-4)
	jw := MeasureTextFont(jl, jf)
	jy := FitY(w.Y+optOpenJukebox[1], G1FontMediumBold, jf)
	if jx := w.X + optOpenJukebox[0] + (optOpenJukebox[2]-1)/2 - jw/2; w.GameMusic {
		DrawTextFont(screen, jl, jf, jx, jy, text)
	} else {
		DrawTextInsetFont(screen, jl, jf, jx, jy, sec)
	}
	labels := [6]string{i18n.Label(i18n.MasterVolume), i18n.Label(i18n.MusicChannelVolume), i18n.Label(i18n.EffectsVolume), i18n.Label(i18n.VehiclesVolume), i18n.Label(i18n.UiVolume), i18n.Label(i18n.AmbientVolume)}
	for i, l := range labels {
		lx, _, y := optSliderRow(i)
		DrawTextBold(screen, l, w.X+lx, w.Y+y+3, text)
	}
}

// groupBox is GroupBox::draw's border (the label is drawn by the caller, so
// the gap is computed from the label width here), w × h the widget's size:
// the right and bottom edges inside it, as upstream since 588abac ("Address
// groupbox border regression") — before, they lay one pixel outside.
// OpenLoco reference: src/OpenLoco/src/Ui/Widgets/GroupBoxWidget.cpp.
func groupBox(rt *gfx8.RenderTarget, x, y, w, h int, cmap []uint8, label string) {
	s4, s7 := gfx8.Shade(cmap, 4), gfx8.Shade(cmap, 7)
	tw, _ := MeasureTextBold(label)
	textEnd := x + 5 + tw + 1
	by, bh := y+4, h-4
	f := func(l, t, ww, hh int, c uint8) { gfx8.FillRect(rt, l, t, l+ww-1, t+hh-1, c) }
	f(x, by, 5, 1, s4)
	f(x+1, by+1, 4, 1, s7)
	f(textEnd, by, w-(textEnd-x)-1, 1, s4)
	f(textEnd, by+1, w-(textEnd-x)-2, 1, s7)
	f(x+w-2, by+1, 1, bh-1, s4)
	f(x+w-1, by, 1, bh, s7)
	f(x, by+bh-2, w-1, 1, s4)
	f(x, by+bh-1, w, 1, s7)
	f(x, by+1, 1, bh-2, s4)
	f(x+1, by+2, 1, bh-4, s7)
}

// currencyDisabled is prepareDraw's test for the current-currency dropdown:
// usePreferredCurrencyAlways or title mode.
func (w *OptionsWindow) currencyDisabled() bool { return w.PreferredCurrency[1] || w.TitleMode }

// resolutionText is display_resolution_dropdown_format "{UINT16} x {UINT16}".
func resolutionText(r [2]int) string { return strconv.Itoa(r[0]) + " x " + strconv.Itoa(r[1]) }

// The lists drawn in the active language (Options.cpp's StringIds), read when
// drawn so a language switch shows at once.
func optScales() []string {
	return []string{i18n.Label(i18n.FullScale), i18n.Label(i18n.HalfScale), i18n.Label(i18n.QuarterScale), i18n.Label(i18n.EighthScale)}
}

func optMarkers() []string { return []string{i18n.Label(i18n.White), i18n.Label(i18n.Translucent)} }

func optTabCaption() [7]string {
	return [7]string{i18n.Label(i18n.OptionsTitleDisplay), i18n.Label(i18n.TitleOptionsRendering), i18n.Label(i18n.OptionsTitleAudio), i18n.Label(i18n.OptionsTitleRegional), i18n.Label(i18n.OptionsTitleControls), i18n.Label(i18n.OptionsTitleCompany), i18n.Label(i18n.OptionsTitleMiscellaneous)}
}

func optControlLabels() [5]string {
	return [5]string{i18n.Label(i18n.ScrollScreenEdge), i18n.Label(i18n.ZoomToCursor), i18n.Label(i18n.InvertRightMouseDragging),
		i18n.Label(i18n.ToolbarAutoMenu), i18n.Label(i18n.ToolbarButtonsCentred)}
}

// Ui::ScaleFactor (Ui.h): the window scale's range and step.
const (
	ScaleFactorMin  = 1.0
	ScaleFactorMax  = 4.0
	ScaleFactorStep = 0.25
)

// scale is Scale, 1 when unset.
func (w *OptionsWindow) scale() float64 {
	if w.Scale < ScaleFactorMin {
		return ScaleFactorMin
	}
	return w.Scale
}

// autosaveFrequencyText is Misc::draw's frequency: never, every month, every N months.
func autosaveFrequencyText(months int) string {
	switch months {
	case 0:
		return i18n.Label(i18n.AutosaveNever)
	case 1:
		return i18n.Label(i18n.AutosaveEveryMonth)
	}
	return strings.Replace(i18n.Label(i18n.AutosaveEveryXMonths), "{INT32}", strconv.Itoa(months), 1)
}

// optStepper draws stepperWidgets at (x, y), w × 12: the inset TextBox and
// the "-" (x+w-26, 13 wide) and "+" (x+w-13, 12 wide) Buttons, both y+1 and
// 10 high.
func optStepper(rt *gfx8.RenderTarget, x, y, w int, sec []uint8) {
	gfx8.FillRectInset(rt, x, y, x+w-1, y+12-1, gfx8.InsetColour{Map: sec}, gfx8.InsetBorderInset|gfx8.InsetFillDarker)
	gfx8.FillRectInset(rt, x+w-26, y+1, x+w-26+13-1, y+1+10-1, gfx8.InsetColour{Map: sec}, 0)
	gfx8.FillRectInset(rt, x+w-13, y+1, x+w-13+12-1, y+1+10-1, gfx8.InsetColour{Map: sec}, 0)
}

// optCompGroup is the goloco group's caption.
const optCompGroup = "Competing companies"

const optScenarioValue = "Scenario's"

// The loaded-games rows' texts.
const (
	optLoadedLabel  = "Loaded OpenLoco AIs:"
	optGameAIsLabel = "This game's OpenLoco AIs:"
)

var optGameAIsChoices = [3]string{"As the setting", "Keep OpenLoco's", "Take over now"}

func optLoadedText(takeOver bool) string {
	if takeOver {
		return "Take over"
	}
	return "Keep OpenLoco's"
}

func (w *OptionsWindow) gameAIsText() string {
	if w.GameKeepAIs {
		return optGameAIsChoices[GameAIsKeep]
	}
	return optGameAIsChoices[GameAIsAsSetting]
}

// loadedClick is the loaded-games rows' dropdowns: the setting (keep / take
// over, told by OnCompetitors) and, with a game open, its own choice (take
// over now only while it has OpenLoco AI companies and there is an AI).
func (w *OptionsWindow) loadedClick(px, py int) bool {
	if dropdownPress(&w.WinBase, [4]int{250, optCompRows[3], 156, 12}, px, py) {
		if w.OpenDropdown == nil {
			return true
		}
		items := []DropdownItem{{Text: optLoadedText(false), Selected: !w.TakeOverLoaded, MoveX10: true},
			{Text: optLoadedText(true), Selected: w.TakeOverLoaded, MoveX10: true}}
		d := NewDropdownShow(w.X+250, w.Y+optCompRows[3], 156-4, 11, w.Colour, items, w.screenW(), w.screenH())
		d.OnSelect = func(i int) {
			if (i == 0 || i == 1) && (i == 1) != w.TakeOverLoaded {
				w.TakeOverLoaded = i == 1
				if w.OnCompetitors != nil {
					w.OnCompetitors()
				}
			}
		}
		w.OpenDropdown(d)
		return true
	}
	if w.TitleMode || !dropdownPress(&w.WinBase, [4]int{250, optCompRows[4], 156, 12}, px, py) {
		return false
	}
	if w.OpenDropdown == nil {
		return true
	}
	items := make([]DropdownItem, len(optGameAIsChoices))
	for i, t := range optGameAIsChoices {
		items[i] = DropdownItem{Text: t, MoveX10: true}
	}
	items[GameAIsAsSetting].Selected, items[GameAIsKeep].Selected = !w.GameKeepAIs, w.GameKeepAIs
	items[GameAIsTakeOver].Disabled = w.GameOpenLocoAIs == 0 || w.CompetitorAI == ""
	d := NewDropdownShow(w.X+250, w.Y+optCompRows[4], 156-4, 11, w.Colour, items, w.screenW(), w.screenH())
	d.OnSelect = func(i int) {
		if i < 0 || i >= len(items) || items[i].Disabled {
			return
		}
		switch i {
		case GameAIsAsSetting, GameAIsKeep:
			w.GameKeepAIs = i == GameAIsKeep
		case GameAIsTakeOver:
			w.GameKeepAIs = false
		}
		if w.OnGameAIs != nil {
			w.OnGameAIs(i)
		}
	}
	w.OpenDropdown(d)
	return true
}

func (w *OptionsWindow) competitorAIText(name string) string {
	if name == "" {
		return "None"
	}
	return name
}

// competitorsText is max_competing_companies_value ({INT16}), or the scenario's.
func (w *OptionsWindow) competitorsText() string {
	if w.Competitors < 0 {
		return optScenarioValue
	}
	return strings.Replace(i18n.Label(i18n.MaxCompetingCompaniesValue), "{INT16}", strconv.Itoa(w.Competitors), 1)
}

// startDelayText is delay_before_competing_companies_start_months ({INT16}
// months), or the scenario's.
func (w *OptionsWindow) startDelayText() string {
	if w.StartDelay < 0 {
		return optScenarioValue
	}
	return strings.Replace(i18n.Label(i18n.DelayBeforeCompetingCompaniesStartMonths), "{INT16}", strconv.Itoa(w.StartDelay), 1)
}

// competitorsClick is the goloco group's widgets: the AI dropdown (as the
// autosave frequency's: Dropdown::show at the widget, width() − 4) and the
// steppers (ScenarioOptions' max_competing_companies_down/up and
// delay_before_competing_companies_start_down/up: 0–14 and 0–240 months,
// Scenario::kMaxCompetingCompanies / kMaxCompetitorStartDelay, with the
// scenario's value below 0).
func (w *OptionsWindow) competitorsClick(px, py int) bool {
	changed := func() {
		if w.OnCompetitors != nil {
			w.OnCompetitors()
		}
	}
	if dropdownPress(&w.WinBase, [4]int{250, optCompRows[0], 156, 12}, px, py) {
		if w.OpenDropdown == nil {
			return true
		}
		names := append(append([]string(nil), w.CompetitorAIs...), "")
		items := make([]DropdownItem, len(names))
		for i, n := range names {
			items[i] = DropdownItem{Text: w.competitorAIText(n), Selected: n == w.CompetitorAI, MoveX10: true}
		}
		d := NewDropdownShow(w.X+250, w.Y+optCompRows[0], 156-4, 11, w.Colour, items, w.screenW(), w.screenH())
		d.OnSelect = func(i int) {
			if i >= 0 && i < len(names) && names[i] != w.CompetitorAI {
				w.CompetitorAI = names[i]
				changed()
			}
		}
		w.OpenDropdown(d)
		return true
	}
	for k, row := range []struct {
		v   *int
		max int
	}{{&w.Competitors, 14}, {&w.StartDelay, 240}} {
		y := optCompRows[k+1]
		step := 0
		if w.Button([4]int{250 + 156 - 26, y + 1, 13, 10}, px, py) {
			step = -1
		} else if w.Button([4]int{250 + 156 - 13, y + 1, 12, 10}, px, py) {
			step = 1
		}
		if step == 0 {
			continue
		}
		if n := min(max(*row.v+step, -1), row.max); n != *row.v {
			*row.v = n
			changed()
		}
		return true
	}
	return false
}
