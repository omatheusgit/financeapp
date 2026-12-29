// What each app gives the shared "Fiado" logic: the "Guardar" helpers plus what only loans need.
import type { SaveUi } from '@/views/base/finance/save/ui.ts';

import { useI18n } from '@/locales/helpers.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';

import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';
import { parseDateTimeFromString } from '@/lib/datetime.ts';
import { getTodayDate } from '@/lib/finance/loans.ts';

export interface LoanUi extends SaveUi {
    // "29/12" within this year, the full date otherwise
    readonly formatDueDate: (date: string) => string;
    // accounts money can come from or go into: the server only takes the default currency
    readonly getAccounts: (noCreditCard: boolean) => Account[];
    // a loan may have booked entries
    readonly invalidateLedger: () => void;
}

export function useLoanUiFrom(ui: SaveUi): LoanUi {
    const { formatDateTimeToShortMonthDay } = useI18n();
    const accountsStore = useAccountsStore();
    const transactionsStore = useTransactionsStore();
    const overviewStore = useOverviewStore();

    return {
        ...ui,
        formatDueDate(date: string): string {
            const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');

            if (!parsed) {
                return '';
            }

            return date.startsWith(getTodayDate().slice(0, 5)) ? formatDateTimeToShortMonthDay(parsed) : ui.formatDateString(date);
        },
        getAccounts(noCreditCard: boolean): Account[] {
            return accountsStore.allVisiblePlainAccounts.filter(account => account.currency === ui.defaultCurrency.value
                && (!noCreditCard || account.category !== AccountCategory.CreditCard.type));
        },
        invalidateLedger(): void {
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
        }
    };
}
