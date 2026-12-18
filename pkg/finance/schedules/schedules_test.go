package schedules

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// memStore is an in-memory Store with the same unique keys as the migration.
type memStore struct {
	overrides   map[string]*Override
	occurrences map[string]*Occurrence
	failFind    bool
}

func newMemStore() *memStore {
	return &memStore{overrides: map[string]*Override{}, occurrences: map[string]*Occurrence{}}
}

func overrideKey(templateId int64, year, month int) string {
	return fmt.Sprintf("%d/%d/%d", templateId, year, month)
}

func occurrenceKey(o *Occurrence) string {
	return fmt.Sprintf("%d/%d/%d/%d", o.TemplateId, o.ReferenceYear, o.ReferenceMonth, o.ReferenceDay)
}

func (m *memStore) FindOverride(_ context.Context, uid, templateId int64, year, month int) (*Override, error) {
	if m.failFind {
		return nil, errors.New("database down")
	}
	o := m.overrides[overrideKey(templateId, year, month)]
	if o == nil || o.Uid != uid {
		return nil, nil
	}
	return o, nil
}

func (m *memStore) ClaimOccurrence(_ context.Context, occ *Occurrence) (bool, error) {
	if _, ok := m.occurrences[occurrenceKey(occ)]; ok {
		return false, nil
	}
	copied := *occ
	m.occurrences[occurrenceKey(occ)] = &copied
	return true, nil
}

func (m *memStore) LinkOccurrence(_ context.Context, occ *Occurrence, transactionId int64) error {
	if o, ok := m.occurrences[occurrenceKey(occ)]; ok && o.Status == OccurrenceCreated {
		o.TransactionId = transactionId
	}
	return nil
}

func (m *memStore) ReleaseOccurrence(_ context.Context, occ *Occurrence) error {
	if o, ok := m.occurrences[occurrenceKey(occ)]; ok && o.Status == OccurrenceCreated && o.TransactionId == 0 {
		delete(m.occurrences, occurrenceKey(occ))
	}
	return nil
}

func (m *memStore) SaveOverride(_ context.Context, o *Override) error {
	m.overrides[overrideKey(o.TemplateId, o.ReferenceYear, o.ReferenceMonth)] = o
	return nil
}

func (m *memStore) ListOverrides(context.Context, int64, int, int) ([]*Override, error) {
	return nil, nil
}

func (m *memStore) DeleteOverride(context.Context, int64, int64) (bool, error) { return false, nil }

const (
	ownerUid   = int64(42)
	otherUid   = int64(43)
	salaryId   = int64(1001)
	salary     = int64(500000) // R$ 5.000,00, fictitious
	brtMinutes = int16(-180)
)

func salaryTemplate() *models.TransactionTemplate {
	return &models.TransactionTemplate{
		TemplateId:             salaryId,
		Uid:                    ownerUid,
		TemplateType:           models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE,
		Type:                   models.TRANSACTION_TYPE_INCOME,
		ScheduledFrequencyType: models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY,
		ScheduledFrequency:     "5",
		Amount:                 salary,
	}
}

// salaryTransaction builds what the base job builds for the 5th of a month, at 09:00 in Brasília.
func salaryTransaction(template *models.TransactionTemplate, year, month int) *models.Transaction {
	at := time.Date(year, time.Month(month), 5, 9, 0, 0, 0, time.FixedZone("BRT", int(brtMinutes)*60))
	return &models.Transaction{
		Uid:               template.Uid,
		Type:              models.TRANSACTION_DB_TYPE_INCOME,
		TransactionTime:   utils.GetMinTransactionTimeFromUnixTime(at.Unix()),
		TimezoneUtcOffset: brtMinutes,
		Amount:            template.Amount,
	}
}

// runMonth calls the hook like the base job and returns whether a transaction was created and its amount.
func runMonth(t *testing.T, h *Hook, template *models.TransactionTemplate, year, month int, createErr error) (bool, int64) {
	t.Helper()
	c := core.NewNullContext()
	tx := salaryTransaction(template, year, month)

	create, err := h.BeforeCreate(c, template, tx)
	if err != nil {
		t.Fatalf("BeforeCreate %d-%02d: %v", year, month, err)
	}
	if !create {
		return false, 0
	}

	if createErr == nil {
		tx.TransactionId = int64(year*100 + month)
	}
	h.AfterCreate(c, template, tx, createErr)

	return createErr == nil, tx.Amount
}

func TestOverridesApplyOnlyToTheirMonth(t *testing.T) {
	type month struct {
		year, month int
		create      bool
		amount      int64
	}

	cases := []struct {
		name      string
		overrides []*Override
		months    []month
	}{
		{
			name:   "no override: every month normal",
			months: []month{{2027, 2, true, salary}, {2027, 3, true, salary}},
		},
		{
			name:      "skip March: nothing in March, normal in April",
			overrides: []*Override{{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionSkip}},
			months:    []month{{2027, 2, true, salary}, {2027, 3, false, 0}, {2027, 4, true, salary}},
		},
		{
			name:      "change May to 5.500,00: only May changes",
			overrides: []*Override{{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 5, Action: ActionAmount, Amount: 550000}},
			months:    []month{{2027, 4, true, salary}, {2027, 5, true, 550000}, {2027, 6, true, salary}},
		},
		{
			name:      "skip December rolls into a normal January",
			overrides: []*Override{{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 12, Action: ActionSkip}},
			months:    []month{{2027, 12, false, 0}, {2028, 1, true, salary}},
		},
		{
			name:      "same month of another year is not affected",
			overrides: []*Override{{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionSkip}},
			months:    []month{{2028, 3, true, salary}},
		},
		{
			name:      "an override stored under another user does not apply",
			overrides: []*Override{{Uid: otherUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionSkip}},
			months:    []month{{2027, 3, true, salary}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			for _, o := range tc.overrides {
				_ = store.SaveOverride(context.Background(), o)
			}
			h := &Hook{Store: store}

			for _, m := range tc.months {
				created, amount := runMonth(t, h, salaryTemplate(), m.year, m.month, nil)
				if created != m.create || amount != m.amount {
					t.Fatalf("%d-%02d: created=%v amount=%d, want created=%v amount=%d", m.year, m.month, created, amount, m.create, m.amount)
				}
			}
		})
	}
}

func TestJobTwiceCreatesOnce(t *testing.T) {
	cases := []struct {
		name     string
		override *Override
	}{
		{"normal month", nil},
		{"changed month", &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 5, Action: ActionAmount, Amount: 550000}},
		{"skipped month", &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 5, Action: ActionSkip}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			if tc.override != nil {
				_ = store.SaveOverride(context.Background(), tc.override)
			}
			h := &Hook{Store: store}

			runMonth(t, h, salaryTemplate(), 2027, 5, nil)
			if created, _ := runMonth(t, h, salaryTemplate(), 2027, 5, nil); created {
				t.Fatal("second run created another transaction")
			}
			if len(store.occurrences) != 1 {
				t.Fatalf("occurrences = %d, want 1", len(store.occurrences))
			}
		})
	}
}

func TestFailedCreationCanBeRetried(t *testing.T) {
	store := newMemStore()
	h := &Hook{Store: store}

	if created, _ := runMonth(t, h, salaryTemplate(), 2027, 5, errors.New("account hidden")); created {
		t.Fatal("failed creation reported as created")
	}
	if len(store.occurrences) != 0 {
		t.Fatal("failed occurrence was kept")
	}
	if created, amount := runMonth(t, h, salaryTemplate(), 2027, 5, nil); !created || amount != salary {
		t.Fatalf("retry created=%v amount=%d", created, amount)
	}
	for _, o := range store.occurrences {
		if o.TransactionId != 202705 {
			t.Fatalf("occurrence not linked: %+v", o)
		}
	}
}

func TestOverrideIgnoredForNonMonthlyOrTransfer(t *testing.T) {
	cases := []struct {
		name   string
		modify func(*models.TransactionTemplate)
	}{
		{"weekly", func(t *models.TransactionTemplate) {
			t.ScheduledFrequencyType = models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_WEEKLY
		}},
		{"transfer", func(t *models.TransactionTemplate) { t.Type = models.TRANSACTION_TYPE_TRANSFER }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			_ = store.SaveOverride(context.Background(), &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionSkip})
			template := salaryTemplate()
			tc.modify(template)

			if created, amount := runMonth(t, &Hook{Store: store}, template, 2027, 3, nil); !created || amount != salary {
				t.Fatalf("created=%v amount=%d, want the template unchanged", created, amount)
			}
		})
	}
}

func TestLookupErrorCreatesNothing(t *testing.T) {
	store := newMemStore()
	store.failFind = true
	tx := salaryTransaction(salaryTemplate(), 2027, 3)

	create, err := (&Hook{Store: store}).BeforeCreate(core.NewNullContext(), salaryTemplate(), tx)
	if err == nil || create {
		t.Fatalf("create=%v err=%v, want no transaction and an error", create, err)
	}
}

func TestLocalDateUsesTransactionOffset(t *testing.T) {
	// 2027-03-01 01:00 UTC is still 2027-02-28 in Brasília.
	unix := time.Date(2027, 3, 1, 1, 0, 0, 0, time.UTC).Unix()
	if y, m, d := LocalDate(unix, brtMinutes); y != 2027 || m != 2 || d != 28 {
		t.Fatalf("got %d-%02d-%02d, want 2027-02-28", y, m, d)
	}
}

func TestValidate(t *testing.T) {
	base := func() *Override {
		return &Override{Uid: ownerUid, TemplateId: salaryId, ReferenceYear: 2027, ReferenceMonth: 3, Action: ActionSkip}
	}

	cases := []struct {
		name   string
		modify func(*Override)
		ok     bool
	}{
		{"skip", func(*Override) {}, true},
		{"amount", func(o *Override) { o.Action = ActionAmount; o.Amount = 550000 }, true},
		{"amount zero", func(o *Override) { o.Action = ActionAmount; o.Amount = 0 }, false},
		{"amount negative", func(o *Override) { o.Action = ActionAmount; o.Amount = -1 }, false},
		{"skip with amount", func(o *Override) { o.Amount = 100 }, false},
		{"unknown action", func(o *Override) { o.Action = "pause" }, false},
		{"month 13", func(o *Override) { o.ReferenceMonth = 13 }, false},
		{"month 0", func(o *Override) { o.ReferenceMonth = 0 }, false},
		{"year 1999", func(o *Override) { o.ReferenceYear = 1999 }, false},
		{"no template", func(o *Override) { o.TemplateId = 0 }, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := base()
			tc.modify(o)
			err := o.Validate()
			if tc.ok != (err == nil) {
				t.Fatalf("Validate() = %v, want ok=%v", err, tc.ok)
			}
		})
	}
}

type fakeLookup map[int64]*models.TransactionTemplate

// GetTemplate filters by user like the base service.
func (f fakeLookup) GetTemplate(_ context.Context, uid, templateId int64) (*models.TransactionTemplate, error) {
	t := f[templateId]
	if t == nil || t.Uid != uid {
		return nil, errors.New("template not found")
	}
	return t, nil
}

func TestAddOverride(t *testing.T) {
	weekly := salaryTemplate()
	weekly.TemplateId = 2001
	weekly.ScheduledFrequencyType = models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_WEEKLY

	transfer := salaryTemplate()
	transfer.TemplateId = 2002
	transfer.Type = models.TRANSACTION_TYPE_TRANSFER

	othersSalary := salaryTemplate()
	othersSalary.TemplateId = 2003
	othersSalary.Uid = otherUid

	normal := salaryTemplate()
	normal.TemplateId = 2004
	normal.TemplateType = models.TRANSACTION_TEMPLATE_TYPE_NORMAL

	lookup := fakeLookup{salaryId: salaryTemplate(), 2001: weekly, 2002: transfer, 2003: othersSalary, 2004: normal}

	cases := []struct {
		name       string
		templateId int64
		action     string
		amount     int64
		want       error
	}{
		{"skip own monthly salary", salaryId, ActionSkip, 0, nil},
		{"change own monthly salary", salaryId, ActionAmount, 550000, nil},
		{"another user's template", 2003, ActionSkip, 0, ErrTemplateNotFound},
		{"missing template", 9999, ActionSkip, 0, ErrTemplateNotFound},
		{"weekly template", 2001, ActionSkip, 0, ErrNotMonthly},
		{"transfer template", 2002, ActionSkip, 0, ErrNotMonthly},
		{"normal (not scheduled) template", 2004, ActionSkip, 0, ErrNotMonthly},
		{"invalid amount", salaryId, ActionAmount, 0, ErrInvalidOverride},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			o := &Override{Uid: ownerUid, TemplateId: tc.templateId, ReferenceYear: 2027, ReferenceMonth: 3, Action: tc.action, Amount: tc.amount}

			err := AddOverride(context.Background(), store, lookup, o)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if saved := len(store.overrides) == 1; saved != (tc.want == nil) {
				t.Fatalf("saved = %v, want %v", saved, tc.want == nil)
			}
		})
	}
}
