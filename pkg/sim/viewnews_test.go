package sim

import (
	"strings"
	"testing"
)

// Each screen reads the seats' news as its own player would
// (docs/MULTIPLAYER.md §5): seat 2's completed challenge is "beaten" on
// seat 1's screen and its bankruptcy a competitor's; seat 2's failure,
// warnings and promotion don't show there. A company in no seat, and the
// screen's own, read as posted: single player never changes.
func TestViewedType(t *testing.T) {
	m := &Map{}
	m.PlayerCompanies = [2]uint8{1, 2}
	m.ControllingCompany = 1
	cases := []struct {
		e     Message
		want  MessageType
		shown bool
	}{
		{Message{Type: MsgCongratulationsCompleted, CompanyID: 1}, MsgCongratulationsCompleted, true},
		{Message{Type: MsgCongratulationsCompleted, CompanyID: 2}, MsgHaveBeenBeaten, true},
		{Message{Type: MsgCongratulationsCompleted, CompanyID: 5}, MsgCongratulationsCompleted, true}, // no seat's (a company switched away from)
		{Message{Type: MsgHaveBeenBeaten, CompanyID: 5}, MsgHaveBeenBeaten, true},
		{Message{Type: MsgBankruptcyDeclared, CompanyID: 1}, MsgBankruptcyDeclared, true},
		{Message{Type: MsgBankruptcyDeclared, CompanyID: 2}, MsgBankruptcyDeclaredCompetitor, true},
		{Message{Type: MsgBankruptcyDeclaredCompetitor, CompanyID: 4}, MsgBankruptcyDeclaredCompetitor, true},
		{Message{Type: MsgFailedObjectives, CompanyID: 1}, MsgFailedObjectives, true},
		{Message{Type: MsgFailedObjectives, CompanyID: 2}, MsgFailedObjectives, false},
		{Message{Type: MsgBankruptcyWarning6MonthsRemaining, CompanyID: 2}, MsgBankruptcyWarning6MonthsRemaining, false},
		{Message{Type: MsgBankruptcyWarning3MonthsRemaining, CompanyID: 2}, MsgBankruptcyWarning3MonthsRemaining, false},
		{Message{Type: MsgBankruptcyWarning3MonthsRemaining, CompanyID: 1}, MsgBankruptcyWarning3MonthsRemaining, true},
		{Message{Type: MsgCompanyPromoted, CompanyID: 0xFF, Subjects: [3]uint16{2, 3, 0xFFFF}}, MsgCompanyPromoted, false},
		{Message{Type: MsgCompanyPromoted, CompanyID: 0xFF, Subjects: [3]uint16{1, 3, 0xFFFF}}, MsgCompanyPromoted, true},
		{Message{Type: MsgCargoNowAccepted, CompanyID: 2}, MsgCargoNowAccepted, true}, // a competitor's news by the settings (OpenNews)
	}
	for _, c := range cases {
		if got, shown := m.ViewedType(&c.e); got != c.want || shown != c.shown {
			t.Errorf("type %d of company %d: %d %v, want %d %v", c.e.Type, c.e.CompanyID, got, shown, c.want, c.shown)
		}
	}
	// The other wording, formatted now; the screen's own as posted.
	e := Message{Type: MsgCongratulationsCompleted, CompanyID: 2, Subjects: [3]uint16{2, 0xFFFF, 0xFFFF}, Text: "posted"}
	if got := m.ViewedText(&e, nil); got == "posted" || !strings.Contains(got, "Beaten") {
		t.Errorf("seat 2's congratulations on seat 1's screen: %q", got)
	}
	m.ControllingCompany = 2
	if got := m.ViewedText(&e, nil); got != "posted" {
		t.Errorf("seat 2's congratulations on its own screen: %q", got)
	}
	// OpenNews: another seat's failure is not shown (no longer active).
	m.ControllingCompany = 1
	m.Messages = []Message{{Type: MsgFailedObjectives, CompanyID: 2}}
	if o, ok := m.OpenNews(0, 0, func(uint8) NewsType { return NewsWindow }, false); !ok || o.Kind != NewsKindNone || m.Messages[0].IsActive() {
		t.Errorf("seat 2's failure on seat 1's screen: %+v, active %v", o, m.Messages[0].IsActive())
	}
}
