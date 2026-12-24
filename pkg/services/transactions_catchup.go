package services

import (
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// financeapp: the base only creates a scheduled transaction if the server is running at its time,
// which a home computer often is not.

// scheduledCatchUpWindow is how far back a missed scheduled transaction is still created.
const scheduledCatchUpWindow = 92 * 24 * time.Hour

// scheduledCatchUpDelay leaves the latest times to the regular job.
const scheduledCatchUpDelay = 15 * time.Minute

// saveScheduledTransaction creates a transaction built from a scheduled template, unless the hook
// says it must not be created. It returns whether it was created.
func (s *TransactionService) saveScheduledTransaction(c core.Context, template *models.TransactionTemplate, transaction *models.Transaction, tagIds []int64) (bool, error) {
	if ScheduledTransactionHookInstance != nil {
		create, err := ScheduledTransactionHookInstance.BeforeCreate(c, template, transaction)

		if err != nil || !create {
			return false, err
		}
	}

	err := s.CreateTransaction(c, transaction, tagIds, nil)

	if ScheduledTransactionHookInstance != nil {
		ScheduledTransactionHookInstance.AfterCreate(c, template, transaction, err)
	}

	return err == nil, err
}

// CatchUpScheduledTransactions creates the missed transactions of every scheduled template. A time
// before the template was last saved is never filled in, so a new or edited schedule does not
// create transactions in the past. The hook is what keeps a date from being created twice, so
// without it nothing is done.
func (s *TransactionService) CatchUpScheduledTransactions(c core.Context, currentUnixTime int64) error {
	if ScheduledTransactionHookInstance == nil {
		return nil
	}

	now := time.Unix(currentUnixTime, 0).UTC()
	latest := now.Add(-scheduledCatchUpDelay)

	for i := 0; i < s.UserDataDBCount(); i++ {
		var templates []*models.TransactionTemplate
		err := s.UserDataDBByIndex(i).NewSession(c).Where("deleted=? AND template_type=?", false, models.TRANSACTION_TEMPLATE_TYPE_SCHEDULE).Find(&templates)

		if err != nil {
			return err
		}

		for _, template := range templates {
			s.catchUpTemplate(c, template, now.Add(-scheduledCatchUpWindow), latest)
		}
	}

	return nil
}

func (s *TransactionService) catchUpTemplate(c core.Context, template *models.TransactionTemplate, from, latest time.Time) {
	if saved := time.Unix(max(template.CreatedUnixTime, template.UpdatedUnixTime), 0).UTC(); saved.After(from) {
		from = saved
	}

	if template.ScheduledFrequencyType == models.TRANSACTION_SCHEDULE_FREQUENCY_TYPE_DISABLED || template.ScheduledFrequency == "" {
		return
	}

	frequencyValues, err := utils.StringArrayToInt64Array(strings.Split(template.ScheduledFrequency, ","))

	if err != nil {
		return
	}

	location := time.FixedZone("Template Timezone", int(template.ScheduledTimezoneUtcOffset)*60)

	if loaded, err := time.LoadLocation(template.ScheduledTimezoneName); template.ScheduledTimezoneName != "" && err == nil {
		location = loaded
	}

	for day := from.Truncate(24 * time.Hour); !day.After(latest); day = day.AddDate(0, 0, 1) {
		slot := day.Add(time.Duration(template.ScheduledAt) * time.Minute)

		if !slot.After(from) || slot.After(latest) {
			continue
		}

		// Checked here first, so that the builder does not log every date without a transaction.
		at := utils.GetScheduledTransactionFinalTime(day.Unix(), template.ScheduledAt, template.CreatedUnixTime, location)

		if at == nil || !template.IsScheduledOnDate(*at, frequencyValues) ||
			(template.ScheduledStartTime != nil && *template.ScheduledStartTime > at.Unix()) ||
			(template.ScheduledEndTime != nil && *template.ScheduledEndTime < at.Unix()) {
			continue
		}

		transaction, tagIds := s.createTransactionByScheduledTransactionTemplate(c, template, slot, day.Unix())

		if transaction == nil {
			continue
		}

		created, err := s.saveScheduledTransaction(c, template, transaction, tagIds)

		if err != nil {
			log.Errorf(c, "[transactions.CatchUpScheduledTransactions] transaction template \"id:%d\" failed to create missed transaction, because %s", template.TemplateId, err.Error())
		} else if created {
			log.Infof(c, "[transactions.CatchUpScheduledTransactions] transaction template \"id:%d\" has created the missed transaction \"id:%d\"", template.TemplateId, transaction.TransactionId)
		}
	}
}
