// The accounts investment money can come from or go to, the same rule as the server: an asset of
// the same currency that is not a meal voucher.
import { computed } from 'vue';

import { useAccountsStore } from '@/stores/account.ts';
import { AccountCategory } from '@/core/account.ts';

export function useInvestmentAccounts(currency: () => string, holdingId: () => string) {
    const accountsStore = useAccountsStore();

    const accountOptions = computed(() => accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset
        && AccountCategory.countsInNetWorth(account.category) && account.id !== holdingId() && account.currency === currency()));

    // where a form starts: the first current account, else money from outside the app
    function defaultAccountId(): string {
        return accountOptions.value.find(account => account.category === AccountCategory.CheckingAccount.type)?.id ?? '0';
    }

    return { accountOptions, defaultAccountId };
}
