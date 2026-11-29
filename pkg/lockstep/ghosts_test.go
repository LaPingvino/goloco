package lockstep

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"sort"
	"testing"

	"github.com/LaPingvino/goloco/pkg/objects"
	"github.com/LaPingvino/goloco/pkg/scenario"
	"github.com/LaPingvino/goloco/pkg/sim"
)

// ghostFlags are the construction windows' ghost commands' flags
// (placeTrackGhost, placeSignalGhost, the station and overhead tabs).
const ghostFlags = sim.CmdApply | sim.CmdPreventBuildingClearing | sim.CmdNoErrorWindow | sim.CmdNoPayment | sim.CmdGhost

// ghostsOn puts one of each construction ghost on s as company's screen
// would — a track piece and a road piece on empty land, signals on a bare
// track, a signal on the empty side of a real one, a track mod and a
// station on tracks; the industry tool's ghost; the pickup tool's ghost
// of a train of the company off the map, if it has one — and returns their
// removal and what was placed. The
// company must be s's controlling company (a ghost is the screen's).
func ghostsOn(s *sim.State, om *objects.ObjectManager, company uint8) (off func(), placed []string) {
	c := &sim.Cmd{Company: company, Objects: om, Players: func(id uint8) bool { return s.IsPlayerCompany(int(id)) }}
	var g1 sim.G1Raw
	if om != nil {
		g1, _ = om.G1File.(sim.G1Raw)
	}
	var offs []func()
	used := map[[2]int]bool{}
	// Bare straight tracks of the company, one per use.
	var bare [][2]int
	var oneSided [][2]int
	for y := 1; y < s.Height-1; y++ {
		for x := 1; x < s.Width-1; x++ {
			t := s.TileAt(x, y)
			for i := range t.Tracks {
				tk := &t.Tracks[i]
				if tk.Owner != company || tk.TrackID != 0 || tk.Ghost || tk.AiAllocated || tk.HasBridge || tk.HasStation || tk.HasLevelCrossing || tk.Mods != 0 {
					continue
				}
				if !tk.HasSignal && len(t.Tracks) == 1 {
					bare = append(bare, [2]int{x, y})
				}
				if tk.HasSignal && len(t.Signals) == 1 && t.Signals[0].Sides[0].HasSignal() != t.Signals[0].Sides[1].HasSignal() {
					oneSided = append(oneSided, [2]int{x, y})
				}
			}
		}
	}
	take := func(l [][2]int) (int, int, *scenario.TrackElement, bool) {
		for _, p := range l {
			if !used[p] {
				used[p] = true
				t := s.TileAt(p[0], p[1])
				return p[0], p[1], &t.Tracks[0], true
			}
		}
		return 0, 0, nil, false
	}
	signalType := uint8(0xFF)
	for i, o := range om.TrainSignalObjects {
		if o != nil {
			signalType = uint8(i)
			break
		}
	}
	if x, y, tk, ok := take(bare); ok && signalType != 0xFF {
		a := sim.SignalPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(tk.BaseZ) * 4, Rotation: tk.Rotation, TrackID: tk.TrackID,
			Type: signalType, TrackObjectID: tk.TrackObjectID, Left: true, Right: true}
		if _, ok := s.CreateSignal(c, ghostFlags, a); ok {
			placed = append(placed, fmt.Sprintf("signals on a bare track at %d,%d", x, y))
			offs = append(offs, func() {
				s.RemoveSignal(c, ghostFlags, signalRemoval(a))
			})
		}
	}
	if x, y, tk, ok := take(oneSided); ok && signalType != 0xFF {
		sig := &s.TileAt(x, y).Signals[0]
		a := sim.SignalPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(tk.BaseZ) * 4, Rotation: tk.Rotation, TrackID: tk.TrackID,
			Type: signalType, TrackObjectID: tk.TrackObjectID, Left: !sig.Sides[0].HasSignal(), Right: !sig.Sides[1].HasSignal()}
		if _, ok := s.CreateSignal(c, ghostFlags, a); ok {
			placed = append(placed, fmt.Sprintf("a signal on a real signal's empty side at %d,%d", x, y))
			offs = append(offs, func() {
				s.RemoveSignal(c, ghostFlags, signalRemoval(a))
			})
		}
	}
	if x, y, tk, ok := take(bare); ok {
		a := sim.TrackModsPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(tk.BaseZ) * 4, Rotation: tk.Rotation, TrackID: tk.TrackID,
			Type: 1, TrackObjectID: tk.TrackObjectID, Section: sim.ModSectionSingle}
		if _, ok := s.CreateTrackMod(c, ghostFlags, a); ok {
			placed = append(placed, fmt.Sprintf("a track mod at %d,%d", x, y))
			offs = append(offs, func() { s.RemoveTrackMod(c, ghostFlags, a) })
		}
	}
	for i, o := range om.TrainStationObjects {
		if o == nil {
			continue
		}
		if x, y, tk, ok := take(bare); ok {
			a := sim.TrainStationPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(tk.BaseZ) * 4, Rotation: tk.Rotation, TrackID: tk.TrackID,
				TrackObjectID: tk.TrackObjectID, Type: uint8(i)}
			if _, ok := s.CreateTrainStation(c, ghostFlags, a, g1); ok {
				placed = append(placed, fmt.Sprintf("a station at %d,%d", x, y))
				offs = append(offs, func() {
					s.RemoveTrainStation(c, ghostFlags, sim.TrainStationRemoval{X: a.X, Y: a.Y, Z: a.Z, Rotation: a.Rotation, TrackID: a.TrackID, TrackObjectID: a.TrackObjectID}, g1)
				})
			}
		}
		break
	}
	// A track piece and a road piece on flat empty land.
	trackObj, roadObj := uint8(0xFF), uint8(0xFF)
	if _, _, tk, ok := take(bare); ok {
		trackObj = tk.TrackObjectID
	}
	for i := range om.RoadObjects {
		if om.GetRoadObjectByIndex(i) != nil {
			roadObj = uint8(i)
			break
		}
	}
	empty := func() (int, int, bool) {
		for y := 16; y < s.Height-16; y++ {
			for x := 16; x < s.Width-16; x++ {
				t := s.TileAt(x, y)
				if !used[[2]int{x, y}] && len(t.Order) == 1 && t.Slope == 0 && t.WaterLevel == 0 {
					used[[2]int{x, y}] = true
					return x, y, true
				}
			}
		}
		return 0, 0, false
	}
	if x, y, ok := empty(); ok && trackObj != 0xFF {
		a := sim.TrackPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(s.TileAt(x, y).BaseZ) * 4, TrackID: 0, Bridge: 0xFF, TrackObjectID: trackObj}
		if r := s.DoCommand(c, sim.BuildTrack{TrackPlacement: a}, ghostFlags); r.OK {
			placed = append(placed, fmt.Sprintf("a track piece at %d,%d", x, y))
			offs = append(offs, func() {
				s.RemoveTrack(c, ghostFlags&^sim.CmdPreventBuildingClearing, sim.TrackRemoval{X: a.X, Y: a.Y, Z: a.Z, TrackID: 0, TrackObjectID: trackObj}, g1)
			})
		}
	}
	if x, y, ok := empty(); ok && roadObj != 0xFF {
		a := sim.RoadPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(s.TileAt(x, y).BaseZ) * 4, RoadID: 0, Bridge: 0xFF, RoadObjectID: roadObj}
		if r := s.DoCommand(c, sim.BuildRoad{RoadPlacement: a}, ghostFlags); r.OK {
			placed = append(placed, fmt.Sprintf("a road piece at %d,%d", x, y))
			offs = append(offs, func() {
				s.RemoveRoad(c, ghostFlags&^sim.CmdPreventBuildingClearing, sim.RoadRemoval{X: a.X, Y: a.Y, Z: a.Z, RoadID: 0, RoadObjectID: roadObj}, g1)
			})
		}
	}
	// The pickup tool's ghost (sim ghostlayer.go): a train of the company
	// off the map placed as a ghost, as near its running trains as it goes
	// (in a block they come to).
	for i := range s.Entities {
		h := s.Entities[i]
		if h.EntityType != scenario.VehicleTypeHead || h.Owner != company || h.TileX != -1 || h.Mode > 1 {
			continue
		}
		var running [][2]int
		for j := range s.Entities {
			if e := s.Entities[j]; e.EntityType == scenario.VehicleTypeHead && e.Owner == company && e.TileX != -1 && e.Mode == h.Mode {
				running = append(running, [2]int{int(e.TileX) / 32, int(e.TileY) / 32})
			}
		}
		near := func(cmd sim.Command) int {
			p := cmd.(sim.PlaceVehicle)
			best := 1 << 30
			for _, r := range running {
				best = min(best, abs(int(p.X/32)-r[0])+abs(int(p.Y/32)-r[1]))
			}
			return best
		}
		cands := vehiclePlacements(s, om, h.ID)
		sort.SliceStable(cands, func(i, j int) bool { return near(cands[i]) < near(cands[j]) })
		for _, p := range cands {
			if s.PlaceVehicleGhost(c, p) {
				placed = append(placed, fmt.Sprintf("vehicle %d's ghost: %v (%d tiles from a running one)", h.ID, p, near(p)))
				offs = append(offs, s.RemoveVehicleGhost)
				break
			}
		}
		break
	}
	// The Fund New Industries tool's ghost (sim ghostlayer.go).
industry:
	for typ := range om.IndustryObjects {
		if om.GetIndustryObjectByIndex(typ) == nil {
			continue
		}
		for y := 8; y < s.Height-8; y += 5 {
			for x := 8; x < s.Width-8; x += 5 {
				if used[[2]int{x, y}] {
					continue
				}
				a := sim.IndustryPlacement{Type: uint8(typ), X: int32(x) * 32, Y: int32(y) * 32, BuildImmediately: true, Srand0: uint32(x), Srand1: uint32(y)}
				const flags = sim.CmdApply | sim.CmdNoErrorWindow | sim.CmdNoPayment | sim.CmdGhost
				if r := s.DoCommand(c, sim.BuildIndustry{IndustryPlacement: a}, flags); r.OK {
					placed = append(placed, fmt.Sprintf("an industry of type %d at %d,%d", typ, x, y))
					id := r.Industry
					offs = append(offs, func() { s.DoCommand(c, sim.RemoveIndustry{Industry: id}, flags) })
					break industry
				}
			}
		}
	}
	return func() {
		for i := len(offs) - 1; i >= 0; i-- {
			offs[i]()
		}
	}, placed
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// trackCompany is the company with the most track on s.
func trackCompany(s *sim.State) uint8 {
	n := map[uint8]int{}
	best := uint8(0)
	for y := range s.Tiles {
		for x := range s.Tiles[y] {
			for _, tk := range s.Tiles[y][x].Tracks {
				if n[tk.Owner]++; n[tk.Owner] > n[best] {
					best = tk.Owner
				}
			}
		}
	}
	return best
}

func signalRemoval(a sim.SignalPlacement) sim.SignalRemoval {
	return sim.SignalRemoval{X: a.X, Y: a.Y, Z: a.Z, Rotation: a.Rotation, TrackID: a.TrackID, Index: a.Index,
		TrackObjectID: a.TrackObjectID, Left: a.Left, Right: a.Right}
}

// sharedDiff lists where two states' shared parts (SharedState of their
// snapshots) differ: the GameState offsets and the tile element bytes.
func sharedDiff(a, b *sim.State) []string {
	fa, fb := snapshot(a), snapshot(b)
	ga, ta := scenario.SharedState(fa.GameState, fa.TileElements)
	gb, tb := scenario.SharedState(fb.GameState, fb.TileElements)
	var out []string
	for i := range min(len(ga), len(gb)) {
		if ga[i] != gb[i] && len(out) < 20 {
			out = append(out, fmt.Sprintf("gs 0x%X: %02x / %02x", i, ga[i], gb[i]))
		}
	}
	if len(ta) != len(tb) {
		out = append(out, fmt.Sprintf("tiles: %d / %d bytes", len(ta), len(tb)))
	} else {
		for i := 0; i < len(ta); i += 8 {
			if !bytes.Equal(ta[i:i+8], tb[i:i+8]) && len(out) < 40 {
				out = append(out, fmt.Sprintf("tile element %d: % x / % x", i/8, ta[i:i+8], tb[i:i+8]))
			}
		}
	}
	if !bytes.Equal(fa.GolocoAI, fb.GolocoAI) || !bytes.Equal(fa.GolocoText, fb.GolocoText) {
		out = append(out, "goloco chunks")
	}
	return out
}

// A screen's ghosts stay out of the shared state: a peer with every kind
// of ghost up — the construction windows', the Fund New Industries tool's
// and the pickup tool's train — hashes as one with none, and again once
// they are removed. A real signal or mod where the ghost was does change the hash.
func TestGhostsOutOfHash(t *testing.T) {
	const data = "../../../locomotion"
	if _, err := os.Stat(data + "/Data/title.dat"); err != nil {
		t.Skip("game data not present")
	}
	s0, om, err := LoadGame(data, "title.dat")
	if err != nil {
		t.Fatal(err)
	}
	cp, err := TakeCheckpoint(s0)
	if err != nil {
		t.Fatal(err)
	}
	a, err := Load(cp.Save, om)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load(cp.Save, om)
	if err != nil {
		t.Fatal(err)
	}
	company := trackCompany(b)
	a.ControllingCompany, b.ControllingCompany = company, company // the ghosts' screen (a ghost mod is the controlling company's)
	// A train off the map, for the pickup tool's ghost.
	if _, ok := liftOne(om, company, 0, a, b); !ok {
		t.Fatal("no train lifted")
	}
	off, placed := ghostsOn(b, om, company)
	t.Logf("company %d: %v", company, placed)
	if len(placed) < 8 {
		t.Errorf("only %d ghosts placed: %v", len(placed), placed)
	}
	if d := sharedDiff(a, b); len(d) != 0 {
		t.Errorf("with the ghosts up the shared state differs:\n%v", d)
	}
	// What the save leaves to the model, compared as held.
	if !reflect.DeepEqual(a.Entities, b.Entities) || !reflect.DeepEqual(a.Routings, b.Routings) ||
		!reflect.DeepEqual(a.Industries, b.Industries) || !reflect.DeepEqual(a.Animations, b.Animations) || !reflect.DeepEqual(a.StationNames, b.StationNames) {
		t.Error("with the ghosts up the entities, routings, industries, animations or stations differ")
	}
	if Seeds(a) != Seeds(b) {
		t.Error("placing the ghosts drew the main rng")
	}
	off()
	if d := sharedDiff(a, b); len(d) != 0 {
		t.Errorf("with the ghosts removed the shared state differs:\n%v", d)
	}
	// The same commands for real do change it.
	c, err := Load(cp.Save, om)
	if err != nil {
		t.Fatal(err)
	}
	c.ControllingCompany = company
	h := Hash(c)
	ghostsOn(c, om, company) // placed as ghosts …
	for y := range c.Tiles { // … then made real: the hash must see them
		for x := range c.Tiles[y] {
			tl := &c.Tiles[y][x]
			for i := range tl.Signals {
				if tl.Signals[i].LeftGhost {
					tl.Signals[i].LeftGhost = false
				}
				if tl.Signals[i].RightGhost {
					tl.Signals[i].RightGhost = false
				}
				tl.Signals[i].Ghost = false
			}
			for i := range tl.Tracks {
				if tl.Tracks[i].HasGhostMods {
					tl.Tracks[i].HasGhostMods, tl.Tracks[i].Mods = false, tl.Tracks[i].Mods|1
				}
			}
		}
	}
	if Hash(c) == h {
		t.Error("real signals and mods where the ghosts were leave the hash as it was")
	}
}
