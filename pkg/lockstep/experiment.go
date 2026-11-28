package lockstep

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/LaPingvino/goloco/pkg/assets"
	_ "github.com/LaPingvino/goloco/pkg/companyai" // registers goloco's AIs (the recording's players)
	"github.com/LaPingvino/goloco/pkg/objects"
	"github.com/LaPingvino/goloco/pkg/scenario"
	"github.com/LaPingvino/goloco/pkg/sim"
)

// Options is the headless experiment's setup (Run).
type Options struct {
	Data     string // the Locomotion folder (Data/, ObjData/)
	Scenario string // a saved game under Data/ (title.dat: the title screen's game)
	AI       string // the goloco AI that plays the recorded game ("buslink")
	Players  int    // how many companies it plays (each a new company)
	Ticks    int    // game ticks to play
	// HashEvery is the ticks between state hashes; CheckpointEvery between
	// checkpoints (a multiple of HashEvery: a checkpoint's hash is that
	// tick's).
	HashEvery, CheckpointEvery int
	// PerturbAt, if not 0, is the tick after which peer B's first player
	// company gets 1000 more cash than A's: a desync the seed check doesn't
	// see at once, that the hash finds and a repair mends.
	PerturbAt int
	Log       io.Writer // progress lines (nil: none)
}

// Report is what the experiment found.
type Report struct {
	Companies     []int // the player companies
	Commands      int   // commands recorded (applied by the AIs)
	Replayed      int   // commands run on peer A
	SameOutcome   int   // of those, with the recording's outcome (OK and cost)
	ReplayedOK    int   // of those, applied
	SeedChecks    int
	HashChecks    int
	Checkpoints   int
	CheckpointLen int // the last checkpoint's size in bytes
	// Desyncs are the ticks where the peers parted, each with what saw it
	// ("seeds" or "hash").
	Desyncs        []string
	Repaired       []string // each repair: from which checkpoint, at which tick
	RepairReplayed int      // commands the repairs replayed
	// Agree: the peers' seeds and hashes are equal at the end (and at
	// every check after the last repair).
	Agree     bool
	FinalHash uint64
	FinalDay  uint32
}

func (r Report) String() string {
	return fmt.Sprintf("companies %v: %d commands recorded, %d replayed (%d applied, %d with the recording's outcome); "+
		"%d seed checks, %d hash checks, %d checkpoints (%d bytes); desyncs %v; repairs %v; agree %v (hash %016x, day %d)",
		r.Companies, r.Commands, r.Replayed, r.ReplayedOK, r.SameOutcome, r.SeedChecks, r.HashChecks, r.Checkpoints,
		r.CheckpointLen, r.Desyncs, r.Repaired, r.Agree, r.FinalHash, r.FinalDay)
}

// LoadGame is a saved game of the game's data with its objects
// (gosave's set-up).
func LoadGame(data, file string) (*sim.State, *objects.ObjectManager, error) {
	sc, err := scenario.LoadScenarioData(filepath.Join(data, "Data", file))
	if err != nil {
		return nil, nil, err
	}
	om := objects.NewObjectManager(filepath.Join(data, "ObjData"))
	if g1, err := assets.LoadG1(filepath.Join(data, "Data", "g1.DAT")); err == nil {
		om.SetBaseSpriteIndex(uint32(g1.GetSpriteCount()))
		om.G1File = g1
	}
	if err := om.LoadAllObjects(); err != nil {
		return nil, nil, err
	}
	for _, po := range sc.PackedObjectsRaw {
		_, _ = om.LoadObjectFromHeaderAndData(po.HeaderBytes, po.Data)
	}
	sim.ReorderObjectsForScenario(om, sc)
	s := &sim.State{}
	s.LoadScenario(sc)
	s.CreateAllMapAnimations(om)
	s.LoadWaves(sc.Waves)
	return s, om, nil
}

type recorded struct {
	c Stamped
	r sim.AIResult
}

// Run is the headless lockstep experiment. (1) The recording: the game is
// played Ticks ticks with Players new companies run by the AI, and every
// command they apply is recorded, stamped for the next tick (the AI issues
// it inside CompanyManager::tick; on a peer it runs at the next tick's
// start). (2) Two peers, A and B, start from the same checkpoint (the
// game's start, a joining peer's download), the companies' AIs released:
// they move by the recorded commands alone, each sent through the wire
// encoding. The seeds are compared every tick, the state hashes every
// HashEvery ticks, and both peers keep a checkpoint every CheckpointEvery.
// (3) With PerturbAt, B is pushed off; the check that sees it repairs B
// from its last agreed checkpoint and the commands since.
func Run(o Options) (Report, error) {
	var rep Report
	logf := func(format string, args ...any) {
		if o.Log != nil {
			fmt.Fprintf(o.Log, format+"\n", args...)
		}
	}
	if o.CheckpointEvery%o.HashEvery != 0 {
		return rep, fmt.Errorf("checkpoints every %d ticks: not a multiple of the hash's %d", o.CheckpointEvery, o.HashEvery)
	}
	s0, om, err := LoadGame(o.Data, o.Scenario)
	if err != nil {
		return rep, err
	}
	for range o.Players {
		id := s0.CreateAICompany(o.AI, sim.AIOptions{}, om)
		if id == 0xFF {
			return rep, fmt.Errorf("no company made for AI %q", o.AI)
		}
		rep.Companies = append(rep.Companies, int(id))
	}
	start, err := TakeCheckpoint(s0)
	if err != nil {
		return rep, err
	}

	// (1) The recording.
	rec, err := Load(start.Save, om)
	if err != nil {
		return rep, err
	}
	if h := Hash(rec); h != start.Hash { // the round trip: a loaded checkpoint is the state saved
		return rep, fmt.Errorf("the start loads with hash %016x, saved %016x", h, start.Hash)
	}
	var stream []recorded
	rec.OnCommand = func(company uint8, cmd sim.Command, r sim.AIResult) {
		c, err := Stamp(rec.ScenarioTicks+1, uint32(len(stream)), company, cmd)
		if err == nil {
			stream = append(stream, recorded{c, r})
		}
	}
	for range o.Ticks {
		rec.Tick(offScreen, om)
	}
	rep.Commands = len(stream)
	if len(stream) > 0 {
		t0 := start.Tick
		logf("recorded %d commands of companies %v in %d ticks (ticks %d-%d of the run)", len(stream), rep.Companies, o.Ticks,
			stream[0].c.Tick-t0, stream[len(stream)-1].c.Tick-t0)
	}

	// (2) The peers.
	a, err := NewPeer("A", start.Save, om, rep.Companies)
	if err != nil {
		return rep, err
	}
	b, err := NewPeer("B", start.Save, om, rep.Companies)
	if err != nil {
		return rep, err
	}
	if ha, hb := Hash(a.S), Hash(b.S); ha != hb {
		return rep, fmt.Errorf("the peers start apart: hashes %016x / %016x", ha, hb)
	}
	a.OnResult = func(c Stamped, r sim.AIResult) {
		rep.Replayed++
		if r.OK {
			rep.ReplayedOK++
		}
		if want := stream[c.Seq].r; want.OK == r.OK && want.Cost == r.Cost {
			rep.SameOutcome++
		}
	}
	for _, rc := range stream { // the authority sends every command ahead of its tick
		a.Send(rc.c)
		b.Send(rc.c)
	}
	var agreed uint32 // the last scenario tick whose hashes agreed
	rep.Agree = true
	for t := 1; t <= o.Ticks; t++ {
		a.Step()
		b.Step()
		if t == o.PerturbAt && len(rep.Companies) > 0 {
			b.S.Companies[rep.Companies[0]].Cash += 1000
			logf("tick %d: B's company %d given 1000", t, rep.Companies[0])
		}
		rep.SeedChecks++
		seedsOff := Seeds(a.S) != Seeds(b.S)
		hashTick := t%o.HashEvery == 0
		hashOff := false
		if hashTick {
			rep.HashChecks++
			var ha, hb uint64
			if t%o.CheckpointEvery == 0 {
				if ha, err = a.Checkpoint(); err == nil {
					hb, err = b.Checkpoint()
				}
				if err != nil {
					return rep, err
				}
				rep.Checkpoints++
				rep.CheckpointLen = len(a.Checkpoints[len(a.Checkpoints)-1].Save)
			} else {
				ha, hb = Hash(a.S), Hash(b.S)
			}
			hashOff = ha != hb
			if !hashOff && !seedsOff {
				agreed = a.S.ScenarioTicks // checkpoints go by the scenario's tick count
			}
		}
		if seedsOff || hashOff {
			what := "seeds"
			if !seedsOff {
				what = "hash"
			}
			rep.Desyncs = append(rep.Desyncs, fmt.Sprintf("%d (%s)", t, what))
			logf("tick %d: desync (%s); last agreed scenario tick %d", t, what, agreed)
			if len(rep.Desyncs) > 3 {
				rep.Agree = false
				return rep, fmt.Errorf("the peers keep parting: %v", rep.Desyncs)
			}
			// (3) B mends: back to its newest checkpoint the hashes agreed on.
			from, n, err := b.Repair(agreed)
			if err != nil {
				rep.Agree = false
				return rep, err
			}
			rep.RepairReplayed += n
			rep.Repaired = append(rep.Repaired, fmt.Sprintf("from %d at %d, %d commands replayed", from, t, n))
			ha, hb := Hash(a.S), Hash(b.S)
			logf("tick %d: B repaired from checkpoint %d: seeds equal %v, hashes %016x / %016x",
				t, from, Seeds(a.S) == Seeds(b.S), ha, hb)
			if ha != hb || Seeds(a.S) != Seeds(b.S) {
				rep.Agree = false
				return rep, fmt.Errorf("tick %d: B still differs after the repair from %d", t, from)
			}
		}
		if t%10000 == 0 {
			logf("tick %d: day %d, seeds %08x %08x, %d commands run", t, a.S.CurrentDay, a.S.Rng1.Srand0(), a.S.Rng1.Srand1(), rep.Replayed)
		}
	}
	if a.Err != nil || b.Err != nil {
		return rep, fmt.Errorf("commands: %v / %v", a.Err, b.Err)
	}
	ha, hb := Hash(a.S), Hash(b.S)
	rep.Agree = rep.Agree && ha == hb && Seeds(a.S) == Seeds(b.S)
	rep.FinalHash, rep.FinalDay = ha, a.S.CurrentDay
	return rep, nil
}
