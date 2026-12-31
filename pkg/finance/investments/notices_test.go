package investments

import (
	"testing"
	"time"
)

func TestNoticeStep(t *testing.T) {
	cases := []struct {
		maturity, today string
		days, step      int
	}{
		{"2027-03-31", "2027-02-28", 31, 0},
		{"2027-03-31", "2027-03-01", 30, 30},
		{"2027-03-31", "2027-03-23", 8, 30},
		{"2027-03-31", "2027-03-24", 7, 7},
		{"2027-03-31", "2027-03-31", 0, 7},
		{"2027-03-31", "2027-04-01", -1, 0},
		{"2027-01-05", "2026-12-31", 5, 7},
		{"", "2027-03-01", 0, 0},
	}

	for _, c := range cases {
		if days, step := noticeStep(c.maturity, c.today); days != c.days || step != c.step {
			t.Errorf("noticeStep(%q, %q) = %d, %d; want %d, %d", c.maturity, c.today, days, step, c.days, c.step)
		}
	}
}

func TestMaturityNotices(t *testing.T) {
	b := startBase(t)
	view := b.cdb(0, 100_00, 0, "")
	id := view.AccountId

	day := func(offset int) time.Time { return b.now.AddDate(0, 0, offset) }
	maturity := day(30).Format("2006-01-02")
	modify := func(date string) {
		t.Helper()
		details := view.Details
		details.MaturityDate = date
		if _, err := Default.Modify(b.c, b.uid, id, view.Name, details, brt); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(offset, step int) {
		t.Helper()
		got, err := Default.Notices(b.c, b.uid, day(offset))
		if err != nil {
			t.Fatal(err)
		}
		if step == 0 {
			if len(got) != 0 {
				t.Fatalf("day %d: want no notice, got %+v", offset, got)
			}
			return
		}
		if len(got) != 1 || got[0].Step != step || got[0].Value != 100_00 || got[0].AccountId != id {
			t.Fatalf("day %d: want step %d, got %+v", offset, step, got)
		}
	}
	dismiss := func(date string, step int) error { return Default.DismissNotice(b.c, b.uid, id, date, step) }

	expect(0, 0) // no maturity date
	modify(maturity)
	expect(-1, 0)
	expect(0, 30)
	expect(1, 30) // stays until dismissed
	if err := dismiss(maturity, 30); err != nil {
		t.Fatal(err)
	}
	expect(1, 0)
	expect(23, 7) // the last step warns once more
	if err := dismiss(maturity, 7); err != nil {
		t.Fatal(err)
	}
	if err := dismiss(maturity, 30); err != nil { // a stale screen
		t.Fatal(err)
	}
	expect(23, 0)
	expect(22, 0) // a device still on the earlier day

	// Another date warns again, also after editing other details.
	other := day(29).Format("2006-01-02")
	modify(other)
	expect(0, 30)
	modify(other)
	if err := dismiss(other, 30); err != nil {
		t.Fatal(err)
	}
	modify(other)
	expect(0, 0)

	for _, c := range []struct {
		date string
		step int
	}{{maturity, 30}, {other, 8}, {"", 7}} {
		if err := dismiss(c.date, c.step); err == nil {
			t.Errorf("dismiss(%q, %d) must fail", c.date, c.step)
		}
	}
	if err := Default.DismissNotice(b.c, b.uid+1, id, other, 7); err == nil {
		t.Error("another user must not dismiss")
	}
}
