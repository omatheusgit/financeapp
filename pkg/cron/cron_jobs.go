package cron

import (
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/finance/idempotency"
	"github.com/mayswind/ezbookkeeping/pkg/finance/installments"
	"github.com/mayswind/ezbookkeeping/pkg/finance/rates"
	"github.com/mayswind/ezbookkeeping/pkg/finance/savings"
	"github.com/mayswind/ezbookkeeping/pkg/finance/schedules"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// RemoveExpiredTokensJob represents the cron job which periodically remove expired user tokens from the database
var RemoveExpiredTokensJob = &CronJob{
	Name:        "RemoveExpiredTokens",
	Description: "Periodically remove expired user tokens and old idempotency keys from the database.",
	Period: CronJobFixedHourPeriod{
		Hour: 0,
	},
	Run: func(c *core.CronContext) error {
		err := services.Tokens.DeleteAllExpiredTokens(c)

		if err != nil {
			return err
		}

		// financeapp: purge idempotency keys older than 30 days (issue #175)
		return idempotency.PurgeAll(c, time.Now())
	},
}

// CreateScheduledTransactionJob represents the cron job which periodically create transaction by scheduled transaction template
var CreateScheduledTransactionJob = &CronJob{
	Name:        "CreateScheduledTransaction",
	Description: "Periodically create transaction by scheduled transaction template.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 0,
	},
	Run: func(c *core.CronContext) error {
		return services.Transactions.CreateScheduledTransactions(c, time.Now().Unix(), c.GetInterval())
	},
}

// CatchUpScheduledTransactionJob creates the scheduled transactions whose time passed while the
// server was off or asleep. It only runs with the guard of pkg/finance/schedules.
var CatchUpScheduledTransactionJob = &CronJob{
	Name:        "CatchUpScheduledTransactions",
	Description: "Periodically create scheduled transactions missed while the server was off.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 15,
	},
	Run: func(c *core.CronContext) error {
		return services.Transactions.CatchUpScheduledTransactions(c, time.Now().Unix())
	},
}

// CreateDueInstallmentsJob represents the cron job which periodically creates due installments (prototype, issue #11)
var CreateDueInstallmentsJob = &CronJob{
	Name:        "CreateDueInstallments",
	Description: "Periodically create due installments of installment plans.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 30,
	},
	Run: func(c *core.CronContext) error {
		return installments.RunJob(c)
	},
}

// UpdateInterestRatesJob represents the cron job which keeps the official CDI rates up to date (issue #90).
// It runs often but calls the Central Bank API at most every 3 hours, and only when a business day is missing.
var UpdateInterestRatesJob = &CronJob{
	Name:        "UpdateInterestRates",
	Description: "Periodically fetch new official CDI rates from the Central Bank of Brazil.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 45,
	},
	Run: func(c *core.CronContext) error {
		return rates.RunJob(c)
	},
}

// CloseSavingsMonthsJob closes the finished months of every savings box (what each box yielded in
// the month: confirmed plus CDI estimate). Running it again adds nothing.
var CloseSavingsMonthsJob = &CronJob{
	Name:        "CloseSavingsMonths",
	Description: "Periodically record the yield of finished months of savings boxes.",
	Period: CronJobEvery15MinutesPeriod{
		Second: 50,
	},
	Run: func(c *core.CronContext) error {
		return savings.RunMonthJob(c)
	},
}

// registerFinanceHooks wires the finance modules into the base jobs. It runs for every path that
// builds the cron container (web server and the "cron run" CLI command), so scheduled transactions
// always get the month overrides and the idempotency guard of pkg/finance/schedules (issue #77).
func registerFinanceHooks() {
	services.ScheduledTransactionHookInstance = schedules.Default
}
