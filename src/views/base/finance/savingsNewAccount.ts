import { useAccountsStore } from '@/stores/account.ts';

import { AccountCategory } from '@/core/account.ts';
import { Account } from '@/models/account.ts';
import { getDefaultOpeningBalanceTime } from '@/lib/finance/opening_balance.ts';
import { generateRandomUUID } from '@/lib/misc.ts';

// Value of the account select that means "create the account now".
export const NEW_SAVINGS_ACCOUNT = 'new';

// The account starts empty: the savings box records the money already in it with its own date.
export async function createSavingsAccount(name: string, currency: string): Promise<string> {
    const account = Account.createNewAccount(AccountCategory.SavingsAccount, currency, getDefaultOpeningBalanceTime());
    account.name = name.trim();

    const saved = await useAccountsStore().saveAccount({ account, subAccounts: [], isEdit: false, clientSessionId: generateRandomUUID() });
    return saved.id;
}
