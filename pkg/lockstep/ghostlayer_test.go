package lockstep

import (
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/LaPingvino/goloco/pkg/objects"
	"github.com/LaPingvino/goloco/pkg/scenario"
	"github.com/LaPingvino/goloco/pkg/sim"
)

// mapDiff lists the fields of two states' maps that differ, the View (a
// screen's) and the hooks (funcs) left out: a reflect walk of everything
// else, the unexported fields too.
func mapDiff(a, b *sim.State) []string {
	ma, mb := a.Map, b.Map
	for _, m := range []*sim.Map{&ma, &mb} {
		m.View = sim.View{}
		m.Sounds = nil // asked-for sounds: the screen's speakers
		m.InvalidateEntity, m.InvalidateTile, m.AutosaveCheck, m.CloseNewsWindow, m.CompanyRemoved, m.OnCommand = nil, nil, nil, nil, nil, nil
	}
	var out []string
	if d := tileDiff(a, b); d != nil {
		out = append(out, d...)
	}
	ma.Tiles, mb.Tiles = nil, nil
	if reflect.DeepEqual(ma, mb) {
		return out
	}
	va, vb := reflect.ValueOf(ma), reflect.ValueOf(mb)
	for i := range va.NumField() {
		f := va.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		if !reflect.DeepEqual(va.Field(i).Interface(), vb.Field(i).Interface()) {
			out = append(out, f.Name)
		}
	}
	if len(out) == 0 {
		out = append(out, "an unexported field")
	}
	return out
}

// vehiclePlacements are place commands for head to try: on every track or
// road piece of its type (rail, road), every terminal of every airport
// (air), every dock (water).
func vehiclePlacements(s *sim.State, om *objects.ObjectManager, head uint16) []sim.Command {
	tr, err := s.TrainOf(head)
	if err != nil {
		return nil
	}
	h := s.Entities[tr.Head]
	var out []sim.Command
	switch h.Mode {
	case 0, 1:
		for y := range s.Tiles {
			for x := range s.Tiles[y] {
				t := &s.Tiles[y][x]
				px, py := int32(x)*32, int32(y)*32
				if h.Mode == 0 {
					for _, tk := range t.Tracks {
						if tk.TrackObjectID == h.TrackType && tk.Owner == h.Owner && !tk.Ghost && !tk.AiAllocated {
							out = append(out, sim.PlaceVehicle{VehiclePlacement: sim.VehiclePlacement{X: px, Y: py, Z: int32(tk.BaseZ) * 4,
								TrackAndDirection: uint16(tk.TrackID)<<3 | uint16(tk.Rotation), Head: head}})
						}
					}
				} else {
					for _, rd := range t.Roads {
						if (rd.RoadObjectID == h.TrackType || h.TrackType == 0xFF) && !rd.Ghost && !rd.AiAllocated {
							out = append(out, sim.PlaceVehicle{VehiclePlacement: sim.VehiclePlacement{X: px, Y: py, Z: int32(rd.BaseZ) * 4,
								TrackAndDirection: uint16(rd.RoadID)<<3 | uint16(rd.Rotation), Head: head}})
						}
					}
				}
			}
		}
	case 2:
		for id := range s.StationNames {
			p := s.StationNames[id].AirportStartPos
			t := s.TileAt(int(p[0])>>5, int(p[1])>>5)
			if t == nil {
				continue
			}
			for _, el := range t.Stations {
				if el.StationType != 2 || int(el.ObjectID) >= len(om.AirportObjects) || om.AirportObjects[el.ObjectID] == nil {
					continue
				}
				for n, node := range om.AirportObjects[el.ObjectID].MovementNodes {
					if node.Flags&objects.AirportNodeTerminal != 0 {
						out = append(out, sim.PlaceVehicleAir{VehicleAirPlacement: sim.VehicleAirPlacement{StationID: uint16(id), AirportNode: uint8(n), Head: head}})
					}
				}
			}
		}
	case 3:
		for y := range s.Tiles {
			for x := range s.Tiles[y] {
				for _, el := range s.Tiles[y][x].Stations {
					if el.StationType == 3 && el.SequenceIndex == 0 {
						out = append(out, sim.PlaceVehicleWater{VehicleWaterPlacement: sim.VehicleWaterPlacement{X: int32(x) * 32, Y: int32(y) * 32, Z: int32(el.BaseZ) * 4, Head: head}})
					}
				}
			}
		}
	}
	return out
}

// liftOne lifts, on every state given, the company's first placed vehicle
// of a transport mode (the real pickup command): its head.
func liftOne(om *objects.ObjectManager, company, mode uint8, ss ...*sim.State) (uint16, bool) {
	s := ss[0]
	for i := range s.Entities {
		h := s.Entities[i]
		if h.EntityType != scenario.VehicleTypeHead || h.Owner != company || h.TileX == -1 || h.Mode != mode {
			continue
		}
		ok := true
		for _, st := range ss {
			c := &sim.Cmd{Company: company, Objects: om}
			var lifted bool
			switch h.Mode {
			case 2:
				_, lifted = st.VehiclePickupAir(c, sim.CmdApply, h.ID)
			case 3:
				_, lifted = st.VehiclePickupWater(c, sim.CmdApply, h.ID)
			default:
				_, lifted = st.VehiclePickup(c, sim.CmdApply, h.ID)
			}
			ok = ok && lifted
		}
		if ok {
			return h.ID, true
		}
	}
	return 0, false
}

// partsOf is head's components on s (applyToComponents order).
func partsOf(s *sim.State, head uint16) []scenario.VehicleEntity {
	tr, err := s.TrainOf(head)
	if err != nil {
		return nil
	}
	ids := []int{tr.Head, tr.Veh1, tr.Veh2}
	for _, car := range tr.Cars {
		for _, cc := range car {
			ids = append(ids, cc.Front, cc.Back, cc.Body)
		}
	}
	ids = append(ids, tr.Tail)
	var out []scenario.VehicleEntity
	for _, i := range ids {
		out = append(out, s.Entities[i])
	}
	return out
}

func gameStates(t *testing.T, n int) ([]*sim.State, *objects.ObjectManager, Checkpoint) {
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
	var out []*sim.State
	for range n {
		s, err := Load(cp.Save, om)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out, om, cp
}

// The pickup tool's ghost vehicle is this screen's (sim ghostlayer.go): a
// peer with one up — rail, road, air, water as the title save has them —
// holds the same map as a peer with none, field for field, and goes on
// alike; the ghost is posed as the real placement then poses the train.
// Upstream's ghost command (the train itself placed, flagged) does part
// the maps: the check sees it.
func TestVehicleGhostOutOfState(t *testing.T) {
	_, om, cp := gameStates(t, 0)
	covered := 0
	for company := uint8(0); company < 15; company++ {
		for mode := uint8(0); mode < 4; mode++ {
			// Four fresh states from the save, the company's first vehicle
			// of the mode lifted on each (the real pickup command).
			var a, b, real, old *sim.State
			for _, s := range []**sim.State{&a, &b, &real, &old} {
				var err error
				if *s, err = Load(cp.Save, om); err != nil {
					t.Fatal(err)
				}
			}
			head, ok := liftOne(om, company, mode, a, b, real, old)
			if !ok {
				continue
			}
			a.ControllingCompany, b.ControllingCompany = company, company
			c := &sim.Cmd{Company: company, Objects: om, Players: func(id uint8) bool { return b.IsPlayerCompany(int(id)) }}
			var cmd sim.Command
			for _, p := range vehiclePlacements(b, om, head) {
				if b.PlaceVehicleGhost(c, p) {
					cmd = p
					break
				}
			}
			if cmd == nil {
				t.Logf("company %d mode %d: vehicle %d finds no place", company, mode, head)
				continue
			}
			covered |= 1 << mode
			if !b.HasVehicleGhost(head) || len(b.VehicleGhost.Parts) == 0 {
				t.Fatalf("mode %d: placed, but no ghost", mode)
			}
			if d := mapDiff(a, b); d != nil {
				t.Errorf("mode %d (%v): with the ghost up the maps differ in %v", mode, cmd, d)
			}
			if Hash(a) != Hash(b) {
				t.Errorf("mode %d: with the ghost up the hashes differ", mode)
			}
			// The real placement poses the train as the ghost was posed.
			if !real.DoCommand(&sim.Cmd{Company: company, Objects: om}, cmd, sim.CmdApply).OK {
				t.Errorf("mode %d: %v placed as a ghost but refused for real", mode, cmd)
			} else {
				got := partsOf(real, head)
				for i := range got {
					got[i].Flags38 |= 1 << 4 // the ghost's isGhost
				}
				if d := partsDiff(got, b.VehicleGhost.Parts); d != nil {
					t.Errorf("mode %d: the ghost isn't posed as the real placement: %v", mode, d)
				}
			}
			// Upstream's ghost command, the train itself placed, parts them.
			if !old.DoCommand(&sim.Cmd{Company: company, Objects: om}, cmd, sim.CmdApply|sim.CmdGhost|sim.CmdNoErrorWindow).OK {
				t.Errorf("mode %d: upstream's ghost command refused", mode)
			} else if d := mapDiff(a, old); d == nil {
				t.Errorf("mode %d: upstream's ghost leaves the map as it was: the check sees nothing", mode)
			}
			for range 200 {
				a.Tick(offScreen, om)
				b.Tick(offScreen, om)
			}
			if Hash(a) != Hash(b) || Seeds(a) != Seeds(b) {
				t.Errorf("mode %d: 200 ticks with the ghost up part the peers", mode)
			}
			b.RemoveVehicleGhost()
			if d := mapDiff(a, b); d != nil {
				t.Errorf("mode %d: with the ghost removed the maps differ in %v", mode, d)
			}
		}
	}
	t.Logf("modes covered (bit per rail, road, air, water): %04b", covered)
	if covered&1 == 0 {
		t.Error("no rail vehicle ghost placed")
	}
}

// The Fund New Industries tool's ghost is this screen's (sim
// ghostlayer.go): no industry slot, no freed record, no shared animation.
// A peer with one up holds the same shared state as a peer with none and
// goes on alike; removed, the maps are field for field the same.
func TestIndustryGhostOutOfState(t *testing.T) {
	ss, om, _ := gameStates(t, 2)
	a, b := ss[0], ss[1]
	c := &sim.Cmd{Company: sim.CompanyNeutral, Objects: om}
	const ghost = sim.CmdApply | sim.CmdNoErrorWindow | sim.CmdNoPayment | sim.CmdGhost
	var at sim.IndustryPlacement
	id, found := uint8(0), false
search:
	for typ := range om.IndustryObjects {
		if om.GetIndustryObjectByIndex(typ) == nil {
			continue
		}
		for y := 8; y < b.Height-8; y += 7 {
			for x := 8; x < b.Width-8; x += 7 {
				at = sim.IndustryPlacement{Type: uint8(typ), X: int32(x) * 32, Y: int32(y) * 32, BuildImmediately: true, Srand0: uint32(x), Srand1: uint32(y)}
				if r := b.DoCommand(c, sim.BuildIndustry{IndustryPlacement: at}, ghost); r.OK {
					id, found = r.Industry, true
					break search
				}
			}
		}
	}
	if !found {
		t.Fatal("no industry ghost placed")
	}
	t.Logf("ghost of type %d at %d,%d: id %d, %d buildings", at.Type, at.X/32, at.Y/32, id, len(b.GhostIndustry.Tiles))
	ids := []uint8{id}
	if ids[0] != sim.GhostIndustryID || b.GhostIndustry == nil || len(b.GhostIndustry.Tiles) == 0 {
		t.Fatalf("the ghost isn't the View's: id %d, record %v", ids[0], b.GhostIndustry)
	}
	if len(a.Industries) != len(b.Industries) || !reflect.DeepEqual(a.Animations, b.Animations) {
		t.Error("the ghost took a slot or a shared animation")
	}
	if d := sharedDiff(a, b); len(d) != 0 {
		t.Errorf("with the ghost up the shared state differs:\n%v", d)
	}
	for range 300 {
		a.Tick(offScreen, om)
		b.Tick(offScreen, om)
	}
	if Hash(a) != Hash(b) || Seeds(a) != Seeds(b) {
		t.Error("300 ticks with the ghost up part the peers")
	}
	if !b.DoCommand(c, sim.RemoveIndustry{Industry: ids[0]}, ghost).OK {
		t.Fatal("the ghost's removal refused")
	}
	if b.GhostIndustry != nil || len(b.GhostAnimations) != 0 {
		t.Error("the ghost's record or animations stay")
	}
	if d := mapDiff(a, b); d != nil {
		t.Errorf("with the ghost removed the maps differ in %v", d)
	}
	// A real command never reaches a screen's ghost.
	if !b.DoCommand(c, sim.BuildIndustry{IndustryPlacement: at}, ghost).OK {
		t.Fatal("the ghost can't go up again")
	}
	if b.DoCommand(c, sim.RemoveIndustry{Industry: sim.GhostIndustryID}, sim.CmdApply).OK || b.GhostIndustry == nil {
		t.Error("a real removal of the ghost id ran")
	}
}

// tileDiff lists the tiles that differ, an empty element list equal to none.
func tileDiff(a, b *sim.State) []string {
	norm := func(t sim.Tile) sim.Tile {
		v := reflect.ValueOf(&t).Elem()
		for i := range v.NumField() {
			if f := v.Field(i); f.Kind() == reflect.Slice && f.Len() == 0 {
				f.Set(reflect.Zero(f.Type()))
			}
		}
		return t
	}
	var out []string
	for y := range a.Tiles {
		for x := range a.Tiles[y] {
			if !reflect.DeepEqual(norm(a.Tiles[y][x]), norm(b.Tiles[y][x])) && len(out) < 10 {
				out = append(out, fmt.Sprintf("%d,%d:\n %+v\n %+v", x, y, a.Tiles[y][x], b.Tiles[y][x]))
			}
		}
	}
	return out
}

// partsDiff lists the fields where two trains' components differ (Raw
// left out).
func partsDiff(a, b []scenario.VehicleEntity) []string {
	if len(a) != len(b) {
		return []string{fmt.Sprintf("%d / %d parts", len(a), len(b))}
	}
	var out []string
	for i := range a {
		va, vb := reflect.ValueOf(a[i]), reflect.ValueOf(b[i])
		for k := range va.NumField() {
			if va.Type().Field(k).Name == "Raw" { // the loaded file's bytes (the save writes over them)
				continue
			}
			if !reflect.DeepEqual(va.Field(k).Interface(), vb.Field(k).Interface()) {
				out = append(out, fmt.Sprintf("part %d %s: %v / %v", i, va.Type().Field(k).Name, va.Field(k).Interface(), vb.Field(k).Interface()))
			}
		}
	}
	return out
}
