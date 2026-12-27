package cards

import (
	"context"
	"time"
)

// StatementHolding returns the statement of a card whose purchase period holds the instant at, in
// the time zone of at. It returns nil when the card has no closing and due day. Hidden cards count.
func (s *Service) StatementHolding(ctx context.Context, uid, accountId int64, at, now time.Time) (*StatementView, error) {
	settings, err := s.Store.GetSettings(ctx, uid, accountId)
	if err != nil || settings == nil {
		return nil, err
	}

	// A statement is due in the month of its closing date or in the next one.
	first := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, at.Location())
	for i := 0; i < 3; i++ {
		ref := first.AddDate(0, i, 0)
		period := StatementPeriod(settings.ClosingDay, settings.DueDay, ref.Year(), ref.Month(), at.Location())

		if at.Before(period.Start) || at.After(period.End) {
			continue
		}

		view, _, _, err := s.statementView(ctx, uid, settings, ref.Year(), int(ref.Month()), now, at.Location())
		return view, err
	}

	return nil, nil
}
