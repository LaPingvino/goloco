package sim

import (
	"fmt"

	"github.com/LaPingvino/goloco/pkg/scenario"
)

// The ghosts upstream keeps in shared records, kept in the View instead
// (docs/MULTIPLAYER.md §5): a peer with one up must hold the same shared
// state as a peer with none.
//
//   - The Fund New Industries tool's ghost industry. Upstream's
//     createIndustry with the ghost flag takes an industry slot (flagged
//     isGhost) and creates its buildings' animations. Here the record is
//     View.GhostIndustry, id GhostIndustryID, and the animations are
//     View.GhostAnimations; its buildings are ghost elements on the tiles,
//     as the construction ghosts' are (never saved, masked in the hash).
//
//   - The pickup tool's ghost vehicle. Upstream's vehiclePlace (rail, road,
//     air, water) with the ghost flag places the train itself — its block,
//     signals, airport edge or dock taken — and the click turns it real
//     (convertGhost). Here the place command runs as upstream's inside a
//     trial: the placed train is kept as a picture (View.VehicleGhost), then
//     the shared state is put back as it was. The click places for real.
//
// Deviations, all from the ghost no longer being in the shared state: a
// ghost train holds no block, no signal turns red at it and no train stops
// for it; a ghost industry doesn't keep a real one from being founded within
// its distance and doesn't count towards the 128; the vehicle counts in the
// company's value and the toolbar's counts read the View; the click
// validates the placement again (upstream's convertGhost doesn't), so a
// place taken since the ghost went up is refused; the ghost vehicle isn't
// ticked (upstream's stands stopped); a save made with a ghost up holds
// neither (upstream's holds the industry slot and the placed train).

// GhostIndustryID is the ghost industry's id on its elements (upstream: the
// free slot it took). Past the 128 slots and not IndustryId::null, so no
// shared lookup (industryByID) ever finds it.
const GhostIndustryID uint8 = 0xFE

// industryRecord is industryByID, or this screen's ghost industry for
// GhostIndustryID: for the code that places, removes and draws the ghost.
func (m *Map) industryRecord(id uint8) *scenario.Industry {
	if id == GhostIndustryID {
		return m.GhostIndustry
	}
	return m.industryByID(id)
}

// VehicleGhost is a ghost vehicle: the train's components (applyToComponents
// order) as the place command posed them, flagged isGhost.
type VehicleGhost struct {
	Head  uint16
	Parts []scenario.VehicleEntity
}

// tileJournal holds, while a trial runs, each tile TileAt handed out as it
// was before (by y*Width+x).
type tileJournal map[int]Tile

func cloneSlice[T any](s []T) []T {
	if s == nil {
		return nil
	}
	return append(make([]T, 0, len(s)), s...)
}

func (t *Tile) clone() Tile {
	c := *t
	c.Trees, c.Buildings, c.Walls = cloneSlice(t.Trees), cloneSlice(t.Buildings), cloneSlice(t.Walls)
	c.Tracks, c.Roads, c.Stations = cloneSlice(t.Tracks), cloneSlice(t.Roads), cloneSlice(t.Stations)
	c.Signals, c.Industries, c.Order = cloneSlice(t.Signals), cloneSlice(t.Industries), cloneSlice(t.Order)
	return c
}

// trial runs f, then puts the shared state back as it was before: the map's
// fields, the entities, routings, stations, animations and entity lists in
// place (pointers into them stay good), and every tile f reached through
// TileAt. What f changed of the View is put back too. For a ghost: the
// command runs as upstream's, nothing of it stays (TestVehicleGhostTrial
// checks the whole map).
func (m *Map) trial(f func()) {
	saved := *m
	ents, routings := cloneSlice(m.Entities), cloneSlice(m.Routings)
	stations, anims := cloneSlice(m.StationNames), cloneSlice(m.Animations)
	var lists EntityLists
	var links []scenario.EntityLink
	if m.EntityLists != nil {
		lists, links = *m.EntityLists, cloneSlice(m.EntityLists.Links)
	}
	m.journal = tileJournal{}
	f()
	j := m.journal
	*m = saved
	copy(m.Entities, ents)
	copy(m.Routings, routings)
	copy(m.StationNames, stations)
	copy(m.Animations, anims)
	if m.EntityLists != nil {
		*m.EntityLists = lists
		copy(m.EntityLists.Links, links)
	}
	for k, t := range j {
		m.Tiles[k/m.Width][k%m.Width] = t
	}
}

// vehicleOfPlacement is the head a place command places.
func vehicleOfPlacement(cmd Command) (uint16, error) {
	switch p := cmd.(type) {
	case PlaceVehicle:
		return p.Head, nil
	case PlaceVehicleAir:
		return p.Head, nil
	case PlaceVehicleWater:
		return p.Head, nil
	}
	return 0, fmt.Errorf("%T is no place command", cmd)
}

// PlaceVehicleGhost is the pickup tool's ghost placement (Vehicle.cpp
// pickupToolUpdateLand / Air / Water: the place command with apply | ghost |
// noErrorWindow) on this screen only: the old ghost removed, the command
// run in a trial, the train it placed kept as View.VehicleGhost. false: the
// command refused (no ghost).
func (m *Map) PlaceVehicleGhost(c *Cmd, cmd Command) bool {
	m.RemoveVehicleGhost()
	head, err := vehicleOfPlacement(cmd)
	if err != nil {
		return false
	}
	var parts []scenario.VehicleEntity
	m.trial(func() {
		if !m.DoCommand(c, cmd, CmdApply|CmdGhost|CmdNoErrorWindow).OK {
			return
		}
		tr, err := m.TrainOf(head)
		if err != nil {
			return
		}
		m.eachComponent(tr, func(i int) {
			e := m.Entities[i]
			e.Flags38 |= flags38IsGhost
			parts = append(parts, e)
		})
	})
	if parts == nil {
		return false
	}
	m.VehicleGhost = &VehicleGhost{Head: head, Parts: parts}
	return true
}

// RemoveVehicleGhost is removeLandGhost / removeAirplaneGhost /
// removeBoatGhost's pickup with the ghost flag for this screen's ghost: its
// pictures invalidated and gone.
func (m *Map) RemoveVehicleGhost() {
	if m.VehicleGhost == nil {
		return
	}
	for i := range m.VehicleGhost.Parts {
		m.invalidateSprite(&m.VehicleGhost.Parts[i])
	}
	m.VehicleGhost = nil
}

// HasVehicleGhost reports whether this screen shows head's ghost (upstream:
// head->tileX != -1 && head->has38Flags(isGhost)).
func (m *Map) HasVehicleGhost(head uint16) bool {
	return m.VehicleGhost != nil && m.VehicleGhost.Head == head
}
