package scenario

import (
	"bytes"
	"testing"

	"github.com/LaPingvino/goloco/pkg/i18n"
)

// The wide texts (N56) survive a save: "?" in the 8-bit tables, the text in
// GolocoText; one the 8-bit table no longer matches stays as it is.
func TestTextChunkRoundTrip(t *testing.T) {
	sc := &Scenario{UserStrings: make([]string, userStringsCount)}
	sc.UserStrings[3] = "東京駅"
	sc.UserStrings[4] = "Plain"
	sc.UserStrings[5] = "Москва"
	sc.Messages = []MessageRecord{{Text: []byte("At \x02\xe6\x9d\xb1!")}, {Text: []byte("plain")}}
	gs := sc.EncodeGameState()
	if got := gs[userStringsOffset+3*userStringSize : userStringsOffset+3*userStringSize+4]; string(got) != "???\x00" {
		t.Fatalf("8-bit user string %q", got)
	}
	chunk := sc.EncodeTextChunk()
	if !bytes.HasPrefix(chunk, []byte(GolocoTextMagic)) {
		t.Fatal("no chunk")
	}
	back := &Scenario{UserStrings: parseUserStrings(gs)}
	back.Messages, _ = parseMessages(gs)
	if string(back.Messages[0].Text) != "At ?!" {
		t.Fatalf("8-bit message %q", back.Messages[0].Text)
	}
	back.UserStrings[5] = "Edited" // changed by another program
	back.decodeTextChunk(chunk)
	if back.UserStrings[3] != "東京駅" || back.UserStrings[4] != "Plain" || back.UserStrings[5] != "Edited" {
		t.Errorf("user strings %q %q %q", back.UserStrings[3], back.UserStrings[4], back.UserStrings[5])
	}
	if !bytes.Equal(back.Messages[0].Text, sc.Messages[0].Text) || string(back.Messages[1].Text) != "plain" {
		t.Errorf("messages %q %q", back.Messages[0].Text, back.Messages[1].Text)
	}
	if (&Scenario{UserStrings: []string{"x", "Čech"}, Messages: []MessageRecord{{Text: []byte("Caf\xe9")}}}).EncodeTextChunk() != nil {
		t.Error("a chunk without wide text")
	}
}

// Loco's Polish letters on Latin-1 code points (221 ą, 253 ż …) load as
// their letters and save back byte for byte without a chunk; a typed ý / Ý
// (goloco's own letters there, LOOP.md LANGUAGES) saves as upstream's y / Y
// and comes back as itself through the chunk; a typed ø as o (upstream).
func TestLatin1CodePointsRoundTrip(t *testing.T) {
	i18n.RegisterOwnGlyph('ý')
	i18n.RegisterOwnGlyph('Ý')
	polish := []byte{'G', 0xF3, 'r', 'a', ' ', 0xDD, 0xFD, 0xC6, 0xD0, 0xD8, 0xDE, 0xE6, 0xF0, 0xF8, 0xFE}
	gs := make([]byte, GameStateSize)
	copy(gs[userStringsOffset+2*userStringSize:], polish)
	sc := &Scenario{UserStrings: parseUserStrings(gs)}
	if want := "Góra ążŃŚŻćęńśź"; sc.UserStrings[2] != want {
		t.Fatalf("loaded %q, want %q", sc.UserStrings[2], want)
	}
	if sc.EncodeTextChunk() != nil {
		t.Error("a chunk for Loco's own letters")
	}
	sc.Raw = nil
	out := sc.EncodeGameState()
	if got := out[userStringsOffset+2*userStringSize : userStringsOffset+2*userStringSize+len(polish)+1]; !bytes.Equal(got, append(polish, 0)) {
		t.Errorf("saved % x, want % x", got, polish)
	}

	sc.UserStrings[3] = "Brýně Ýo ø"
	out = sc.EncodeGameState()
	if got := out[userStringsOffset+3*userStringSize : userStringsOffset+3*userStringSize+11]; string(got) != "Bryne Yo o\x00" {
		t.Errorf("8-bit %q, want y, Y and o as upstream", got)
	}
	chunk := sc.EncodeTextChunk()
	if chunk == nil {
		t.Fatal("no chunk for ý")
	}
	back := &Scenario{UserStrings: parseUserStrings(out)}
	back.decodeTextChunk(chunk)
	if back.UserStrings[3] != "Brýně Ýo ø" {
		t.Errorf("loaded back %q", back.UserStrings[3])
	}
	if back.UserStrings[2] != sc.UserStrings[2] {
		t.Errorf("Polish %q", back.UserStrings[2])
	}
}
