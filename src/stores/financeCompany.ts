import { ref } from 'vue';
import { defineStore } from 'pinia';

import { useOverviewStore } from './overview.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// Accounts of the user's company: left out of the personal numbers (see pkg/finance/company).
export const useFinanceCompanyStore = defineStore('financeCompany', () => {
    const accountIds = ref<string[]>([]);

    function isCompanyAccount(accountId: string): boolean {
        return accountIds.value.includes(accountId);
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
        loadCompanyAccounts,
        setCompanyAccount,
        resetCompanyAccounts
    };
});
