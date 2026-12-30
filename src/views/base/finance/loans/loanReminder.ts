// The "Fiado" reminder on the home: what is due today or late. A failure only hides it.
import { computed, ref } from 'vue';

import type { LoanUi } from './ui.ts';

import { useI18n } from '@/locales/helpers.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useSettingsStore } from '@/stores/setting.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';
import { type LoanReminderItem, getReminderItems } from '@/lib/finance/loans.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import type { LoanSummaryResponse } from '@/models/finance_loans.ts';

// the home stays compact: the rest is on the Fiado screen
export const LOAN_REMINDER_LIMIT = 2;

export function useLoanReminder(ui: LoanUi) {
    const { tt } = ui;
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
    const accountsStore = useAccountsStore();
    const settingsStore = useSettingsStore();

    const data = ref<LoanSummaryResponse | null>(null);
    let latest = 0;

    const all = computed<LoanReminderItem[]>(() => data.value ? getReminderItems(data.value.loans, data.value.reminders ?? []) : []);
    const items = computed<LoanReminderItem[]>(() => all.value.slice(0, LOAN_REMINDER_LIMIT));
    const hasMore = computed<boolean>(() => (data.value?.reminders?.length ?? 0) > 1);

    function reload(): void {
        const request = ++latest;

        // the accounts are what "Recebi" offers
        Promise.all([services.getLoanSummary(), accountsStore.loadAllAccounts({ force: false })]).then(([response]) => {
            if (request === latest) {
                data.value = response.data?.result ?? null;
            }
        }).catch(error => {
            logger.warn('failed to load the fiado reminders', error);

            if (request === latest) {
                data.value = null;
            }
        });
    }

    function getText(item: LoanReminderItem): string {
        const values = { name: item.person, date: ui.formatDueDate(item.dueDate) };

        if (item.state === 'due_today') {
            return item.person ? tt('format.misc.loanReminderToday', values) : tt('loan.reminderTodayNoName');
        }

        return tt(item.person ? 'format.misc.loanReminderLate' : 'format.misc.loanReminderLateNoName', values);
    }

    // follows the "eye" of the home
    function getAmount(item: LoanReminderItem): string {
        return settingsStore.appSettings.showAmountInHomePage
            ? ui.formatCents(item.amount)
            : formatAmountToLocalizedNumeralsWithCurrency(DISPLAY_HIDDEN_AMOUNT, ui.defaultCurrency.value);
    }

    return { items, hasMore, reload, getText, getAmount };
}
