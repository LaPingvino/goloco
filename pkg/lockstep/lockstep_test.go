package lockstep

import (
	"os"
	"strings"
	"testing"

	"github.com/LaPingvino/goloco/pkg/sim"
)

// A command goes over the wire and comes back the same.
func TestCommandWire(t *testing.T) {
	for _, cmd := range []sim.Command{
		sim.BuildRoad{RoadPlacement: sim.RoadPlacement{X: 32, Y: 64, Z: 8, Rotation: 2, RoadID: 3, Bridge: 0xFF, RoadObjectID: 1}},
		sim.AppendOrder{Head: 7, Raw: []byte{1, 2, 3}},
		sim.ChangeLoan{To: 250000},
	} {
		c, err := Stamp(10, 1, 3, cmd)
		if err != nil {
			t.Fatal(err)
		}
		back, err := sim.DecodeCommand(c.Kind, c.Args)
		if err != nil {
			t.Fatal(err)
		}
		if back.String() != cmd.String() {
			t.Errorf("%s came back as %s", cmd, back)
		}
	}
	if _, err := sim.DecodeCommand("NoSuchCommand", []byte("{}")); err == nil {
		t.Error("an unknown kind decoded")
	}
}

// The headless lockstep experiment (docs/MULTIPLAYER.md): two peers fed the
// command stream a buslink company played on the title save agree tick for
// tick; B pushed off is found by the hash and repaired from a checkpoint
// and the commands since. Short by default; GOLOCO_LOCKSTEP_LONG=1 plays
// 100,000 ticks (go test -timeout 60m ./pkg/lockstep, or go run ./cmd/lockstep).
func TestLockstepExperiment(t *testing.T) {
	o := Options{Data: "../../../locomotion", Scenario: "title.dat", AI: "buslink", Players: 1,
		Ticks: 4000, HashEvery: 100, CheckpointEvery: 100, PerturbAt: 250}
	// buslink's commands come at ticks 19-467: B is pushed off amid them, so
	// the repair (from the checkpoint at 200, found at 300) replays some.
	long := os.Getenv("GOLOCO_LOCKSTEP_LONG") != ""
	if long {
		o.Ticks, o.CheckpointEvery, o.PerturbAt = 100000, 1000, 61350
	}
	if _, err := os.Stat(o.Data + "/Data/title.dat"); err != nil {
		t.Skip("game data not present")
	}
	var log strings.Builder
	o.Log = &log
	rep, err := Run(o)
	t.Log(log.String())
	t.Log(rep)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Commands == 0 || rep.Replayed != rep.Commands {
		t.Errorf("%d commands recorded, %d replayed", rep.Commands, rep.Replayed)
	}
	if rep.ReplayedOK == 0 {
		t.Error("no replayed command applied: the stream says nothing")
	}
	if len(rep.Desyncs) != 1 || len(rep.Repaired) != 1 {
		t.Errorf("want the one desync, found and repaired: desyncs %v, repairs %v", rep.Desyncs, rep.Repaired)
	}
	if !long && rep.RepairReplayed == 0 {
		t.Errorf("the repair replayed no commands: %v", rep.Repaired)
	}
	if !rep.Agree {
		t.Error("the peers disagree at the end")
	}
}
