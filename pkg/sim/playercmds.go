package sim

import "fmt"

// The player's game commands as Command kinds (docs/MULTIPLAYER.md; LOOP.md
// Multiplayer (a)): what the windows and tools of cmd/goloco and the
// construction window issue, each its upstream command function with its
// arguments and its setExpenditureType. They go through Map.DoCommand with
// the window's Cmd, a peer's through RunCommand; the AI's set
// (companyai_actions.go) is used by the windows too where it fits.

// RemoveTrack is removeTrack (RemoveTrack.cpp).
type RemoveTrack struct{ TrackRemoval }

func (b RemoveTrack) String() string   { return fmt.Sprintf("remove track %+v", b.TrackRemoval) }
func (RemoveTrack) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveTrack) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveTrack(c, f, b.TrackRemoval, cmdG1(c))
}

// BuildSignals is createSignal along a block (CreateSignalsAuto: step 0 one
// signal).
type BuildSignals struct{ SignalsPlacementAuto }

func (b BuildSignals) String() string {
	return fmt.Sprintf("build signals %+v", b.SignalsPlacementAuto)
}
func (BuildSignals) expenditure() uint8 { return ExpenditureConstruction }
func (b BuildSignals) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.CreateSignalsAuto(c, f, b.SignalsPlacementAuto)
}

// RemoveSignals is removeSignal along a block (RemoveSignalsAuto).
type RemoveSignals struct{ SignalsRemovalAuto }

func (b RemoveSignals) String() string {
	return fmt.Sprintf("remove signals %+v", b.SignalsRemovalAuto)
}
func (RemoveSignals) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveSignals) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveSignalsAuto(c, f, b.SignalsRemovalAuto)
}

// RemoveTrackMod is removeTrackMod (RemoveTrackMod.cpp).
type RemoveTrackMod struct{ TrackModsPlacement }

func (b RemoveTrackMod) String() string {
	return fmt.Sprintf("remove track mod %+v", b.TrackModsPlacement)
}
func (RemoveTrackMod) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveTrackMod) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveTrackMod(c, f, b.TrackModsPlacement)
}

// RemoveRoadMod is removeRoadMod (RemoveRoadMod.cpp).
type RemoveRoadMod struct{ RoadModsPlacement }

func (b RemoveRoadMod) String() string {
	return fmt.Sprintf("remove road mod %+v", b.RoadModsPlacement)
}
func (RemoveRoadMod) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveRoadMod) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveRoadMod(c, f, b.RoadModsPlacement)
}

// BuildTrainStation is createTrainStation (CreateTrainStation.cpp).
type BuildTrainStation struct{ TrainStationPlacement }

func (b BuildTrainStation) String() string {
	return fmt.Sprintf("build train station %+v", b.TrainStationPlacement)
}
func (BuildTrainStation) expenditure() uint8 { return ExpenditureConstruction }
func (b BuildTrainStation) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.CreateTrainStation(c, f, b.TrainStationPlacement, cmdG1(c))
}

// RemoveTrainStation is removeTrainStation (RemoveTrainStation.cpp).
type RemoveTrainStation struct{ TrainStationRemoval }

func (b RemoveTrainStation) String() string {
	return fmt.Sprintf("remove train station %+v", b.TrainStationRemoval)
}
func (RemoveTrainStation) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveTrainStation) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveTrainStation(c, f, b.TrainStationRemoval, cmdG1(c))
}

// RemoveRoadStation is removeRoadStation (RemoveRoadStation.cpp).
type RemoveRoadStation struct{ RoadStationRemoval }

func (b RemoveRoadStation) String() string {
	return fmt.Sprintf("remove road station %+v", b.RoadStationRemoval)
}
func (RemoveRoadStation) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveRoadStation) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveRoadStation(c, f, b.RoadStationRemoval, cmdG1(c))
}

// BuildPort is createPort (CreatePort.cpp).
type BuildPort struct{ PortPlacement }

func (b BuildPort) String() string   { return fmt.Sprintf("build port %+v", b.PortPlacement) }
func (BuildPort) expenditure() uint8 { return ExpenditureConstruction }
func (b BuildPort) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.CreatePort(c, f, b.PortPlacement, cmdG1(c))
}

// RemovePort is removePort (RemovePort.cpp).
type RemovePort struct{ PortRemoval }

func (b RemovePort) String() string   { return fmt.Sprintf("remove port %+v", b.PortRemoval) }
func (RemovePort) expenditure() uint8 { return ExpenditureConstruction }
func (b RemovePort) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemovePort(c, f, b.PortRemoval, cmdG1(c))
}

// BuildAirport is createAirport (CreateAirport.cpp).
type BuildAirport struct{ AirportPlacement }

func (b BuildAirport) String() string   { return fmt.Sprintf("build airport %+v", b.AirportPlacement) }
func (BuildAirport) expenditure() uint8 { return ExpenditureConstruction }
func (b BuildAirport) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.CreateAirport(c, f, b.AirportPlacement, cmdG1(c))
}

// RemoveAirport is removeAirport (RemoveAirport.cpp).
type RemoveAirport struct{ AirportRemoval }

func (b RemoveAirport) String() string   { return fmt.Sprintf("remove airport %+v", b.AirportRemoval) }
func (RemoveAirport) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveAirport) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveAirport(c, f, b.AirportRemoval, cmdG1(c))
}

// BuildTree is createTree (CreateTree.cpp); applied, the result's BaseZ is
// the tree's.
type BuildTree struct{ TreePlacement }

func (b BuildTree) String() string   { return fmt.Sprintf("build tree %+v", b.TreePlacement) }
func (BuildTree) expenditure() uint8 { return ExpenditureConstruction }
func (b BuildTree) run(m *Map, c *Cmd, f uint8, r *AIResult) (int32, bool) {
	cost, z, ok := m.CreateTreeCmd(c, f, b.TreePlacement)
	r.BaseZ = z
	return cost, ok
}

// RemoveTree is removeTree (RemoveTree.cpp).
type RemoveTree struct{ TreeRemoval }

func (b RemoveTree) String() string   { return fmt.Sprintf("remove tree %+v", b.TreeRemoval) }
func (RemoveTree) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveTree) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveTree(c, f, b.TreeRemoval)
}

// BuildWall is createWall (CreateWall.cpp); applied, the result's BaseZ is
// the wall's (Map.LastPlacedWallBaseZ).
type BuildWall struct{ WallPlacement }

func (b BuildWall) String() string   { return fmt.Sprintf("build wall %+v", b.WallPlacement) }
func (BuildWall) expenditure() uint8 { return ExpenditureConstruction }
func (b BuildWall) run(m *Map, c *Cmd, f uint8, r *AIResult) (int32, bool) {
	cost, ok := m.CreateWall(c, f, b.WallPlacement)
	r.BaseZ = m.LastPlacedWallBaseZ
	return cost, ok
}

// RemoveWall is removeWall (RemoveWall.cpp).
type RemoveWall struct {
	X, Y, Z  int32
	Rotation uint8
}

func (b RemoveWall) String() string {
	return fmt.Sprintf("remove wall rot %d at %d,%d,%d", b.Rotation, b.X/32, b.Y/32, b.Z)
}
func (RemoveWall) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveWall) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveWall(c, f, b.X, b.Y, b.Z, b.Rotation)
}

// RemoveBuilding is removeBuilding (RemoveBuilding.cpp), at the building's
// first tile.
type RemoveBuilding struct{ X, Y, Z int32 }

func (b RemoveBuilding) String() string {
	return fmt.Sprintf("remove building at %d,%d,%d", b.X/32, b.Y/32, b.Z)
}
func (RemoveBuilding) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveBuilding) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveBuilding(c, b.X, b.Y, b.Z, f)
}

// RemoveHeadquarters is removeCompanyHeadquarters
// (RemoveCompanyHeadquarters.cpp), at the building's first tile.
type RemoveHeadquarters struct{ X, Y, Z int32 }

func (b RemoveHeadquarters) String() string {
	return fmt.Sprintf("remove headquarters at %d,%d,%d", b.X/32, b.Y/32, b.Z)
}
func (RemoveHeadquarters) expenditure() uint8 { return ExpenditureConstruction }
func (b RemoveHeadquarters) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveCompanyHeadquarters(c, f, b.X, b.Y, b.Z)
}

// RaiseLand and LowerLand are raiseLand / lowerLand (RaiseLand.cpp,
// LowerLand.cpp) on a selection with its corner.
type RaiseLand struct{ LandArgs }

func (b RaiseLand) String() string   { return fmt.Sprintf("raise land %+v", b.LandArgs) }
func (RaiseLand) expenditure() uint8 { return ExpenditureConstruction }
func (b RaiseLand) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RaiseLand(c, f, b.LandArgs)
}

type LowerLand struct{ LandArgs }

func (b LowerLand) String() string   { return fmt.Sprintf("lower land %+v", b.LandArgs) }
func (LowerLand) expenditure() uint8 { return ExpenditureConstruction }
func (b LowerLand) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.LowerLand(c, f, b.LandArgs)
}

// AdjustMountain is lowerRaiseLandMountain (LowerRaiseLandMountain.cpp).
type AdjustMountain struct{ MountainArgs }

func (b AdjustMountain) String() string   { return fmt.Sprintf("adjust mountain %+v", b.MountainArgs) }
func (AdjustMountain) expenditure() uint8 { return ExpenditureConstruction }
func (b AdjustMountain) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.LowerRaiseLandMountain(c, f, b.MountainArgs)
}

// TileArea is a terraform command's tile rectangle (pos A to pos B).
type TileArea struct{ AX, AY, BX, BY int }

// RaiseWater and LowerWater are raiseWater / lowerWater (RaiseWater.cpp,
// LowerWater.cpp).
type RaiseWater struct{ TileArea }

func (b RaiseWater) String() string   { return fmt.Sprintf("raise water %+v", b.TileArea) }
func (RaiseWater) expenditure() uint8 { return ExpenditureConstruction }
func (b RaiseWater) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RaiseWater(c, f, b.AX, b.AY, b.BX, b.BY)
}

type LowerWater struct{ TileArea }

func (b LowerWater) String() string   { return fmt.Sprintf("lower water %+v", b.TileArea) }
func (LowerWater) expenditure() uint8 { return ExpenditureConstruction }
func (b LowerWater) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.LowerWater(c, f, b.AX, b.AY, b.BX, b.BY)
}

// ClearLand is clearLand (ClearLand.cpp) round centre CX, CY.
type ClearLand struct {
	CX, CY int32
	TileArea
}

func (b ClearLand) String() string   { return fmt.Sprintf("clear land %+v", b.TileArea) }
func (ClearLand) expenditure() uint8 { return ExpenditureConstruction }
func (b ClearLand) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.ClearLand(c, f, b.CX, b.CY, b.AX, b.AY, b.BX, b.BY)
}

// ChangeLandMaterial is changeLandMaterial (ChangeLandMaterial.cpp).
type ChangeLandMaterial struct {
	TileArea
	LandType uint8
}

func (b ChangeLandMaterial) String() string {
	return fmt.Sprintf("change land %+v to %d", b.TileArea, b.LandType)
}
func (ChangeLandMaterial) expenditure() uint8 { return ExpenditureConstruction }
func (b ChangeLandMaterial) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.ChangeLandMaterial(c, f, b.AX, b.AY, b.BX, b.BY, b.LandType)
}

// BuildIndustry is createIndustry (CreateIndustry.cpp); applied, the
// result names the industry. The command's position is the site at the land
// height of its first tile's centre (setPosition, CreateIndustry.cpp
// 419-422): where the cost shows.
type BuildIndustry struct{ IndustryPlacement }

func (b BuildIndustry) String() string   { return fmt.Sprintf("build industry %+v", b.IndustryPlacement) }
func (BuildIndustry) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b BuildIndustry) run(m *Map, c *Cmd, f uint8, r *AIResult) (int32, bool) {
	land, _ := m.GetHeight(b.X+16, b.Y+16)
	c.Pos = &[3]int32{b.X, b.Y, int32(land)}
	cost, id, ok := m.CreateIndustry(c, f, b.IndustryPlacement)
	r.Industry = id
	return cost, ok
}

// RemoveIndustry is removeIndustry (RemoveIndustry.cpp).
type RemoveIndustry struct{ Industry uint8 }

func (b RemoveIndustry) String() string   { return fmt.Sprintf("remove industry %d", b.Industry) }
func (RemoveIndustry) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b RemoveIndustry) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RemoveIndustry(c, f, b.Industry)
}

// InsertOrder is vehicleOrderInsert after the order at Offset. Upstream's
// command sets no expenditure type (it costs nothing); the Route tab passed
// 0 and so does this.
type InsertOrder struct {
	Head, Offset uint16
	Raw          []byte
}

func (b InsertOrder) String() string {
	return fmt.Sprintf("insert order %x into vehicle %d at %d", b.Raw, b.Head, b.Offset)
}
func (InsertOrder) expenditure() uint8 { return 0 }
func (b InsertOrder) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.VehicleOrderInsert(c, f, b.Head, b.Offset, b.Raw)
}

// RenameTown, RenameIndustry, RenameStation, RenameCompany and
// RenameCompanyOwner are the rename commands (RenameTown.cpp,
// RenameIndustry.cpp, RenameStation.cpp, RenameCompanyName.cpp,
// RenameCompanyOwner.cpp): the whole new name in one command (goloco's
// commands take it whole, not in upstream's three 12-byte parts).
type RenameTown struct {
	Town int
	Name string
}

func (b RenameTown) String() string   { return fmt.Sprintf("rename town %d to %q", b.Town, b.Name) }
func (RenameTown) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b RenameTown) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RenameTown(c, f, b.Town, b.Name, cmdG1(c))
}

type RenameIndustry struct {
	Industry int
	Name     string
}

func (b RenameIndustry) String() string {
	return fmt.Sprintf("rename industry %d to %q", b.Industry, b.Name)
}
func (RenameIndustry) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b RenameIndustry) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RenameIndustry(c, f, b.Industry, b.Name, c.Objects)
}

type RenameStation struct {
	Station int
	Name    string
}

func (b RenameStation) String() string {
	return fmt.Sprintf("rename station %d to %q", b.Station, b.Name)
}
func (RenameStation) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b RenameStation) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RenameStation(c, f, b.Station, b.Name, c.Objects, cmdG1(c))
}

type RenameCompany struct {
	Company int
	Name    string
}

func (b RenameCompany) String() string {
	return fmt.Sprintf("rename company %d to %q", b.Company, b.Name)
}
func (RenameCompany) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b RenameCompany) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RenameCompany(c, f, b.Company, b.Name)
}

type RenameCompanyOwner struct {
	Company int
	Name    string
}

func (b RenameCompanyOwner) String() string {
	return fmt.Sprintf("rename company %d's owner to %q", b.Company, b.Name)
}
func (RenameCompanyOwner) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b RenameCompanyOwner) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.RenameCompanyOwner(c, f, b.Company, b.Name, c.Objects)
}

// ChangeCompanyColour is changeCompanyColourScheme (ChangeCompanyColour.cpp).
type ChangeCompanyColour struct{ ColourSchemeChange }

func (b ChangeCompanyColour) String() string {
	return fmt.Sprintf("change company colour %+v", b.ColourSchemeChange)
}
func (ChangeCompanyColour) expenditure() uint8 { return ExpenditureMiscellaneous }
func (b ChangeCompanyColour) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.ChangeCompanyColourScheme(c, f, b.ColourSchemeChange, c.Objects)
}

// CloneVehicle is cloneVehicle (CloneVehicle.cpp); applied, the result
// names the new head.
type CloneVehicle struct{ Head uint16 }

func (b CloneVehicle) String() string   { return fmt.Sprintf("clone vehicle %d", b.Head) }
func (CloneVehicle) expenditure() uint8 { return ExpenditureVehiclePurchases }
func (b CloneVehicle) run(m *Map, c *Cmd, f uint8, r *AIResult) (int32, bool) {
	return m.CloneVehicle(c, f, b.Head, &r.Vehicle)
}

// RearrangeVehicle is vehicleRearrange (VehicleRearrange.cpp): car Source
// moved before Dest.
type RearrangeVehicle struct{ Source, Dest uint16 }

func (b RearrangeVehicle) String() string {
	return fmt.Sprintf("move car %d before %d", b.Source, b.Dest)
}
func (RearrangeVehicle) expenditure() uint8 { return ExpenditureTrainRunningCosts }
func (b RearrangeVehicle) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.VehicleRearrange(c, f, b.Source, b.Dest)
}

// PassSignal is vehiclePassSignal (VehiclePassSignal.cpp).
type PassSignal struct{ Head uint16 }

func (b PassSignal) String() string   { return fmt.Sprintf("vehicle %d pass signal", b.Head) }
func (PassSignal) expenditure() uint8 { return ExpenditureTrainRunningCosts }
func (b PassSignal) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.VehiclePassSignal(c, f, b.Head)
}

// ReverseVehicle is vehicleReverse (VehicleReverse.cpp).
type ReverseVehicle struct{ Head uint16 }

func (b ReverseVehicle) String() string   { return fmt.Sprintf("reverse vehicle %d", b.Head) }
func (ReverseVehicle) expenditure() uint8 { return ExpenditureTrainRunningCosts }
func (b ReverseVehicle) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.VehicleReverse(c, f, b.Head)
}

// SpeedControl is vehicleSpeedControl (VehicleSpeedControl.cpp).
type SpeedControl struct {
	Head  uint16
	Speed int8
}

func (b SpeedControl) String() string   { return fmt.Sprintf("vehicle %d speed %d", b.Head, b.Speed) }
func (SpeedControl) expenditure() uint8 { return ExpenditureTrainRunningCosts }
func (b SpeedControl) run(m *Map, c *Cmd, f uint8, _ *AIResult) (int32, bool) {
	return m.VehicleSpeedControl(c, f, b.Head, b.Speed)
}
