package sim

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"github.com/LaPingvino/goloco/pkg/objects"
)

// The game commands on the wire (docs/MULTIPLAYER.md): a Command is a plain
// struct of its arguments, so it travels as its kind (the Go type's name)
// and its fields as JSON, and a peer runs it with RunCommand for the company
// that issued it. Only the closed set below goes on the wire: the commands an
// AI issues (companyai_actions.go) and the player's (playercmds.go), which
// the windows and tools issue through Map.DoCommand. What still calls the
// sim outside a kind is listed under LOOP.md Multiplayer (a).

// commandKinds is every Command type, by its wire name.
var commandKinds = func() map[string]reflect.Type {
	k := map[string]reflect.Type{}
	for _, c := range []Command{BuildTrack{}, BuildRoad{}, RemoveRoad{}, BuildRoadStation{}, BuyVehicle{}, AddCar{},
		PlaceVehicle{}, PlaceVehicleAir{}, PlaceVehicleWater{}, AppendOrder{}, StartVehicle{}, StopVehicle{}, SellVehicle{}, ChangeLoan{},
		RemoveTrack{}, BuildSignals{}, RemoveSignals{}, RemoveTrackMod{}, RemoveRoadMod{},
		BuildTrainStation{}, RemoveTrainStation{}, RemoveRoadStation{}, BuildPort{}, RemovePort{}, BuildAirport{}, RemoveAirport{},
		BuildTree{}, RemoveTree{}, BuildWall{}, RemoveWall{}, RemoveBuilding{}, RemoveHeadquarters{},
		RaiseLand{}, LowerLand{}, AdjustMountain{}, RaiseWater{}, LowerWater{}, ClearLand{}, ChangeLandMaterial{},
		BuildIndustry{}, RemoveIndustry{}, InsertOrder{},
		RenameTown{}, RenameIndustry{}, RenameStation{}, RenameCompany{}, RenameCompanyOwner{}, ChangeCompanyColour{},
		CloneVehicle{}, RearrangeVehicle{}, PassSignal{}, ReverseVehicle{}, SpeedControl{}} {
		t := reflect.TypeOf(c)
		k[t.Name()] = t
	}
	return k
}()

// CommandKinds is every kind's wire name, sorted.
func CommandKinds() []string {
	k := make([]string, 0, len(commandKinds))
	for name := range commandKinds {
		k = append(k, name)
	}
	sort.Strings(k)
	return k
}

// NewCommand is a zero command of a kind (nil: no such kind).
func NewCommand(kind string) Command {
	t, ok := commandKinds[kind]
	if !ok {
		return nil
	}
	return reflect.New(t).Elem().Interface().(Command)
}

// CommandKind is c's wire name.
func CommandKind(c Command) string { return reflect.TypeOf(c).Name() }

// EncodeCommand is c's arguments on the wire.
func EncodeCommand(c Command) ([]byte, error) { return json.Marshal(c) }

// DecodeCommand is the command of a kind with its arguments.
func DecodeCommand(kind string, args []byte) (Command, error) {
	t, ok := commandKinds[kind]
	if !ok {
		return nil, fmt.Errorf("unknown command kind %q", kind)
	}
	p := reflect.New(t)
	if err := json.Unmarshal(args, p.Interface()); err != nil {
		return nil, fmt.Errorf("command %s: %w", kind, err)
	}
	return p.Elem().Interface().(Command), nil
}

// RunCommand is GameCommands::doCommandForReal for a command that came over
// the wire (NetworkClient::runGameCommandsForTick): run for company as at
// the top level, checked, funded and, with CmdApply, applied and paid.
// Without CmdApply it is the query pass alone: the authority's test run
// before it sends a command on.
func (m *Map) RunCommand(company uint8, cmd Command, flags uint8, om *objects.ObjectManager) AIResult {
	c := &Cmd{Company: company, Objects: om, Players: func(id uint8) bool { return m.IsPlayerCompany(int(id)) }}
	return m.doCommandForReal(c, cmd, flags)
}

// ReleaseCompanyAI takes company id's goloco AI away and leaves the company:
// from now on it moves only by the commands it is sent (a player taking the
// company over; the lockstep experiment's replaying peers).
func (m *Map) ReleaseCompanyAI(id int) {
	if id >= 0 && id < companyMaxCount {
		m.companyAIs[id] = nil
	}
}
