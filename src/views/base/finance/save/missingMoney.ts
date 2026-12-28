// Asked before money is saved, by the computer and the phone screens.
import { ref } from 'vue';

import { useAccountsStore } from '@/stores/account.ts';
import { TransactionType } from '@/core/transaction.ts';
import { missingAmount, transferSource } from '@/lib/finance/funds.ts';

export interface MissingMoney {
    readonly accountId: string;
    readonly accountName: string;
    readonly amount: number;
    /** Where a transfer could bring it from; empty when no account has money. */
    readonly sourceId: string;
}

export function useMissingMoney() {
    const accountsStore = useAccountsStore();
    const missing = ref<MissingMoney | null>(null);

    function reloadAccounts(): Promise<unknown> {
        // the store rejects a forced load that brings nothing new
        return accountsStore.loadAllAccounts({ force: true }).catch(() => undefined);
    }

    /** False, and "missing" is set, when the account does not have the amount. */
    async function hasMoney(accountId: string, amount: number): Promise<boolean> {
        await reloadAccounts();

        const account = accountsStore.allAccountsMap[accountId];
        const short = account ? missingAmount(account.balance, amount) : 0;

        if (!account || !short) {
            return true;
        }

        missing.value = { accountId, accountName: account.name, amount: short, sourceId: transferSource(accountsStore.allVisiblePlainAccounts, account) };
        return false;
    }

    return { missing, hasMoney, reloadAccounts };
}

/** The entry that brings the missing money: an income, or a transfer into the account. */
export function missingEntry(missing: MissingMoney, kind: 'income' | 'transfer') {
    return kind === 'income'
        ? { type: TransactionType.Income, accountId: missing.accountId, amount: missing.amount }
        : { type: TransactionType.Transfer, accountId: missing.sourceId, destinationAccountId: missing.accountId, amount: missing.amount, destinationAmount: missing.amount };
}
