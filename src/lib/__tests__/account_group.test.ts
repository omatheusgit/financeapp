import { describe, expect, it } from 'vitest';

import { AccountCategory } from '@/core/account.ts';
import { getAccountGroup } from '@/lib/finance/account_group.ts';

describe('account group', () => {
    const group = (category: AccountCategory, id = '1') => getAccountGroup({ id, category: category.type }, ['9'], ['8']);

    it('matches what "Quanto sobra" counts', () => {
        expect(group(AccountCategory.CheckingAccount)).toBe('For spending');
        expect(group(AccountCategory.Cash)).toBe('For spending');
        expect(group(AccountCategory.SavingsAccount)).toBe('Put aside');
        expect(group(AccountCategory.CheckingAccount, '8')).toBe('Put aside');
        expect(group(AccountCategory.CheckingAccount, '9')).toBe('Company');
        expect(group(AccountCategory.CreditCard)).toBe('Card');
        expect(group(AccountCategory.DebtAccount)).toBe('Debt');
        expect(group(AccountCategory.Receivables)).toBe('To receive');
    });
});
