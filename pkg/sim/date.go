package sim

import (
	"github.com/LaPingvino/goloco/pkg/objects"
	"github.com/LaPingvino/goloco/pkg/scenario"
)

// The game date and the daily updates — OpenLoco.cpp dateTick, Date.cpp
// (updateDayCounter, calcDate), VehicleHead::updateDaily (via
// VehicleManager::updateDaily), Company::updateDailyPlayer's challenge part.
//
// PARTIAL: of dateTick only the day itself, VehicleManager::updateDaily and
// the player companies' challenge progress run; StationManager /
// IndustryManager daily updates (the MessageManager one is in), the snow line, the monthly,
// quarterly and yearly updates (of the monthly ones monthsInChallenge,
// CompanyManager::updateMonthly1, VehicleManager::updateMonthly and
// Economy::updateMonthly run), and the rest of
// VehicleHead::updateDaily: the stopped-road-vehicle restart (a game
// command) and selling crashed AI vehicles are not ported.

// Date is Date (year, month 0–11, day of month 0-based, day of year).
type Date struct {
	Year       int
	Month, Day int
	DayOfYear  int
}

var monthLengths = [12]int{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31} // getMonthDay's 366-day table

// CalcDate is calcDate: the date of a day number (Julian, from 1800).
func CalcDate(totalDays uint32) Date {
	const daysInYear, olympiad, feb29 = 365, 365*4 + 1, 31 + 28
	years := int((totalDays/olympiad)&0xFFFF) * 4
	day := int(totalDays % olympiad)
	if day > daysInYear {
		day -= daysInYear + 1
		for {
			years++
			day -= daysInYear
			if day < 0 {
				break
			}
		}
		day += daysInYear
		if day >= feb29 {
			day++
		}
	}
	d := Date{Year: 1800 + years, DayOfYear: day}
	for d.Month = 0; d.Month < 11 && day >= monthLengths[d.Month]; d.Month++ {
		day -= monthLengths[d.Month]
	}
	d.Day = day
	return d
}

// updateDayCounter: true when a new day starts (dayCounter wraps).
func (m *Map) updateDayCounter() bool {
	const increment = 682 // ~96 updates a day
	newDay := uint32(m.DayCounter)+increment > 0xFFFF
	if newDay {
		m.CurrentDay++
	}
	m.DayCounter += increment
	return newDay
}

// dateTick is dateTick's ported part (see PARTIAL).
func (m *Map) dateTick(om *objects.ObjectManager) {
	if !m.updateDayCounter() {
		return
	}
	m.stationsUpdateDaily(om) // StationManager::updateDaily (stationmanager.go)
	m.vehiclesUpdateDaily(om)
	m.industriesUpdateDaily(om) // IndustryManager::updateDaily (industryprod.go)
	m.UpdateMessagesDaily()     // MessageManager::updateDaily (messages.go)
	yesterday, today := CalcDate(m.CurrentDay-1), CalcDate(m.CurrentDay)
	m.CurrentYear, m.CurrentMonth, m.CurrentDayOfMonth = uint16(today.Year), uint8(today.Month), uint8(today.Day)
	m.updateSnowLine(today.DayOfYear, om) // Scenario::updateSnowLine
	if today.Month != yesterday.Month {   // end of every month
		m.ObjectiveMonthsInChallenge++
		m.townsUpdateMonthly() // TownManager::updateMonthly (townmonthly.go)
		m.industriesUpdateMonthly(om) // IndustryManager::updateMonthly (industryprod.go)
		m.companiesUpdateMonthly1(om)
		m.companiesUpdateMonthlyHeadquarters(om) // headquarters.go
		m.vehiclesUpdateMonthly(om)
		if today.Year <= 2029 {
			m.EconomyUpdateMonthly()
		}
		if today.Month%3 == 0 { // January, April, July, October
			m.companiesUpdateQuarterly(om) // companydaily.go
		}
		if today.Year != yesterday.Year { // end of every year
			m.companiesUpdateYearly()
			m.UpdateDefaultLevelCrossingType(om)
			m.updateYearly2(om)
			m.tilesUpdateYearly() // TileManager::updateYearly
		}
		if m.AutosaveCheck != nil { // GameScene's autosaveCheck: the game's (cmd/goloco autosave.go)
			m.AutosaveCheck()
		}
	}
	m.companiesUpdateDaily(om)
}

// companiesUpdateDaily is CompanyManager::updateDaily: Company::updateDaily
// for every company in play (companydaily.go).
func (m *Map) companiesUpdateDaily(om *objects.ObjectManager) {
	for id := range m.Companies {
		if !m.CompanyEmpty(id) {
			m.companyUpdateDaily(id, om)
		}
	}
}

// companyUpdateDailyPlayer is Company::updateDailyPlayer: the challenge
// progress, then its evaluation while the challenge isn't over (not on the
// title screen).
func (m *Map) companyUpdateDailyPlayer(id int, om *objects.ObjectManager) {
	if m.TitleMode {
		return
	}
	m.Companies[id].ChallengeProgress = m.NewChallengeProgress(id, om)
	if m.CompanyFaces[id].ChallengeFlags&(companyFlagChallengeBeaten|companyFlagChallengeCompleted|companyFlagChallengeFailed) == 0 {
		m.evaluateChallengeProgress(id, om)
	}
}

// evaluateChallengeProgress (Company.cpp): progress 100 completes the
// challenge — for the controlling company the secondary player is marked
// beaten and congratulationsCompleted posted, for another the controlling
// company is marked beaten and haveBeenBeaten posted; either way the months
// taken are kept —, 255 fails it (failedObjectives for the controlling
// company); the owner happy, surprised or dejected at it. PARTIAL: the
// company window's challenge tab, saveNewScore.
func (m *Map) evaluateChallengeProgress(id int, om *objects.ObjectManager) {
	switch m.Companies[id].ChallengeProgress {
	case 100:
		m.CompanyFaces[id].ChallengeFlags |= companyFlagChallengeCompleted
		// Upstream asks getControllingId; here the seats (view.go): a seat
		// that completes beats the other seat, anyone else beats the seats.
		// Single player (one seat, the controlling company) is the same.
		// Which seat's screen reads "Congratulations" or "beaten" is the
		// news window's to say (LOOP.md MULTIPLAYER (b)).
		if m.IsPlayerCompany(id) {
			for _, s := range m.PlayerCompanies {
				if s := int(s); s != id && s != companyIDNull && s < len(m.CompanyFaces) {
					m.CompanyFaces[s].ChallengeFlags |= companyFlagChallengeBeaten
				}
			}
			m.PostMessage(om, MsgCongratulationsCompleted, uint8(id), uint16(id), 0xFFFF, 0xFFFF)
			m.companyEmotionEvent(id, emotionHappy)
			m.updateOwnerEmotion(id)
		} else {
			for _, c := range m.PlayerCompanies {
				if c := int(c); c != companyIDNull && c < len(m.CompanyFaces) {
					m.CompanyFaces[c].ChallengeFlags |= companyFlagChallengeBeaten
				}
			}
			m.PostMessage(om, MsgHaveBeenBeaten, uint8(id), uint16(id), 0xFFFF, 0xFFFF)
			m.companyEmotionEvent(id, emotionSurprised)
			m.updateOwnerEmotion(id)
		}
		m.ObjectiveCompletedInMonths = m.ObjectiveMonthsInChallenge
	case 255:
		m.CompanyFaces[id].ChallengeFlags |= companyFlagChallengeFailed
		if m.IsPlayerCompany(id) { // upstream getControllingId: a seat (view.go)
			m.PostMessage(om, MsgFailedObjectives, uint8(id), uint16(id), 0xFFFF, 0xFFFF)
			m.companyEmotionEvent(id, emotionDejected)
			m.updateOwnerEmotion(id)
		}
	}
}

// ChallengeStatus is what TimePanel's formatChallenge reads of the player
// company: its flags and progress.
func (m *Map) ChallengeStatus() (completed, failed, beaten bool, progress uint8) {
	id := int(m.ControllingCompany)
	if id >= len(m.Companies) || id >= len(m.CompanyFaces) {
		return
	}
	f := m.CompanyFaces[id].ChallengeFlags
	return f&companyFlagChallengeCompleted != 0, f&companyFlagChallengeFailed != 0, f&companyFlagChallengeBeaten != 0, m.Companies[id].ChallengeProgress
}

const (
	reliabilityLossPerDay         = 4
	reliabilityLossPerDayObsolete = 10
)

// vehiclesUpdateDaily is VehicleManager::updateDaily → VehicleHead::updateDaily.
func (m *Map) vehiclesUpdateDaily(om *objects.ObjectManager) {
	trains, err := m.Trains()
	if err != nil {
		return
	}
	for _, tr := range trains {
		head := &m.Entities[tr.Head]
		if head.Status == StatusCrashed || head.Status == StatusStuck {
			if head.CrashedTimeout != 0xFF {
				head.CrashedTimeout++
			}
			// AI selling a long-crashed vehicle: PARTIAL
		}
		for _, car := range tr.Cars {
			for _, cc := range car {
				for _, i := range []int{cc.Front, cc.Back, cc.Body} {
					if c := &m.Entities[i].Cargo; c.Qty != 0 && c.NumDays != 0xFF {
						c.NumDays++
					}
				}
			}
		}
		for _, car := range tr.Cars {
			front := &m.Entities[car[0].Front]
			if front.Reliability == 0 {
				continue
			}
			if front.BreakdownFlags&BreakdownBrokenDn != 0 {
				front.BreakdownTimeout--
				if front.BreakdownTimeout == 0 {
					front.BreakdownFlags &^= BreakdownBrokenDn
					m.ApplyBreakdownToTrain(tr, om)
					m.aiVehicleEvent(head.Owner, EventVehicleRepaired, head.ID, front.ID) // goloco
				}
			} else if front.TimeoutToBreakdown != 0xFFFF {
				if front.TimeoutToBreakdown > 0 {
					front.TimeoutToBreakdown--
				}
				if front.TimeoutToBreakdown == 0 {
					m.Sub4BA873(front)
					front.BreakdownFlags |= BreakdownPending
				}
			}
			loss := uint16(reliabilityLossPerDay)
			if obj := vehicleObject(om, front.ObjectID); obj != nil && obj.Obsolete <= m.CurrentYear {
				loss = reliabilityLossPerDayObsolete
			}
			front.Reliability = max(front.Reliability-loss, 100)
		}
		m.recalculateTrainMinReliability(tr)
	}
}

// recalculateTrainMinReliability (VehicleHead.cpp): Vehicle2's reliability is
// the least reliable car's front bogie reliability / 256 (a car at 0 counts
// as the best); 0 for a train without cars.
func (m *Map) recalculateTrainMinReliability(tr Train) {
	minRel := uint16(0xFFFF)
	for _, car := range tr.Cars {
		r := m.Entities[car[0].Front].Reliability
		if r == 0 {
			r = 0xFFFF
		}
		minRel = min(minRel, r)
	}
	if minRel == 0xFFFF {
		m.Entities[tr.Veh2].Veh2Reliability = 0
	} else {
		m.Entities[tr.Veh2].Veh2Reliability = uint8(minRel / 256)
	}
}

// Sub4BA873 is sub_4BA873: the days until the bogie's next breakdown, from
// its reliability (gPrng1).
func (m *Map) Sub4BA873(b *scenario.VehicleEntity) {
	b.TimeoutToBreakdown = 0xFFFF
	if b.Reliability == 0 {
		return
	}
	f := int32(b.Reliability / 256)
	f *= f
	f /= 16
	randVal := int32(m.Rng1.RandNextBound(65535)) * (f / 2) / 65536
	f -= f / 4
	f += randVal
	b.TimeoutToBreakdown = uint16(max(4, f))
}

const flags38IsGhost uint8 = 1 << 4

// vehiclesUpdateMonthly is VehicleManager::updateMonthly →
// VehicleHead::updateMonthly: running costs charged (expenditure by vehicle
// type), Vehicle2's monthly profit history, refund value decay.
func (m *Map) vehiclesUpdateMonthly(om *objects.ObjectManager) {
	trains, err := m.Trains()
	if err != nil {
		return
	}
	for _, tr := range trains {
		head := &m.Entities[tr.Head]
		if head.TileX != -1 && head.Flags38&flags38IsGhost == 0 {
			costs := m.calculateRunningCost(tr, om)
			m.ApplyPaymentToCompany(head.Owner, costs, head.VehicleType*2+1) // vehTypeToCost
			v2 := &m.Entities[tr.Veh2]
			copy(v2.Profit[1:], v2.Profit[:3])
			v2.Profit[0] = v2.CurMonthRevenue - costs
			v2.CurMonthRevenue = 0
		}
		for _, car := range tr.Cars {
			f := &m.Entities[car[0].Front]
			f.RefundCost -= f.RefundCost / 128 // -0.78% a month
		}
		m.calculateRefundCost(tr)
	}
}

// RunningCost is VehicleHead::calculateRunningCost, for the vehicle window's
// Finances tab.
func (m *Map) RunningCost(tr Train, om *objects.ObjectManager) int32 {
	return m.calculateRunningCost(tr, om)
}

// calculateRunningCost: each car's object running cost, inflation adjusted.
func (m *Map) calculateRunningCost(tr Train, om *objects.ObjectManager) int32 {
	var total int32
	for _, car := range tr.Cars {
		if obj := vehicleObject(om, m.Entities[car[0].Front].ObjectID); obj != nil {
			total += m.InflationAdjustedCost(obj.RunCostFactor, obj.RunCostIndex, 10)
		}
	}
	return total
}

// CalcDays is calcDays: the day number of a date (month 0–11, day 1-based as
// upstream's Date). Note upstream's quirk, kept: calcDays(1 January) is one
// more than the day calcDate reads as 1 January.
func CalcDays(year, month, day int) uint32 {
	diff := year - 1800
	n := uint32(diff*365 + diff/4)
	for mo := range month {
		n += uint32(monthLengths[mo])
		if mo == 1 && year%4 != 0 { // getMonthTotalDay: February 28, 29 in a leap year (year % 4 == 0)
			n--
		}
	}
	return n + uint32(day)
}

// InitialiseDate is Scenario's initialiseDate(year): 1 January of the year,
// day progression and scenario ticks reset, inflation set for the year.
// PARTIAL: the season, the vehicle preview rotation and
// CompanyManager::determineAvailableVehicles.
func (m *Map) InitialiseDate(year uint16) { m.InitialiseDateYMD(year, 0, 1) }

// InitialiseDateYMD is initialiseDate(year, month, day) (month 0-based, day
// 1-based), as InitialiseDate.
func (m *Map) InitialiseDateYMD(year uint16, month, day uint8) {
	m.CurrentDay = CalcDays(int(year), int(month), int(day))
	m.CurrentYear, m.CurrentMonth, m.CurrentDayOfMonth = year, month, day-1 // setDate: day − 1
	m.DayCounter = 0
	m.ScenarioTicks = 0
	m.SetInflationForYear(m.CurrentYear)
}
