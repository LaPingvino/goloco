# Multiplayer: the design

Written 2026-11-28. Joop's decision: goloco gets multiplayer of its own, not compatible with OpenLoco's. The
gameplay follows OpenTTD's multiplayer, a mature design for this kind of game. The sync is goloco's own design,
the one Accolade's collaboration uses (internal/collab): commands laid over a checkpoint, hashes, and background
checkpoints.

Status: the foundation is in. Commands go over the wire (`pkg/sim` netcmd.go), and peers run in lockstep with
seed checks, state hashes, checkpoints and repair (`pkg/lockstep`). The headless experiment proves it on a real
save (`go run ./cmd/lockstep`, the test `pkg/lockstep TestLockstepExperiment`). There is no network and no UI yet.
The next steps are in LOOP.md's Multiplayer item.

## 0. Where things stand

### goloco

- **Player actions bypass any command layer.** The construction window, the station, signal and terraform tools
  and the vehicle windows call `Map.DoCommandFor(c, flags, expenditure, run)` with a closure. The closure is the
  command body, with its arguments captured, and nothing can serialise it. That is OpenLoco's
  `GameCommands::doCommand` without the registers.
- **The AI's commands form the one closed, typed set.** `sim.Command` (formerly `AICommand`,
  companyai_actions.go) has 12 kinds: BuildTrack, BuildRoad, RemoveRoad, BuildRoadStation, BuyVehicle, AddCar,
  PlaceVehicle, AppendOrder, StartVehicle, StopVehicle, SellVehicle and ChangeLoan. Each is a plain struct of
  arguments, run through `DoCommandFor` under the issuing company at a player's price.
- **That set is now the wire format.**
  - `sim.EncodeCommand` / `DecodeCommand` send the kind as the type name and the fields as JSON.
  - `Map.RunCommand(company, cmd, flags, om)` runs a command for any company. With `CmdApply` it applies.
    Without it, it is the query pass: the authority's test run.
  - `State.TickCommands` runs a tick's commands at its start. That is where OpenLoco's
    `GameScene::tick` calls `Network::processGameCommands`, right after the tick count goes up.
- **The UI's call sites come next.** Each needs a Command kind before a player's action can reach a peer
  (LOOP.md).

### Upstream OpenLoco

OpenLoco v26.11 lists multiplayer as "not available at this time". The source at ~/Projects/OpenLoco does have
an experimental network layer, about 2,500 lines in `src/OpenLoco/src/Network/`.

- **Switching it on.** It sits behind `Config::network.enabled` (`include/OpenLoco/Config.h`), and the top
  toolbar menu opens a server (`ToolbarTop.cpp`). It runs over UDP (`Socket.cpp`).
- **Commands.** `GameCommands::doCommand` returns the query result for a networked game's applying command and
  queues the registers (`Network::queueGameCommand`, GameCommands.cpp 277). The server's `runGameCommands` runs
  each one on its own current tick and then broadcasts it stamped with that tick (`NetworkServer.cpp`). Clients
  run behind the server: `shouldProcessTick` holds them at the tick of the next command they have.
- **Failed commands still go out.** A command that fails on the server is broadcast anyway. A `TODO` there
  says skipping it would leave a hole in the command index.
- **Sync checks.** The server's ping carries the tick and `srand0` / `srand1`. `NetworkClient::receivePingPacket`
  reads only the tick, so nothing checks the seeds and no desync is ever detected.
- **Joining.** A joining client asks for the state, and the server sends an S5 dump in 4,000-byte chunks
  (`onReceiveStateRequestPacket`).
- **Vanilla's mode.** `MultiPlayer.h` keeps the original game's flags for its two-player mode.

goloco takes none of this code. Upstream itself took the ideas from OpenTTD: a command stamped with a tick,
seeds in the ping, and the map downloaded on joining.

### OpenTTD, the model

The reference is read only, and none of its code is copied (it is GPL). Sources: `docs/desync.md` and
`src/network/network_command.cpp`.

- **Commands.** A client test-runs a command locally, and the test run must not change the game state. If it
  would succeed, the client sends it to the server. The server stamps it with the frame
  `_frame_counter_max + 1` and sends it to every client, the sender included. Every machine runs it when its
  `_frame_counter` reaches that frame (`NetworkExecuteLocalCommandQueue`; a frame already past is fatal).
- **Pacing.** The server's own commands are delayed by one frame, so its player is not faster than the remote
  ones. A per-frame command limit applies (`commands_per_frame`).
- **Sync checks.** The checksum is the game logic's random seed, sent every now and then. On a mismatch the
  client disconnects with a desync error and joins again, downloading the map. desync.md notes the check is
  late: one desync went 20 game years before anyone noticed.
- **Desync causes desync.md names.** State not saved, or not reset before loading; cache mismatches;
  undefined behaviour (sorting equal keys, CPU differences); a test run that changes state; and state changed
  outside commands.
- **Desync tools.** `-d desync=2/3` logs every command to `commands-out.log` and saves `dmp_cmds_*.sav` at
  intervals. A replay from a save plus the log finds where it parts.

## 1. Deterministic lockstep of commands

Every peer runs the whole simulation. Only commands travel.

- **Command.** A `Stamped`: `{tick, seq, company, kind, args}` (pkg/lockstep). `seq` is the authority's running
  count and orders one tick's commands.
- **Authority.** One peer, the host or the relay's chosen peer, as OpenTTD's server:
  - It receives a command and test-runs it on its own state (`RunCommand` without `CmdApply`).
  - It sends the command on only if the test run succeeds. **Adopted from OpenTTD**, and unlike OpenLoco,
    which broadcasts failures.
  - A refused command goes back to its sender alone with the refusal's text, for the error window.
- **Scheduling.** The authority stamps a command `now + delay`. At goloco's tick of about 31 ms
  (`calculateNumTicks`: `_time_since_last_tick / 31`), 100 to 200 ms is **4 to 6 ticks**.
  - This is the delay the network gets to deliver the command. OpenTTD stamps `frame_max + 1` instead and
    lets the clients trail the server.
  - goloco differs: every peer, the authority included, runs a command on the same stamped tick, so the host
    is as late as everyone. OpenTTD's one-frame delay for its server player comes to the same thing.
  - The delay adapts: about the slowest peer's round trip, at least 4 ticks.
- **Pacing.** The authority sends a tick allowance ("run up to tick T") with each heartbeat, as OpenTTD's
  frame_max. A peer never runs past it, and a peer that falls behind runs several ticks per frame to catch up.
  OpenLoco's `calculateNumTicks` already caps this at 4 when behind.
- **Game speed.** Pause and fast-forward are commands too. They are applied by the authority's allowance,
  never by a local key.
- **Local feel.** The player's own command shows at once as a ghost (the construction ghost and the money
  text are already non-sim). It is real only when it comes back stamped. Prediction and rollback are left out.
  In this kind of game 100 to 200 ms is acceptable, as OpenTTD shows.

## 2. Periodic state hashes

There are two levels, the cheap one every tick.

- **Seeds, every tick: adopted from OpenTTD.** The main rng's `Srand0` / `Srand1` (`lockstep.Seeds`). Nearly
  every system draws from gPrng1, so most desyncs show in a few ticks.
  - The heartbeat carries them for the tick before. That is 8 bytes.
  - OpenTTD sends them only every few frames. We send them every tick because they are this cheap and the
    20-years-late case is the one to avoid.
- **State hash, every N ticks** (N = 100 in the experiment, about 3 s). FNV-1a over the S5 game state, the
  tile elements and goloco's AI and text chunks (`lockstep.Hash`).
  - It catches what the seeds miss: a cash or cargo difference that has not yet changed a draw. The experiment's
    perturbation (cash +1,000) is found only by it.
  - Left out: the news messages' text after its terminator. A loaded save keeps it and a played game zeroes
    it, and it has no effect on play.
  - Cost: one export, about 15 ms on the title save. Later it will be per chunk; see §3.
  - The hash runs `PrepareSave`. That tidies the state as every save does, so all peers hash on the same ticks.
- **Deliberate difference from OpenTTD:** on a mismatch the peer is repaired (§3), not disconnected.

## 3. Background checkpoints, repair, joining

- **Checkpoints.**
  - A checkpoint is a saved game in goloco's own format (`lockstep.TakeCheckpoint`: S5 plus goloco's chunks),
    taken every M ticks (M = 1,000 in the experiment). Each peer keeps the last few, plus the commands run
    since the oldest.
  - A checkpoint's hash is that tick's hash, so a peer knows which of its checkpoints everyone agreed on.
- **Loading a checkpoint is not loading a game.**
  - `lockstep.Load` restores the state as saved, into a fresh `State`.
  - The game's own load (world.go `LoadFromScenario`) also runs `S5::importSaveToGameState`'s
    `IndustryManager::createAllMapAnimations`. That puts back every industry animation that has ended since the
    game began.
  - So a game loaded plays on otherwise than the game saved, in OpenLoco too. The experiment found this: the
    first repair's loaded checkpoint hashed differently, with 8,383 bytes of animation table and a count of
    416 → 2,213.
  - Checkpoints therefore load without it. A fresh state every time, never a reused one: OpenTTD's "not reset
    before loading".
- **Repair: our own design, not OpenTTD's.**
  1. A peer whose seeds or hash differ loads its newest checkpoint at or before the last tick everyone agreed
     on.
  2. It replays the commands since (`Peer.Repair`), checks the hash, and plays on.
  3. No download and no rejoin; the other players do not notice.
  4. If its own checkpoints are suspect (two repairs in a row fail), it asks the authority for the authority's
     checkpoint. That is the same path as joining.
- **Joining and reconnecting are one path, as in OpenTTD.**
  1. The authority sends its newest checkpoint and the commands since. OpenTTD and OpenLoco send the map;
     OpenLoco sends S5 chunks.
  2. The joiner loads the checkpoint, replays, and runs until it reaches the allowance.
  3. The game pauses for everyone while someone joins (§7), as in OpenTTD.
  4. The checkpoint must carry the packed objects of a scenario's custom objects. `TakeCheckpoint` leaves them
     out today because peers in one process share an ObjectManager.
- **Later: chunked deltas.**
  - A checkpoint becomes a base plus deltas of what changed: map chunks (16×16 tiles) marked dirty by the tile
    writers, and the entity, company, town, industry and station records that changed.
  - A delta is small enough to send in the background, so a joiner downloads a base once and then catches up.
  - Hashes per chunk tell a repair which chunks to fetch instead of the whole map.
  - This is where we differ most from OpenTTD: a desync is mended in place, with no full reload.
- **Recording and replay.** The same pieces work offline: a game's start checkpoint plus its command log
  replays it. That is OpenTTD's `commands-out.log` + `dmp_cmds` with one format. This is the desync debugging
  tool and the experiment's method.

## 4. Transport

- **First: a small relay over WebSocket.** It is a Go program on the VPS that every peer dials, the wasm build
  and desktop alike (browsers cannot open raw sockets).
  - It carries rooms and frames and nothing of the game. The authority is a peer, not the relay, so the relay
    stays simple and the game rules stay in one place.
  - Messages are JSON at first (`Stamped` is already JSON). Every message carries a protocol number; a peer of
    another protocol is told apart, never half understood. That is Accolade's collab `Protocol` rule.
  - The hello carries the peer's newest agreed tick, so the authority sends only what it lacks. That is
    Accolade's hello-with-versions catch-up.
  - Library: `github.com/coder/websocket`, as Accolade uses. It builds for wasm.
- **Later: WebRTC data channels** between peers, signalled through the relay, as Accolade signals through
  WebTorrent trackers. NAT traversal by STUN, with the relay as fallback. OpenTTD's lobby and coordinator role
  is the relay's room list.

## 5. Risks to determinism

What the sim must never depend on, and what this audit found:

- **Floating point.**
  - `cheats.go` (a float32 ranking, as upstream) and `terraingen.go` (float64 in landscape generation) use it.
    Go does not use x87 and does not fuse multiply-add on amd64 or wasm, so these agree there. arm64 may fuse
    `x*y+z`; write such expressions with explicit conversions or keep them integer.
  - Landscape generation runs once, before the first checkpoint, so it never needs to agree: the joiner gets
    the map.
- **Go map iteration.**
  - **Effects.** `pkg/sim` keeps `MoneyEffects`, `Effects`, `OtherEffects` and `AnimationSlots` in maps.
    Updates walk the entity lists in list order (`UpdateEffects`), and the export writes by entity id, so order
    does not leak.
  - **buslink.** It sorts its tried pairs before saving.
  - **One process covers this.** Each peer in it ranges its maps in a different random order, which is why the
    experiment runs two.
  - New sim code must never range over a map where the order matters: sort the keys, or keep a slice.
- **Wall-clock timing.** No `time` use in `pkg/sim` or `pkg/companyai`. The tick is the only clock. Autosave,
  sound and animation of the UI stay outside.
- **rng use outside the sim.**
  - gPrng2 (`Rng2`) is drawn by waves and sounds, which depend on what a window shows: `Tick(onScreen)`'s
    waves, `findWindowShowing`. It is left out of the seed check.
  - *Done 2026-11-29.* Rng2 and the wave table are in `sim.View` (one screen's); the hash leaves them out with
    the surfaces' wave flag (`scenario.SharedState`). The save still holds them, as upstream's.
- **The local player inside the sim.** *Done 2026-11-29* (`sim.View`, view.go):
  - `ControllingCompany` is one screen's company. The sim branches on the seats (`PlayerCompanies`,
    `IsPlayerCompany`), which every peer holds alike: loan autorepay, the challenge flags, the messages'
    audiences, the cheats (the issuing company's).
  - A command's money effect is made for every seat and drawn on that seat's screen only.
  - `UpdateEffects` takes no rotation: money effects move at rotation 0's nudge and the painter adds the
    rest at its own (`MoneyEffect.Drift`). Name labels' frames follow the rotation and are left out of the
    hash; sprite bounds are never saved.
  - *Done 2026-11-29, second pass.* The windows' remembered choices (`sim.Choices`) are the view's and
    masked. The messages are hashed without their display state (timeActive, activeMessageIndex). The
    construction ghosts never reach a save (removeGhostElements); what they leave on real elements
    (hasGhostMods, hasSignal / hasStation of a ghost's track, a ghost signal side) is masked. Each screen
    reads the seats' news as its own (`Map.ViewedType`).
  - *Done 2026-11-29, ghost layer* (`pkg/sim` ghostlayer.go). The ghosts upstream keeps in shared records
    are the View's:
    - The Fund New Industries tool's industry: its record is `View.GhostIndustry` (id `GhostIndustryID`,
      0xFE: no slot taken, no freed record written), its buildings' animations `View.GhostAnimations`
      (updated with the shared list); its elements are ghost elements on the tiles, as the construction
      ghosts'. Shared code that resolves an industry element skips ghost ones (the type-3 animation
      update, `removeIndustryElement`); only a ghost command reaches the ghost id.
    - The pickup tool's vehicle (rail, road, air, water): the place command runs as upstream's inside a
      trial that puts the shared state back (the map's fields, entities, routings, stations, animations,
      entity lists, and every tile reached through `TileAt`); the placed train is kept as a picture,
      `View.VehicleGhost`, which the painter draws, the rotation re-poses and a repair keeps. The click
      places for real through the place command (`PlaceVehicle`, and new `PlaceVehicleAir` /
      `PlaceVehicleWater`); upstream's `convertGhost` is not used, as no other peer holds the ghost.
    - The element count (`countElements`, the tree insert's `EntriesEnd`) leaves ghost elements out:
      `generateTrees` stops by it.
    - Deviations, all from the ghosts leaving the shared state: a ghost train holds no block (no signal
      turns red at it, no train stops for it), isn't ticked, and counts in its company's value; the click
      validates the placement again, so a place taken since is refused; a ghost industry neither keeps a
      real one from being founded within its distance nor counts towards the 128; a save made with
      either ghost up holds neither. Single player draws and plays the ghosts as before.
  - *Done 2026-11-30 (Joop's rule).* The eviction at 200 messages: upstream's (MessageManager::post) drops a
    message already shown (timeActive ≠ 0) first, so display state would decide which goes. Single player
    keeps it exactly. In a lockstep game (`Map.Lockstep`, set by every `Peer` at each load, never saved) the
    oldest message by date goes, the first in the list on a tie (`evictShared`, messages.go): shared state
    only. Tests: `TestMessageEvictionRule` (sim), `TestMessageEvictionInSync` (lockstep: two peers with
    different news shown stay on one hash past the limit; upstream's rule parts them).
- **Process globals.**
  - `sim.Config` (the Options window's settings) is shared state that must be equal on all peers: the
    authority's settings travel with the checkpoint.
  - `core.TraceHook` is debug only.
- **State outside the save.** Whatever a save leaves out, a checkpoint loses. The experiment's round-trip check
  (the loaded checkpoint's hash equals the saved one) guards it. The entity spatial index is rebuilt and the
  waves are loaded.
- **Save bytes not taken from the state.** The S5 encoder starts from the loaded file's bytes (`Raw`) and
  writes the modelled fields over them. Anything it does not model keeps the file's value.
  - *Found and fixed by the experiment.* An industry freed in play, such as a farm closing, had its empty
    slot written from the file it was loaded from. A game loaded from a later save wrote other bytes for the
    same slot. Peer B, repaired from a checkpoint, hashed apart from A 95 ticks later, though both held the
    same industries in memory.
  - Now the sim keeps a freed industry's last record (`Map.freedIndustries`) and the save writes it. This is
    also what OpenLoco does: IndustryManager only nulls the name.
- **Two in-memory forms of one save.** A reflect walk of a live state against the same state loaded found
  these. None of them moved a hash in 3,000 ticks, but each is a latent desync (LOOP.md):
  - A tile's per-kind element slices in another order, the same `Order` (walls swapped). Code that ranges
    `t.Walls` or `t.Tracks` directly sees another first match.
  - Stale bit-7 flags in `Order`.
  - Vehicle heads' `LastIncome`: zero live, the file's bytes loaded.
  - `Sounds`.
- **Different builds.** wasm and amd64 must print the same seed and hash log (`cmd/lockstep`'s output, diffed).

## 6. The experiment (done)

`go run ./cmd/lockstep [-ticks 100000] [-perturb 61350]` and `pkg/lockstep TestLockstepExperiment`. The test
runs 4,000 ticks; `GOLOCO_LOCKSTEP_LONG=1` runs 100,000.

1. **Recording.** On the title save (game data, never committed), a new company runs buslink. Every command it
   applies is recorded through `Map.OnCommand` and stamped for the next tick's start.
2. **Two peers.** They start from the start checkpoint, with the company's AI released
   (`Map.ReleaseCompanyAI`), so it moves by the commands alone. Each command passes through the wire encoding.
   - Every replayed command is checked against the recording's outcome (OK and cost), so two peers that refuse
     everything alike cannot pass.
   - Seeds are compared every tick, hashes every 100 ticks, and checkpoints taken every 1,000.
3. **Perturbation.** Peer B's company gets +1,000 cash after the perturb tick. The seeds miss it and the next
   hash finds it. B is repaired from its newest agreed checkpoint plus the commands since. Seeds and hashes then
   agree to the end.

Result (2026-11-28):

- **Short run** (4,000 ticks, in test-all.sh): 36 commands recorded at ticks 19–467, and all 36 replayed with
  the recording's outcome. B was pushed off at 250 and the hash found it at 300. It was repaired from the
  checkpoint at 200, replaying 9 commands, and the peers agreed to the end.
- **Long run** (100,000 ticks, about 52 minutes of game time and 2.7 game years; `go run ./cmd/lockstep`):
  100,000 seed checks, 1,000 hash checks and 100 checkpoints of 1.9 MB each. B was pushed off at 61,350 and the
  hash found it at 61,400. It was repaired from the checkpoint 300 ticks back, and the peers agreed to the end
  (final hash `0d267b97fc5c9068`). buslink's commands all fall in the first 467 ticks, so the long run tests
  the simulation's determinism more than the commands' (a busier recorded game: LOOP.md item 8).

Speed: about 5 ms a tick on the title save. More than half of that is `vehiclesOnTile`'s scan of every entity
for each collision check (no tile index yet; LOOP.md).

## 7. Gameplay: OpenTTD's model, mapped to goloco

Locomotion is one player company plus AI competitors. The list below runs in the order a first playable session
needs, co-op and versus alike.

1. **Companies and seats.** Each player runs a company, or several share one (co-op), as in OpenTTD.
   - *goloco has:* `PlayerCompanies` (two slots, from vanilla's two-player mode), `ControllingCompany`,
     company creation (`createCompany`, used by the AI), and `IsPlayerCompany`.
   - *needs:* a seat table outside the save (peer → company, or spectator); a `Join company` command, which
     creates one or takes a free slot; `ControllingCompany` turned into a per-peer view value (§5); and more
     player slots than two.
2. **Commands for every player action.** These are the wire's Command kinds for the construction window, the
   tools and the vehicle windows (§0). Without them nothing the UI does reaches a peer.
3. **Pausing.** The game pauses while someone joins and, as a server setting, while no player is connected
   (OpenTTD's `pause_on_join` / `min_active_clients`).
   - *goloco has:* the pause (`isPaused`, a local flag) and game speed (local).
   - *needs:* both as commands under the authority's allowance; a join pause; and the setting.
4. **Server settings** (from the host's options, sent with the checkpoint):
   - *Maximum companies:* `MaxCompetingCompanies` exists for AIs; add a player maximum.
   - *Auto-clean of inactive companies:* none yet; it would use the AI's end-company path (`AIDestroy`,
     `endCompany`).
   - *Building next to or over another company's track and road:* the commands already refuse with
     `ErrorBelongsToOther` (`checkCompanyCompatibility`). The setting chooses whether a co-op seat's company
     may use a teammate's track. In OpenTTD that is a shared company, so this is mostly settled by item 1.
   - *Scenario and objective:* `Scenario.Objective` and the challenge are per company today
     (`ChallengeProgress`, the performance index). The options are *versus* (each company has its own objective
     and the first to finish wins) or *shared* (one objective over the co-op company). Both are settings over
     what exists.
5. **Competitive and cooperative modes.** These are not a separate system: co-op is several seats on one
   company plus the shared objective, and versus is a company each plus per-company objectives. A lobby preset
   picks the settings.
6. **Company passwords.** A hash in the seat table, outside the save, checked by the authority when a peer asks
   for a seat. Needed only once games are public.
7. **Spectators.** A peer with no seat: it runs the sim, issues no commands, and sees any company's windows.
   That needs the view to take its company from the seat, not from `ControllingCompany`.
8. **Chat: all, team (a company's seats) and private.** Not a game command: messages through the relay,
   outside the lockstep. *goloco has:* the news ticker for showing them. OpenLoco has `SendChatMessage` and a
   chat box in TimePanel.cpp to model the input on.
9. **Giving money.** OpenTTD's "give money". A new Command kind, `GiveMoney{To, Amount}`: cash from one company
   to another, refused below zero. It needs a Company list button.
10. **AI companies as players.** goloco's AIs (the AI interface, buslink) run inside the sim on every peer:
    they are deterministic, with their own rng in the save. They are not in the command stream, so they cost no
    bandwidth.
    - The host picks them as it does today (`Competitors`, the options' AI choice).
    - A player may take over an AI's company (`ReleaseCompanyAI`, which the experiment uses) or hand theirs to
      an AI when leaving (`TakeOverCompanyAI`). OpenTTD's AIs run on the server alone and send commands; ours
      can run everywhere because our AI is pure sim. That is a deliberate difference.
