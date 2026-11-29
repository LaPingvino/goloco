package scenario

// SharedState is a saved game's GameState and TileElements with what one
// player's screen owns blanked (docs/MULTIPLAYER.md §5, sim view.go): the
// part every peer of a multiplayer game must hold alike, for its state
// hash (pkg/lockstep). gs and tiles are copied, never changed.
//
// Blanked in the GameState:
//   - unkRng (gPrng2, drawn by the waves on visible tiles and by sounds),
//     the saved view (savedViewX/Y/Zoom/Rotation), the wave table, every
//     town's and station's labelFrame (the name's box at the view's
//     rotation);
//   - the windows' remembered choices (sim.Choices): the construction
//     window's per track / road object, the toolbar's last railroad, road,
//     airport and dock, the Vehicles and Build Vehicles menus' last type,
//     the pickup direction, the map window's last attributes;
//   - the messages' display state: activeMessageIndex and each message's
//     timeActive. The messages themselves (numMessages, each live
//     message's type, text, company, subjects and date) stay; their text
//     past its terminator and the records past numMessages are blanked (a
//     loaded game keeps the file's bytes there, a played one others:
//     MessageManager::remove rotates a removed record to the end).
//
// Blanked in the TileElements: the surface elements' wave flag (flag 6: a
// wave on the tile), and what a construction ghost leaves on a real
// element (the ghost elements never reach a save: removeGhostElements):
// a track's or road's hasGhostMods, its hasSignal / hasStation when the
// signal or station after it was a ghost (no such element follows: upstream
// inserts it right after the track or road), a signal side that is
// a ghost, and an empty signal side's object (a removed ghost's stays).
func SharedState(gs, tiles []byte) ([]byte, []byte) {
	gs = append([]byte(nil), gs...)
	tiles = append([]byte(nil), tiles...)
	if len(gs) >= wavesOffset+MaxWaves*6 {
		clear(gs[8:16])      // unkRng
		clear(gs[0x1E:0x24]) // savedViewX, savedViewY, savedViewZoom, savedViewRotation
		clear(gs[wavesOffset : wavesOffset+MaxWaves*6])
		for i := range townMaxCount {
			r := townsGameStateOffset + i*townRecordSize + 0x08
			clear(gs[r : r+labelFrameSize])
		}
		for i := range stationMaxCount {
			r := stationsGameStateOffset + i*stationRecordSize + 0x08
			clear(gs[r : r+labelFrameSize])
		}
		clear(gs[ConstructionOffset : ConstructionOffset+constructionSize]) // scenarioConstruction
		clear(gs[0x192:0x196])                                              // lastRailroadOption, lastRoadOption, lastAirport, lastShipPort
		clear(gs[0x197:0x199])                                              // lastVehicleType, pickupDirection
		gs[0x414] = 0                                                       // lastBuildVehiclesOption
		clear(gs[0x46C:0x478])                                              // lastMapWindowAttributes
		sharedMessages(gs)
	}
	for i := 0; i+tileElementSize <= len(tiles); i += tileElementSize {
		e := tiles[i : i+tileElementSize]
		switch (e[0] & elementTypeMask) >> elementTypeShift {
		case KindSurface:
			e[1] &^= surfaceFlagWave
		case KindTrack, KindRoad:
			e[4] &^= ghostModsBit
			// hasSignal / hasStation (byte 0 bits 6 / 7, track and road
			// alike) with no such element after it: that one was a ghost.
			next := -1
			if e[1]&elementFlagLast == 0 && i+2*tileElementSize <= len(tiles) {
				next = int((tiles[i+tileElementSize] & elementTypeMask) >> elementTypeShift)
			}
			if next != KindSignal {
				e[0] &^= hasSignalBit
			}
			if next != KindStation {
				e[0] &^= hasStationBit
			}
		case KindSignal:
			for side, ghost := range [2]uint8{signalLeftGhost, signalRightGhost} {
				b4, b5 := &e[4+2*side], &e[5+2*side]
				if e[0]&ghost != 0 {
					*b4, *b5 = *b4&^(signalSideHas|0x0F), 0
					e[0] &^= ghost
				}
				if *b4&signalSideHas == 0 {
					*b4 &^= 0x0F // the object a removed ghost leaves (RemoveSignal keeps it)
				}
			}
		}
	}
	return gs, tiles
}

// sharedMessages blanks the messages' display state and the bytes no
// message holds (SharedState).
func sharedMessages(gs []byte) {
	const base, size, maxMessages = 0x13BA, 0xD4, 200
	n := min(int(gs[0x13B6])|int(gs[0x13B7])<<8, maxMessages)
	clear(gs[0x13B8:0x13BA]) // activeMessageIndex
	for i := range maxMessages {
		r := gs[base+i*size : base+(i+1)*size]
		if i >= n {
			clear(r)
			continue
		}
		text := r[1 : 1+198]
		if j := indexByte(text, 0); j >= 0 {
			clear(text[j:])
		}
		clear(r[0xC8:0xCA]) // timeActive
	}
}

const (
	labelFrameSize   = 32     // LabelFrame: left, right, top, bottom at four zooms (int16)
	surfaceFlagWave  = 1 << 6 // SurfaceElement flag_6
	constructionSize = 0x38   // Scenario::Construction
	ghostModsBit     = 0x40   // Track/RoadElement hasGhostMods (byte 4 bit 6)
	hasSignalBit     = 0x40   // Track/RoadElement hasSignal (byte 0 bit 6)
	hasStationBit    = 0x80   // Track/RoadElement hasStation (byte 0 bit 7)
	signalLeftGhost  = 0x80   // SignalElement isLeftGhost (byte 0 bit 7)
	signalRightGhost = 0x40   // SignalElement isRightGhost (byte 0 bit 6)
	signalSideHas    = 0x80   // SignalElement::Side hasSignal (its byte 4 bit 7)
)
