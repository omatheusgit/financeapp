package rates

import (
	"context"
	"sync"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/httpclient"
)

// Store persists rates.
type Store interface {
	// Latest returns the most recent rate of the series, or nil when there is none.
	Latest(ctx context.Context, series int) (*Rate, error)
	// Between returns the rates of the series between two dates (inclusive, DateLayout), oldest first.
	Between(ctx context.Context, series int, from, to string) ([]Rate, error)
	// Save stores new rates and returns how many were new.
	Save(ctx context.Context, rates []Rate) (int, error)
}

// Fetcher reads a series from the official source.
type Fetcher interface {
	Fetch(ctx context.Context, series int, from, to time.Time) ([]Rate, error)
}

// Service updates and reads rates.
type Service struct {
	Store   Store
	Fetcher Fetcher

	// HistoryYears is how far back the first update goes.
	HistoryYears int
	// RetryAfter is the shortest time between two calls to the API.
	RetryAfter time.Duration

	mu          sync.Mutex
	lastAttempt time.Time
}

// brt is the time zone of the Central Bank calendar (UTC-3, no daylight saving).
var brt = time.FixedZone("BRT", -3*3600)

// Update fetches the CDI values the database does not have yet. It calls the API at most once
// per RetryAfter and not at all when the latest stored date is yesterday or later (today's value
// is published the next business day). Running it twice stores nothing new.
func (s *Service) Update(ctx context.Context, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	today := dateOf(now.In(brt))
	latest, err := s.Store.Latest(ctx, SeriesCdiDaily)
	if err != nil {
		return 0, err
	}

	from := today.AddDate(-s.HistoryYears, 0, 0)
	if latest != nil {
		last := latest.Date()
		if !last.Before(today.AddDate(0, 0, -1)) {
			return 0, nil
		}
		from = last.AddDate(0, 0, 1)
	}

	if !s.lastAttempt.IsZero() && now.Sub(s.lastAttempt) < s.RetryAfter {
		return 0, nil
	}
	s.lastAttempt = now

	rates, err := s.Fetcher.Fetch(ctx, SeriesCdiDaily, from, today)
	if err != nil {
		return 0, err
	}

	fetched := now.Unix()
	for i := range rates {
		rates[i].FetchedUnixTime = fetched
	}

	return s.Store.Save(ctx, rates)
}

// DailyCdi returns the CDI values between two dates (inclusive), oldest first.
func (s *Service) DailyCdi(ctx context.Context, from, to time.Time) ([]Rate, error) {
	return s.Store.Between(ctx, SeriesCdiDaily, from.Format(DateLayout), to.Format(DateLayout))
}

// LatestCdi returns the most recent stored CDI value, or nil when there is none yet.
func (s *Service) LatestCdi(ctx context.Context) (*Rate, error) {
	return s.Store.Latest(ctx, SeriesCdiDaily)
}

func dateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// requestTimeoutMs is the timeout of one SGS request.
const requestTimeoutMs = 30000

// Default reads the SGS API through the system proxy and keeps rates in the base database.
var Default = &Service{
	Store: XormStore{},
	Fetcher: &Client{
		BaseURL: DefaultBaseURL,
		HTTP:    httpclient.NewHttpClient(requestTimeoutMs, "system", false, core.GetOutgoingUserAgent(), false, nil),
	},
	HistoryYears: 5,
	RetryAfter:   3 * time.Hour,
}

// RunJob updates the CDI values. It is safe to call often: see Update.
func RunJob(c core.Context) error {
	_, err := Default.Update(c, time.Now())
	return err
}
