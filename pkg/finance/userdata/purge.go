// Package userdata handles what spans the finance modules of one user: erasing it with the rest of
// the data and keeping accounts and categories that are still in use.
package userdata

import (
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
)

// tables are the finance tables holding data of a user. A new one must be added here or to
// keptTables (TestEveryFinanceTableIsClassified).
var tables = []string{
	"finance_account_profile",
	"finance_achievement_result",
	"finance_achievement_seen",
	"finance_card_settings",
	"finance_card_statement",
	"finance_category_limit",
	"finance_company_account",
	"finance_goal",
	"finance_goal_contribution",
	"finance_idempotency_key",
	"finance_installment_entry",
	"finance_installment_plan",
	"finance_investment_dividends",
	"finance_investment_events",
	"finance_investment_holdings",
	"finance_loan",
	"finance_loan_event",
	"finance_loan_split",
	"finance_recurring_bill",
	"finance_recurring_bill_occurrence",
	"finance_reserve_settings",
	"finance_saving_target",
	"finance_savings_box",
	"finance_savings_check",
	"finance_savings_month",
	"finance_schedule_occurrence",
	"finance_schedule_override",
	"finance_tour_state",
	"finance_trip",
}

// keptTables survive "clear all data": the security history and what is not data of a user.
var keptTables = []string{
	"finance_audit_event",
	"finance_data_repair",
	"finance_login_event",
	"finance_rate",
}

// Purge erases the finance data of one user. It is safe to run again after a failure.
func Purge(c core.Context, uid int64) error {
	db := datastore.Container.UserDataStore.Choose(uid)

	return db.DoTransaction(c, func(sess datastore.DatabaseSession) error {
		for _, table := range tables {
			if _, err := sess.Exec("DELETE FROM "+table+" WHERE uid=?", uid); err != nil {
				return err
			}
		}

		return nil
	})
}
