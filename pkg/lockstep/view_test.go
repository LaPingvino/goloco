package lockstep

import (
	"os"
	"testing"

	"github.com/LaPingvino/goloco/pkg/sim"
)

// The view is out of the shared simulation (docs/MULTIPLAYER.md §5): two
// peers fed one command stream, one playing the commanding company at
// rotation 0 with nothing on screen, the other another company, rotated
// (and rotated again mid-run) with every tile on screen, keep one seed and
// one state hash for the whole run — and through a repair, which keeps the
// peer's own view.
func TestViewOutOfSim(t *testing.T) {
	const data = "../../../locomotion"
	if _, err := os.Stat(data + "/Data/title.dat"); err != nil {
		t.Skip("game data not present")
	}
	s0, om, err := LoadGame(data, "title.dat")
	if err != nil {
		t.Fatal(err)
	}
	if s0.TitleMode {
		t.Fatal("title mode: no money effects would be made")
	}
	id := s0.CreateAICompany("buslink", sim.AIOptions{}, om)
	if id == 0xFF {
		t.Fatal("no company made")
	}
	start, err := TakeCheckpoint(s0)
	if err != nil {
		t.Fatal(err)
	}
	// The peers start with the buslink company in the player's seat (its AI
	// plays only while it has none): the branches on the player (money
	// effects, messages, the daily player update) run for it.
	s0.PlayerCompanies[0], s0.ControllingCompany = id, id
	seated, err := TakeCheckpoint(s0)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := Load(start.Save, om)
	if err != nil {
		t.Fatal(err)
	}
	var stream []Stamped
	rec.OnCommand = func(company uint8, cmd sim.Command, r sim.AIResult) {
		if c, err := Stamp(rec.ScenarioTicks+1, uint32(len(stream)), company, cmd); err == nil {
			stream = append(stream, c)
		}
	}
	const ticks = 3000
	for range ticks {
		rec.Tick(offScreen, om)
	}
	if len(stream) == 0 {
		t.Fatal("no commands recorded")
	}

	players := []int{int(id)}
	a, err := NewPeer("A", seated.Save, om, players)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewPeer("B", seated.Save, om, players)
	if err != nil {
		t.Fatal(err)
	}
	other := uint8(0)
	if other == id {
		other = 1
	}
	a.SetView(View{Company: id})
	b.SetView(View{Company: other, Rotation: 1, OnScreen: func(int, int) bool { return true }})
	for _, c := range stream {
		a.Send(c)
		b.Send(c)
	}
	moneyA, moneyB, wavesB := 0, 0, 0
	var at2000 uint32 // the scenario tick of the checkpoint at 2000 (checkpoints go by it)
	for tk := 1; tk <= ticks; tk++ {
		a.Step()
		b.Step()
		moneyA, moneyB = max(moneyA, len(a.S.MoneyEffects)), max(moneyB, len(b.S.MoneyEffects))
		for _, w := range b.S.Waves {
			if !w.Empty() {
				wavesB++
			}
		}
		if tk == 1500 { // B turns its view
			b.View.Rotation = 2
			b.applyView()
		}
		if Seeds(a.S) != Seeds(b.S) {
			t.Fatalf("tick %d: the seeds part", tk)
		}
		if tk%100 == 0 {
			var ha, hb uint64
			if tk%500 == 0 {
				if ha, err = a.Checkpoint(); err == nil {
					hb, err = b.Checkpoint()
				}
				if err != nil {
					t.Fatal(err)
				}
			} else {
				ha, hb = Hash(a.S), Hash(b.S)
			}
			if ha != hb {
				t.Fatalf("tick %d: the hashes part: %016x / %016x", tk, ha, hb)
			}
			if tk == 2000 {
				at2000 = a.S.ScenarioTicks
			}
		}
		if tk == 2200 { // a repair from the checkpoint at 2000 keeps B's view
			if _, _, err := b.Repair(at2000); err != nil {
				t.Fatal(err)
			}
			if b.S.ControllingCompany != other || b.S.CurrentRotation != 2 {
				t.Fatalf("the repair moved B's view: company %d, rotation %d", b.S.ControllingCompany, b.S.CurrentRotation)
			}
		}
	}
	if a.Err != nil || b.Err != nil {
		t.Fatal(a.Err, b.Err)
	}
	// The views did differ.
	if moneyA == 0 || moneyB == 0 {
		t.Errorf("money effects: A %d, B %d (want some on both: they are the seat's, not the viewer's)", moneyA, moneyB)
	}
	if wavesB == 0 {
		t.Error("B started no waves: its gPrng2 was never drawn")
	}
	if a.S.Rng2 == b.S.Rng2 {
		t.Error("A's and B's gPrng2 agree: the test does not show it is out of the hash")
	}
	if len(a.S.Messages) != len(b.S.Messages) {
		t.Errorf("messages: A has %d, B %d", len(a.S.Messages), len(b.S.Messages))
	}
	for i := range min(len(a.S.Messages), len(b.S.Messages)) {
		if ma, mb := a.S.Messages[i], b.S.Messages[i]; ma.Type != mb.Type || ma.CompanyID != mb.CompanyID || ma.Text != mb.Text {
			t.Errorf("message %d: A %d %q, B %d %q", i, ma.Type, ma.Text, mb.Type, mb.Text)
		}
	}
	t.Logf("%d commands, money effects at most A %d / B %d, wave-ticks on B %d, %d messages", len(stream), moneyA, moneyB, wavesB, len(a.S.Messages))
}
