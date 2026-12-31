package investments

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/finance/taxrules"
)

// The steps of a maturity notice, in days before the maturity date.
const (
	NoticeFirstDays = 30
	NoticeLastDays  = 7
)

// Notice says that the money of a holding matures soon. It stays until the owner dismisses it or
// the maturity day passes.
type Notice struct {
	AccountId    int64  `json:"accountId,string"`
	Name         string `json:"name"`
	Currency     string `json:"currency"`
	Value        int64  `json:"value"`
	MaturityDate string `json:"maturityDate"`
	// Days left until the maturity date, 0 on the day.
	Days int `json:"days"`
	// Step is NoticeFirstDays or NoticeLastDays: each one is dismissed on its own.
	Step int `json:"step"`
}

// noticeStep returns the days left and the step of a maturity date seen on today ("YYYY-MM-DD"),
// with step 0 when there is nothing to say.
func noticeStep(maturityDate, today string) (days, step int) {
	maturity, err := time.Parse(taxrules.DateLayout, maturityDate)
	if err != nil {
		return 0, 0
	}
	start, err := time.Parse(taxrules.DateLayout, today)
	if err != nil {
		return 0, 0
	}

	days = int(maturity.Sub(start).Hours() / 24)
	switch {
	case days < 0 || days > NoticeFirstDays:
		return days, 0
	case days > NoticeLastDays:
		return days, NoticeFirstDays
	default:
		return days, NoticeLastDays
	}
}

// noticeKey is what a dismissal stores. It carries the date, so a new maturity date warns again.
func noticeKey(maturityDate string, step int) string {
	return maturityDate + "/" + strconv.Itoa(step)
}

// Notices returns the maturity notices of now not yet dismissed, the nearest first. A holding
// without money says nothing.
func (s *Service) Notices(ctx context.Context, uid int64, now time.Time) ([]Notice, error) {
	views, err := s.List(ctx, uid)
	if err != nil {
		return nil, err
	}

	today := now.Format(taxrules.DateLayout)
	notices := []Notice{}
	for _, v := range views {
		days, step := noticeStep(v.MaturityDate, today)
		// Dismissing the last step covers the first one, which a client in an earlier time zone
		// could still be in.
		if step == 0 || v.Value <= 0 || v.MaturitySeen == noticeKey(v.MaturityDate, step) ||
			v.MaturitySeen == noticeKey(v.MaturityDate, NoticeLastDays) {
			continue
		}
		notices = append(notices, Notice{AccountId: v.AccountId, Name: v.Name, Currency: v.Currency, Value: v.Value,
			MaturityDate: v.MaturityDate, Days: days, Step: step})
	}

	slices.SortStableFunc(notices, func(a, b Notice) int { return strings.Compare(a.MaturityDate, b.MaturityDate) })

	return notices, nil
}

// DismissNotice records that the owner saw the notice of a step of a maturity date. A late
// dismissal of the first step never brings back the last one.
func (s *Service) DismissNotice(ctx context.Context, uid, accountId int64, maturityDate string, step int) error {
	holding, _, err := s.load(ctx, uid, accountId)
	if err != nil {
		return err
	}
	if holding.MaturityDate == "" || holding.MaturityDate != maturityDate ||
		(step != NoticeFirstDays && step != NoticeLastDays) {
		return invalid("maturityDate or step is invalid")
	}
	if holding.MaturitySeen == noticeKey(maturityDate, NoticeLastDays) {
		return nil
	}

	return s.Store.MarkMaturitySeen(ctx, uid, accountId, noticeKey(maturityDate, step))
}
