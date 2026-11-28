package scenario

import (
	"fmt"
	"github.com/LaPingvino/goloco/pkg/assets"
)

// Scenario represents a loaded scenario or saved game
// Animation is World::Animation (6 bytes): a map animation's base height,
// type and tile position (world units).
type Animation struct {
	BaseZ, Type uint8
	X, Y        int16
}

// MaxWaves is S5::Limits::kMaxWaves.
const MaxWaves = 64

// Wave is S5::Wave: a water tile's wave (loc, world units; X Location::null
// an empty slot) and its frame.
type Wave struct {
	X, Y  int16
	Frame uint16
}

type Scenario struct {
	// Animations is the map's animation list (GameState animations, the first
	// numMapAnimations).
	Animations []Animation
	// AnimationSlots are slots past the count the game wrote (AnimationManager::
	// tick fills those it frees with the old last entry): the save writes them.
	AnimationSlots map[int]Animation
	// Raw is the file's chunks as read (raw.go): the save's base.
	Raw *Raw
	// Waves is GameState waves (WaveManager's table).
	Waves [MaxWaves]Wave
	// MiscEntities are the saved game's effect entities.
	MiscEntities []MiscEntity
	// ScenarioFileName, ScenarioName, ScenarioDetails are GameState
	// scenarioFileName (0x1BC), scenarioName (0x2BC), scenarioDetails (0x2FC).
	ScenarioFileName, ScenarioName, ScenarioDetails string
	// ObjectiveCompletedInMonths is scenarioObjectiveProgress.completedChallengeInMonths (0x42D).
	ObjectiveCompletedInMonths uint16
	// Header information
	Header   assets.S5Header
	FilePath string

	// Map data
	MapWidth  int
	MapHeight int
	Tiles     [][]Tile

	// Scenario metadata
	Options Options

	// Packed objects (DAT file references)
	PackedObjects []PackedObject

	// PackedObjectsRaw holds fully decoded (header + decompressed data) for
	// each packed object embedded in the scenario file.
	PackedObjectsRaw []PackedObjectRaw

	// LandObjectOrder is the list of land-object names in terrain-slot order,
	// as specified by the RequiredObjects chunk.  Slot 0 = terrain index 0, etc.
	// Empty entries (0xFF-filled headers) are stored as "".
	LandObjectOrder []string

	// TreeObjectOrder is the list of tree-object names in tree-slot order,
	// as specified by the RequiredObjects chunk.  Slot 0 = treeObjectId 0, etc.
	TreeObjectOrder []string

	// BuildingObjectOrder is the list of building-object names in building-slot order.
	BuildingObjectOrder []string

	// WallObjectOrder is the list of wall-object names in wall-slot order,
	// as specified by the RequiredObjects chunk. Slots 236-267.
	WallObjectOrder []string

	// TrainSignalObjectOrder is the list of train-signal-object names in slot order.
	// Slots 268-283 (16 slots, ObjectType::trackSignal).
	TrainSignalObjectOrder []string

	// BridgeObjectOrder is the list of bridge-object names in slot order.
	// Slots 305-312 (8 slots, ObjectType::bridge).
	BridgeObjectOrder []string

	// IndustryObjectOrder is the list of industry-object names in slot order.
	IndustryObjectOrder []string
	// CurrencyObject is the DAT name in the currency slot (RequiredObjects 129).
	CurrencyObject string
	// TrackExtraOrder is the track-extra DAT names in slot order (329..336).
	TrackExtraOrder []string
	// RoadExtraOrder is the road-extra DAT names in slot order (361..364).
	RoadExtraOrder []string
	// UnlockedVehicles is each company's unlockedVehicles bitset.
	UnlockedVehicles [][7]uint32
	// CurrentYear is GameState general.currentYear (getCurrentYear).
	CurrentYear uint16
	// CurrencyMultiplicationFactor is GameState general.currencyMultiplicationFactor.
	CurrencyMultiplicationFactor [32]uint32

	// TrainStationObjectOrder is the list of train-station-object names in slot order.
	// Slots 313-328 (16 slots).
	TrainStationObjectOrder []string

	// RoadStationObjectOrder is the list of road-station-object names in slot order.
	// Slots 345-360 (16 slots).
	RoadStationObjectOrder []string

	// AirportObjectOrder is the airport-object names in slot order (slots 373..380).
	AirportObjectOrder []string
	// CompanyColours is owner → main colour (neutral 15 = grey); nil without a GameState.
	CompanyColours []uint8
	// CompanyColourSchemes is every company slot's full colour scheme (main,
	// per vehicle colour type, custom set); nil without a GameState.
	CompanyColourSchemes []CompanyColourScheme
	// StationOwners is station id → owner (GameState stations); nil without a GameState.
	StationOwners []uint8
	// UserStrings is the GameState user string table (StringIds 0x8000+).
	UserStrings []string
	// StationNames is station id → name StringId and town (GameState stations).
	StationNames []StationName
	// DockObjectOrder is the dock-object names in slot order (slots 381..388).
	DockObjectOrder []string
	// SoundObjectOrder is the sound-object names in slot order (slots 1..128).
	SoundObjectOrder []string

	// TrackObjectOrder is the list of track-object names in track-slot order.
	// Slots 337-344 (8 slots).
	TrackObjectOrder []string

	// RoadObjectOrder is the list of road-object names in road-slot order.
	// Slots 365-372 (8 slots).
	RoadObjectOrder []string

	// LevelCrossingObjectOrder is the list of level-crossing-object names in slot order.
	// Slots 284-287 (4 slots, ObjectType::levelCrossing).
	LevelCrossingObjectOrder []string

	// VehicleObjectOrder is the list of vehicle-object names in slot order.
	// Slots 389-612 (224 slots, ObjectType::vehicle).
	VehicleObjectOrder []string

	// Entities contains vehicle entities parsed from the GameState chunk of
	// an .SV5 saved-game file.  Only VehicleHead and VehicleBody types are
	// included — enough for world-space rendering.  Nil for .SC5 scenarios.
	//
	// OpenLoco reference: src/OpenLoco/src/S5/S5GameState.h  GameState::entities
	CargoObjectOrder []string  // cargo slot -> DAT name (for objective cargo names)
	Objective        Objective // win condition (valid when HasObjective)
	HasObjective     bool
	// ObjectiveTimeLimitUntilYear / MonthsInChallenge: scenarioObjectiveProgress.
	ObjectiveTimeLimitUntilYear, ObjectiveMonthsInChallenge uint16
	CurrentMonth                                            uint8          // general.currentMonth (0x1C)
	CurrentDayOfMonth                                       uint8          // general.currentDayOfMonth (0x1D)
	GameStateFlags                                          uint32         // GameState flags (0x10): tileManagerLoaded 1, unk2 2
	IndustryManagerFlags                                    uint8          // GameState industryFlags (0x42F): disallowIndustriesCloseDown 1
	CompanyRecords                                          CompanyRecords // GameState companyRecords (0x436)
	NumberOfIndustries                                      uint8          // GameState numberOfIndustries (0x415): 0 low, 1 medium, 2 high
	DayCounter                                              uint16         // general.dayCounter (0x18)
	PlayerCompanies                                         [2]uint8       // playerCompanies (0x24)
	LoanInterestRate                                        uint8          // loanInterestRate (0x1AE)
	MaxLoanSize                                             uint16         // maxLoanSize (0x402)
	StartingLoanSize                                        uint16         // startingLoanSize (0x400)
	SeaLevel, LastLandOption                                uint8          // GameState seaLevel (0x19A), lastLandOption (0x19E)
	DefaultTreeObjectId, DefaultWallObjectId                uint8          // GameState defaultTreeObjectId (0x199), defaultWallObjectId (0x1B2)
	CurrentSnowLine, CurrentSeason                          uint8          // GameState 0x19C / 0x19D
	PreferredAI                                             [3]uint8       // preferredAIIntelligence / Aggressiveness / Competitiveness (0x3FD)
	// maxCompetingCompanies (0x19F), competitorStartDelay (0x3FC, months)
	// and produceAICompanyTimeout (0x1B3): CompanyManager's produceCompanies.
	MaxCompetingCompanies, CompetitorStartDelay, ProduceAICompanyTimeout uint8
	// GolocoAI is goloco's own chunk after the tile elements (the company
	// AIs' state, AI-INTERFACE.md G11), nil when the file has none.
	GolocoAI []byte
	DefaultLevelCrossingType                                uint8          // currentDefaultLevelCrossingType (0x1AC)
	ForbiddenVehiclesPlayers, ForbiddenVehiclesCompetitors  uint16         // 0x430 / 0x432
	Orders                                                  []byte         // GameState orders[] (ParseOrders)
	OrderTableLength                                        uint32         // GameState orderTableLength (0x1A0): the bytes of orders[] in use
	Routings                                                []uint16       // GameState routings[] (ParseRoutings), by RoutingHandle
	// GameState roadObjectIdIsAnyRoadTypeCompatible (0x1A4) and
	// roadObjectIdIsUsableByAllCompanies (0x1A8): bit per road object id.
	// Messages / ActiveMessageIndex are GameState numMessages + messages (0x13B6 / 0x13BA, 0xD4
	// bytes each) and activeMessageIndex (0x13B8).
	Messages              []MessageRecord
	ActiveMessageIndex    uint16
	RoadAnyTypeCompatible uint32
	// Rng is GameState rng (gPrng1: srand0, srand1 at 0x00); UnkRng gPrng2 (0x08).
	Rng, UnkRng   [2]uint32
	ScenarioTicks uint32 // GameState scenarioTicks (0x146)
	// SavedView is GameState savedViewX / Y (0x1E, 0x20: the view's centre in
	// viewport coordinates), savedViewZoom (0x22) and savedViewRotation (0x23);
	// HasSavedView: GameStateFlags::tileManagerLoaded (the file carries a map).
	SavedViewX, SavedViewY           int16
	SavedViewZoom, SavedViewRotation uint8
	HasSavedView                     bool
	TileUpdateStart                  [2]int16         // GameState tileUpdateStartLocation (0x156, world units): the tile loop's next start
	Companies                        []CompanyEconomy // per company slot (parseCompanyEconomy)
	Industries                       []Industry       // non-empty industry slots (parseIndustries)
	// FreedIndustries are industries freed in play, as they last were: their
	// empty slots' records (the name aside) are written from them, not from
	// Raw (putIndustries). Set by the sim's export, not by a load.
	FreedIndustries []Industry
	RoadUsableByAll                  uint32
	Entities                         []VehicleEntity
	EntityLists                      *EntityLists       // EntityManager's lists (saved games; nil for a .SC5)
	VehicleList                      []VehicleListEntry // heads with veh1/veh2 list data (VehicleList.cpp)
	CurrentDay                       uint32             // GameState general.currentDay
	CompanyNames                     []uint16           // company slot → name StringId
	CompanyFaces                     []CompanyFace      // company slot → competitor, emotion, performance
	LandscapeToGenerate              bool               // a .SC5 without tile elements: Scenario::start generates the landscape
	TownNamesObjectOrder             []string
	RegionObjectOrder                []string
	ClimateObjectOrder               []string
	HillShapesObjectOrder            []string // the hill shapes slot → DAT name
	CompetitorObjectOrder            []string // competitor slot → DAT name
	ControllingCompany               uint8    // playerCompanies[0] (getControllingId)
	TrafficHandedness                uint8    // GameState trafficHandedness: 0 left-hand traffic, 1 right-hand
	// The toolbar's last track / road choices (GameState lastRailroadOption,
	// lastRoadOption, lastTrackTypeOption).
	LastRailroadOption, LastRoadOption, LastTrackTypeOption uint8
	LastAirport, LastShipPort                               uint8 // GameState 0x194 / 0x195: the Port menu's objects (0xFF none)
	// Construction is GameState 0x15A–0x191 (Scenario::getConstruction): the
	// construction window's remembered choices per track / road object.
	Construction            Construction
	LastBuildVehiclesOption uint8 // a VehicleType (0x414)
	LastVehicleType         uint8 // the Vehicles menu's last type, a VehicleType (0x197)
	PickupDirection         uint8 // GameState 0x198: placing vehicles facing the other way
	LastMapWindow           LastMapWindow

	// Towns holds the non-empty town records parsed from the scenario Towns
	// chunk (or the towns array embedded in a saved-game GameState chunk).
	// OpenLoco reference: include/OpenLoco/S5/S5Town.h struct Town
	Towns []Town
}

// Town is one parsed town record.  The town name is stored as a StringId that
// references a dynamically-registered user string (built from a TownNamesObject
// at generation time); resolving it back to text is non-trivial, so callers
// display "Town N (pop P)" instead.
//
// OpenLoco reference: include/OpenLoco/S5/S5Town.h struct Town (0x270 bytes)
type Town struct {
	Name uint16 // 0x00 StringId (0xFFFF = empty slot)
	X    int16  // 0x02 world-units X of the town centre (1 tile = 32)
	Y    int16  // 0x04 world-units Y
	// LabelFrame (0x08) is the name label's box per zoom level, in that
	// zoom's viewport pixels: Left, Right, Top, Bottom (LabelFrame.h).
	LabelFrame   LabelFrame
	Population   uint32 // 0x30
	NumBuildings int16  // 0x38
	Size         uint8  // 0x5A TownSize: 0 hamlet .. 4 metropolis
	NumStations  int16  // 0x1A6 (offsetof(S5::Town, numStations), from the compiler)
	// ID is the town's slot (TownId): Towns skips empty slots, so ids and
	// indices differ when an empty slot comes first.
	ID uint16
	// Delivery state (offsets from the compiler): monthlyCargoDelivered[32]
	// at 0x158, var_1A8 (cargo types ever delivered here, bits) at 0x1A8.
	MonthlyCargoDelivered [32]uint16
	Var1A8                uint32
	// The rest of S5::Town (S5Town.h offsets): what TownManager::initialiseTown
	// sets and Town::grow / the monthly updates use.
	Flags                uint16     // 0x06 TownFlags
	Prng                 [2]uint32  // 0x28 the town's own prng (names, growth)
	PopulationCapacity   uint32     // 0x34
	CompanyRatings       [15]int16  // 0x3A
	CompaniesWithRating  uint16     // 0x58
	HistorySize          uint8      // 0x5B
	History              [240]uint8 // 0x5C (20 years × 12 months)
	HistoryMinPopulation int32      // 0x14C
	AmenityCounts        [8]uint8   // 0x150
	CargoInfluenceFlags  uint32     // 0x198
	Var19C               [2][2]uint16
	BuildSpeed           uint8 // 0x1A4 (1 slow … 4 fast)
	NumberOfAirports     uint8 // 0x1A5
}

// Industry is what deliveries read and write of an S5 Industry (offsets from
// the compiler; 128 slots at GameState 0x09E744, Type2 0x09CB24).
type Industry struct {
	ID                   uint8
	ObjectID             uint8     // 0x10
	Name                 uint16    // 0x00: its name (StringId; 0xFFFF a free slot)
	FoundingYear         uint16    // 0x12
	Owner                uint8     // 0xE0: the company that founded it (flag_04), else neutral
	TileLoop             [2]int16  // 0xD7: the farm tile loop's position (world units)
	NumFarmTiles         int16     // 0xDB
	NumIdleFarmTiles     int16     // 0xDD
	Town                 uint16    // 0xD5
	ReceivedMonthlyTotal [3]uint16 // 0x18D receivedCargoQuantityMonthlyTotal
	ReceivedDailyTotal   [3]uint16 // 0x199 receivedCargoQuantityDailyTotal
	HistoryMinProduction uint32    // 0x38B history_min_production[0] (cargo types that celebrated)
	// Production (CP): flags (0x06: isGhost 1), under_construction (0x11:
	// 0xFF finished), productionRate (0xDF, of 256), the stations its two
	// cargoes go to (0x161), dailyProductionTarget (0x179), dailyProduction
	// (0x17D), outputBuffer (0x181), the monthly produced and delivered
	// totals (0x185, 0x19F).
	Flags                 uint16
	UnderConstruction     uint8
	ProductionRate        uint8
	ProducedStations      [2][4]uint16
	DailyProductionTarget [2]uint16
	DailyProduction       [2]uint16
	OutputBuffer          [2]uint16
	ProducedMonthlyTotal  [2]uint16
	DeliveredMonthlyTotal [2]uint16
	// StationsInRange (0xE1, a bit per station) is set by the tile loop's
	// industry elements and read (then cleared) each round by
	// updateProducedCargoStats into ProducedStations and their
	// ProducedRatings (0x171).
	StationsInRange [1024 / 32]uint32
	ProducedRatings [2][4]uint8
	// X, Y (0x02, 0x04): its position; Tiles (0x15, numTiles 0x14): its
	// buildings' tiles (z bit 15: a 2×2 building).
	X, Y  int16
	Tiles [][3]int16
	// The monthly update's (Industry::updateMonthly): its own prng (0x08),
	// the previous month's produced / received / delivered totals (0x189,
	// 0x193, 0x1A3), the percentage transported (0x1A7), and the produced
	// cargo's 20-year monthly histories (sizes 0x1A9, 0x1AB, 0x29B).
	Prng               [2]uint32
	ProducedPrevMonth  [2]uint16
	ReceivedPrevMonth  [3]uint16
	DeliveredPrevMonth [2]uint16
	PercentTransported [2]uint8
	HistorySize        [2]uint8
	History            [2][20 * 12]uint8
}

// GetTile returns tile at the given coordinates
// (implementation moved to loader.go)

// IsTitleSequence returns true if this is a title sequence file
// (implementation moved to loader.go)

// Tile represents a single map tile
type Tile struct {
	Surface      SurfaceType
	Height       uint8
	Water        uint8
	UpdateTimer  uint8 // byte 5 bits [7:5]: an industrial field's update timer
	TerrainIndex uint8 // byte 6 bits [4:0] — LandObject slot (0-31)
	GrowthStage  uint8 // byte 6 bits [7:5] — growth/season stage (0-7); used in sprite variation formula
	Variation    uint8 // byte 7 — alternate terrain style; non-zero in snowy/special scenarios
	IsIndustrial bool  // type byte bit 7 — surface belongs to an industry (farm fields etc.)
	Type6Flag    bool  // type byte bit 6 (hasType6Flag) — water a ship route needs
	Slope        uint8 // slope byte from surface element byte 4
	ClearZ       uint8 // the surface's clearZ (byte 3)
	Ownership    uint8
	BuildingID   uint16
	TrackType    uint8
	Flags        uint8

	// Non-surface elements on this tile
	Trees      []TreeElement
	Buildings  []BuildingElement
	Walls      []WallElement
	Tracks     []TrackElement
	Roads      []RoadElement
	Stations   []StationElement
	Signals    []SignalElement
	Industries []IndustryElement

	// Order is the tile's elements in stored order (ascending height, as
	// upstream paints them): Kind is the element type (0 surface, 1 track,
	// 2 station, 3 signal, 4 building, 5 tree, 6 wall, 7 road, 8 industry) and
	// Index the position in that kind's slice (0 for the surface).
	Order []ElemRef
}

// TreeElement represents a tree on a tile.
//
// OpenLoco reference: src/OpenLoco/src/Map/TreeElement.h
type TreeElement struct {
	TreeObjectID uint8 // byte 4: which TreeObject (index into RequiredObjects tree slots)
	Rotation     uint8 // byte 0 bits [1:0]
	Quadrant     uint8 // byte 0 bits [7:6]
	Growth       uint8 // byte 5 bits [3:0]: tree size 0-15
	Season       uint8 // byte 7 bits [7:3]
	Colour       uint8 // byte 6 bits [4:0]
	HasSnow      bool  // byte 6 bit 6
	BaseZ        uint8 // byte 2: height in SmallZ
	ClearZ       uint8 // byte 3: clear height
	Unk7l        uint8 // byte 7 bits [2:0]: seasonal transition state
	Unk5h        uint8 // byte 5 bits [7:4]: the growth timer (a step when it wraps)
	IsDying      bool  // byte 6 bit 7
}

// BuildingElement represents a building on a tile.
//
// OpenLoco reference: src/OpenLoco/src/Map/BuildingElement.h
type BuildingElement struct {
	ObjectID      uint8 // byte 4: which BuildingObject
	Rotation      uint8 // byte 0 bits [1:0]
	SequenceIndex uint8 // byte 5 bits [1:0]: multi-tile position
	Variation     uint8 // building variant
	Colour        uint8 // company/building color
	IsConstructed bool  // byte 0 bit 7
	IsMisc        bool  // byte 0 bit 6 (isMiscBuilding)
	BaseZ         uint8 // byte 2
	ClearZ        uint8 // byte 3
	// Age (byte 6 & 0x3F: the sections built so far while under construction)
	// and SectionProgress (unk5u, byte 5 >> 5).
	Age, SectionProgress uint8
}

// WallElement represents a wall/fence on a tile edge.
//
// OpenLoco reference: src/OpenLoco/src/Map/WallElement.h
type WallElement struct {
	WallObjectID  uint8 // byte 4: which WallObject (index into RequiredObjects wall slots)
	Rotation      uint8 // byte 0 bits [1:0]
	EdgeSlope     uint8 // byte 0 bits [7:6]: 0=none, 1=upwards, 2=downwards
	PrimaryColour uint8 // byte 6 bits [4:0]
	// TertiaryColour is getTertiaryColour (byte 5).
	TertiaryColour uint8
	// SecondaryColour is getSecondaryColour: byte 6 bits 7:5 | byte 1 (_flags) bits 6:5 << 3.
	SecondaryColour uint8
	BaseZ           uint8 // byte 2: height in SmallZ
	ClearZ          uint8 // byte 3: clear height
}

// TrackElement represents a railway track section on a tile.
//
// OpenLoco reference: src/OpenLoco/src/Map/TrackElement.h
// Objective is the scenario win condition, from GameState offset 0x418.
// OpenLoco reference: include/OpenLoco/Scenario/ScenarioObjective.h
type Objective struct {
	Type                 uint8 // 0 companyValue, 1 vehicleProfit, 2 performanceIndex, 3 cargoDelivery
	Flags                uint8 // bit0 beTopCompany, bit1 topThree, bit2 withinTimeLimit
	CompanyValue         uint32
	MonthlyVehicleProfit uint32
	PerformanceIndex     uint8 // x10 = percent
	DeliveredCargoType   uint8 // cargo object slot
	DeliveredCargoAmount uint32
	TimeLimitYears       uint8
}

// DescribeWithCargo renders the objective using a cargo name when known.
func (o Objective) DescribeWithCargo(cargoName string) string {
	if o.Type == 3 && cargoName != "" {
		s := fmt.Sprintf("Deliver %d units of %s", o.DeliveredCargoAmount, cargoName)
		if o.Flags&0x04 != 0 {
			s += fmt.Sprintf(" within %d years", o.TimeLimitYears)
		}
		return s
	}
	return o.Describe()
}

// Describe renders the objective as a human-readable sentence.
func (o Objective) Describe() string {
	s := ""
	switch o.Type {
	case 0:
		s = fmt.Sprintf("Achieve a company value of £%d", o.CompanyValue)
	case 1:
		s = fmt.Sprintf("Achieve a monthly vehicle profit of £%d", o.MonthlyVehicleProfit)
	case 2:
		s = fmt.Sprintf("Achieve a performance index of %d%%", o.PerformanceIndex)
	case 3:
		s = fmt.Sprintf("Deliver %d units of cargo type %d", o.DeliveredCargoAmount, o.DeliveredCargoType)
	default:
		return "Unknown objective"
	}
	if o.Flags&0x04 != 0 {
		s += fmt.Sprintf(" within %d years", o.TimeLimitYears)
	}
	if o.Flags&0x01 != 0 {
		s += " (be the top company)"
	}
	if o.Flags&0x02 != 0 {
		s += " (be in the top three)"
	}
	return s
}

type TrackElement struct {
	TrackObjectID uint8 // byte 5 bits [7:4]: index into RequiredObjects track slots
	TrackID       uint8 // byte 4 bits [5:0]: track piece type (0-63)
	Rotation      uint8 // byte 0 bits [1:0]: 0-3
	SequenceIndex uint8 // byte 5 bits [3:0]: multi-tile piece index
	HasBridge     bool  // byte 4 bit 7
	BridgeID      uint8 // byte 6 bits [7:5]: bridge object slot index (only valid if HasBridge)
	HasSignal     bool  // byte 0 bit 6
	HasStation    bool  // byte 0 bit 7
	Owner         uint8 // byte 7 bits [3:0]
	Mods          uint8 // byte 7 bits [7:4]: modifier bitmask
	BaseZ         uint8 // byte 2
	ClearZ        uint8 // byte 3
	IsLast        bool  // byte 1 (element flags) bit 6: flag_6 — last tile of the piece
	// HasLevelCrossing is TrackElement::hasLevelCrossing (byte 6 bit 4).
	HasLevelCrossing bool
	// HasGhostMods is TrackElement::hasGhostMods (byte 4 bit 6): a ghost track mod is shown on it.
	HasGhostMods bool
	Ghost        bool // byte 1 bit 4: ElementFlags::ghost
	AiAllocated  bool // byte 1 bit 5: ElementFlags::aiAllocated
}

// RoadElement represents a road section on a tile.
//
// OpenLoco reference: src/OpenLoco/src/Map/RoadElement.h
type RoadElement struct {
	RoadObjectID          uint8 // byte 5 bits [7:4]: index into RequiredObjects road slots
	RoadID                uint8 // byte 4 bits [3:0]: road piece type (0-15)
	Rotation              uint8 // byte 0 bits [1:0]: 0-3
	SequenceIndex         uint8 // byte 5 bits [1:0]: multi-tile piece index
	HasBridge             bool  // byte 4 bit 7
	HasGhostMods          bool  // byte 4 bit 6: RoadElement::hasGhostMods
	BridgeID              uint8 // byte 6 bits [7:5]: bridge object slot index (only valid if HasBridge)
	HasLevelCrossing      bool  // byte 7 bit 5
	HasStationElement     bool  // byte 0 bit 7 (hasStationElement)
	HasSignalElement      bool  // byte 0 bit 6 (hasSignalElement)
	LevelCrossingObjectID uint8 // byte 5 bits [3:2]: index into RequiredObjects level-crossing slots
	AnimFrame             uint8 // byte 6 bits [3:0]: level crossing animation state
	Owner                 uint8 // byte 7 bits [3:0]
	Mods                  uint8 // byte 7 bits [7:6]: modifier bitmask
	BaseZ                 uint8 // byte 2
	ClearZ                uint8 // byte 3
	IsLast                bool  // byte 1 bit 6: ElementFlags::flag_6 — last tile of the piece
	Ghost                 bool  // byte 1 bit 4: ElementFlags::ghost
	AiAllocated           bool  // byte 1 bit 5: ElementFlags::aiAllocated
	LaneOccupation        uint8 // byte 4 bits [5:4]: laneOccupation
	Unk7_10               bool  // byte 7 bit 4: level crossing in use (setUnk7_10)
}

// StationElement represents a station tile (rail, road, airport, or dock).
//
// OpenLoco reference: src/OpenLoco/src/Map/StationElement.h
type StationElement struct {
	StationType   uint8  // byte 5 bits [7:5]: 0=train, 1=road, 2=airport, 3=docks
	ObjectID      uint8  // byte 5 bits [4:0]: StationObject index
	Rotation      uint8  // byte 0 bits [1:0]
	SequenceIndex uint8  // byte 0 bits [7:6]: multi-tile position
	StationID     uint16 // bytes 6-7 bits [9:0]: which station instance
	BuildingType  uint8  // bytes 6-7 bits [15:10]: airport building type
	Owner         uint8  // byte 4 bits [3:0]
	BaseZ         uint8  // byte 2
	ClearZ        uint8  // byte 3
	Ghost         bool   // byte 1 bit 4: ElementFlags::ghost
	AiAllocated   bool   // byte 1 bit 5: ElementFlags::aiAllocated
	Flag6         bool   // byte 1 bit 6: ElementFlags::flag_6 (a dock: a boat is placed at it)
}

// SignalElement represents a railway signal on a tile.
//
// OpenLoco reference: src/OpenLoco/src/Map/SignalElement.h
type SignalElement struct {
	SignalObjectID      uint8 // byte 4 bits [3:0]: left side's signal object
	RightSignalObjectID uint8 // byte 6 bits [3:0]: right side's signal object (SignalElement.h Side)
	Rotation            uint8 // byte 0 bits [1:0]
	LeftFrame           uint8 // byte 5 bits [3:0]: animation frame for left signal
	RightFrame          uint8 // byte 7 bits [3:0]: animation frame for right signal
	HasLeftSignal       bool  // byte 4 bit 7
	HasRightSignal      bool  // byte 6 bit 7
	BaseZ               uint8 // byte 2
	ClearZ              uint8 // byte 3
	Ghost               bool  // byte 1 bit 4: ElementFlags::ghost
	AiAllocated         bool  // byte 1 bit 5: ElementFlags::aiAllocated
	// Sides are SignalElement::sides (left = bytes 4–5, right = 6–7) as
	// stored: the simulation changes their occupied / state / light bits
	// (the fields above are load-time copies of the parts it never changes).
	Sides      [2]SignalSide
	LeftGhost  bool // byte 0 bit 7: isLeftGhost
	RightGhost bool // byte 0 bit 6: isRightGhost
}

// SignalSide is SignalElement::Side (_4, _5).
type SignalSide struct{ B4, B5 uint8 }

func (s SignalSide) HasSignal() bool { return s.B4&0x80 != 0 }
func (s *SignalSide) SetHasSignal(v bool) {
	s.B4 &^= 0x80
	if v {
		s.B4 |= 0x80
	}
}
func (s SignalSide) IsOccupied() bool { return s.B4&0x40 != 0 }
func (s SignalSide) Unk4() uint8      { return (s.B4 >> 4) & 3 }
func (s SignalSide) AllLights() uint8 { return s.B5 >> 4 }
func (s *SignalSide) SetIsOccupied(v bool) {
	s.B4 &^= 0x40
	if v {
		s.B4 |= 0x40
	}
}
func (s *SignalSide) SetUnk4(v uint8)      { s.B4 = s.B4&^0x30 | (v&3)<<4 }
func (s *SignalSide) SetAllLights(v uint8) { s.B5 = s.B5&0x0F | v<<4 }

// Frame is the side's animation frame (_5 & 0xF), ObjectID its signal object
// (_4 & 0xF) — the live values (the element's LeftFrame / RightFrame are
// load-time copies).
func (s SignalSide) Frame() uint8      { return s.B5 & 0x0F }
func (s *SignalSide) SetFrame(v uint8) { s.B5 = s.B5&0xF0 | v&0x0F }
func (s SignalSide) ObjectID() uint8   { return s.B4 & 0x0F }

// IndustryElement represents an industry building tile.
//
// OpenLoco reference: src/OpenLoco/src/Map/IndustryElement.h
type IndustryElement struct {
	IndustryID      uint8 // byte 4: industry index
	BuildingType    uint8 // bytes 6-7 bits [10:6]
	Colour          uint8 // bytes 6-7 bits [15:11] (var_6_F800)
	Var6Low         uint8 // bytes 6-7 bits [5:0] (var_6_003F: sections / animation sequence select)
	SectionProgress uint8 // byte 5 bits [7:5]
	SequenceIndex   uint8 // byte 5 bits [1:0]
	Rotation        uint8 // byte 0 bits [1:0]
	IsConstructed   bool  // byte 0 bit 7
	BaseZ           uint8 // byte 2
	ClearZ          uint8 // byte 3
}

// SurfaceType represents type of terrain surface
type SurfaceType uint8

const (
	SurfaceGrass SurfaceType = iota
	SurfaceSand
	SurfaceDirt
	SurfaceRock
	SurfaceSnow
	SurfaceWater
)

// ScenarioCategory is the difficulty level stored in ScenarioOptions.difficulty (offset 0x01).
//
// OpenLoco reference: src/OpenLoco/src/S5/S5Options.h  Options::difficulty
type ScenarioCategory uint8

const (
	CategoryBeginner    ScenarioCategory = 0
	CategoryEasy        ScenarioCategory = 1
	CategoryMedium      ScenarioCategory = 2
	CategoryChallenging ScenarioCategory = 3
	CategoryExpert      ScenarioCategory = 4
)

func (c ScenarioCategory) String() string {
	switch c {
	case CategoryBeginner:
		return "Beginner"
	case CategoryEasy:
		return "Easy"
	case CategoryMedium:
		return "Medium"
	case CategoryChallenging:
		return "Challenging"
	case CategoryExpert:
		return "Expert"
	default:
		return "Unknown"
	}
}

// ScenarioFlagLandscapeGenerationDone is bit 0 of ScenarioOptions.scenarioFlags (offset 0x06).
// When set, the map was hand-crafted and a 128×128 preview image is stored.
// When clear, the map is generated from stored parameters (no preview).
//
// OpenLoco reference: src/OpenLoco/src/S5/S5Options.h  ScenarioFlags::landscapeGenerationDone
const ScenarioFlagLandscapeGenerationDone uint16 = 0x0001

// PreviewSize is the side length of the scenario preview image in pixels.
const PreviewSize = 128

// Options contains scenario configuration
type Options struct {
	// Parsed from ScenarioOptions chunk (S5::Options)
	Name        string
	Description string
	Category    ScenarioCategory
	Flags       uint16 // ScenarioFlags bitmask (bit 0 = landscapeGenerationDone)
	HasPreview  bool   // true when landscapeGenerationDone flag is set
	// Preview is the 128×128 palette-indexed preview image.
	// Each byte is a palette colour index; zero-filled if no preview.
	Preview        [PreviewSize * PreviewSize]byte
	StartYear      uint16
	MaxCompetitors uint8
	ObjectiveType  uint8

	Objective          Objective
	HasObjective       bool
	ObjectiveCargoName string // DAT name of the delivery cargo (e.g. PASS)
	// ScenarioTextName is options.scenarioText's DAT name (0x16A; "" when
	// its flags byte is 0xFF: the name and details above are the text).
	ScenarioTextName string

	// Generation parameters (used when landscapeGenerationDone is clear)
	MinLandHeight   uint8 // base height (0-15)
	TopographyStyle uint8 // 0=flat,1=smallHills,2=mountains,3=halfMtHills,4=halfMtFlat
	HillDensity     uint8 // 0-100
	// NumberOfTowns (0x187) and MaxTownSize (0x188): generateTowns' count and largest size.
	NumberOfTowns, MaxTownSize uint8
	// OptNumberOfIndustries (0x189): generateIndustries' factor (0 low, 1 medium, 2 high).
	OptNumberOfIndustries                                                                                          uint8
	NumberOfForests, NumberRandomTrees                                                                             uint16
	MinForestRadius, MaxForestRadius, MinForestDensity, MaxForestDensity, MinAltitudeForTrees, MaxAltitudeForTrees uint8
	LandDistributionPatterns                                                                                       [32]uint8 // per land object slot (0x0A): LandDistributionPattern
	// OpenLoco additions (0x41BD…, offsets from the compiler): generator, rivers.
	Generator, NumRiverbeds, MinRiverWidth, MaxRiverWidth, RiverbankWidth, RiverMeanderRate uint8

	// Legacy / unused fields kept for compatibility
	EndYear    uint16
	StartMoney int64
	MaxLoans   int64
}

// PackedObject represents a reference to a DAT object file
type PackedObject struct {
	Name     [8]byte
	Checksum uint32
	Type     ObjectType
}

// PackedObjectRaw stores a packed object's header and decompressed data as
// embedded directly in an SC5/SV5 file.  These objects are loaded into the
// ObjectManager before reordering so that scenario-specific assets (buildings,
// vehicles, etc.) that are not present in ObjData are still available.
type PackedObjectRaw struct {
	HeaderBytes [16]byte // raw 16-byte ObjectHeader (flags, name, checksum)
	Data        []byte   // decompressed object payload
}

// ObjectType identifies category of a DAT object
type ObjectType uint8

const (
	ObjectTypeInterface ObjectType = iota
	ObjectTypeSound
	ObjectTypeCurrency
	ObjectTypeSteam
	ObjectTypeRockObj
	ObjectTypeWaterObj
	ObjectTypeLand
	ObjectTypeTownNames
	ObjectTypeCargo
	ObjectTypeWall
	ObjectTypeTrackSignal
	ObjectTypeLevelCrossing
	ObjectTypeStreetLight
	ObjectTypeTunnel
	ObjectTypeBridge
	ObjectTypeTrackStation
	ObjectTypeTrackMod
	ObjectTypeTrack
	ObjectTypeRoadStation
	ObjectTypeRoadMod
	ObjectTypeRoad
	ObjectTypeAirport
	ObjectTypeDock
	ObjectTypeVehicle
	ObjectTypeTree
	ObjectTypeSnow
	ObjectTypeClimate
	ObjectTypeHillShapes
	ObjectTypeBuilding
	ObjectTypeScaffold
	ObjectTypeIndustry
	ObjectTypeRegion
	ObjectTypeCompetitor
	ObjectTypeScenarioText
)

// ChunkType identifies type of data chunk in an S5 file
type ChunkType uint8

const (
	ChunkTypeFlags ChunkType = iota
	ChunkTypePackedObjects
	ChunkTypeGameState
	ChunkTypeTileElements
	// Add more as needed
)

// ElemRef points at one element of a tile, in stored order (see Tile.Order).
type ElemRef struct {
	Kind  uint8
	Index uint16
	// Flags is the element's flags byte (TileElementBase::_flags): the low
	// nibble its occupied quarters, bit 4 ghost, bit 5 AI-allocated.
	Flags uint8
}

// Element kinds of ElemRef (upstream World::ElementType).
const (
	KindSurface  = 0
	KindTrack    = 1
	KindStation  = 2
	KindSignal   = 3
	KindBuilding = 4
	KindTree     = 5
	KindWall     = 6
	KindRoad     = 7
	KindIndustry = 8
)

// LabelFrame is LabelFrame.h: a label's box at each of the four zoom levels
// (left[4], right[4], top[4], bottom[4], int16).
type LabelFrame struct {
	Left, Right, Top, Bottom [4]int16
}

// ParseLabelFrame reads a LabelFrame (32 bytes).
func ParseLabelFrame(b []byte) LabelFrame {
	var f LabelFrame
	for z := 0; z < 4; z++ {
		f.Left[z] = int16(uint16(b[2*z]) | uint16(b[2*z+1])<<8)
		f.Right[z] = int16(uint16(b[8+2*z]) | uint16(b[8+2*z+1])<<8)
		f.Top[z] = int16(uint16(b[16+2*z]) | uint16(b[16+2*z+1])<<8)
		f.Bottom[z] = int16(uint16(b[24+2*z]) | uint16(b[24+2*z+1])<<8)
	}
	return f
}

// Contains is LabelFrame::contains: the frame at zoom overlaps the rectangle
// (l, t)–(r, b) (inclusive, that zoom's viewport pixels).
func (f LabelFrame) Contains(l, t, r, b int, zoom int) bool {
	return !(t > int(f.Bottom[zoom]) || b < int(f.Top[zoom]) || l > int(f.Right[zoom]) || r < int(f.Left[zoom]))
}

// CompanyRecords is CompanyManager::Records: the land, air and water speed
// records (Speed16 mph, 0 none), who set each (0xFF none) and when (days).
type CompanyRecords struct {
	Speed   [3]uint16 // 0x436
	Company [3]uint8  // 0x43C
	Date    [3]uint32 // 0x440
}

// MessageRecord is Message.h's Message as stored (0xD4 bytes): type (0x00),
// messageString (0x01, 198 bytes, Loco-encoded), companyId (0xC7),
// timeActive (0xC8), itemSubjects (0xCA), date (0xD0).
type MessageRecord struct {
	Type       uint8
	Text       []byte
	CompanyID  uint8
	TimeActive uint16
	Subjects   [3]uint16
	Date       uint32
}

// Construction is Scenario::Construction (GameState 0x15A, 0x38 bytes): the
// construction window's last signal, bridge, train station and mods per
// track object, and road station and mods per road object (0xFF: none —
// the window takes the first available). Bridges is one list for track
// type n and road type n alike, as upstream.
// OpenLoco reference: src/OpenLoco/include/OpenLoco/Scenario/ScenarioConstruction.h
type Construction struct {
	Signals, Bridges, TrainStations, TrackMods [8]uint8
	Var17A                                     [8]uint8 // not used, always 0xFF
	RoadStations, RoadMods                     [8]uint8
}

// ConstructionOffset is Construction's place in the GameState.
const ConstructionOffset = 0x15A

// ResetTrackObjects is Scenario::resetTrackObjects: signals, bridges, train
// stations and track mods all 0xFF.
func (c *Construction) ResetTrackObjects() {
	for i := range 8 {
		c.Signals[i], c.Bridges[i], c.TrainStations[i], c.TrackMods[i] = 0xFF, 0xFF, 0xFF, 0xFF
	}
}

// ResetRoadObjects is Scenario::resetRoadObjects (0x00475988): var_17A, road
// stations and road mods all 0xFF.
func (c *Construction) ResetRoadObjects() {
	for i := range 8 {
		c.Var17A[i], c.RoadStations[i], c.RoadMods[i] = 0xFF, 0xFF, 0xFF
	}
}

// arrays is the struct's seven lists in their GameState order.
func (c *Construction) arrays() []*[8]uint8 {
	return []*[8]uint8{&c.Signals, &c.Bridges, &c.TrainStations, &c.TrackMods, &c.Var17A, &c.RoadStations, &c.RoadMods}
}

// Decode reads the struct from the GameState gs.
func (c *Construction) Decode(gs []byte) {
	for i, a := range c.arrays() {
		copy(a[:], gs[ConstructionOffset+8*i:])
	}
}

// Encode writes the struct into the GameState gs.
func (c *Construction) Encode(gs []byte) {
	for i, a := range c.arrays() {
		copy(gs[ConstructionOffset+8*i:], a[:])
	}
}

// LastMapWindow is GameState lastMapWindowAttributes (LastMapWindowAttributes.h,
// S5GameState.h 0x46C–0x477): the map window's state as it was last closed —
// its flags in upstream's Ui::WindowFlags bits (maximised 1 << 16,
// hasStoredState 1 << 31; 0: never closed in this game), its size, and its
// var_88A / var_88C (the size to restore from maximised).
type LastMapWindow struct {
	Flags          uint32
	Width, Height  uint16
	Var88A, Var88C uint16
}
