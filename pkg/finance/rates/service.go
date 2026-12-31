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
	lastIpca    time.Time
	lastSavings time.Time
	lastSelic   time.Time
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

// UpdateSavings fetches the poupança rates the database does not have yet, one for each calendar
// day, up to today. It follows the same rules as Update.
func (s *Service) UpdateSavings(ctx context.Context, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	today := dateOf(now.In(brt))
	return s.updateCalendarDays(ctx, SeriesSavings, today.AddDate(-s.HistoryYears, 0, 0), now, &s.lastSavings)
}

// selicHistoryDays is how far back the first Selic update goes: only the rate in force is shown.
const selicHistoryDays = 30

// UpdateSelic fetches the Selic target of the days the database does not have yet, up to today.
func (s *Service) UpdateSelic(ctx context.Context, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.updateCalendarDays(ctx, SeriesSelicTarget, dateOf(now.In(brt)).AddDate(0, 0, -selicHistoryDays), now, &s.lastSelic)
}

// updateCalendarDays updates a series with one value per calendar day, known on the day itself.
// first is where an empty database starts. s.mu is held.
func (s *Service) updateCalendarDays(ctx context.Context, series int, first, now time.Time, lastAttempt *time.Time) (int, error) {
	today := dateOf(now.In(brt))
	latest, err := s.Store.Latest(ctx, series)
	if err != nil {
		return 0, err
	}

	from := first
	if latest != nil {
		if !latest.Date().Before(today) {
			return 0, nil
		}
		from = latest.Date().AddDate(0, 0, 1)
	}

	if !lastAttempt.IsZero() && now.Sub(*lastAttempt) < s.RetryAfter {
		return 0, nil
	}
	*lastAttempt = now

	values, err := s.Fetcher.Fetch(ctx, series, from, today)
	if err != nil {
		return 0, err
	}

	fetched := now.Unix()
	for i := range values {
		values[i].FetchedUnixTime = fetched
	}

	return s.Store.Save(ctx, values)
}

// SavingsRates returns the poupança rates of the periods starting between two dates, oldest first.
func (s *Service) SavingsRates(ctx context.Context, from, to time.Time) ([]Rate, error) {
	return s.Store.Between(ctx, SeriesSavings, from.Format(DateLayout), to.Format(DateLayout))
}

// LatestSavings returns the most recent stored poupança rate, or nil when there is none yet.
func (s *Service) LatestSavings(ctx context.Context) (*Rate, error) {
	return s.Store.Latest(ctx, SeriesSavings)
}

// LatestSelic returns the most recent stored Selic target, or nil when there is none yet.
func (s *Service) LatestSelic(ctx context.Context) (*Rate, error) {
	return s.Store.Latest(ctx, SeriesSelicTarget)
}

// UpdateIpca fetches the monthly IPCA values the database does not have yet. The IBGE publishes a
// month around the 10th of the next one, so a month is expected from the 11th of the following month
// on; before that the previous one is the newest expected. It calls the API at most once per
// RetryAfter, and not at all when the expected month is stored. Running it twice stores nothing new.
func (s *Service) UpdateIpca(ctx context.Context, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	today := dateOf(now.In(brt))
	thisMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	expected := thisMonth.AddDate(0, -1, 0)
	if today.Day() < ipcaPublishDay {
		expected = thisMonth.AddDate(0, -2, 0)
	}

	from := thisMonth.AddDate(-s.HistoryYears, 0, 0)
	latest, err := s.Store.Latest(ctx, SeriesIpcaMonthly)
	if err != nil {
		return 0, err
	}
	if latest != nil {
		if !latest.Date().Before(expected) {
			return 0, nil
		}
		from = latest.Date().AddDate(0, 1, 0)
	}

	if !s.lastIpca.IsZero() && now.Sub(s.lastIpca) < s.RetryAfter {
		return 0, nil
	}
	s.lastIpca = now

	// The SGS period filter works by date, and a month is dated its first day: ask until today.
	values, err := s.Fetcher.Fetch(ctx, SeriesIpcaMonthly, from, today)
	if err != nil {
		return 0, err
	}

	fetched := now.Unix()
	for i := range values {
		values[i].FetchedUnixTime = fetched
	}

	return s.Store.Save(ctx, values)
}

// ipcaPublishDay is the day of the month from which the IPCA of the previous month is expected.
const ipcaPublishDay = 11

// MonthlyIpca returns the IPCA values (percent * 10^8, one per month, dated the 1st) between two
// dates, oldest first.
func (s *Service) MonthlyIpca(ctx context.Context, from, to time.Time) ([]Rate, error) {
	return s.Store.Between(ctx, SeriesIpcaMonthly, from.Format(DateLayout), to.Format(DateLayout))
}

// LatestIpca returns the most recent stored IPCA month, or nil when there is none yet.
func (s *Service) LatestIpca(ctx context.Context) (*Rate, error) {
	return s.Store.Latest(ctx, SeriesIpcaMonthly)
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
	now := time.Now()
	_, cdiErr := Default.Update(c, now)
	// The series do not depend on each other: a failure of one never blocks the others.
	_, savingsErr := Default.UpdateSavings(c, now)
	_, ipcaErr := Default.UpdateIpca(c, now)
	_, selicErr := Default.UpdateSelic(c, now)
	if cdiErr != nil {
		return cdiErr
	}
	if savingsErr != nil {
		return savingsErr
	}
	if ipcaErr != nil {
		return ipcaErr
	}
	return selicErr
}
