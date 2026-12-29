// What the cards and dialogs of the Fiado screen share.
import { useI18n } from '@/locales/helpers.ts';
import { useDesktopSaveUi } from '../save/ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';

import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';
import { parseDateTimeFromString } from '@/lib/datetime.ts';

export function useLoanUi() {
    const ui = useDesktopSaveUi();
    const { formatDateTimeToShortMonthDay } = useI18n();
    const accountsStore = useAccountsStore();
    const transactionsStore = useTransactionsStore();
    const overviewStore = useOverviewStore();

    return {
        ...ui,
        // "29/12" within this year, the full date otherwise
        formatDueDate(date: string): string {
            const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');

            if (!parsed) {
                return '';
            }

            return date.startsWith(`${new Date().getFullYear()}-`) ? formatDateTimeToShortMonthDay(parsed) : ui.formatDateString(date);
        },
        // Accounts money can come from or go into: the server only takes the default currency.
        getAccounts(noCreditCard: boolean): Account[] {
            return accountsStore.allVisiblePlainAccounts.filter(account => account.currency === ui.defaultCurrency.value
                && (!noCreditCard || account.category !== AccountCategory.CreditCard.type));
        },
        // a loan may have booked entries
        invalidateLedger(): void {
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
        }
    };
}

export function todayInputValue(): string {
    const now = new Date();

    return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
}

// 0 lets the server use the current time; another day is stored just after noon (ADR-0035).
export function getDayTime(date: string): number {
    if (date === todayInputValue()) {
        return 0;
    }

    const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');

    return parsed ? parsed.getUnixTime() + 12 * 3600 + 1 : 0;
}
