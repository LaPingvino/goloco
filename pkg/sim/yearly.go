package sim

import "github.com/LaPingvino/goloco/pkg/objects"

// The year's end — CompanyManager::updateYearly (Company.cpp updateYearly),
// ObjectManager::updateDefaultLevelCrossingType and updateYearly2.
//
// PARTIAL: TileManager::updateYearly; in updateYearly2 the construction
// window's road / rail options.

const expenditureHistoryCapacity = 16

// companiesUpdateYearly: each company's expenditure table moves on a year
// (the oldest year drops off).
func (m *Map) companiesUpdateYearly() {
	for id := range m.Companies {
		if m.CompanyEmpty(id) {
			continue
		}
		c := &m.Companies[id]
		for t := range c.Expenditures[0] {
			var last int32
			for i := range expenditureHistoryCapacity {
				last, c.Expenditures[i][t] = c.Expenditures[i][t], last
			}
		}
		c.NumExpenditureYears = min(c.NumExpenditureYears+1, expenditureHistoryCapacity)
	}
}

// UpdateDefaultLevelCrossingType is updateDefaultLevelCrossingType: the
// newest level crossing designed by now (else the newest of all) for crossings
// built from now on.
func (m *Map) UpdateDefaultLevelCrossingType(om *objects.ObjectManager) {
	best, bestYear := 0, int32(-1<<31)
	pick := func(onlyDesigned bool) {
		for i, o := range om.LevelCrossingObjects {
			if o == nil || (onlyDesigned && int32(m.CurrentYear) < int32(o.DesignedYear)) || bestYear > int32(o.DesignedYear) {
				continue
			}
			bestYear, best = int32(o.DesignedYear), i
		}
	}
	pick(true)
	if bestYear == -1<<31 {
		pick(false)
	}
	m.DefaultLevelCrossingType = uint8(best)
}

// updateYearly2 (0x004C3A9E): vehicles designed this year are unlocked for
// every company allowed their type and not having them yet — its available
// types recalculated and, for the controlling company and an announced
// (not quietInvention) vehicle, newVehicle posted; vehicles going obsolete
// this year are locked for all.
func (m *Map) updateYearly2(om *objects.ObjectManager) {
	for vid, v := range om.Vehicles {
		if v == nil {
			continue
		}
		if m.CurrentYear == v.Designed {
			for id := range m.Companies {
				if m.CompanyEmpty(id) || id >= len(m.UnlockedVehicles) {
					continue
				}
				forbidden := m.ForbiddenVehiclesCompetitors
				if m.IsPlayerCompany(id) {
					forbidden = m.ForbiddenVehiclesPlayers
				}
				if forbidden&(1<<v.Type) != 0 || m.UnlockedVehicles[id][vid/32]&(1<<(vid%32)) != 0 {
					continue
				}
				m.UnlockedVehicles[id][vid/32] |= 1 << (vid % 32)
				m.Companies[id].AvailableVehicles = m.availableVehicleTypes(id, om)
				if uint8(id) != m.PlayerCompanies[0] || v.Flags&vehicleFlagQuietInvention != 0 { // upstream getControllingId: the first seat's (one message, no company: view.go)
					continue
				}
				m.PostMessage(om, MsgNewVehicle, 0xFF, uint16(vid), 0xFFFF, 0xFFFF)
			}
		}
		if m.CurrentYear == v.Obsolete {
			for id := range m.UnlockedVehicles {
				if !m.CompanyEmpty(id) {
					m.UnlockedVehicles[id][vid/32] &^= 1 << (vid % 32)
				}
			}
		}
	}
}

// DetermineUnlockedVehicles is VehicleManager's determineUnlockedVehicles:
// every vehicle object designed by now and not yet obsolete, unless the
// company's kind (player / competitor) is forbidden its type.
func (m *Map) DetermineUnlockedVehicles(id int, om *objects.ObjectManager) (bits [7]uint32) {
	forbidden := m.ForbiddenVehiclesCompetitors
	if m.IsPlayerCompany(id) {
		forbidden = m.ForbiddenVehiclesPlayers
	}
	for i, v := range om.Vehicles {
		if v == nil || m.CurrentYear < v.Designed || m.CurrentYear >= v.Obsolete || forbidden&(1<<v.Type) != 0 {
			continue
		}
		bits[i/32] |= 1 << (i % 32)
	}
	return bits
}

// DetermineAvailableVehicles is VehicleManager::determineAvailableVehicles:
// the company's unlocked vehicles, then the vehicle types among them
// (determineAvailableVehicleTypes: a bit per VehicleObject::type) — what the
// Build Vehicles menu offers.
func (m *Map) DetermineAvailableVehicles(id int, om *objects.ObjectManager) {
	if id < 0 || id >= len(m.UnlockedVehicles) {
		return
	}
	bits := m.DetermineUnlockedVehicles(id, om)
	m.UnlockedVehicles[id] = bits
	if id >= len(m.Companies) {
		return
	}
	m.Companies[id].AvailableVehicles = m.availableVehicleTypes(id, om)
}

const vehicleFlagQuietInvention = 1 << 15 // VehicleObjectFlags::quietInvention: no newspaper announcement

// availableVehicleTypes is determineAvailableVehicleTypes: a bit per
// VehicleObject::type among the company's unlocked vehicles.
func (m *Map) availableVehicleTypes(id int, om *objects.ObjectManager) uint16 {
	var types uint16
	for i, v := range om.Vehicles {
		if v != nil && i < 224 && m.UnlockedVehicles[id][i/32]&(1<<(i%32)) != 0 {
			types |= 1 << uint(v.Type)
		}
	}
	return types
}
