package savings

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
)

// LotTaxes returns each open lot with its estimated yield (gains, same order; nil means none)
// and the IOF and income tax on redeeming it today, plus the totals. Each deposit counts as a
// title issued on the deposit date (ADR-0006), which decides the income tax of LCI and LCA.
func LotTaxes(box *Box, lots []Lot, gains []int64, now time.Time) ([]LotView, Redemption) {
	views := make([]LotView, 0, len(lots))
	var total Redemption

	for i, l := range lots {
		var gain int64
		if i < len(gains) {
			gain = gains[i]
		}

		tax := taxrules.Compute(box.TaxKind, time.Unix(l.UnixTime, 0).In(now.Location()), now, gain)
		net := l.Remaining + gain - tax.Iof - tax.Ir
		views = append(views, LotView{Lot: l, Gain: gain, Tax: tax, Net: net})

		total.Gain += gain
		total.Iof += tax.Iof
		total.Ir += tax.Ir
		total.Net += net
	}

	return views, total
}

// UnderIof returns how much of the open lots is still inside the 30 IOF days, and the date the
// newest of them leaves it, when the whole amount is free of IOF ("" when none is).
func UnderIof(box *Box, lots []Lot, now time.Time) (int64, string) {
	var amount int64
	freeDate := ""

	for _, l := range lots {
		if l.Remaining <= 0 {
			continue
		}
		tax := taxrules.Compute(box.TaxKind, time.Unix(l.UnixTime, 0).In(now.Location()), now, 0)
		if tax.IofPercent == 0 {
			continue
		}
		amount += l.Remaining
		if tax.IofFreeDate > freeDate {
			freeDate = tax.IofFreeDate
		}
	}

	return amount, freeDate
}
