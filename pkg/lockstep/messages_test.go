package lockstep

import (
	"os"
	"testing"

	"github.com/LaPingvino/goloco/pkg/sim"
)

// Past the 200-message limit two peers whose screens have shown different
// news stay in sync: in a lockstep game PostMessage's eviction reads no
// display state (timeActive), only the messages' dates and order (Joop
// 2026-11-30, LOOP.md MULTIPLAYER (b) (2)). The control run, the same
// peers on upstream's rule (Lockstep off), parts — so the test sees what it
// guards.
func TestMessageEvictionInSync(t *testing.T) {
	const data = "../../../locomotion"
	if _, err := os.Stat(data + "/Data/title.dat"); err != nil {
		t.Skip("game data not present")
	}
	s0, om, err := LoadGame(data, "title.dat")
	if err != nil {
		t.Fatal(err)
	}
	start, err := TakeCheckpoint(s0)
	if err != nil {
		t.Fatal(err)
	}
	run := func(lockstep bool) (a, b *Peer, parted int) {
		if a, err = NewPeer("A", start.Save, om, nil); err != nil {
			t.Fatal(err)
		}
		if b, err = NewPeer("B", start.Save, om, nil); err != nil {
			t.Fatal(err)
		}
		if !a.S.Lockstep || !b.S.Lockstep {
			t.Fatal("a peer is not marked as lockstep")
		}
		a.S.Lockstep, b.S.Lockstep = lockstep, lockstep
		news := &testNews{}
		const ticks = 400
		parted = -1
		for tk := 1; tk <= ticks; tk++ {
			// The same message posted on both (as the shared sim would),
			// two a tick: the limit is reached by tick 100 and passed often
			// after, several on one day (the tie-break).
			for k := range 2 {
				subj := uint16(tk*2 + k)
				a.S.PostMessage(om, sim.MsgNewCompany, 0, subj, 0xFFFF, 0xFFFF)
				b.S.PostMessage(om, sim.MsgNewCompany, 0, subj, 0xFFFF, 0xFFFF)
			}
			// Display state: A shows nothing; B shows its news (UpdateNews)
			// and has seen every third message besides.
			news.update(&b.S.Map)
			for i := range b.S.Messages {
				if i%3 == 0 && b.S.Messages[i].TimeActive == 0 {
					b.S.Messages[i].TimeActive = 0xFFFF
				}
			}
			a.Step()
			b.Step()
			if parted < 0 && Hash(a.S) != Hash(b.S) {
				parted = tk
				if lockstep {
					t.Fatalf("tick %d: the peers part (%d / %d messages)", tk, len(a.S.Messages), len(b.S.Messages))
				}
			}
		}
		return a, b, parted
	}
	a, b, _ := run(true)
	if len(a.S.Messages) < 200 {
		t.Fatalf("only %d messages: the limit was never reached", len(a.S.Messages))
	}
	shown := 0
	for _, e := range b.S.Messages {
		if e.TimeActive != 0 {
			shown++
		}
	}
	for _, e := range a.S.Messages {
		if e.TimeActive != 0 {
			t.Fatal("A's screen showed a message")
		}
	}
	if shown == 0 {
		t.Fatal("B showed no message: the display states agree")
	}
	for i := range a.S.Messages {
		if a.S.Messages[i].Subjects != b.S.Messages[i].Subjects {
			t.Fatalf("message %d: A %v, B %v", i, a.S.Messages[i].Subjects, b.S.Messages[i].Subjects)
		}
	}
	t.Logf("in sync: %d messages, %d shown on B only", len(a.S.Messages), shown)
	if _, _, parted := run(false); parted < 0 {
		t.Error("control: upstream's rule kept the peers in sync — the test doesn't see the display state")
	} else {
		t.Logf("control: upstream's rule parts the peers at tick %d", parted)
	}
}
