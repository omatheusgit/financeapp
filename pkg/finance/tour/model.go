// Package tour remembers that a user already saw the guided tour, so it is offered once, on
// whichever device they use first (issue #418).
package tour

// Outcomes of the tour offer.
const (
	OutcomeCompleted = "completed"
	OutcomeDismissed = "dismissed"
)

// Modes: in "auto" a screen explains itself on the first visit (issue #474).
const (
	ModeAuto = "auto"
	ModeOff  = "off"
)

// MaxSeenPages bounds the list of explained screens of one user.
const MaxSeenPages = 40

// State is the answer of one user. The table comes from migrations 20261227100000_tour_state.sql
// and 20261227180000_tour_pages.sql.
type State struct {
	Uid             int64  `xorm:"PK"`
	Outcome         string `xorm:"NOT NULL"`
	TourVersion     int    `xorm:"NOT NULL"`
	Mode            string `xorm:"NOT NULL"`
	SeenPages       string `xorm:"NOT NULL"` // comma separated page keys
	UpdatedUnixTime int64
}

// TableName returns the database table name.
func (State) TableName() string { return "finance_tour_state" }

// Status is the response of every tour route. A user without a row has not seen the tour.
type Status struct {
	Seen    bool     `json:"seen"`
	Outcome string   `json:"outcome,omitempty"`
	Version int      `json:"version,omitempty"`
	Mode    string   `json:"mode"`
	Pages   []string `json:"pages"`
}

// SaveRequest is the body of save.json.
type SaveRequest struct {
	Outcome string `json:"outcome" binding:"required,oneof=completed dismissed"`
	Version int    `json:"version" binding:"required,min=1,max=1000"`
	// empty keeps the stored mode
	Mode string `json:"mode" binding:"omitempty,oneof=auto off"`
}

// SeenRequest is the body of seen.json: screens that have just been explained.
type SeenRequest struct {
	Pages []string `json:"pages" binding:"required,min=1,max=40"`
}
