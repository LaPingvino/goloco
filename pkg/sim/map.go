package sim

import (
	"log"

	"github.com/LaPingvino/goloco/pkg/core"
	"github.com/LaPingvino/goloco/pkg/scenario"
)

// Map is the loaded map: its size, tiles, towns and the vehicle entities saved
// in the scenario (OpenLoco: Map/TileManager for tiles, Towns/TownManager,
// Entities/EntityManager — state only, no drawing).
type Map struct {
	// Sounds are the sounds asked for since the game last took them (sounds.go).
	Sounds []SoundEvent

	// Raw is the loaded file's chunks (scenario.Raw): the save writes what
	// the map models over them (s5export.go).
	Raw *scenario.Raw
	// ScenarioFileName / Name / Details are GameState scenarioFileName,
	// scenarioName, scenarioDetails (Scenario::loadAndStart / start set them).
	ScenarioFileName, ScenarioName, ScenarioDetails string
	// OtherEffects are the save's effect entities goloco doesn't model
	// (fireball, explosion smoke, smoke): kept, by id, to be saved as they were.
	OtherEffects map[uint16]scenario.MiscEntity
	// Animations is the AnimationManager list (animation.go).
	Animations []scenario.Animation
	// AnimationSlots: slots past the count UpdateAnimations wrote (the save's).
	AnimationSlots map[int]scenario.Animation
	// InvalidateEntity: see entitymove.go (EntityBase::invalidateSprite).
	InvalidateEntity InvalidateEntity
	// InvalidateTile: ViewportManager::invalidate(pos, …) (entitymove.go).
	InvalidateTile InvalidateTile
	// CurrentRotation is WindowManager::getCurrentRotation: the views' rotation,
	// 0–3 (viewrotation.go).
	CurrentRotation  uint8
	Width, Height    int
	Tiles            [][]Tile        // [y][x]
	Towns            []scenario.Town // parsed town records
	Entities         []scenario.VehicleEntity
	EntityLists      *EntityLists                // EntityManager's lists (entitylists.go): from the save, else reset
	MoneyEffects     map[uint16]*MoneyEffect     // money effect entities by id (moneyeffect.go)
	Effects          map[uint16]*Effect          // crash effect entities by id (effect.go)
	VehicleListData  []scenario.VehicleListEntry // heads + veh1/veh2 data for the vehicle list
	CompanyFaces     []scenario.CompanyFace      // company slot → competitor, emotion, performance
	Orders           []byte                      // GameState orders[]
	OrderTableLength uint32                      // GameState orderTableLength: the bytes of Orders in use
	Routings         []uint16                    // GameState routings[], by RoutingHandle (routing.go)
	// Messages / ActiveMessageIndex are GameState messages / numMessages and
	// activeMessageIndex (messages.go; 0xFFFF none).
	Messages           []Message
	ActiveMessageIndex uint16
	// AutosaveCheck is tickDate's autosaveCheck, at the end of every month
	// (nil: none — the title, the tests).
	AutosaveCheck func()
	// CloseNewsWindow is clearActiveMessage's WindowManager::close(
	// WindowType::news): the game's (nil: no interface).
	CloseNewsWindow func()
	// CompanyRemoved is aiDestroy's window part: the company's Company,
	// Vehicle list and Station list windows and the map closed, and the
	// company select dropdown (the game's; nil: no interface).
	CompanyRemoved        func(id uint8)
	RoadAnyTypeCompatible uint32    // GameState roadObjectIdIsAnyRoadTypeCompatible
	RoadUsableByAll       uint32    // GameState roadObjectIdIsUsableByAllCompanies
	Rng1                  core.Prng // GameState rng (gPrng1), from the save
	Rng2                  core.Prng // GameState unkRng (gPrng2: waves, sound frequencies), from the save
	// companyAIs is each company's goloco AI (companyai.go), nil none; saved
	// in goloco's own chunk (companyai_save.go).
	companyAIs            [companyMaxCount]*companyAI
	// OnCommand sees every Command applied (an AI's or RunCommand's), with
	// its outcome: the lockstep experiment records a game's command stream
	// with it (pkg/lockstep). nil: nobody listens. Not saved.
	OnCommand func(company uint8, cmd Command, r AIResult)
	TitleMode             bool                      // SceneManager::isTitleMode (pending breakdowns don\'t happen)
	ScenarioTicks         uint32                    // GameState scenarioTicks: +1 per game tick (UpdateVehicles)
	Companies             []scenario.CompanyEconomy // the save\'s companies (economy)
	Industries            []scenario.Industry       // the save\'s industries (deliveries)
	// freedIndustries are the industries freed in play, by id order, as they
	// last were: an empty slot keeps its record but the name (IndustryManager
	// only nulls it), and a save writes those bytes (industryremove.go).
	freedIndustries []scenario.Industry
	vehicleMangled113623B uint8                     // VehicleHead.cpp module static _vehicleMangled_113623B (sub_4ACEF1)
	CurrentDay            uint32                    // GameState general.currentDay
	CompanyNames          []uint16                  // company slot → name StringId
	ControllingCompany    uint8                     // playerCompanies[0] (getControllingId)

	// tileUpdateX/Y is GameState tileUpdateStartLocation in tiles: the tile
	// loop's start offset within its 16×16 block (UpdateTiles, wave.go). It
	// comes with the save — which building meets which roll of its town's
	// rng depends on it — and TileManager::initialise zeroes it.
	tileUpdateX, tileUpdateY int

	// LastAdjoiningStation / Pos are the legacy return state's
	// lastConstructedAdjoiningStation (-1 null) and ...Pos (X -1: none), set
	// by a ghost CreateTrainStation for the Station tab.
	LastAdjoiningStation                                    int
	LastAdjoiningStationX, LastAdjoiningStationY            int32
	TrafficHandedness                                       uint8                   // GameState trafficHandedness
	LastRailroadOption, LastRoadOption, LastTrackTypeOption uint8                   // GameState: the toolbar's last track / road
	LastBuildVehiclesOption                                 uint8                   // GameState: the Build Vehicles menu's last type (VehicleType)
	LastVehicleType                                         uint8                   // GameState: the Vehicles menu's last type (VehicleType)
	LastAirport, LastShipPort                               uint8                   // GameState: the Port menu's airport / dock object (0xFF: none)
	Construction                                            scenario.Construction   // Scenario::getConstruction: the construction window's remembered choices
	LastMapWindow                                           scenario.LastMapWindow  // GameState lastMapWindowAttributes (getLastMapWindowAttributes)
	PickupDirection                                         uint8                   // GameState pickupDirection: placing vehicles facing the other way
	UnlockedVehicles                                        [][7]uint32             // per company: Company::unlockedVehicles
	CurrentYear                                             uint16                  // GameState general.currentYear
	CurrentMonth                                            uint8                   // GameState general.currentMonth
	CurrentDayOfMonth                                       uint8                   // GameState general.currentDayOfMonth
	GameStateFlags                                          uint32                  // GameState flags: tileManagerLoaded 1, unk2 2
	IndustryManagerFlags                                    uint8                   // GameState industryFlags: disallowIndustriesCloseDown 1
	CompanyRecords                                          scenario.CompanyRecords // GameState companyRecords (PARTIAL: setting a record, arrival.go)
	NumberOfIndustries                                      uint8                   // GameState numberOfIndustries: 0 low, 1 medium, 2 high
	DayCounter                                              uint16                  // GameState general.dayCounter
	PlayerCompanies                                         [2]uint8                // GameState playerCompanies
	LoanInterestRate                                        uint8                   // GameState loanInterestRate
	MaxLoanSize                                             uint16                  // GameState maxLoanSize
	StartingLoanSize                                        uint16                  // GameState startingLoanSize
	SeaLevel, LastLandOption                                uint8                   // GameState seaLevel, lastLandOption
	DefaultTreeObjectId, DefaultWallObjectId                uint8                   // GameState defaultTreeObjectId / defaultWallObjectId: the Terraform window's tree and wall (0xFF none), saved; reset on load
	CurrentSnowLine, CurrentSeason                          uint8                   // GameState currentSnowLine, currentSeason
	EntriesEnd                                              int                     // TileManager entriesEnd as the generator's inserts move it (numFreeElements = kMaxElements − EntriesEnd)
	PreferredAI                                             [3]uint8                // GameState preferredAI intelligence / aggressiveness / competitiveness
	MaxCompetingCompanies                                   uint8                   // GameState maxCompetingCompanies (produceCompanies, companyai.go)
	CompetitorStartDelay                                    uint8                   // GameState competitorStartDelay: months until produceCompanies starts competitors
	ProduceAICompanyTimeout                                 uint8                   // GameState produceAICompanyTimeout: ticks to the next produceCompanies (192)
	// Competitors is the goloco AI produceCompanies gives the competitors it
	// starts (companyai.go); its zero value, no AI, starts none.
	Competitors Competitors
	// KeepOpenLocoAI is the game's override of goloco's loaded-games setting
	// (cmd/goloco companyai.go): its OpenLoco AI companies stay OpenLoco's
	// even when the setting takes them over on load. goloco's own, in the
	// save's AI chunk (companyai_save.go).
	KeepOpenLocoAI bool
	DefaultLevelCrossingType                                uint8                   // GameState currentDefaultLevelCrossingType
	ForbiddenVehiclesPlayers, ForbiddenVehiclesCompetitors  uint16
	Objective                                               scenario.Objective // the scenario objective
	ObjectiveUntilYear                                      uint16             // scenarioObjectiveProgress.timeLimitUntilYear
	ObjectiveMonthsInChallenge                              uint16             // scenarioObjectiveProgress.monthsInChallenge
	ObjectiveCompletedInMonths                              uint16             // scenarioObjectiveProgress.completedChallengeInMonths
	// CurrencyMultiplicationFactor prices cost indices (Economy).
	CurrencyMultiplicationFactor [32]uint32

	// LastPlacedWallBaseZ is getLegacyReturnState().lastPlacedWall's baseZ: the
	// wall the last createWall placed (0: none).
	LastPlacedWallBaseZ  uint8
	CompanyColours       []uint8                        // owner → main colour (CompanyManager::updateColours); nil if none
	CompanyColourSchemes []scenario.CompanyColourScheme // company slot → main / vehicle colours, custom set
	UserStrings          []string                       // GameState userStrings (StringIds 0x8000+); town names
	StationNames         []scenario.StationName         // station id → name StringId + town
}

// TileAt returns the tile at (x, y), or nil outside the map.
func (m *Map) TileAt(x, y int) *Tile {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return nil
	}
	return &m.Tiles[y][x]
}

// AddTrack appends a track element to tile (x, y).
// Returns false if the tile is out of bounds or an identical element already exists.
func (m *Map) AddTrack(x, y int, te scenario.TrackElement) bool {
	t := m.TileAt(x, y)
	if t == nil {
		return false
	}
	for _, ex := range t.Tracks {
		if ex.TrackObjectID == te.TrackObjectID &&
			ex.TrackID == te.TrackID &&
			ex.Rotation == te.Rotation &&
			ex.BaseZ == te.BaseZ {
			return false
		}
	}
	t.Tracks = append(t.Tracks, te)
	t.insertRef(scenario.KindTrack, len(t.Tracks)-1, te.BaseZ)
	return true
}

// AddRoad appends a road element to tile (x, y).
// Returns false if the tile is out of bounds or an identical element already exists.
func (m *Map) AddRoad(x, y int, re scenario.RoadElement) bool {
	t := m.TileAt(x, y)
	if t == nil {
		return false
	}
	for _, ex := range t.Roads {
		if ex.RoadObjectID == re.RoadObjectID &&
			ex.RoadID == re.RoadID &&
			ex.Rotation == re.Rotation &&
			ex.BaseZ == re.BaseZ {
			return false
		}
	}
	t.Roads = append(t.Roads, re)
	t.insertRef(scenario.KindRoad, len(t.Roads)-1, re.BaseZ)
	return true
}

// LoadScenario fills the map from a loaded scenario or save: size, every
// tile's surface and elements, towns and the saved vehicle entities.
func (m *Map) LoadScenario(sc *scenario.Scenario) {
	m.Raw = sc.Raw
	m.ScenarioFileName, m.ScenarioName, m.ScenarioDetails = sc.ScenarioFileName, sc.ScenarioName, sc.ScenarioDetails
	m.ObjectiveCompletedInMonths = sc.ObjectiveCompletedInMonths
	m.loadEffects(sc.MiscEntities)
	m.Messages, m.ActiveMessageIndex = nil, sc.ActiveMessageIndex
	for _, r := range sc.Messages { // the save's messages (their stored, already formatted text)
		m.Messages = append(m.Messages, Message{Type: MessageType(r.Type), Text: string(r.Text), CompanyID: r.CompanyID, TimeActive: r.TimeActive, Subjects: r.Subjects, Date: r.Date})
	}
	if sc.Messages == nil {
		m.ActiveMessageIndex = messageIDNull
	}
	m.Width, m.Height = sc.MapWidth, sc.MapHeight
	m.Tiles = make([][]Tile, m.Height)
	for y := 0; y < m.Height; y++ {
		m.Tiles[y] = make([]Tile, m.Width)
		for x := 0; x < m.Width; x++ {
			st := sc.GetTile(x, y)
			if st == nil {
				continue
			}
			m.Tiles[y][x] = Tile{
				TerrainIndex: st.TerrainIndex,
				BaseZ:        st.Height,
				ClearZ:       st.ClearZ,
				Slope:        st.Slope,
				WaterLevel:   st.Water,
				UpdateTimer:  st.UpdateTimer,
				GrowthStage:  st.GrowthStage,
				Variation:    st.Variation,
				IsIndustrial: st.IsIndustrial,
				Type6Flag:    st.Type6Flag,
				Trees:        st.Trees,
				Buildings:    st.Buildings,
				Walls:        st.Walls,
				Tracks:       st.Tracks,
				Roads:        st.Roads,
				Stations:     st.Stations,
				Signals:      st.Signals,
				Industries:   st.Industries,
				Order:        st.Order,
				// SurfaceElement flag_6: a wave runs on the tile (wave.go).
				WaveFlag: surfaceFlags(st.Order)&surfaceFlagWave != 0,
			}
		}
	}
	m.resetSurfaceClearance()
	m.EntriesEnd = 0 // loadTileElements: entriesEnd the file's element count
	for y := range m.Tiles {
		for x := range m.Tiles[y] {
			m.EntriesEnd += len(m.Tiles[y][x].Order)
		}
	}
	m.Towns = sc.Towns
	m.Entities = sc.Entities
	m.EntityLists = resetEntityLists()
	if el := sc.EntityLists; el != nil {
		m.EntityLists = &EntityLists{Heads: el.Heads, Counts: el.Counts, Links: el.Links}
	}
	m.VehicleListData = sc.VehicleList
	m.Orders = sc.Orders
	m.OrderTableLength = sc.OrderTableLength
	m.Routings = sc.Routings
	m.RoadAnyTypeCompatible, m.RoadUsableByAll = sc.RoadAnyTypeCompatible, sc.RoadUsableByAll
	m.Rng1 = *core.NewPrngSeed(sc.Rng[0], sc.Rng[1])
	m.Rng2 = *core.NewPrngSeed(sc.UnkRng[0], sc.UnkRng[1])
	m.ScenarioTicks = sc.ScenarioTicks
	m.tileUpdateX, m.tileUpdateY = int(sc.TileUpdateStart[0]>>5)&0xF, int(sc.TileUpdateStart[1]>>5)&0xF
	m.Companies = sc.Companies
	m.Industries = sc.Industries
	m.freedIndustries = nil // an empty slot's bytes are the file's (Raw) until one is freed in play
	m.CurrentDay = sc.CurrentDay
	m.CompanyNames = sc.CompanyNames
	m.CompanyFaces = sc.CompanyFaces
	m.ControllingCompany = sc.ControllingCompany
	m.TrafficHandedness = sc.TrafficHandedness
	m.LastRailroadOption, m.LastRoadOption, m.LastTrackTypeOption = sc.LastRailroadOption, sc.LastRoadOption, sc.LastTrackTypeOption
	m.LastBuildVehiclesOption, m.LastVehicleType = sc.LastBuildVehiclesOption, sc.LastVehicleType
	m.LastAirport, m.LastShipPort = sc.LastAirport, sc.LastShipPort
	m.Construction = sc.Construction
	m.LastMapWindow = sc.LastMapWindow
	m.PickupDirection = sc.PickupDirection
	m.UnlockedVehicles = sc.UnlockedVehicles
	m.Animations = append([]scenario.Animation(nil), sc.Animations...)
	m.AnimationSlots = nil
	m.CurrentYear = sc.CurrentYear
	m.CurrentMonth = sc.CurrentMonth
	m.CurrentDayOfMonth = sc.CurrentDayOfMonth
	m.GameStateFlags = sc.GameStateFlags
	m.IndustryManagerFlags = sc.IndustryManagerFlags
	m.CompanyRecords = sc.CompanyRecords
	m.NumberOfIndustries = sc.NumberOfIndustries
	m.DayCounter = sc.DayCounter
	m.PlayerCompanies, m.LoanInterestRate, m.MaxLoanSize = sc.PlayerCompanies, sc.LoanInterestRate, sc.MaxLoanSize
	m.DefaultLevelCrossingType = sc.DefaultLevelCrossingType
	m.StartingLoanSize = sc.StartingLoanSize
	m.SeaLevel, m.LastLandOption = sc.SeaLevel, sc.LastLandOption
	m.DefaultTreeObjectId, m.DefaultWallObjectId = 0xFF, 0xFF // resetDefaultObjectIds (S5.cpp:974): the file's values go
	m.CurrentSnowLine, m.CurrentSeason = sc.CurrentSnowLine, sc.CurrentSeason
	m.PreferredAI = sc.PreferredAI
	m.MaxCompetingCompanies, m.CompetitorStartDelay, m.ProduceAICompanyTimeout = sc.MaxCompetingCompanies, sc.CompetitorStartDelay, sc.ProduceAICompanyTimeout
	m.companyAIs = [companyMaxCount]*companyAI{}
	m.KeepOpenLocoAI = false // the chunk's game switches, if it has them
	if err := m.DecodeAIChunk(sc.GolocoAI); err != nil {
		log.Printf("[AI] the save's company AIs: %v", err)
	}
	m.ForbiddenVehiclesPlayers, m.ForbiddenVehiclesCompetitors = sc.ForbiddenVehiclesPlayers, sc.ForbiddenVehiclesCompetitors
	m.Objective = sc.Objective
	m.ObjectiveUntilYear = sc.ObjectiveTimeLimitUntilYear
	m.ObjectiveMonthsInChallenge = sc.ObjectiveMonthsInChallenge
	m.CurrencyMultiplicationFactor = sc.CurrencyMultiplicationFactor
	m.CompanyColours = sc.CompanyColours
	m.CompanyColourSchemes = sc.CompanyColourSchemes
	m.UserStrings = sc.UserStrings
	m.StationNames = sc.StationNames
	if len(m.StationNames) == 0 { // a scenario has no station table: StationManager::reset — every slot empty
		m.StationNames = make([]scenario.StationName, MaxStations)
		for i := range m.StationNames {
			m.StationNames[i].Name = stationNameNull
		}
	}
	// S5::importSaveToGameState / Scenario::start: the view starts unrotated
	// (goloco doesn't take the save's view yet), and
	// EntityManager::updateSpatialIndex gives every entity its sprite bounds
	// for it — a save keeps those of the rotation it was saved in.
	m.CurrentRotation = 0
	m.UpdateSpatialIndex()
}

// MaxStations is Limits::kMaxStations.
const MaxStations = 1024
