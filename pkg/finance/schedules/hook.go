package schedules

import (
	"context"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// Store keeps overrides and occurrences.
type Store interface {
	// FindOverride returns the override of one template in one month, or nil.
	FindOverride(ctx context.Context, uid, templateId int64, year, month int) (*Override, error)
	// ClaimOccurrence inserts the occurrence; it returns false when the same template, year,
	// month and day was already recorded (the unique key is the real guard).
	ClaimOccurrence(ctx context.Context, occ *Occurrence) (bool, error)
	// LinkOccurrence stores the transaction created for a claimed occurrence.
	LinkOccurrence(ctx context.Context, occ *Occurrence, transactionId int64) error
	// ReleaseOccurrence removes a claimed occurrence whose transaction failed, so a later run may retry.
	ReleaseOccurrence(ctx context.Context, occ *Occurrence) error
	// SaveOverride inserts the override, replacing an existing one for the same template and month.
	SaveOverride(ctx context.Context, o *Override) error
	// ListOverrides returns the overrides of a user from the given month on.
	ListOverrides(ctx context.Context, uid int64, fromYear, fromMonth int) ([]*Override, error)
	// DeleteOverride removes one override of the user; false when it does not exist.
	DeleteOverride(ctx context.Context, uid, overrideId int64) (bool, error)
}

// Hook is called by the base scheduled transaction job (services.ScheduledTransactionHook).
type Hook struct {
	Store Store
	Now   func() time.Time
}

// occurrenceFor returns the occurrence key of a transaction built from a template.
func occurrenceFor(template *models.TransactionTemplate, transaction *models.Transaction) *Occurrence {
	year, month, day := LocalDate(utils.GetUnixTimeFromTransactionTime(transaction.TransactionTime), transaction.TimezoneUtcOffset)

	return &Occurrence{
		Uid:            template.Uid,
		TemplateId:     template.TemplateId,
		ReferenceYear:  year,
		ReferenceMonth: month,
		ReferenceDay:   day,
	}
}

// supportsOverride reports whether month overrides apply to the template.
func supportsOverride(template *models.TransactionTemplate) bool {
	return template.TemplateType == models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE &&
		template.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_MONTHLY &&
		(template.Type == models.TRANSACTION_TYPE_INCOME || template.Type == models.TRANSACTION_TYPE_EXPENSE)
}

// BeforeCreate records the occurrence and applies the month override. It returns false when the
// transaction must not be created: the month is skipped or the occurrence already exists.
func (h *Hook) BeforeCreate(c core.Context, template *models.TransactionTemplate, transaction *models.Transaction) (bool, error) {
	occ := occurrenceFor(template, transaction)

	var override *Override
	if supportsOverride(template) {
		var err error
		override, err = h.Store.FindOverride(c, template.Uid, template.TemplateId, occ.ReferenceYear, occ.ReferenceMonth)
		if err != nil {
			return false, err
		}
	}

	decision := Decide(transaction.Amount, override)

	occ.Status = OccurrenceCreated
	occ.Amount = decision.Amount
	if !decision.Create {
		occ.Status = OccurrenceSkipped
		occ.Amount = 0
	}
	occ.CreatedUnixTime = h.now().Unix()

	claimed, err := h.Store.ClaimOccurrence(c, occ)
	if err != nil {
		return false, err
	}

	if !claimed {
		log.Debugf(c, "[schedules.BeforeCreate] template \"id:%d\" already handled %04d-%02d-%02d", template.TemplateId, occ.ReferenceYear, occ.ReferenceMonth, occ.ReferenceDay)
		return false, nil
	}

	if !decision.Create {
		log.Infof(c, "[schedules.BeforeCreate] template \"id:%d\" skipped in %04d-%02d by override", template.TemplateId, occ.ReferenceYear, occ.ReferenceMonth)
		return false, nil
	}

	transaction.Amount = decision.Amount
	return true, nil
}

// AfterCreate links the created transaction to its occurrence, or releases the occurrence when
// creation failed.
func (h *Hook) AfterCreate(c core.Context, template *models.TransactionTemplate, transaction *models.Transaction, createErr error) {
	occ := occurrenceFor(template, transaction)

	if createErr != nil {
		if err := h.Store.ReleaseOccurrence(c, occ); err != nil {
			log.Errorf(c, "[schedules.AfterCreate] cannot release occurrence of template \"id:%d\", because %s", template.TemplateId, err.Error())
		}
		return
	}

	if err := h.Store.LinkOccurrence(c, occ, transaction.TransactionId); err != nil {
		log.Errorf(c, "[schedules.AfterCreate] cannot link transaction \"id:%d\" to template \"id:%d\", because %s", transaction.TransactionId, template.TemplateId, err.Error())
	}
}

func (h *Hook) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}

	return time.Now()
}

// Default is wired into the base job by cmd/webserver.go.
var Default = &Hook{Store: XormStore{}}
