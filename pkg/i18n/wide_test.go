package i18n

import "testing"

func TestWideLocoBytes(t *testing.T) {
	b := string(AppendLoco(AppendLoco([]byte("A"), '日'), 'é'))
	if b != "A\x02\xe6\x97\xa5\xe9" {
		t.Fatalf("AppendLoco: %q", b)
	}
	if r, n, ok := DecodeWide(b, 1); !ok || r != '日' || n != 4 {
		t.Errorf("DecodeWide: %q %d %v", r, n, ok)
	}
	if _, n, ok := DecodeWide(b[:3], 1); ok || n != 2 { // cut by a length limit
		t.Errorf("cut DecodeWide: %d %v", n, ok)
	}
	if got := string(StripWide([]byte(b))); got != "A?\xe9" {
		t.Errorf("StripWide: %q", got)
	}
	if got := NameLoco("Gare é 日"); got != "Gare \xe9 \x02\xe6\x97\xa5" {
		t.Errorf("NameLoco: %q", got)
	}
	if raw := "Coal \xe9"; NameLoco(raw) != raw { // Loco bytes already
		t.Error("NameLoco changed Loco bytes")
	}
	if HasWide("Café") || HasWide("Čech") || !HasWide("日") || HasWideLoco([]byte("Caf\xe9")) || !HasWideLoco([]byte(b)) {
		t.Error("HasWide")
	}
	if got := ClipLoco(b, 2); got != "A\x02\xe6\x97\xa5" {
		t.Errorf("ClipLoco: %q", got)
	}
}

// goloco's own letters (pkg/ui g1extra.go) stay themselves in memory and
// become convertUnicodeToLoco's stripped letter in an 8-bit field: ə → e
// (upstream's kUnicodeTemporaryStrip), Ə → "?".
func TestOwnGlyphsWide(t *testing.T) {
	RegisterOwnGlyph('ə')
	RegisterOwnGlyph('Ə')
	if !IsWide('ə') || !IsWide('Ə') || IsWide('é') {
		t.Fatal("IsWide: own letters wide, Latin-1 not")
	}
	b := AppendLoco(AppendLoco(nil, 'Ə'), 'ə')
	if got := string(StripWide(b)); got != "?e" {
		t.Errorf("StripWide %q, want \"?e\"", got)
	}
}

// YAML's single-quoted values (pl-PL, sv-SE, nl-NL) lose their quotes; ”
// inside is one quote.
func TestUnquoteSingle(t *testing.T) {
	for in, want := range map[string]string{`'{COLOUR BLACK}Wybierz'`: "{COLOUR BLACK}Wybierz", `'it''s'`: "it's", `"a"`: "a", `bare `: "bare"} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%s) = %q, want %q", in, got, want)
		}
	}
}

// Loco bytes come in as runes that go back to the same byte (LocoRune,
// LocoByte), the Polish letters on Latin-1 code points as themselves; only
// 255 has no Loco letter (convertLocoToUnicode gives ÿ, which is y).
func TestLocoRuneRoundTrip(t *testing.T) {
	for c := 0x20; c <= 0xFF; c++ {
		r := LocoRune(byte(c))
		if got := LocoByte(r); int(got) != c && c != 0xFF {
			t.Errorf("Loco %d → %U → %d", c, r, got)
		}
	}
	for c, want := range map[byte]rune{198: 'Ń', 208: 'Ś', 216: 'Ż', 221: 'ą', 222: 'ć', 230: 'ę', 240: 'ń', 248: 'ś', 253: 'ż', 254: 'ź', 233: 'é', 'A': 'A', 170: 170} {
		if got := LocoRune(c); got != want {
			t.Errorf("LocoRune(%d) = %q, want %q", c, got, want)
		}
	}
	RegisterOwnGlyph('ý')
	if !IsWide('ý') || IsWide('é') || IsWide('ż') {
		t.Error("ý is wide (own letter on ż's code point); é and ż are Loco's")
	}
	if got := NameLoco("ý-ż"); got != "\x02ý-\xfd" {
		t.Errorf("NameLoco %q", got)
	}
	if got := StripWide([]byte(NameLoco("Brýno"))); string(got) != "Bryno" {
		t.Errorf("stripped %q", got)
	}
}
