package scenario

import (
	"bytes"
	"testing"
)

// SharedState blanks a screen's bytes and keeps the shared ones beside
// them: each window choice, a message's display state and the bytes no
// message holds change nothing; the traffic handedness, the default track
// type, the number of industries and each shared field of a live message
// do.
func TestSharedStateMasks(t *testing.T) {
	base := make([]byte, wavesOffset+MaxWaves*6+16)
	const msg = 0x13BA // the first message record
	base[0x13B6] = 2   // numMessages
	copy(base[msg+1:], "Hello\x00")
	ref, _ := SharedState(base, nil)
	same := map[string]func(gs []byte){
		"construction":            func(gs []byte) { gs[ConstructionOffset+0x37] = 1 },
		"lastRailroadOption":      func(gs []byte) { gs[0x192] = 1 },
		"lastRoadOption":          func(gs []byte) { gs[0x193] = 1 },
		"lastAirport":             func(gs []byte) { gs[0x194] = 1 },
		"lastShipPort":            func(gs []byte) { gs[0x195] = 1 },
		"lastVehicleType":         func(gs []byte) { gs[0x197] = 1 },
		"pickupDirection":         func(gs []byte) { gs[0x198] = 1 },
		"lastBuildVehiclesOption": func(gs []byte) { gs[0x414] = 1 },
		"lastMapWindow":           func(gs []byte) { gs[0x46C] = 1; gs[0x477] = 1 },
		"activeMessageIndex":      func(gs []byte) { gs[0x13B8] = 1 },
		"timeActive":              func(gs []byte) { gs[msg+0xC8] = 1; gs[msg+0xC9] = 0x80 },
		"text past its end":       func(gs []byte) { gs[msg+1+7] = 'x' },
		"a record past the last":  func(gs []byte) { gs[msg+2*0xD4] = 3 },
	}
	differs := map[string]func(gs []byte){
		"trafficHandedness":   func(gs []byte) { gs[0x196] = 1 },
		"lastTrackTypeOption": func(gs []byte) { gs[0x1AD] = 1 },
		"numberOfIndustries":  func(gs []byte) { gs[0x415] = 1 },
		"numMessages":         func(gs []byte) { gs[0x13B6] = 3 },
		"message type":        func(gs []byte) { gs[msg] = 1 },
		"message text":        func(gs []byte) { gs[msg+2] = 'a' },
		"message company":     func(gs []byte) { gs[msg+0xC7] = 1 },
		"message subject":     func(gs []byte) { gs[msg+0xCA] = 1 },
		"message date":        func(gs []byte) { gs[msg+0xD0] = 1 },
		"second message":      func(gs []byte) { gs[msg+0xD4] = 1 },
	}
	for name, f := range same {
		gs := append([]byte(nil), base...)
		f(gs)
		if got, _ := SharedState(gs, nil); !bytes.Equal(got, ref) {
			t.Errorf("%s changes the shared state", name)
		}
	}
	for name, f := range differs {
		gs := append([]byte(nil), base...)
		f(gs)
		if got, _ := SharedState(gs, nil); bytes.Equal(got, ref) {
			t.Errorf("%s leaves the shared state as it was", name)
		}
	}
}
