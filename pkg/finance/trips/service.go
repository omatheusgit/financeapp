package trips

import (
	"context"
	"sync"
)

// Store keeps trips. Every method is scoped to one user.
type Store interface {
	// ListActive returns the trips, latest start first.
	ListActive(ctx context.Context, uid int64) ([]*Trip, error)
	// Get returns nil when the trip does not exist, is deleted or belongs to another user.
	Get(ctx context.Context, uid int64, tripId int64) (*Trip, error)
	Insert(ctx context.Context, trip *Trip) error
	Update(ctx context.Context, trip *Trip) error
	SoftDelete(ctx context.Context, uid int64, tripId int64) error
}

// Tags manages the base transaction tags that mark the expenses of trips.
type Tags interface {
	// Find returns the id of the user's tag with this name, or 0.
	Find(ctx context.Context, uid int64, name string) (int64, error)
	Create(ctx context.Context, uid int64, name string) (int64, error)
	// Rename returns false when the tag no longer exists.
	Rename(ctx context.Context, uid, tagId int64, name string) (bool, error)
}

// Expenses reads the user's expenses from the base.
type Expenses interface {
	// ByTag returns every expense with the tag, newest first, and the user's default currency.
	ByTag(ctx context.Context, uid, tagId int64) ([]*Expense, string, error)
}

// Service holds the business rules of the trips module.
type Service struct {
	Store    Store
	Tags     Tags
	Expenses Expenses
	// writes keeps the name check and the insert of one request together.
	writes sync.Mutex
}

func nameTaken(trips []*Trip, name string, tagId, exceptId int64) bool {
	for _, t := range trips {
		if t.TripId != exceptId && (t.Name == name || (tagId > 0 && t.TagId == tagId)) {
			return true
		}
	}

	return false
}

// tagFor returns the tag of a new trip: an existing tag with the same name is adopted, so a
// tag the user already used for the trip keeps its expenses.
func (s *Service) tagFor(ctx context.Context, uid int64, name string, trips []*Trip, exceptId int64) (int64, error) {
	tagId, err := s.Tags.Find(ctx, uid, name)
	if err != nil {
		return 0, err
	}

	if nameTaken(trips, name, tagId, exceptId) {
		return 0, ErrTripNameInUse
	}

	if tagId > 0 {
		return tagId, nil
	}

	return s.Tags.Create(ctx, uid, name)
}

// Add creates a trip and its tag.
func (s *Service) Add(ctx context.Context, uid int64, req *SaveRequest) (*Trip, error) {
	s.writes.Lock()
	defer s.writes.Unlock()

	if err := req.normalize(); err != nil {
		return nil, err
	}

	trips, err := s.Store.ListActive(ctx, uid)
	if err != nil {
		return nil, err
	}

	tagId, err := s.tagFor(ctx, uid, req.Name, trips, 0)
	if err != nil {
		return nil, err
	}

	trip := &Trip{Uid: uid, Name: req.Name, StartDate: req.StartDate, EndDate: req.EndDate, Budget: req.Budget, TagId: tagId}

	if err := s.Store.Insert(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

// Modify changes a trip; a new name renames its tag, so the expenses follow.
func (s *Service) Modify(ctx context.Context, uid int64, req *SaveRequest) (*Trip, error) {
	s.writes.Lock()
	defer s.writes.Unlock()

	if err := req.normalize(); err != nil {
		return nil, err
	}

	trip, err := s.get(ctx, uid, req.Id)
	if err != nil {
		return nil, err
	}

	if req.Name != trip.Name {
		trips, err := s.Store.ListActive(ctx, uid)
		if err != nil {
			return nil, err
		}

		other, err := s.Tags.Find(ctx, uid, req.Name)
		if err != nil {
			return nil, err
		}

		if nameTaken(trips, req.Name, 0, trip.TripId) || (other > 0 && other != trip.TagId) {
			return nil, ErrTripNameInUse
		}

		renamed, err := s.Tags.Rename(ctx, uid, trip.TagId, req.Name)
		if err != nil {
			return nil, err
		}

		if !renamed {
			if trip.TagId, err = s.tagFor(ctx, uid, req.Name, trips, trip.TripId); err != nil {
				return nil, err
			}
		}
	}

	trip.Name = req.Name
	trip.StartDate = req.StartDate
	trip.EndDate = req.EndDate
	trip.Budget = req.Budget

	if err := s.Store.Update(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

// Delete removes the trip. Its expenses and tag stay, and count in the monthly limits again.
func (s *Service) Delete(ctx context.Context, uid, tripId int64) (*Trip, error) {
	s.writes.Lock()
	defer s.writes.Unlock()

	trip, err := s.get(ctx, uid, tripId)
	if err != nil {
		return nil, err
	}

	return trip, s.Store.SoftDelete(ctx, uid, tripId)
}

func (s *Service) get(ctx context.Context, uid, tripId int64) (*Trip, error) {
	trip, err := s.Store.Get(ctx, uid, tripId)
	if err != nil {
		return nil, err
	}

	if trip == nil {
		return nil, ErrTripNotFound
	}

	return trip, nil
}

func (s *Service) detail(ctx context.Context, uid int64, trip *Trip) (*Detail, error) {
	expenses, currency, err := s.Expenses.ByTag(ctx, uid, trip.TagId)
	if err != nil {
		return nil, err
	}

	detail := &Detail{Summary: Summary{Trip: trip, Count: len(expenses)}, Expenses: expenses}

	for _, e := range expenses {
		if e.Currency == currency {
			detail.Spent += e.Amount
		} else {
			detail.OtherCurrencyExcluded = true
		}
	}

	return detail, nil
}

// List returns every trip with its totals.
func (s *Service) List(ctx context.Context, uid int64) ([]*Summary, error) {
	trips, err := s.Store.ListActive(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := make([]*Summary, 0, len(trips))

	for _, trip := range trips {
		detail, err := s.detail(ctx, uid, trip)
		if err != nil {
			return nil, err
		}

		result = append(result, &detail.Summary)
	}

	return result, nil
}

// Get returns one trip with its expenses.
func (s *Service) Get(ctx context.Context, uid, tripId int64) (*Detail, error) {
	trip, err := s.get(ctx, uid, tripId)
	if err != nil {
		return nil, err
	}

	return s.detail(ctx, uid, trip)
}

// TagIds returns the tags of the user's trips.
func (s *Service) TagIds(ctx context.Context, uid int64) ([]int64, error) {
	trips, err := s.Store.ListActive(ctx, uid)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(trips))

	for _, trip := range trips {
		ids = append(ids, trip.TagId)
	}

	return ids, nil
}
