// What a change to an investment makes the other screens load again.
import { useAccountsStore } from '@/stores/account.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';

export function useInvestmentRefresh() {
    const accountsStore = useAccountsStore();
    const overviewStore = useOverviewStore();
    const transactionsStore = useTransactionsStore();

    return (): void => {
        accountsStore.updateAccountListInvalidState(true);
        overviewStore.updateTransactionOverviewInvalidState(true);
        transactionsStore.updateTransactionListInvalidState(true);
    };
}
