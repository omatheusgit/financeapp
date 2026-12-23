package trips

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type memory struct {
	trips    []*Trip
	tags     map[int64]string
	expenses map[int64][]*Expense
}

func (m *memory) ListActive(context.Context, int64) ([]*Trip, error) { return m.trips, nil }
func (m *memory) Get(_ context.Context, _ int64, id int64) (*Trip, error) {
	for _, t := range m.trips {
		if t.TripId == id {
			trip := *t
			return &trip, nil
		}
	}
	return nil, nil
}
func (m *memory) Insert(_ context.Context, t *Trip) error {
	t.TripId = int64(len(m.trips) + 1)
	m.trips = append(m.trips, t)
	return nil
}
func (m *memory) Update(_ context.Context, t *Trip) error {
	for i := range m.trips {
		if m.trips[i].TripId == t.TripId {
			m.trips[i] = t
		}
	}
	return nil
}
func (m *memory) SoftDelete(_ context.Context, _ int64, id int64) error {
	for i, t := range m.trips {
		if t.TripId == id {
			m.trips = append(m.trips[:i], m.trips[i+1:]...)
			break
		}
	}
	return nil
}
func (m *memory) Find(_ context.Context, _ int64, name string) (int64, error) {
	for id, n := range m.tags {
		if n == name {
			return id, nil
		}
	}
	return 0, nil
}
func (m *memory) Create(_ context.Context, _ int64, name string) (int64, error) {
	id := int64(100 + len(m.tags))
	m.tags[id] = name
	return id, nil
}
func (m *memory) Rename(_ context.Context, _, id int64, name string) (bool, error) {
	if _, ok := m.tags[id]; !ok {
		return false, nil
	}
	m.tags[id] = name
	return true, nil
}
func (m *memory) ByTag(_ context.Context, _, tagId int64) ([]*Expense, string, error) {
	return m.expenses[tagId], "BRL", nil
}

func request(name string) *SaveRequest {
	return &SaveRequest{Name: name, StartDate: "2027-01-10", EndDate: "2027-01-20", Budget: 100000}
}

func TestSaveRequestValidation(t *testing.T) {
	cases := []struct {
		name   string
		change func(*SaveRequest)
		err    error
	}{
		{"valid", func(*SaveRequest) {}, nil},
		{"one day", func(r *SaveRequest) { r.EndDate = r.StartDate }, nil},
		{"blank name", func(r *SaveRequest) { r.Name = "  " }, ErrTripValues},
		{"no budget", func(r *SaveRequest) { r.Budget = 0 }, ErrTripValues},
		{"bad date", func(r *SaveRequest) { r.StartDate = "10/01/2027" }, ErrTripValues},
		{"ends before start", func(r *SaveRequest) { r.EndDate = "2027-01-09" }, ErrTripDatesOrder},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := request("Praia")
			c.change(req)
			assert.Equal(t, c.err, req.normalize())
		})
	}
}

func TestTripLifecycle(t *testing.T) {
	ctx := context.Background()
	m := &memory{tags: map[int64]string{7: "Serra"}, expenses: map[int64][]*Expense{}}
	s := &Service{Store: m, Tags: m, Expenses: m}

	trip, err := s.Add(ctx, 1, request("Praia"))
	assert.NoError(t, err)

	_, err = s.Add(ctx, 1, request("Praia"))
	assert.Equal(t, ErrTripNameInUse, err)

	adopted, err := s.Add(ctx, 1, request("Serra"))
	assert.NoError(t, err)
	assert.Equal(t, int64(7), adopted.TagId, "an existing tag keeps its expenses")

	m.expenses[trip.TagId] = []*Expense{{Amount: 3000, Currency: "BRL"}, {Amount: 500, Currency: "USD"}, {Amount: 2000, Currency: "BRL"}}
	detail, err := s.Get(ctx, 1, trip.TripId)
	assert.NoError(t, err)
	assert.Equal(t, int64(5000), detail.Spent)
	assert.Equal(t, 3, detail.Count)
	assert.True(t, detail.OtherCurrencyExcluded)

	rename := request("Serra")
	rename.Id = trip.TripId
	_, err = s.Modify(ctx, 1, rename)
	assert.Equal(t, ErrTripNameInUse, err)

	rename.Name = "Praia de janeiro"
	_, err = s.Modify(ctx, 1, rename)
	assert.NoError(t, err)
	assert.Equal(t, "Praia de janeiro", m.tags[trip.TagId])

	_, err = s.Delete(ctx, 1, trip.TripId)
	assert.NoError(t, err)
	ids, _ := s.TagIds(ctx, 1)
	assert.Equal(t, []int64{7}, ids)

	_, err = s.Get(ctx, 1, trip.TripId)
	assert.Equal(t, ErrTripNotFound, err)
}
