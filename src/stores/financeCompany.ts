import { ref } from 'vue';
import { defineStore } from 'pinia';

import { useOverviewStore } from './overview.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import { getFinalAccountIdsByFilteredAccountIds } from '@/lib/account.ts';
import type { Account } from '@/models/account.ts';
import type { ReportScope } from '@/lib/finance_reports.ts';

// Accounts of the user's company: left out of the personal numbers (see pkg/finance/company).
export const useFinanceCompanyStore = defineStore('financeCompany', () => {
    const accountIds = ref<string[]>([]);

    function isCompanyAccount(accountId: string): boolean {
        return accountIds.value.includes(accountId);
    }

    function isAccountInScope(accountId: string, scope: ReportScope): boolean {
        return scope === 'all' || isCompanyAccount(accountId) === (scope === 'company');
    }

    /** Filter for the transaction list so it matches the totals of a scope; empty when nothing is left out. */
    function getScopeListQuery(allAccountsMap: Record<string, Account>, scope: ReportScope): string {
        if (!accountIds.value.length || scope === 'all') {
            return '';
        }

        const excluded: Record<string, boolean> = Object.fromEntries(Object.keys(allAccountsMap)
            .filter(id => !isAccountInScope(id, scope)).map(id => [ id, true ]));
        return `&accountIds=${getFinalAccountIdsByFilteredAccountIds(allAccountsMap, excluded)}`;
    }

    /** Filter for the transaction list so it matches personal totals. */
    function getPersonalListQuery(allAccountsMap: Record<string, Account>): string {
        return getScopeListQuery(allAccountsMap, 'personal');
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
        getScopeListQuery,
        isAccountInScope,
        loadCompanyAccounts,
        setCompanyAccount,
        resetCompanyAccounts
    };
});
