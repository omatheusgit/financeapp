import { ref } from 'vue';
import { defineStore } from 'pinia';

import { useOverviewStore } from './overview.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import { getFinalAccountIdsByFilteredAccountIds } from '@/lib/account.ts';
import type { Account } from '@/models/account.ts';

// Accounts of the user's company: left out of the personal numbers (see pkg/finance/company).
export const useFinanceCompanyStore = defineStore('financeCompany', () => {
    const accountIds = ref<string[]>([]);

    function isCompanyAccount(accountId: string): boolean {
        return accountIds.value.includes(accountId);
    }

    /** Filter for the transaction list so it matches personal totals; empty without a company account. */
    function getPersonalListQuery(allAccountsMap: Record<string, Account>): string {
        if (!accountIds.value.length) {
            return '';
        }

        const excluded: Record<string, boolean> = Object.fromEntries(accountIds.value.map(id => [ id, true ]));
        return `&accountIds=${getFinalAccountIdsByFilteredAccountIds(allAccountsMap, excluded)}`;
    }

    function loadCompanyAccounts(): Promise<string[]> {
        return services.getCompanyAccounts().then(response => {
            accountIds.value = response.data?.result?.accountIds ?? [];
            return accountIds.value;
        }).catch(error => {
            logger.warn('failed to load the company accounts', error);
            return accountIds.value;
        });
    }

    function setCompanyAccount(accountId: string, company: boolean): Promise<void> {
        return services.setCompanyAccount(accountId, company).then(() => {
            useOverviewStore().updateTransactionOverviewInvalidState(true);
            return loadCompanyAccounts().then(() => undefined);
        });
    }

    function resetCompanyAccounts(): void {
        accountIds.value = [];
    }

    return {
        accountIds,
        isCompanyAccount,
        getPersonalListQuery,
        loadCompanyAccounts,
        setCompanyAccount,
        resetCompanyAccounts
    };
});
