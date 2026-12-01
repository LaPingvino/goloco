package i18n

import "unicode/utf8"

// Wide characters in Loco byte strings — a goloco deviation (LOOP.md N56).
// Upstream's 8-bit buffers (a message's text, a user string) can only hold
// Loco codes, so convertUnicodeToLoco makes everything else "?". goloco keeps
// a rune the Loco fonts lack (above U+00FF, LocoChar '?') in memory as
// LocoWide followed by its UTF-8 bytes, so the text renderer draws it from the
// fallback font. LocoWide is ControlCodes::adjustPalette (2), which upstream
// marks "Not used" and no language pack writes. It never reaches a save's
// 8-bit fields: StripWide makes it "?" there, and the Unicode text goes to
// goloco's own chunk (scenario GolocoTextMagic).
const LocoWide = 2

// IsWide is a rune the Loco code page has no glyph for: above Latin-1 and
// converted to '?', or a letter goloco draws itself (HasOwnGlyph: ə, ş …,
// which convertUnicodeToLoco strips to e, s …) — kept as itself in memory.
// ý and Ý (U+00FD, U+00DD) are own letters inside Latin-1: their code points
// are Loco's ż and ą, so they are wide too (an 8-bit field gets y / Y).
func IsWide(r rune) bool { return ownGlyphs[r] || r > 0xFF && LocoChar(r) == '?' }

// ownGlyphs are the letters goloco's fonts draw though Locomotion's lack them
// (pkg/ui g1extra.go composes them; LOOP.md LANGUAGES (a)).
var ownGlyphs = map[rune]bool{}

// RegisterOwnGlyph marks r as drawn by goloco's own glyph (pkg/ui's init).
func RegisterOwnGlyph(r rune) { ownGlyphs[r] = true }

// HasOwnGlyph: r is one of goloco's own letters.
func HasOwnGlyph(r rune) bool { return ownGlyphs[r] }

// AppendLoco appends r converted for a Loco byte string: its Loco code, or
// LocoWide + UTF-8 for a wide rune.
func AppendLoco(b []byte, r rune) []byte {
	if IsWide(r) {
		return utf8.AppendRune(append(b, LocoWide), r)
	}
	return append(b, byte(LocoChar(r)))
}

// NameLoco is a name as goloco's strings carry it (a user string: runes of
// Loco codes, plus wide runes typed by the player) as Loco bytes. A string
// that is not valid UTF-8 is Loco bytes already (an object's string) and is
// returned as it is.
func NameLoco(s string) string {
	if !utf8.ValidString(s) {
		return s
	}
	b := make([]byte, 0, len(s))
	for _, r := range s {
		if r < 0x20 { // control codes pass as they are
			b = append(b, byte(r))
		} else {
			b = AppendLoco(b, r)
		}
	}
	return string(b)
}

// The Loco code page and goloco's strings. goloco's strings carry Loco codes
// as runes (170 ▼), but language packs and typed text are Unicode — the two
// agree except where Latin-1 and Loco differ: Loco puts Polish letters on
// eleven Latin-1 code points (198 Ń, 208 Ś, 216 Ż, 221 ą, 222 ć, 230 ę,
// 240 ń, 248 ś, 253 ż, 254 ź), which convertUnicodeToLoco reads as Æ Ð Ø Ý Þ
// æ ð ø ý þ (stripped to A D O Y T a d o y t). So a string never holds those
// Loco codes as runes: Loco bytes come in as their Unicode letter (LocoRune,
// upstream's convertLocoToUnicode) and runes go out through convertUnicodeToLoco
// (LocoByte) — a loaded ż stays ż, a typed ý is ý (goloco's own letter), and
// each saves as upstream would.

// locoToRune is LocoRune's table, made from unicodeToLoco at init.
var locoToRune [256]rune

func init() {
	for c := range locoToRune {
		locoToRune[c] = rune(c)
	}
	for c := 0x80; c <= 0xFF; c++ {
		if _, ok := unicodeToLoco[rune(c)]; !ok {
			continue // the code point means the Loco code already
		}
		for u, l := range unicodeToLoco {
			if u > 0xFF && int(l) == c && (locoToRune[c] == rune(c) || u < locoToRune[c]) {
				locoToRune[c] = u // kUnicodeToLocoTable's letter (one per code)
			}
		}
	}
}

// LocoRune is a Loco byte as a rune of goloco's strings (convertLocoToUnicode
// for the codes whose Latin-1 code point means another letter).
func LocoRune(c byte) rune { return locoToRune[c] }

// LocoByte is a rune of goloco's strings as the byte an 8-bit field holds
// (convertUnicodeToLoco; control codes as they are).
func LocoByte(r rune) byte {
	if r >= 0 && r < 0x20 {
		return byte(r)
	}
	return byte(LocoChar(r))
}

// LocoRunes is Loco bytes as a string of runes (LocoRune each).
func LocoRunes(b string) string {
	r := make([]rune, len(b))
	for i := 0; i < len(b); i++ {
		r[i] = LocoRune(b[i])
	}
	return string(r)
}

// DecodeWide reads a LocoWide sequence at b[i] (b[i] == LocoWide): the rune
// and the bytes it takes; ok false for a cut or malformed one (a buffer's
// length limit can cut one at the end), which takes LocoWide and the UTF-8
// bytes that follow it.
func DecodeWide(b string, i int) (r rune, n int, ok bool) {
	r, sz := utf8.DecodeRuneInString(b[i+1:])
	if r != utf8.RuneError {
		return r, 1 + sz, true
	}
	n = 1
	for n < 4 && i+n < len(b) && b[i+n] >= 0x80 {
		n++
	}
	return 0, n, false
}

// StripWide is a Loco byte string as an 8-bit field holds it: each wide
// sequence as convertUnicodeToLoco makes it ("?", replacement_character, or
// an own letter stripped of its accent: ş → s); a cut one dropped.
func StripWide(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); {
		if b[i] == LocoWide {
			r, n, ok := DecodeWide(string(b), i)
			if ok {
				out = append(out, byte(LocoChar(r)))
			}
			i += n
			continue
		}
		out = append(out, b[i])
		i++
	}
	return out
}

// HasWide: a string as goloco carries it (a user string: runes) holds a
// rune the Loco code page lacks.
func HasWide(s string) bool {
	for _, r := range s {
		if IsWide(r) {
			return true
		}
	}
	return false
}

// HasWideLoco: Loco bytes (a message's text) hold a LocoWide sequence. Only
// the byte counts: a Loco character above 127 isn't UTF-8.
func HasWideLoco(b []byte) bool {
	for _, c := range b {
		if c == LocoWide {
			return true
		}
	}
	return false
}

// ClipLoco is Loco bytes cut to n characters, a LocoWide sequence counting as
// one (the "?" it is in an 8-bit field).
func ClipLoco(s string, n int) string {
	for i := 0; i < len(s); n-- {
		if n == 0 {
			return s[:i]
		}
		if s[i] == LocoWide {
			_, k, _ := DecodeWide(s, i)
			i += k
		} else {
			i++
		}
	}
	return s
}
