package lockstep

import (
	"os"
	"testing"

	"github.com/LaPingvino/goloco/pkg/sim"
)

// A flat, empty, dry tile on the map (not one of skip).
func flatTile(s *sim.State, skip map[[2]int]bool) (int, int, bool) {
	for y := 8; y < s.Height-8; y++ {
		for x := 8; x < s.Width-8; x++ {
			if skip[[2]int{x, y}] {
				continue
			}
			ok := true
			for dy := -1; dy <= 1 && ok; dy++ {
				for dx := -1; dx <= 1 && ok; dx++ {
					t := s.TileAt(x+dx, y+dy)
					ok = t != nil && len(t.Order) == 1 && t.Slope == 0 && t.WaterLevel == 0 && !t.IsIndustrial &&
						t.BaseZ == s.TileAt(x, y).BaseZ
				}
			}
			if ok {
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						skip[[2]int{x + dx, y + dy}] = true
					}
				}
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// uiStep is one player action: the command the windows now issue
// (Map.DoCommand) and what the window did before (DoCommandFor with the
// command function in a closure), on a state of its own.
type uiStep struct {
	tick int
	cmd  func() sim.Command
	old  func(s *sim.State, c *sim.Cmd) (int32, bool)
}

// The player's commands (LOOP.md Multiplayer (a)) on three copies of a
// game: R as the windows ran them before (the closures), U through
// Map.DoCommand as they run now, recorded by OnCommand, and a peer that
// replays U's recording off the wire (Stamp, DecodeCommand, RunCommand on
// the stamped tick). All three end on the same state hash, and each
// command's outcome is the same in R and U.
func TestUICommandsReplay(t *testing.T) {
	const data = "../../../locomotion"
	if _, err := os.Stat(data + "/Data/title.dat"); err != nil {
		t.Skip("game data not present")
	}
	s0, om, err := LoadGame(data, "title.dat")
	if err != nil {
		t.Fatal(err)
	}
	trains, err := s0.Trains()
	if err != nil || len(trains) == 0 {
		t.Skip("no train on the title save")
	}
	train := s0.Entities[trains[0].Head]
	p := train.Owner // the player: the first train's company
	for len(s0.UnlockedVehicles) <= int(p) {
		s0.UnlockedVehicles = append(s0.UnlockedVehicles, [7]uint32{})
	}
	for _, car := range trains[0].Cars { // its cars buyable, so it can be cloned
		id := s0.Entities[car[0].Front].ObjectID
		s0.UnlockedVehicles[p][id/32] |= 1 << (id % 32)
	}
	s0.Companies[p].Cash += 5_000_000 // enough for the clone and the loan's payback
	colour := uint8(0xFF)
	for v := uint8(0); v < 31 && colour == 0xFF; v++ { // a colour no rival has (the query alone)
		a := sim.ChangeCompanyColour{ColourSchemeChange: sim.ColourSchemeChange{Company: p, Value: v, IsPrimary: true}}
		if s0.DoCommand(&sim.Cmd{Company: p, Objects: om}, a, 0).OK {
			colour = v
		}
	}
	var trackObj uint8
	for _, row := range s0.Tiles {
		for _, t := range row {
			if len(t.Tracks) > 0 {
				trackObj = t.Tracks[0].TrackObjectID
			}
		}
	}
	skip := map[[2]int]bool{}
	var tiles [5][2]int
	for i := range tiles {
		x, y, ok := flatTile(s0, skip)
		if !ok {
			t.Skip("not enough flat land")
		}
		tiles[i] = [2]int{x, y}
	}
	start, err := TakeCheckpoint(s0)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Load(start.Save, om)
	if err != nil {
		t.Fatal(err)
	}
	u, err := Load(start.Save, om)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := NewPeer("P", start.Save, om, nil)
	if err != nil {
		t.Fatal(err)
	}

	z := func(i int) int32 { return int32(r.TileAt(tiles[i][0], tiles[i][1]).BaseZ) * 4 }
	wx := func(i int) int32 { return int32(tiles[i][0]) * 32 }
	wy := func(i int) int32 { return int32(tiles[i][1]) * 32 }
	land := sim.LandArgs{CX: wx(0) + 16, CY: wy(0) + 16, AX: tiles[0][0], AY: tiles[0][1], BX: tiles[0][0], BY: tiles[0][1], Corner: 4}
	area := sim.TileArea{AX: tiles[2][0], AY: tiles[2][1], BX: tiles[2][0] + 1, BY: tiles[2][1]}
	track := sim.TrackPlacement{X: wx(3), Y: wy(3), Z: z(3), Bridge: 0xFF, TrackObjectID: trackObj}
	tree := sim.TreePlacement{X: wx(1), Y: wy(1), Quadrant: 1, Type: 0, BuildImmediately: true}
	loan := max(r.Companies[p].CurrentLoan-10000, 0)
	var clone uint16 = sim.EntityIDNull
	g1 := func(*sim.State) sim.G1Raw { g, _ := om.G1File.(sim.G1Raw); return g }
	steps := []uiStep{
		{5, func() sim.Command { return sim.ChangeLoan{To: loan} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureLoanInterest, func(f uint8) (int32, bool) { return s.ChangeLoan(c, f, loan) })
		}},
		{5, func() sim.Command { return sim.RenameCompany{Company: int(p), Name: "Replay Lines"} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureMiscellaneous, func(f uint8) (int32, bool) { return s.RenameCompany(c, f, int(p), "Replay Lines") })
		}},
		{6, func() sim.Command { return sim.RenameCompanyOwner{Company: int(p), Name: "A. Replay"} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureMiscellaneous, func(f uint8) (int32, bool) { return s.RenameCompanyOwner(c, f, int(p), "A. Replay", om) })
		}},
		{7, func() sim.Command {
			return sim.ChangeCompanyColour{ColourSchemeChange: sim.ColourSchemeChange{Company: p, Value: colour, IsPrimary: true}}
		}, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			a := sim.ColourSchemeChange{Company: p, Value: colour, IsPrimary: true}
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureMiscellaneous, func(f uint8) (int32, bool) { return s.ChangeCompanyColourScheme(c, f, a, om) })
		}},
		{8, func() sim.Command { return sim.RenameTown{Town: 0, Name: "Replayville"} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureMiscellaneous, func(f uint8) (int32, bool) { return s.RenameTown(c, f, 0, "Replayville", g1(s)) })
		}},
		{10, func() sim.Command { return sim.RaiseLand{LandArgs: land} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureConstruction, func(f uint8) (int32, bool) { return s.RaiseLand(c, f, land) })
		}},
		{12, func() sim.Command { return sim.BuildTree{TreePlacement: tree} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureConstruction, func(f uint8) (int32, bool) {
				cost, _, ok := s.CreateTreeCmd(c, f, tree)
				return cost, ok
			})
		}},
		{14, func() sim.Command { return sim.ChangeLandMaterial{TileArea: area, LandType: 1} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureConstruction, func(f uint8) (int32, bool) {
				return s.ChangeLandMaterial(c, f, area.AX, area.AY, area.BX, area.BY, 1)
			})
		}},
		{16, func() sim.Command { return sim.BuildTrack{TrackPlacement: track} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureConstruction, func(f uint8) (int32, bool) { return s.CreateTrack(c, f, track) })
		}},
		{40, func() sim.Command {
			return sim.RemoveTrack{TrackRemoval: sim.TrackRemoval{X: track.X, Y: track.Y, Z: track.Z, TrackObjectID: trackObj}}
		}, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			a := sim.TrackRemoval{X: track.X, Y: track.Y, Z: track.Z, TrackObjectID: trackObj}
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureConstruction, func(f uint8) (int32, bool) { return s.RemoveTrack(c, f, a, g1(s)) })
		}},
		{42, func() sim.Command {
			return sim.ClearLand{CX: wx(4) + 16, CY: wy(4) + 16, TileArea: sim.TileArea{AX: tiles[4][0], AY: tiles[4][1], BX: tiles[4][0], BY: tiles[4][1]}}
		},
			func(s *sim.State, c *sim.Cmd) (int32, bool) {
				return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureConstruction, func(f uint8) (int32, bool) {
					return s.ClearLand(c, f, wx(4)+16, wy(4)+16, tiles[4][0], tiles[4][1], tiles[4][0], tiles[4][1])
				})
			}},
		{50, func() sim.Command { return sim.SpeedControl{Head: train.ID, Speed: -20} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureTrainRunningCosts, func(f uint8) (int32, bool) { return s.VehicleSpeedControl(c, f, train.ID, -20) })
		}},
		{60, func() sim.Command { return sim.CloneVehicle{Head: train.ID} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			var h uint16
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureVehiclePurchases, func(f uint8) (int32, bool) { return s.CloneVehicle(c, f, train.ID, &h) })
		}},
		{90, func() sim.Command { return sim.SellVehicle{Head: clone} }, func(s *sim.State, c *sim.Cmd) (int32, bool) {
			return s.DoCommandFor(c, sim.CmdApply, sim.ExpenditureVehicleDisposals, func(f uint8) (int32, bool) { return s.VehicleSell(c, f, clone) })
		}},
	}

	var stream []Stamped
	u.OnCommand = func(company uint8, cmd sim.Command, _ sim.AIResult) {
		st, err := Stamp(u.ScenarioTicks+1, uint32(len(stream)), company, cmd)
		if err != nil {
			t.Fatal(err)
		}
		stream = append(stream, st)
	}
	player := func() *sim.Cmd { return &sim.Cmd{Company: p, Objects: om} } // the windows' playerCmd
	applied, k := 0, 0
	const ticks = 120
	for tick := 0; tick < ticks; tick++ {
		for ; k < len(steps) && steps[k].tick == tick; k++ {
			st := steps[k]
			cmd := st.cmd()
			ru := u.DoCommand(player(), cmd, sim.CmdApply)
			cost, ok := st.old(r, player())
			if ru.OK != ok || ru.Cost != cost {
				t.Errorf("tick %d %s: now %v %d, before %v %d", tick, cmd, ru.OK, ru.Cost, ok, cost)
			}
			if ru.OK {
				applied++
			}
			if _, isClone := cmd.(sim.CloneVehicle); isClone {
				clone = ru.Vehicle
			}
			t.Logf("tick %d %s: ok %v cost %d", tick, cmd, ru.OK, ru.Cost)
			if hr, hu := Hash(r), Hash(u); hr != hu {
				t.Fatalf("tick %d %s: R and U part: %016x / %016x", tick, cmd, hr, hu)
			}
		}
		r.Tick(offScreen, om)
		u.Tick(offScreen, om)
	}
	if applied != len(steps) {
		t.Errorf("%d of %d commands applied", applied, len(steps))
	}
	if len(stream) != len(steps) { // every applied command is sent, refused or not (GameCommands.cpp 276-284)
		t.Errorf("%d commands recorded, %d issued", len(stream), len(steps))
	}
	for _, c := range stream {
		peer.Send(c)
	}
	for range ticks {
		peer.Step()
	}
	if peer.Err != nil {
		t.Fatal(peer.Err)
	}
	hr, hu, hp := Hash(r), Hash(u), Hash(peer.S)
	if hr != hu || hu != hp {
		t.Fatalf("hashes after %d ticks: before %016x, now %016x, replayed %016x", ticks, hr, hu, hp)
	}
}
