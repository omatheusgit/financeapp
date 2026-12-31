package rates

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"xorm.io/xorm"

	"github.com/mayswind/ezbookkeeping/pkg/finance/migrations"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

func TestParseValue(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"0.055131", 5513100, true},
		{"0.05513100", 5513100, true},
		{"13,65", 1365000000, true},
		{"1", 100000000, true},
		{" 0.000001 ", 100, true},
		{"0.123456789", 0, false},
		{"-0.05", 0, false}, // CDI never goes below zero: signed values are ParseSignedValue's job
		{"abc", 0, false},
		{"", 0, false},
		{".5", 0, false},
		{"1.2.3", 0, false},
	}
	for _, tc := range cases {
		got, ok := ParseValue(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("ParseValue(%q) = %d %v, want %d %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseDate(t *testing.T) {
	if got, ok := ParseDate("02/01/2025"); !ok || got != "2025-01-02" {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := ParseDate("2025-01-02"); ok {
		t.Fatal("ISO date accepted")
	}
}

func TestClientFetch(t *testing.T) {
	var gotPath string
	status := http.StatusOK
	body := `[{"data":"02/12/2026","valor":"0.055131"},{"data":"03/12/2026","valor":"0.055132"}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

	rates, err := c.Fetch(context.Background(), SeriesCdiDaily, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gotPath, "/bcdata.sgs.12/dados?formato=json&dataInicial=01/12/2026&dataFinal=03/12/2026") {
		t.Fatalf("path %s", gotPath)
	}
	if len(rates) != 2 || rates[0].RateDate != "2026-12-02" || rates[0].ValueE8 != 5513100 || rates[1].Series != SeriesCdiDaily {
		t.Fatalf("rates %+v", rates)
	}

	// The SGS limit is 10 years per request: older start dates are clamped.
	if _, err := c.Fetch(context.Background(), SeriesCdiDaily, to.AddDate(-15, 0, 0), to); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gotPath, "dataInicial=03/12/2011") {
		t.Fatalf("15-year request not clamped: %s", gotPath)
	}

	status, body = http.StatusNotFound, `{"error":"Value(s) not found"}`
	if rates, err := c.Fetch(context.Background(), SeriesCdiDaily, from, to); err != nil || len(rates) != 0 {
		t.Fatalf("404: %+v %v", rates, err)
	}

	status, body = http.StatusInternalServerError, `oops`
	if _, err := c.Fetch(context.Background(), SeriesCdiDaily, from, to); err == nil {
		t.Fatal("500 accepted")
	}

	status, body = http.StatusOK, `[{"data":"02/12/2026","valor":"x"}]`
	if _, err := c.Fetch(context.Background(), SeriesCdiDaily, from, to); err == nil {
		t.Fatal("bad value accepted")
	}

	if rates, err := c.Fetch(context.Background(), SeriesCdiDaily, to, from); err != nil || rates != nil {
		t.Fatal("reversed period should return nothing")
	}
}

type memStore struct{ rates map[string]Rate }

func (m *memStore) Latest(_ context.Context, series int) (*Rate, error) {
	var best *Rate
	for _, r := range m.rates {
		if r.Series == series && (best == nil || r.RateDate > best.RateDate) {
			copy := r
			best = &copy
		}
	}
	return best, nil
}

func (m *memStore) Between(_ context.Context, series int, from, to string) ([]Rate, error) {
	return nil, nil
}

func (m *memStore) Save(_ context.Context, rates []Rate) (int, error) {
	n := 0
	for _, r := range rates {
		if _, ok := m.rates[r.RateDate]; !ok {
			m.rates[r.RateDate] = r
			n++
		}
	}
	return n, nil
}

type fakeFetcher struct {
	calls    int
	from, to time.Time
	rates    []Rate
	err      error
}

func (f *fakeFetcher) Fetch(_ context.Context, _ int, from, to time.Time) ([]Rate, error) {
	f.calls++
	f.from, f.to = from, to
	return f.rates, f.err
}

func TestUpdate(t *testing.T) {
	brt := time.FixedZone("BRT", -3*3600)
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, brt)
	store := &memStore{rates: map[string]Rate{}}
	fetcher := &fakeFetcher{rates: []Rate{{Series: 12, RateDate: "2026-12-17", ValueE8: 5513100}, {Series: 12, RateDate: "2026-12-18", ValueE8: 5513100}}}
	s := &Service{Store: store, Fetcher: fetcher, HistoryYears: 5, RetryAfter: 3 * time.Hour}

	n, err := s.Update(context.Background(), now)
	if err != nil || n != 2 {
		t.Fatalf("first update: %d %v", n, err)
	}
	if fetcher.from.Format(DateLayout) != "2021-12-19" || fetcher.to.Format(DateLayout) != "2026-12-19" {
		t.Fatalf("first range %s..%s", fetcher.from, fetcher.to)
	}
	if store.rates["2026-12-18"].FetchedUnixTime != now.Unix() {
		t.Fatal("fetched time not set")
	}

	// Yesterday is stored: no call.
	if n, err := s.Update(context.Background(), now.Add(time.Hour)); err != nil || n != 0 || fetcher.calls != 1 {
		t.Fatalf("up to date: %d %v calls=%d", n, err, fetcher.calls)
	}

	// Next day: fetch from the day after the latest stored date.
	s.lastAttempt = time.Time{}
	next := now.AddDate(0, 0, 3)
	fetcher.rates = []Rate{{Series: 12, RateDate: "2026-12-18", ValueE8: 1}, {Series: 12, RateDate: "2026-12-21", ValueE8: 5513200}}
	if n, err := s.Update(context.Background(), next); err != nil || n != 1 {
		t.Fatalf("incremental: %d %v", n, err)
	}
	if fetcher.from.Format(DateLayout) != "2026-12-19" {
		t.Fatalf("incremental from %s", fetcher.from)
	}
	if store.rates["2026-12-18"].ValueE8 != 5513100 {
		t.Fatal("stored rate overwritten")
	}

	// Failure: the error comes back and the next call waits RetryAfter.
	fetcher.err = errors.New("timeout")
	later := next.AddDate(0, 0, 2)
	if _, err := s.Update(context.Background(), later); err == nil {
		t.Fatal("error swallowed")
	}
	calls := fetcher.calls
	if _, err := s.Update(context.Background(), later.Add(time.Hour)); err != nil || fetcher.calls != calls {
		t.Fatalf("retried too soon: calls %d -> %d, err %v", calls, fetcher.calls, err)
	}
	fetcher.err = nil
	if _, err := s.Update(context.Background(), later.Add(4*time.Hour)); err != nil || fetcher.calls != calls+1 {
		t.Fatalf("no retry after RetryAfter: %v", err)
	}
}

func TestStructFitsMigratedTable(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite3", filepath.Join(t.TempDir(), "finance.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.Close() })
	if _, err := migrations.Up(context.Background(), engine.DB().DB, settings.Sqlite3DbType); err != nil {
		t.Fatal(err)
	}

	if _, err := engine.Insert(&Rate{Series: 12, RateDate: "2026-12-18", ValueE8: 5513100, FetchedUnixTime: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&Rate{Series: 12, RateDate: "2026-12-18", ValueE8: 1}); err == nil {
		t.Fatal("duplicate date accepted")
	}
	if _, err := engine.Insert(&Rate{Series: 4389, RateDate: "2026-12-18", ValueE8: 1}); err != nil {
		t.Fatalf("same date, other series: %v", err)
	}

	var got []Rate
	if err := engine.Where("series=? AND rate_date>=? AND rate_date<=?", 12, "2026-12-01", "2026-12-31").OrderBy("rate_date").Find(&got); err != nil || len(got) != 1 || got[0].ValueE8 != 5513100 {
		t.Fatalf("read back: %+v %v", got, err)
	}
}

func TestParseSignedValue(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"0.52", 52000000, true},
		{"-0.29", -29000000, true},
		{" -0,29 ", -29000000, true},
		{"--1", 0, false},
		{"-", 0, false},
		{"-abc", 0, false},
	}
	for _, tc := range cases {
		got, ok := ParseSignedValue(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("ParseSignedValue(%q) = %d %v, want %d %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestClientFetchIpcaKeepsNegativeMonths(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"data":"01/10/2026","valor":"-0.29"},{"data":"01/11/2026","valor":"0.52"}]`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	got, err := c.Fetch(context.Background(), SeriesIpcaMonthly, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC))
	if err != nil || len(got) != 2 || got[0].ValueE8 != -29000000 || got[1].RateDate != "2026-11-01" {
		t.Fatalf("got %+v, %v", got, err)
	}

	// The CDI still rejects a negative value.
	if _, err := c.Fetch(context.Background(), SeriesCdiDaily, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("negative CDI accepted")
	}
}

func TestUpdateIpca(t *testing.T) {
	brt := time.FixedZone("BRT", -3*3600)
	store := &memStore{rates: map[string]Rate{}}
	fetcher := &fakeFetcher{rates: []Rate{{Series: SeriesIpcaMonthly, RateDate: "2026-10-01", ValueE8: -29000000}}}
	s := &Service{Store: store, Fetcher: fetcher, HistoryYears: 5, RetryAfter: 3 * time.Hour}
	ctx := context.Background()

	// 5 Dec: November is not published yet, October is the newest expected.
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, brt)
	if n, err := s.UpdateIpca(ctx, now); err != nil || n != 1 {
		t.Fatalf("first: %d %v", n, err)
	}
	if fetcher.from.Format(DateLayout) != "2021-12-01" {
		t.Fatalf("first range from %s", fetcher.from)
	}

	// October is stored and is all that is expected until the 11th: no call.
	s.lastIpca = time.Time{}
	if n, err := s.UpdateIpca(ctx, now.AddDate(0, 0, 3)); err != nil || n != 0 || fetcher.calls != 1 {
		t.Fatalf("up to date: %d %v calls=%d", n, err, fetcher.calls)
	}

	// From the 11th November is expected: fetch from the month after the latest stored one.
	fetcher.rates = []Rate{{Series: SeriesIpcaMonthly, RateDate: "2026-11-01", ValueE8: 52000000}}
	if n, err := s.UpdateIpca(ctx, now.AddDate(0, 0, 7)); err != nil || n != 1 {
		t.Fatalf("november: %d %v", n, err)
	}
	if fetcher.from.Format(DateLayout) != "2026-11-01" {
		t.Fatalf("incremental from %s", fetcher.from)
	}

	// Stored twice: nothing new.
	if n, err := s.UpdateIpca(ctx, now.AddDate(0, 0, 8)); err != nil || n != 0 {
		t.Fatalf("again: %d %v", n, err)
	}
}

func TestUpdateSelic(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	store := &memStore{rates: map[string]Rate{}}
	fetcher := &fakeFetcher{rates: []Rate{{Series: SeriesSelicTarget, RateDate: "2026-12-31", ValueE8: 1_375_000_000}}}
	service := &Service{Store: store, Fetcher: fetcher, HistoryYears: 5, RetryAfter: time.Hour}

	saved, err := service.UpdateSelic(context.Background(), now)
	assert.Nil(t, err)
	assert.Equal(t, 1, saved)

	latest, err := service.LatestSelic(context.Background())
	assert.Nil(t, err)
	assert.Equal(t, int64(1_375_000_000), latest.ValueE8)

	// today is stored: the API is not called again
	calls := fetcher.calls
	saved, err = service.UpdateSelic(context.Background(), now.Add(2*time.Hour))
	assert.Nil(t, err)
	assert.Equal(t, 0, saved)
	assert.Equal(t, calls, fetcher.calls)
}
