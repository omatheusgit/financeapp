// Package tour remembers that a user already saw the guided tour, so it is offered once, on
// whichever device they use first (issue #418).
package tour

// Outcomes of the tour offer.
const (
	OutcomeCompleted = "completed"
	OutcomeDismissed = "dismissed"
)

// State is the answer of one user. The table comes from migration 20261227100000_tour_state.sql.
type State struct {
	Uid             int64  `xorm:"PK"`
	Outcome         string `xorm:"NOT NULL"`
	TourVersion     int    `xorm:"NOT NULL"`
	UpdatedUnixTime int64
}

// TableName returns the database table name.
func (State) TableName() string { return "finance_tour_state" }

// Status is the response of get.json and save.json. A user without a row has not seen the tour.
type Status struct {
	Seen    bool   `json:"seen"`
	Outcome string `json:"outcome,omitempty"`
	Version int    `json:"version,omitempty"`
}

// SaveRequest is the body of save.json.
type SaveRequest struct {
	Outcome string `json:"outcome" binding:"required,oneof=completed dismissed"`
	Version int    `json:"version" binding:"required,min=1,max=1000"`
}
