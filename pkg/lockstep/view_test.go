package lockstep

import (
	"os"
	"strings"
	"testing"

	"github.com/LaPingvino/goloco/pkg/sim"
)

// The view is out of the shared simulation (docs/MULTIPLAYER.md §5): two
// peers fed one command stream, one playing the commanding company at
// rotation 0 with nothing on screen, the other another company, rotated
// (and rotated again mid-run) with every tile on screen, construction
// ghosts, an industry ghost and a train's placement ghost (near its
// company's running trains) up for most of the run, other window choices and its own news
// shown (UpdateNews: the messages' display state), keep one seed and one
// state hash for the whole run — and through a repair, which keeps the
// peer's own view and window choices. The messages themselves are in the
// hash: one posted otherwise parts it.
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
	other := trackCompany(s0) // B plays a company with track: its ghosts go on it
	if other == id {
		t.Fatal("the seated company owns the most track")
	}
	if _, ok := liftOne(om, other, 0, s0); !ok { // one of its trains off the map: B's pickup tool shows its ghost
		t.Fatal("no train lifted")
	}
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
	a.SetView(View{Company: id})
	b.SetView(View{Company: other, Rotation: 1, OnScreen: func(int, int) bool { return true }})
	// B's windows remember other choices.
	b.S.LastAirport, b.S.LastShipPort, b.S.LastVehicleType, b.S.PickupDirection = 0xFF, 0xFF, 3, 1
	b.S.LastRailroadOption, b.S.LastRoadOption, b.S.LastBuildVehiclesOption = 0xFF, 0x81, 2
	b.S.Construction.Signals[0], b.S.Construction.RoadMods[1] = 1, 0
	b.S.LastMapWindow.Flags, b.S.LastMapWindow.Width, b.S.LastMapWindow.Height = 1<<31, 400, 300
	choices := b.S.Choices
	if choices == a.S.Choices {
		t.Fatal("A's and B's window choices agree")
	}
	news := &testNews{}
	var ghostsOff func()
	ghostTicks, newsShown := 0, 0
	for _, c := range stream {
		a.Send(c)
		b.Send(c)
	}
	moneyA, moneyB, wavesB := 0, 0, 0
	var at2000 uint32 // the scenario tick of the checkpoint at 2000 (checkpoints go by it)
	for tk := 1; tk <= ticks; tk++ {
		switch tk {
		case 50, 2300: // B's construction windows put their ghosts up …
			var placed []string
			ghostsOff, placed = ghostsOn(b.S, om, other)
			if len(placed) < 8 {
				t.Fatalf("tick %d: only %d ghosts placed: %v", tk, len(placed), placed)
			}
		case 1800: // … and take them down; up again after the repair at 2200 (a checkpoint holds none)
			ghostsOff()
			ghostsOff = nil
		}
		a.Step()
		b.Step()
		news.update(&b.S.Map) // B's screen shows its news, A's none
		if b.S.ActiveMessageIndex != sim.MessageIDNull {
			newsShown++
		}
		if ghostsOff != nil && tk%100 == 0 {
			ghostTicks++ // a hash taken with B's ghosts up
		}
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
			if b.S.Choices != choices {
				t.Fatalf("the repair lost B's window choices: %+v, want %+v", b.S.Choices, choices)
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
	if ghostTicks < 10 {
		t.Errorf("only %d hashes with B's ghosts up", ghostTicks)
	}
	if newsShown == 0 {
		t.Error("B showed no news: the messages' display state never differed")
	}
	if a.S.Choices == b.S.Choices {
		t.Error("A's and B's window choices agree at the end")
	}
	if len(a.S.Messages) != len(b.S.Messages) {
		t.Errorf("messages: A has %d, B %d", len(a.S.Messages), len(b.S.Messages))
	}
	for i := range min(len(a.S.Messages), len(b.S.Messages)) {
		if ma, mb := a.S.Messages[i], b.S.Messages[i]; ma.Type != mb.Type || ma.CompanyID != mb.CompanyID || ma.Text != mb.Text {
			t.Errorf("message %d: A %d %q, B %d %q", i, ma.Type, ma.Text, mb.Type, mb.Text)
		}
	}
	t.Logf("%d commands, money effects at most A %d / B %d, wave-ticks on B %d, %d messages (shown on B %d ticks), %d hashes with ghosts",
		len(stream), moneyA, moneyB, wavesB, len(a.S.Messages), newsShown, ghostTicks)

	// The messages are in the hash: posted otherwise, the peers part.
	cp, err := TakeCheckpoint(a.S)
	if err != nil {
		t.Fatal(err)
	}
	h0 := cp.Hash
	changed := map[string]func(s *sim.State){
		"another posted":      func(s *sim.State) { s.PostMessage(om, sim.MsgCompanyPromoted, 0xFF, uint16(id), 1, 0xFFFF) },
		"another type":        func(s *sim.State) { s.Messages[0].Type = sim.MsgHaveBeenBeaten },
		"another subject":     func(s *sim.State) { s.Messages[0].Subjects[0] ^= 1 },
		"another text":        func(s *sim.State) { s.Messages[0].Text += "!" },
		"another company":     func(s *sim.State) { s.Messages[0].CompanyID ^= 1 },
		"another date":        func(s *sim.State) { s.Messages[0].Date++ },
		"one fewer":           func(s *sim.State) { s.Messages = s.Messages[1:] },
		"timeActive (same)":   func(s *sim.State) { s.Messages[0].TimeActive ^= 0x8001 },
		"active index (same)": func(s *sim.State) { s.ActiveMessageIndex = 0 },
	}
	for name, f := range changed {
		c, err := Load(cp.Save, om)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Messages) == 0 {
			c.PostMessage(om, sim.MsgCompanyPromoted, 0xFF, uint16(id), 2, 0xFFFF)
			h0 = Hash(c) // a message to change
			cp, _ = TakeCheckpoint(c)
		}
		f(c)
		if same := Hash(c) == h0; same != strings.HasSuffix(name, "(same)") {
			t.Errorf("a message's %s: hash unchanged %v", name, same)
		}
	}
}

// testNews is a screen's news window for UpdateNews: open or not, every
// message shown as a window.
type testNews struct {
	m    *sim.Map
	open bool
}

func (n *testNews) update(m *sim.Map) {
	n.m = m
	m.CloseNewsWindow = n.CloseNews
	m.UpdateNews(n)
}
func (n *testNews) NewsWindowOpen() bool { return n.open }
func (n *testNews) OpenNews(id uint16) {
	if o, ok := n.m.OpenNews(id, 100, func(uint8) sim.NewsType { return sim.NewsWindow }, false); ok && o.Kind != sim.NewsKindNone {
		n.open = true
	}
}
func (n *testNews) CloseNews()                     { n.open = false }
func (n *testNews) SpeedNormal() bool              { return true }
func (n *testNews) NewsSetting(uint8) sim.NewsType { return sim.NewsWindow }
