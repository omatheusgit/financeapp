package cron

import (
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/finance/schedules"
	"github.com/mayswind/ezbookkeeping/pkg/services"
)

// The "cron run" CLI command and the web server both build the cron container, so the
// schedules hook must be set there and not only in the web server start-up.
func TestRegisterFinanceHooksSetsScheduledTransactionHook(t *testing.T) {
	previous := services.ScheduledTransactionHookInstance
	t.Cleanup(func() { services.ScheduledTransactionHookInstance = previous })

	services.ScheduledTransactionHookInstance = nil
	registerFinanceHooks()

	if services.ScheduledTransactionHookInstance != schedules.Default {
		t.Fatalf("hook = %v, want schedules.Default", services.ScheduledTransactionHookInstance)
	}
}
