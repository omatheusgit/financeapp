package tour

import (
	"context"
	"time"
)

// Store keeps one state per user.
type Store interface {
	// Get returns nil when the user has no row.
	Get(ctx context.Context, uid int64) (*State, error)
	// Save creates or replaces the row of state.Uid.
	Save(ctx context.Context, state *State) error
}

// Service reads and writes the tour state.
type Service struct {
	Store Store
}

// Default is the service used by the handlers.
var Default = &Service{Store: XormStore{}}

// Get returns whether the user has seen the tour.
func (s *Service) Get(ctx context.Context, uid int64) (*Status, error) {
	state, err := s.Store.Get(ctx, uid)
	if err != nil {
		return nil, err
	}

	if state == nil {
		return &Status{}, nil
	}

	return &Status{Seen: true, Outcome: state.Outcome, Version: state.TourVersion}, nil
}

// Save records the last answer of the user. Saving again replaces it.
func (s *Service) Save(ctx context.Context, uid int64, req *SaveRequest) (*Status, error) {
	err := s.Store.Save(ctx, &State{Uid: uid, Outcome: req.Outcome, TourVersion: req.Version, UpdatedUnixTime: time.Now().Unix()})
	if err != nil {
		return nil, err
	}

	return &Status{Seen: true, Outcome: req.Outcome, Version: req.Version}, nil
}
