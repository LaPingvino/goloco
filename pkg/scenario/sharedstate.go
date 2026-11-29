package scenario

// SharedState is a saved game's GameState and TileElements with what one
// player's screen owns blanked (docs/MULTIPLAYER.md §5, sim view.go): the
// part every peer of a multiplayer game must hold alike, for its state
// hash (pkg/lockstep). gs and tiles are copied, never changed.
//
// Blanked: unkRng (gPrng2, drawn by the waves on visible tiles and by
// sounds), the saved view (savedViewX/Y/Zoom/Rotation), the wave table and
// the surface elements' wave flag (flag 6: a wave on the tile), and every
// town's and station's labelFrame (the name's box at the view's rotation).
// The messages (numMessages, activeMessageIndex, the table: 0x13B6-0xB95A)
// stay the caller's: lockstep leaves the whole range out.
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
	}
	for i := 0; i+tileElementSize <= len(tiles); i += tileElementSize {
		if (tiles[i]&elementTypeMask)>>elementTypeShift == KindSurface {
			tiles[i+1] &^= surfaceFlagWave
		}
	}
	return gs, tiles
}

const (
	labelFrameSize  = 32     // LabelFrame: left, right, top, bottom at four zooms (int16)
	surfaceFlagWave = 1 << 6 // SurfaceElement flag_6
)
