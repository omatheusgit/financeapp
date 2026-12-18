package cards

import "time"

// Period is the purchase window and the due date of one statement, in the user's time zone.
type Period struct {
	// Start is the first instant of the day after the previous closing date (inclusive).
	Start time.Time
	// End is the last second of the closing date (inclusive).
	End time.Time
	// Closing is the closing date at 00:00.
	Closing time.Time
	// Due is the due date at 00:00.
	Due time.Time
}

// dayInMonth returns year/month/day at 00:00 in loc, clamping the day to the last day of short months.
func dayInMonth(year int, month time.Month, day int, loc *time.Location) time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	last := first.AddDate(0, 1, -1).Day()

	if day > last {
		day = last
	}

	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}

// closingDate returns the closing date of the statement due in year/month.
// When the closing day comes before the due day, the statement closes in the same month;
// otherwise (closing day after due day, e.g. closes on 25, due on 5) it closes in the previous month.
// The decision uses the configured days, not the clamped ones, so consecutive statements always
// close in consecutive months.
func closingDate(closingDay, dueDay, year int, month time.Month, loc *time.Location) time.Time {
	ref := time.Date(year, month, 1, 0, 0, 0, 0, loc)

	if closingDay >= dueDay {
		ref = ref.AddDate(0, -1, 0)
	}

	return dayInMonth(ref.Year(), ref.Month(), closingDay, loc)
}

// StatementPeriod returns the period of the statement due in year/month (the reference month).
func StatementPeriod(closingDay, dueDay, year int, month time.Month, loc *time.Location) Period {
	closing := closingDate(closingDay, dueDay, year, month, loc)
	prevRef := time.Date(year, month, 1, 0, 0, 0, 0, loc).AddDate(0, -1, 0)
	prevClosing := closingDate(closingDay, dueDay, prevRef.Year(), prevRef.Month(), loc)

	return Period{
		Start:   prevClosing.AddDate(0, 0, 1),
		End:     closing.AddDate(0, 0, 1).Add(-time.Second),
		Closing: closing,
		Due:     dayInMonth(year, month, dueDay, loc),
	}
}

// StatusAt returns the status of a statement that is not paid: open until the end of the closing
// date, closed after it.
func (p Period) StatusAt(now time.Time) string {
	if now.After(p.End) {
		return StatusClosed
	}

	return StatusOpen
}

// OverdueAt reports whether an unpaid statement is past its due date (the due day itself is not late).
func (p Period) OverdueAt(now time.Time) bool {
	return !now.Before(p.Due.AddDate(0, 0, 1))
}
