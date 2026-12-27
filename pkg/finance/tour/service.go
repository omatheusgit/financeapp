package tour

import (
	"context"
	"regexp"
	"slices"
	"strings"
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

var pageKey = regexp.MustCompile(`^[a-z][a-z-]{0,23}$`)

// Get returns whether the user has seen the tour.
func (s *Service) Get(ctx context.Context, uid int64) (*Status, error) {
	state, err := s.Store.Get(ctx, uid)
	if err != nil {
		return nil, err
	}

	return toStatus(state), nil
}

// Save records the last answer of the user. Saving again replaces it and keeps the seen screens.
func (s *Service) Save(ctx context.Context, uid int64, req *SaveRequest) (*Status, error) {
	state, err := s.Store.Get(ctx, uid)
	if err != nil {
		return nil, err
	}

	if state == nil {
		state = &State{Uid: uid, Mode: ModeOff}
	}

	state.Outcome = req.Outcome
	state.TourVersion = req.Version

	if req.Mode != "" {
		state.Mode = req.Mode
	}

	return s.save(ctx, state)
}

// MarkSeen adds screens to the explained ones. Unknown-looking keys are ignored. A user who has
// not answered the offer yet has nothing to remember.
func (s *Service) MarkSeen(ctx context.Context, uid int64, req *SeenRequest) (*Status, error) {
	state, err := s.Store.Get(ctx, uid)
	if err != nil || state == nil {
		return toStatus(nil), err
	}

	pages := splitPages(state.SeenPages)

	for _, page := range req.Pages {
		if pageKey.MatchString(page) && !slices.Contains(pages, page) && len(pages) < MaxSeenPages {
			pages = append(pages, page)
		}
	}

	state.SeenPages = strings.Join(pages, ",")

	return s.save(ctx, state)
}

func (s *Service) save(ctx context.Context, state *State) (*Status, error) {
	state.UpdatedUnixTime = time.Now().Unix()

	if err := s.Store.Save(ctx, state); err != nil {
		return nil, err
	}

	return toStatus(state), nil
}

func splitPages(value string) []string {
	if value == "" {
		return []string{}
	}

	return strings.Split(value, ",")
}

func toStatus(state *State) *Status {
	if state == nil {
		return &Status{Mode: ModeOff, Pages: []string{}}
	}

	return &Status{Seen: true, Outcome: state.Outcome, Version: state.TourVersion, Mode: state.Mode, Pages: splitPages(state.SeenPages)}
}
