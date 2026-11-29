package sim

import (
	"github.com/LaPingvino/goloco/pkg/core"
	"github.com/LaPingvino/goloco/pkg/scenario"
)

// View is the part of the game one player's screen owns
// (docs/MULTIPLAYER.md §5): what peers in a multiplayer game may hold
// differently without parting. Upstream keeps all of it in the game state
// (single player: one screen); goloco keeps it here so the shared
// simulation never decides by it, and pkg/lockstep's state hash leaves its
// saved parts out (scenario.SharedState).
//
// The rules for the simulation:
//
//   - ControllingCompany is the company this screen plays. The simulation
//     branches on the seats (PlayerCompanies, IsPlayerCompany) instead:
//     those every peer holds alike. In single player the two are one.
//
//   - CurrentRotation only places things on this screen: sprite bounds,
//     name labels, the money effects' drift (moneyeffect.go), all drawn.
//
//   - Rng2 (gPrng2) is drawn by what a screen shows: waves on the visible
//     tiles, sound frequencies. Nothing shared draws it.
//
//   - Choices (the windows' remembered choices) are written by the
//     interface only; the simulation never reads them.
//
// Saved with the game though a screen's, so the hash masks them
// (scenario.SharedState): the surface elements' wave flag (with the
// waves), the name labels' frames, the saved view, Choices' bytes, the
// messages' display state (timeActive, activeMessageIndex) and what the
// construction ghosts leave on real elements (hasGhostMods, a ghost
// signal's traces). The ghost elements themselves never reach a save
// (removeGhostElements).
//
// The ghosts that upstream keeps in shared records live here instead
// (ghostlayer.go), never saved: the Fund New Industries tool's industry
// (its record, its buildings' animations; its elements are ghost elements
// on the tiles, as the construction ghosts') and the pickup tool's vehicle
// (a picture of the train where it would stand; the train itself stays
// off the map).
type View struct {
	// ControllingCompany is getControllingId: this screen's company. A save
	// writes the first seat (PlayerCompanies[0]) as upstream's
	// playerCompanies[0]; a load sets both from it.
	ControllingCompany uint8
	// CurrentRotation is WindowManager::getCurrentRotation: the views'
	// rotation, 0–3 (viewrotation.go).
	CurrentRotation uint8
	// Rng2 is GameState unkRng (gPrng2: waves, sound frequencies), from the
	// save.
	Rng2 core.Prng
	// Waves is the wave table (wave.go; they draw from Rng2).
	Waves [MaxWaves]Wave
	Choices
	// GhostIndustry is the Fund New Industries tool's ghost industry
	// (upstream: an industry slot flagged isGhost), id GhostIndustryID; nil
	// none. GhostAnimations are its buildings' animations (upstream:
	// AnimationManager's list), updated with the shared ones.
	GhostIndustry   *scenario.Industry
	GhostAnimations []scenario.Animation
	// VehicleGhost is the pickup tool's ghost vehicle (upstream: the train
	// itself placed, flagged isGhost); nil none.
	VehicleGhost *VehicleGhost
}

// Choices are the GameState fields the windows remember their last choice
// in — one screen's, kept through a lockstep repair (pkg/lockstep).
type Choices struct {
	LastRailroadOption, LastRoadOption uint8                  // GameState defaultRailroadObjectId / defaultRoadObjectId: the toolbar's last track / road
	LastBuildVehiclesOption            uint8                  // GameState defaultBuildVehicleType: the Build Vehicles menu's last type (VehicleType)
	LastVehicleType                    uint8                  // GameState lastVehicleType: the Vehicles menu's last type (VehicleType)
	LastAirport, LastShipPort          uint8                  // GameState lastAirport / lastShipPort: the Port menu's objects (0xFF: none)
	Construction                       scenario.Construction  // Scenario::getConstruction: the construction window's remembered choices
	LastMapWindow                      scenario.LastMapWindow // GameState lastMapWindowAttributes (getLastMapWindowAttributes)
	PickupDirection                    uint8                  // GameState pickupDirection: placing vehicles facing the other way
}

// PlayAs puts company in the first seat and this screen on it: the
// diagnostics' "play as" (cmd/goloco diag_*.go). The simulation's player
// branches follow the seats, not the screen (see View), so a diagnostic
// that set only ControllingCompany would play as no one. A seated company
// is a player's: its AI stops (CompanyManager::isPlayerCompany).
func (m *Map) PlayAs(company uint8) {
	m.PlayerCompanies[0], m.ControllingCompany = company, company
}
