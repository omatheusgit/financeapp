package savings

import (
	"context"
	"math/big"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
)

// Ipca reads the stored monthly IPCA (pkg/finance/rates). Optional on Service.
type Ipca interface {
	// MonthlyIpca returns the IPCA months between two dates (dated the 1st), oldest first.
	MonthlyIpca(ctx context.Context, from, to time.Time) ([]rates.Rate, error)
	// LatestIpca returns the newest stored month, nil when there is none.
	LatestIpca(ctx context.Context) (*rates.Rate, error)
}

// Inflation compares what a box pays with the inflation (IPCA), for the newest month the IBGE has
// published and for the 12 months ending there. Yields are the gross rate of the box (before
// tax, independent of the balance): the box rate compounded over the business days of the
// period. Percentages are rates, not money, so they are float64. A part that cannot be computed
// (rates missing, fewer than 12 IPCA months) is left out.
type Inflation struct {
	// Month is the newest IPCA month ("2026-11").
	Month string `json:"month"`
	// MonthYield and MonthIpca are percentages for that month.
	MonthYield float64 `json:"monthYield"`
	MonthIpca  float64 `json:"monthIpca"`
	// AboveMonth: the box paid more than the inflation of the month.
	AboveMonth bool `json:"aboveMonth"`
	// Has12 tells whether the 12-month figures are set.
	Has12 bool `json:"has12"`
	// Yield12 and Ipca12 are percentages accumulated over the 12 months ending at Month.
	Yield12 float64 `json:"yield12"`
	Ipca12  float64 `json:"ipca12"`
	Above12 bool    `json:"above12"`
}

// compoundBox returns the gross yield of a box over [from, to] (inclusive) as a fraction, and
// false when the stored CDI does not cover the period (last day within slack of the end).
func compoundBox(ctx context.Context, r Rates, box *Box, from, to time.Time) (float64, bool, error) {
	if followsSavingsRule(box) {
		return compoundSavings(ctx, r, from, to)
	}

	days, err := r.DailyCdi(ctx, from, to)
	if err != nil || len(days) == 0 {
		return 0, false, err
	}
	if days[len(days)-1].Date().Before(to.AddDate(0, 0, -rateSlackDays)) {
		return 0, false, nil
	}

	factor := new(big.Float).SetPrec(precision).SetInt64(1)
	one := new(big.Float).SetPrec(precision).SetInt64(1)
	for _, day := range days {
		rate := DailyRate(box, day)
		if rate == nil {
			return 0, false, nil
		}
		factor.Mul(factor, new(big.Float).SetPrec(precision).Add(one, rate))
	}

	f, _ := factor.Float64()
	return f - 1, true, nil
}

// compoundSavings compounds the poupança rate of the periods that start on the 1st of each month.
func compoundSavings(ctx context.Context, r Rates, from, to time.Time) (float64, bool, error) {
	list, err := r.SavingsRates(ctx, from, to)
	if err != nil {
		return 0, false, err
	}

	factor, months := 1.0, 0
	for _, rate := range list {
		if rate.Date().Day() == 1 {
			factor *= 1 + float64(rate.ValueE8)/rates.Scale/100
			months++
		}
	}
	if months == 0 || months < (to.Year()-from.Year())*12+int(to.Month()-from.Month())+1 {
		return 0, false, nil
	}

	return factor - 1, true, nil
}

// InflationFor builds the comparison of a box with the IPCA; nil when it cannot be built.
func (s *Service) InflationFor(ctx context.Context, box *Box) (*Inflation, error) {
	if s.Ipca == nil || s.Rates == nil || box.YieldKind == YieldNone {
		return nil, nil
	}

	latest, err := s.Ipca.LatestIpca(ctx)
	if err != nil || latest == nil {
		return nil, err
	}

	month := latest.Date()
	monthEnd := month.AddDate(0, 1, -1)
	out := &Inflation{Month: latest.RateDate, MonthIpca: float64(latest.ValueE8) / rates.Scale}

	y, ok, err := compoundBox(ctx, s.Rates, box, month, monthEnd)
	if err != nil || !ok {
		return nil, err
	}
	out.MonthYield = y * 100
	out.AboveMonth = out.MonthYield > out.MonthIpca

	start := month.AddDate(0, -11, 0)
	months, err := s.Ipca.MonthlyIpca(ctx, start, month)
	if err != nil {
		return nil, err
	}
	if len(months) == 12 {
		y12, ok, err := compoundBox(ctx, s.Rates, box, start, monthEnd)
		if err != nil {
			return nil, err
		}
		if ok {
			acc := 1.0
			for _, m := range months {
				acc *= 1 + float64(m.ValueE8)/rates.Scale/100
			}
			out.Has12, out.Yield12, out.Ipca12 = true, y12*100, (acc-1)*100
			out.Above12 = out.Yield12 > out.Ipca12
		}
	}

	return out, nil
}
