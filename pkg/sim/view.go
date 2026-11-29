package sim

import "github.com/LaPingvino/goloco/pkg/core"

// View is the part of the game one player's screen owns
// (docs/MULTIPLAYER.md §5): what peers in a multiplayer game may hold
// differently without parting. Upstream keeps all of it in the game state
// (single player: one screen); goloco keeps it here so the shared
// simulation never decides by it, and pkg/lockstep's state hash leaves its
// saved parts out (scenario.SharedState).
//
// The rules for the simulation:
//   - ControllingCompany is the company this screen plays. The simulation
//     branches on the seats (PlayerCompanies, IsPlayerCompany) instead:
//     those every peer holds alike. In single player the two are one.
//   - CurrentRotation only places things on this screen: sprite bounds,
//     name labels, the money effects' drift (moneyeffect.go), all drawn.
//   - Rng2 (gPrng2) is drawn by what a screen shows: waves on the visible
//     tiles, sound frequencies. Nothing shared draws it.
//
// Still in the shared state though a screen's (LOOP.md, item (b)'s rest):
// the surface elements' wave flag (with the waves), the name labels'
// frames, the saved view — saved, so the hash masks them — and the
// construction ghosts and messages' display state.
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
}
