// Package lockstep is the foundation of goloco's multiplayer
// (docs/MULTIPLAYER.md): game commands stamped with the tick they apply on,
// peers that run the same simulation from the same checkpoint, a seed check
// every tick and a state hash every N, and checkpoints in goloco's own save
// format from which a peer that drifted is repaired by loading and
// replaying the commands since.
//
// There is no network here yet: the peers are simulations in one process,
// fed the same command stream (Run, the headless experiment; cmd/lockstep).
package lockstep

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"

	"github.com/LaPingvino/goloco/pkg/objects"
	"github.com/LaPingvino/goloco/pkg/scenario"
	"github.com/LaPingvino/goloco/pkg/sim"
)

// Stamped is one game command on the wire: the tick it runs on (at the
// tick's start, sim.State.TickCommands), its place among that tick's
// commands (Seq, the authority's running count, as OpenTTD's and OpenLoco's
// command index), the company that issued it, and the command.
type Stamped struct {
	Tick    uint32          `json:"tick"`
	Seq     uint32          `json:"seq"`
	Company uint8           `json:"company"`
	Kind    string          `json:"kind"`
	Args    json.RawMessage `json:"args"`
}

// Stamp puts cmd on the wire.
func Stamp(tick, seq uint32, company uint8, cmd sim.Command) (Stamped, error) {
	b, err := sim.EncodeCommand(cmd)
	if err != nil {
		return Stamped{}, err
	}
	return Stamped{Tick: tick, Seq: seq, Company: company, Kind: sim.CommandKind(cmd), Args: b}, nil
}

// Seeds is the cheap sync check (OpenTTD's sync frames, OpenLoco's ping
// packet): the main rng's state. Nearly every part of the simulation draws
// from it, so most desyncs show here within a few ticks.
func Seeds(s *sim.State) [2]uint32 { return [2]uint32{s.Rng1.Srand0(), s.Rng1.Srand1()} }

// newsText is the news messages in the S5 game state (0x13B6-0xB95A): a
// loaded game keeps a message's bytes after its terminator from the file
// and a played one zeroes them, so a checkpoint round trip changes them
// with no effect on play (companyai TestAISaveResumes). The hash leaves
// them out.
const newsStart, newsEnd = 0x13B6, 0xB95A

// snapshot is the save the state makes now (S5::exportGameStateToFile's
// PrepareSave, then the S5 file without save details or packed objects).
// PrepareSave tidies the state as every save does, so every peer takes its
// snapshots on the same ticks.
func snapshot(s *sim.State) *scenario.S5File {
	s.PrepareSave()
	return s.ExportScenario().SavedGameFile(make([]byte, scenario.SaveDetailsSize), s.Raw.RequiredObjects)
}

// hashFile is the state hash: FNV-1a over the game state (news text left
// out), the tile elements and goloco's AI and text chunks — the shared
// part only (scenario.SharedState): what a peer's own view holds (gPrng2,
// the waves, the name labels at its rotation, the saved view) peers may
// hold apart. The checkpoint's save keeps it all.
func hashFile(f *scenario.S5File) uint64 {
	h := fnv.New64a()
	gs, tiles := scenario.SharedState(f.GameState, f.TileElements)
	if len(gs) >= newsEnd {
		h.Write(gs[:newsStart])
		h.Write(gs[newsEnd:])
	} else {
		h.Write(gs)
	}
	h.Write(tiles)
	h.Write(f.GolocoAI)
	h.Write(f.GolocoText)
	return h.Sum64()
}

// Hash is the state hash of s now (it runs PrepareSave: see snapshot).
func Hash(s *sim.State) uint64 { return hashFile(snapshot(s)) }

// Checkpoint is a peer's state at the end of a tick, as a saved game.
type Checkpoint struct {
	Tick uint32
	Hash uint64
	Save []byte
}

// TakeCheckpoint saves s.
func TakeCheckpoint(s *sim.State) (Checkpoint, error) {
	f := snapshot(s)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return Checkpoint{}, err
	}
	return Checkpoint{Tick: s.ScenarioTicks, Hash: hashFile(f), Save: buf.Bytes()}, nil
}

// Load is a checkpoint loaded into a fresh state: the state as it was
// saved, to the byte. It is not the game's load of a save (world.go
// LoadFromScenario), which also runs S5::importSaveToGameState's
// IndustryManager::createAllMapAnimations: that puts back every industry
// animation AnimationManager::update has ended since the game began, so a
// game loaded goes on otherwise than the game saved — in OpenLoco too.
// A fresh state, never a used one: whatever the old one held that a save
// doesn't would carry over (OpenTTD's desync.md: "not reset before
// loading").
func Load(save []byte, om *objects.ObjectManager) (*sim.State, error) {
	sc, err := scenario.ParseScenario(save, "checkpoint.SV5")
	if err != nil {
		return nil, err
	}
	s := &sim.State{}
	s.LoadScenario(sc)
	s.LoadWaves(sc.Waves)
	return s, nil
}

// Peer is one simulation in a lockstep game: its state, the commands it has
// been sent (due and run), and its checkpoints.
type Peer struct {
	Name string
	S    *sim.State
	om   *objects.ObjectManager
	// Players are the companies moved by commands only: their goloco AIs are
	// released at every load (a save keeps them).
	Players []int
	queue   []Stamped // to run, by (Tick, Seq)
	run     []Stamped // run, by (Tick, Seq): replayed after a repair
	// OnResult sees each command run, with its outcome.
	OnResult    func(c Stamped, r sim.AIResult)
	Checkpoints []Checkpoint // oldest first, at most keepCheckpoints
	Err         error        // the first command that failed to decode or came late
	// View is this peer's own view (nil: the checkpoint's, nothing on
	// screen): put back after every load, as a repair must not move it.
	View *View
}

// View is what one peer looks at, which the others never see
// (docs/MULTIPLAYER.md §5): the company it plays (ControllingCompany), the
// main view's rotation (WindowManager::getCurrentRotation) and which tiles
// its windows show (the tile loop's waves, gPrng2).
type View struct {
	Company  uint8
	Rotation uint8
	OnScreen func(tileX, tileY int) bool
}

// SetView gives the peer its view now and after every load.
func (p *Peer) SetView(v View) {
	p.View = &v
	p.applyView()
}

func (p *Peer) applyView() {
	if p.View == nil {
		return
	}
	p.S.ControllingCompany = p.View.Company
	var g1 sim.G1Raw
	if p.om != nil {
		g1, _ = p.om.G1File.(sim.G1Raw)
	}
	p.S.SetRotation(p.View.Rotation, g1)
}

const keepCheckpoints = 4

// NewPeer starts a peer from a checkpoint.
func NewPeer(name string, save []byte, om *objects.ObjectManager, players []int) (*Peer, error) {
	p := &Peer{Name: name, om: om, Players: players}
	return p, p.load(save)
}

func (p *Peer) load(save []byte) error {
	s, err := Load(save, p.om)
	if err != nil {
		return err
	}
	for _, id := range p.Players {
		s.ReleaseCompanyAI(id)
	}
	s.TickCommands = p.runTick
	p.S = s
	p.applyView()
	return nil
}

// Send hands the peer a command (sent ahead of its tick).
func (p *Peer) Send(c Stamped) {
	if c.Tick <= p.S.ScenarioTicks && p.Err == nil {
		p.Err = fmt.Errorf("%s: command %d for tick %d came at tick %d", p.Name, c.Seq, c.Tick, p.S.ScenarioTicks)
	}
	i := sort.Search(len(p.queue), func(i int) bool { return !before(p.queue[i], c) })
	p.queue = append(p.queue, Stamped{})
	copy(p.queue[i+1:], p.queue[i:])
	p.queue[i] = c
}

func before(a, b Stamped) bool { return a.Tick < b.Tick || a.Tick == b.Tick && a.Seq < b.Seq }

// runTick is the tick's commands, in order (NetworkClient::runGameCommandsForTick).
func (p *Peer) runTick(tick uint32) {
	for len(p.queue) > 0 && p.queue[0].Tick <= tick {
		c := p.queue[0]
		p.queue = p.queue[1:]
		p.run = append(p.run, c)
		cmd, err := sim.DecodeCommand(c.Kind, c.Args)
		if err != nil {
			if p.Err == nil {
				p.Err = err
			}
			continue
		}
		r := p.S.RunCommand(c.Company, cmd, sim.CmdApply, p.om)
		if p.OnResult != nil {
			p.OnResult(c, r)
		}
	}
}

// Step is one game tick, the peer's view's tiles on screen (none without a
// view: no waves start, gPrng2 is drawn for none).
func (p *Peer) Step() {
	onScreen := offScreen
	if p.View != nil && p.View.OnScreen != nil {
		onScreen = p.View.OnScreen
	}
	p.S.Tick(onScreen, p.om)
}

func offScreen(int, int) bool { return false }

// Checkpoint saves the peer now and keeps the save; it returns the hash.
func (p *Peer) Checkpoint() (uint64, error) {
	cp, err := TakeCheckpoint(p.S)
	if err != nil {
		return 0, err
	}
	p.Checkpoints = append(p.Checkpoints, cp)
	if len(p.Checkpoints) > keepCheckpoints {
		p.Checkpoints = p.Checkpoints[1:]
	}
	// Commands run before the oldest checkpoint are never replayed again.
	k := sort.Search(len(p.run), func(i int) bool { return p.run[i].Tick > p.Checkpoints[0].Tick })
	p.run = p.run[k:]
	return cp.Hash, nil
}

// Repair is the desync repair: the peer goes back to its newest checkpoint
// at or before tick good (one whose hash the others agreed with), and
// replays the commands since up to the tick it was on. It returns the
// checkpoint's tick and how many commands it replayed.
func (p *Peer) Repair(good uint32) (uint32, int, error) {
	k := -1
	for i, cp := range p.Checkpoints {
		if cp.Tick <= good {
			k = i
		}
	}
	if k < 0 {
		return 0, 0, fmt.Errorf("%s: no checkpoint at or before tick %d", p.Name, good)
	}
	cp := p.Checkpoints[k]
	p.Checkpoints = p.Checkpoints[:k+1]
	now := p.S.ScenarioTicks
	// The commands since the checkpoint go back in the queue, before the
	// ones not yet due.
	i := sort.Search(len(p.run), func(i int) bool { return p.run[i].Tick > cp.Tick })
	replay := append([]Stamped(nil), p.run[i:]...)
	p.run = p.run[:i]
	p.queue = append(replay, p.queue...)
	if err := p.load(cp.Save); err != nil {
		return 0, 0, err
	}
	if h := Hash(p.S); h != cp.Hash {
		return cp.Tick, 0, fmt.Errorf("%s: checkpoint %d loads with hash %016x, saved %016x", p.Name, cp.Tick, h, cp.Hash)
	}
	n := len(p.run)
	for p.S.ScenarioTicks < now {
		p.Step()
	}
	return cp.Tick, len(p.run) - n, nil
}
