package investments

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

type fakeMarket struct {
	cdi, selic, savings *rates.Rate
	ipca                []rates.Rate
}

func (f fakeMarket) LatestCdi(context.Context) (*rates.Rate, error)     { return f.cdi, nil }
func (f fakeMarket) LatestSelic(context.Context) (*rates.Rate, error)   { return f.selic, nil }
func (f fakeMarket) LatestSavings(context.Context) (*rates.Rate, error) { return f.savings, nil }
func (f fakeMarket) LatestIpca(context.Context) (*rates.Rate, error) {
	if len(f.ipca) == 0 {
		return nil, nil
	}
	return &f.ipca[len(f.ipca)-1], nil
}
func (f fakeMarket) MonthlyIpca(_ context.Context, from, to time.Time) ([]rates.Rate, error) {
	var out []rates.Rate
	for _, r := range f.ipca {
		if !r.Date().Before(from) && !r.Date().After(to) {
			out = append(out, r)
		}
	}
	return out, nil
}

// 0.050788% a day is 13.65% a year.
var testCdi = &rates.Rate{RateDate: "2026-12-29", ValueE8: 5_078_800}

func ipcaMonthsOf(n int) []rates.Rate {
	var out []rates.Rate
	for i := range n {
		month := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC).AddDate(0, i, 0)
		out = append(out, rates.Rate{RateDate: month.Format(rates.DateLayout), ValueE8: 50_000_000}) // 0.5%
	}
	return out
}

func TestMarket(t *testing.T) {
	view, err := Market(context.Background(), fakeMarket{
		cdi:     testCdi,
		selic:   &rates.Rate{RateDate: "2026-12-31", ValueE8: 1_375_000_000},
		savings: &rates.Rate{RateDate: "2026-12-30", ValueE8: 67_000_000},
		ipca:    ipcaMonthsOf(12),
	})
	assert.Nil(t, err)
	assert.Len(t, view.Rates, 4)
	assert.Equal(t, OfficialRate{Key: RateSelic, ValueE8: 1_375_000_000, Date: "2026-12-31"}, view.Rates[0])
	assert.Equal(t, RateCdi, view.Rates[1].Key)
	assert.InDelta(t, 13.65, float64(view.Rates[1].ValueE8)/rates.Scale, 0.005)
	assert.Equal(t, "2026-11-01", view.Rates[2].Date)
	assert.InDelta(t, 6.1678, float64(view.Rates[2].ValueE8)/rates.Scale, 0.0001)
	assert.Equal(t, int64(67_000_000), view.Rates[3].ValueE8)
}

func TestMarketLeavesOutWhatIsMissing(t *testing.T) {
	view, err := Market(context.Background(), fakeMarket{ipca: ipcaMonthsOf(11)})
	assert.Nil(t, err)
	assert.Empty(t, view.Rates)
}

func TestCompare(t *testing.T) {
	cases := []struct {
		name         string
		today        string
		days         int
		cdbIr, lciIr int
		cdbIof       int
	}{
		{"one year, LCI bought in 2026 is exempt", "2026-12-31", 365, 1750, 0, 0},
		{"one year, LCI bought from 2027 pays 5%", "2027-01-01", 365, 1750, 500, 0},
		{"180 days", "2027-01-01", 180, 2250, 500, 0},
		{"over two years", "2027-01-01", 721, 1500, 500, 0},
		{"before 30 days there is IOF", "2027-01-01", 10, 2250, 500, 66},
	}

	for _, c := range cases {
		today, _ := time.Parse(rates.DateLayout, c.today)
		got, err := Compare(context.Background(), fakeMarket{cdi: testCdi}, CompareInput{Amount: 1_000_000, Days: c.days, CdbBp: 11000, LciBp: 9000}, today)
		assert.Nil(t, err, c.name)
		assert.Equal(t, c.cdbIr, got.Cdb.IrRateBp, c.name)
		assert.Equal(t, c.lciIr, got.Lci.IrRateBp, c.name)
		assert.Equal(t, c.cdbIof, got.Cdb.IofPercent, c.name)
		for _, o := range []Offer{got.Cdb, got.Lci} {
			assert.Equal(t, o.Gross-o.Iof-o.Ir, o.Yield, c.name)
			assert.Equal(t, 1_000_000+o.Yield, o.Total, c.name)
		}
	}
}

// R$ 10,000.00 for a year at 100% of the CDI earns the yearly CDI: 252 business days.
func TestCompareGrossYield(t *testing.T) {
	today := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	got, err := Compare(context.Background(), fakeMarket{cdi: testCdi}, CompareInput{Amount: 1_000_000, Days: 365, CdbBp: 10000, LciBp: 10000}, today)
	assert.Nil(t, err)
	assert.Equal(t, int64(136_500), got.Cdb.Gross)
	assert.Equal(t, int64(23_888), got.Cdb.Ir)
	assert.Equal(t, int64(112_612), got.Cdb.Yield)
	assert.Equal(t, int64(6_825), got.Lci.Ir)
}

func TestCompareRejects(t *testing.T) {
	today := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	good := CompareInput{Amount: 100, Days: 30, CdbBp: 10000, LciBp: 9000}

	_, err := Compare(context.Background(), fakeMarket{}, good, today)
	assert.Equal(t, ErrNoRate, err)

	for _, bad := range []func(*CompareInput){
		func(in *CompareInput) { in.Amount = 0 },
		func(in *CompareInput) { in.Days = maxCompareDays + 1 },
		func(in *CompareInput) { in.CdbBp = maxCdiPercentBp + 1 },
		func(in *CompareInput) { in.LciBp = 0 },
	} {
		in := good
		bad(&in)
		_, err := Compare(context.Background(), fakeMarket{cdi: testCdi}, in, today)
		assert.Equal(t, errs.ErrParameterInvalid, err)
	}
}
