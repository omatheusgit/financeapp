import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseSignedAmountTextToCents } from '@/lib/finance_amount_text.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

export interface CurrentBalanceRow {
    accountId: string;
    name: string;
    currency: string;
    balance: number;
    text: string;
}

// "How much is in each account today": the server computes the opening balance from it.
export function useCurrentBalanceBase() {
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

    const accountsStore = useAccountsStore();
    const transactionsStore = useTransactionsStore();
    const overviewStore = useOverviewStore();
    const statisticsStore = useStatisticsStore();

    const rows = ref<CurrentBalanceRow[]>([]);
    const loading = ref<boolean>(false);
    const saving = ref<boolean>(false);

    const invalid = computed<boolean>(() => rows.value.some(row => isInvalid(row)));
    const changed = computed<boolean>(() => rows.value.some(row => row.text.trim() !== ''));

    function isInvalid(row: CurrentBalanceRow): boolean {
        return row.text.trim() !== '' && parseSignedAmountTextToCents(row.text) === null;
    }

    function formatBalance(row: CurrentBalanceRow): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(row.balance), row.currency);
    }

    function load(): Promise<void> {
        rows.value = [];
        loading.value = true;

        return Promise.all([accountsStore.loadAllAccounts({ force: false }), services.getCurrentBalances()]).then(([, response]) => {
            const balances = new Map((response.data?.result ?? []).map(item => [item.accountId, item.balance]));

            rows.value = accountsStore.allPlainAccounts.filter(account => balances.has(account.id)).map(account => {
                const parent = accountsStore.allAccountsMap[account.parentId];

                return {
                    accountId: account.id,
                    name: parent ? `${parent.name} · ${account.name}` : account.name,
                    currency: account.currency,
                    balance: balances.get(account.id)!,
                    text: ''
                };
            });
        }).finally(() => {
            loading.value = false;
        });
    }

    // Saves the filled rows one by one. A saved row is cleared, so trying again after a failure
    // only sends what is left.
    async function save(): Promise<void> {
        if (saving.value || invalid.value) {
            return;
        }

        saving.value = true;

        try {
            for (const row of rows.value) {
                const balance = parseSignedAmountTextToCents(row.text);

                if (balance === null) {
                    continue;
                }

                await services.setCurrentBalance({ accountId: row.accountId, balance });
                row.balance = balance;
                row.text = '';
            }
        } finally {
            saving.value = false;
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
            statisticsStore.updateTransactionStatisticsInvalidState(true);
            accountsStore.loadAllAccounts({ force: true }).catch(error => {
                logger.warn('failed to reload the accounts after informing balances', error);
            });
        }
    }

    return {
        rows,
        loading,
        saving,
        invalid,
        changed,
        isInvalid,
        formatBalance,
        load,
        save
    };
}
