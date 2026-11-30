package ui

import (
	"github.com/LaPingvino/goloco/pkg/assets"
)

// Phonetic tiny text (LOOP.md N56 option 2, LANGUAGES (c)) — a deliberate
// deviation, the player's choice in Options (Regional: "Tiny text"). With it
// on, Korean in the small font (the tiniest; the medium and large fonts keep
// full characters from the 16 px fallback) is drawn at the font's own size:
// each Hangul syllable is taken apart into its letters (jamo) by Unicode
// arithmetic and the letters are written one after the other (풀어쓰기, the
// linear writing proposed by Ju Si-gyeong; known, not common practice — a
// creative option, Joop 2026-11-20). Doubled consonants, consonant clusters
// and compound vowels are written as their basic letters (ㄲ = ㄱㄱ, ㄳ = ㄱㅅ,
// ㅘ = ㅗㅏ, ㅐ = ㅏㅣ), so 24 letters cover every syllable. Being arithmetic,
// it works for every string: the language pack's, the news, the names the
// player types. Text is stored as it was; only drawing and measuring see the
// letters.
//
// The letters are goloco's own pixels (jamoSmall, jamoMedium below), drawn
// to the Loco fonts' cap heights (small 5 rows, medium 8, large 14) and
// widths, with the outline/inset planes by the fonts' rule (element in
// g1extra.go). Medium bold doubles the medium letters' upright strokes, as
// the bold font's own letters are the medium ones with 2 px stems; large
// scales the medium letters to its 14 rows with 3 px stems.

// phoneticSmallText is the setting (SetPhoneticText); off: full characters.
var phoneticSmallText bool

// SetPhoneticText switches the phonetic small text on or off.
func SetPhoneticText(on bool) { phoneticSmallText = on }

// PhoneticText reports whether the phonetic small text is on.
func PhoneticText() bool { return phoneticSmallText }

const (
	hangulFirst = 0xAC00 // 가
	hangulLast  = 0xD7A3 // 힣
	jamoFirst   = 0x3131 // ㄱ (Hangul Compatibility Jamo)
	jamoLast    = 0x3163 // ㅣ
)

// The syllable's parts in Unicode's order (Hangul Syllables: (L·21 + V)·28
// + T from U+AC00), as compatibility jamo.
var (
	hangulInitials = []rune("ㄱㄲㄴㄷㄸㄹㅁㅂㅃㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ")
	hangulMedials  = []rune("ㅏㅐㅑㅒㅓㅔㅕㅖㅗㅘㅙㅚㅛㅜㅝㅞㅟㅠㅡㅢㅣ")
	hangulFinals   = []rune("\x00ㄱㄲㄳㄴㄵㄶㄷㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅄㅅㅆㅇㅈㅊㅋㅌㅍㅎ")
)

// jamoSplit is each compound letter as the basic letters written for it.
var jamoSplit = map[rune]string{
	'ㄲ': "ㄱㄱ", 'ㄳ': "ㄱㅅ", 'ㄵ': "ㄴㅈ", 'ㄶ': "ㄴㅎ", 'ㄸ': "ㄷㄷ",
	'ㄺ': "ㄹㄱ", 'ㄻ': "ㄹㅁ", 'ㄼ': "ㄹㅂ", 'ㄽ': "ㄹㅅ", 'ㄾ': "ㄹㅌ", 'ㄿ': "ㄹㅍ", 'ㅀ': "ㄹㅎ",
	'ㅃ': "ㅂㅂ", 'ㅄ': "ㅂㅅ", 'ㅆ': "ㅅㅅ", 'ㅉ': "ㅈㅈ",
	'ㅐ': "ㅏㅣ", 'ㅒ': "ㅑㅣ", 'ㅔ': "ㅓㅣ", 'ㅖ': "ㅕㅣ",
	'ㅘ': "ㅗㅏ", 'ㅙ': "ㅗㅏㅣ", 'ㅚ': "ㅗㅣ", 'ㅝ': "ㅜㅓ", 'ㅞ': "ㅜㅓㅣ", 'ㅟ': "ㅜㅣ", 'ㅢ': "ㅡㅣ",
}

// isHangul: a syllable or a compatibility jamo — what the phonetic text
// writes as basic letters.
func isHangul(r rune) bool {
	return r >= hangulFirst && r <= hangulLast || r >= jamoFirst && r <= jamoLast
}

// appendJamo appends r's basic letters (r itself when it isn't Hangul).
func appendJamo(out []rune, r rune) []rune {
	if r >= hangulFirst && r <= hangulLast {
		s := int(r - hangulFirst)
		out = appendJamo(out, hangulInitials[s/(21*28)])
		out = appendJamo(out, hangulMedials[s/28%21])
		if t := s % 28; t > 0 {
			out = appendJamo(out, hangulFinals[t])
		}
		return out
	}
	if s, ok := jamoSplit[r]; ok {
		return append(out, []rune(s)...)
	}
	return append(out, r)
}

// phoneticFont: the phonetic text is on and font is the small font — the
// only one it applies to (Joop 2026-11-30: "ONLY use it for the TINIEST font,
// the rest has a way to make normal size work": the medium and large fonts
// keep full characters from the fallback font, lines growing as needed).
func phoneticFont(font int) bool { return phoneticSmallText && font == G1FontSmall }

// phoneticRunes is str as the text functions draw and measure it in font: in
// the small font with the phonetic text on, its Hangul as basic letters; str
// itself otherwise.
func phoneticRunes(str string, font int) string {
	if !phoneticFont(font) {
		return str
	}
	i := 0
	for j, r := range str {
		if isHangul(r) {
			i = j
			goto expand
		}
	}
	return str
expand:
	out := []rune(str[:i])
	for _, r := range str[i:] {
		out = appendJamo(out, r)
	}
	return string(out)
}

// The basic letters as rows of '#': small at the small font's capital rows
// (1–5), medium at the medium fonts' (1–8), the pixel's left column 1 as the
// fonts' letters. A row list shorter than the font's rows stands on the
// baseline (the horizontal vowels ㅗ ㅛ ㅜ ㅠ ㅡ, x-height letters).
var jamoSmall = map[rune][]string{
	'ㄱ': {"###", "..#", "..#", "..#", "..#"},
	'ㄴ': {"#..", "#..", "#..", "#..", "###"},
	'ㄷ': {"###", "#..", "#..", "#..", "###"},
	'ㄹ': {"###", "..#", "###", "#..", "###"},
	'ㅁ': {"###", "#.#", "#.#", "#.#", "###"},
	'ㅂ': {"#.#", "#.#", "###", "#.#", "###"},
	'ㅅ': {".#.", ".#.", "#.#", "#.#", "#.#"},
	'ㅇ': {".##.", "#..#", "#..#", ".##."},
	'ㅈ': {"###", ".#.", ".#.", "#.#", "#.#"},
	'ㅊ': {".#.", "###", ".#.", "#.#", "#.#"},
	'ㅋ': {"###", "..#", "###", "..#", "..#"},
	'ㅌ': {"###", "#..", "###", "#..", "###"},
	'ㅍ': {"#####", ".#.#.", ".#.#.", ".#.#.", "#####"},
	'ㅎ': {".#.", "###", ".#.", "#.#", ".#."},
	'ㅏ': {"#.", "#.", "##", "#.", "#."},
	'ㅑ': {"#.", "##", "#.", "##", "#."},
	'ㅓ': {".#", ".#", "##", ".#", ".#"},
	'ㅕ': {".#", "##", ".#", "##", ".#"},
	'ㅗ': {".#.", ".#.", "###"},
	'ㅛ': {".#.#.", ".#.#.", "#####"},
	'ㅜ': {"###", ".#.", ".#."},
	'ㅠ': {"#####", ".#.#.", ".#.#."},
	'ㅡ': {"###"},
	'ㅣ': {"#", "#", "#", "#", "#"},
}

var jamoMedium = map[rune][]string{
	'ㄱ': {"#####", "....#", "....#", "....#", "...#.", "...#.", "..#..", ".#..."},
	'ㄴ': {"#....", "#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'ㄷ': {"#####", "#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'ㄹ': {"#####", "....#", "....#", "#####", "#....", "#....", "#....", "#####"},
	'ㅁ': {"#####", "#...#", "#...#", "#...#", "#...#", "#...#", "#...#", "#####"},
	'ㅂ': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#", "#####"},
	'ㅅ': {"..#..", "..#..", "..#..", ".#.#.", ".#.#.", ".#.#.", "#...#", "#...#"},
	// ㅇ a wide circle at x-height: at cap height it read as the digit 0
	// ("1월" as "10ㅜ12" in the time panel).
	'ㅇ': {".####.", "#....#", "#....#", "#....#", "#....#", ".####."},
	'ㅈ': {"#####", "..#..", "..#..", ".#.#.", ".#.#.", ".#.#.", "#...#", "#...#"},
	'ㅊ': {"..#..", "#####", "..#..", ".#.#.", ".#.#.", ".#.#.", "#...#", "#...#"},
	'ㅋ': {"#####", "....#", "....#", "#####", "...#.", "...#.", "..#..", ".#..."},
	'ㅌ': {"#####", "#....", "#....", "#####", "#....", "#....", "#....", "#####"},
	'ㅍ': {"#####", ".#.#.", ".#.#.", ".#.#.", ".#.#.", ".#.#.", ".#.#.", "#####"},
	'ㅎ': {"..#..", "#####", ".....", ".###.", "#...#", "#...#", "#...#", ".###."},
	'ㅏ': {"#..", "#..", "#..", "##.", "#..", "#..", "#..", "#.."},
	'ㅑ': {"#..", "#..", "##.", "#..", "##.", "#..", "#..", "#.."},
	'ㅓ': {".#", ".#", ".#", "##", ".#", ".#", ".#", ".#"},
	'ㅕ': {".#", ".#", "##", ".#", "##", ".#", ".#", ".#"},
	'ㅗ': {"..#..", "..#..", "..#..", "#####"},
	'ㅛ': {".#.#.", ".#.#.", ".#.#.", "#####"},
	'ㅜ': {"#####", "..#..", "..#..", "..#..", "..#.."},
	'ㅠ': {"#####", ".#.#.", ".#.#.", ".#.#.", ".#.#."},
	'ㅡ': {"#####"}, // on the baseline as ㅗ's bar: higher up it reads as a hyphen
	'ㅣ': {"#", "#", "#", "#", "#", "#", "#", "#"},
}

// jamoRows are each font's capital rows: the first and the last (the
// baseline's row), as the fonts' 'A' (TestJamoGlyphs checks them).
var jamoRows = [4][2]int{G1FontMediumNormal: {1, 8}, G1FontMediumBold: {1, 8}, G1FontSmall: {1, 5}, G1FontLarge: {1, 14}}

// fromDesign is a design's pixels in text space: its left column at x0, its
// last row on the font's last capital row.
func fromDesign(rows []string, font, x0 int) bm {
	b := bm{}
	top := jamoRows[font][1] - len(rows) + 1
	for y, row := range rows {
		for x, c := range row {
			if c == '#' {
				b[[2]int{x0 + x, top + y}] = true
			}
		}
	}
	return b
}

// stemColumns are the design's columns holding an upright stroke (two pixels
// one above the other): the columns bold and large draw wider.
func stemColumns(rows []string) map[int]bool {
	stems := map[int]bool{}
	for y := 1; y < len(rows); y++ {
		for x := range rows[y] {
			if rows[y][x] == '#' && x < len(rows[y-1]) && rows[y-1][x] == '#' {
				stems[x] = true
			}
		}
	}
	return stems
}

// widen is a design with each stem column drawn stem px wide and every other
// column wide px, rows repeated as rowMap gives them (nil: as they are).
func widen(rows []string, stem, other int, rowMap []int) []string {
	stems := stemColumns(rows)
	src := rows
	if rowMap != nil {
		src = make([]string, len(rowMap))
		for i, r := range rowMap {
			src[i] = rows[r]
		}
	}
	out := make([]string, len(src))
	for i, row := range src {
		var b []byte
		for x := 0; x < len(row); x++ {
			n := other
			if stems[x] {
				n = stem
			}
			for k := 0; k < n; k++ {
				b = append(b, row[x])
			}
		}
		out[i] = string(b)
	}
	return out
}

// jamoDesign is a letter's rows in a font.
func jamoDesign(r rune, font int) []string {
	switch font {
	case G1FontSmall:
		return jamoSmall[r]
	case G1FontMediumNormal:
		return jamoMedium[r]
	case G1FontMediumBold:
		return widen(jamoMedium[r], 2, 1, nil)
	}
	// Large: the medium letter's 8 rows over 14 (a medium row to 1 or 2
	// large rows: the 1.75 the capitals grow by), stems 3 px, the rest 2.
	m := jamoMedium[r]
	n := (len(m)*14 + 7) / 8
	rowMap := make([]int, n)
	for i := range rowMap {
		rowMap[i] = i * len(m) / n
	}
	return widen(m, 3, 2, rowMap)
}

// buildJamoGlyphs adds the 24 basic letters to the font's own glyphs (looked
// up only with the phonetic text on: needsFallback). Advances as the fonts'
// letters: the right edge + 1 (large: + 2), as 'A' and 'H'.
func (f *g1Font) buildJamoGlyphs() {
	for r := range jamoMedium {
		g := &extraGlyph{}
		for font := 0; font < 4; font++ {
			x0 := 1
			if font == G1FontLarge {
				x0 = 0
			}
			b := fromDesign(jamoDesign(r, font), font, x0)
			var e assets.G1Element
			e, _ = element(font, b)
			_, _, right, _ := b.bounds()
			adv := right + 1
			if font == G1FontLarge {
				adv = right + 2
			}
			g.elems[font], g.widths[font], g.ok[font] = e, int8(adv), true
		}
		f.extra[r] = g
	}
}
