import { describe, expect, it } from 'vitest';

import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';
import { separateTransferAccounts } from '@/lib/transfer_accounts.ts';

const accounts = [
    { id: 'card', category: AccountCategory.CreditCard.type },
    { id: 'bank', category: AccountCategory.CheckingAccount.type }
] as Account[];

describe('separateTransferAccounts', () => {
    it('pays the card from another account', () => {
        const sides = { sourceAccountId: 'card', destinationAccountId: 'card' };
        separateTransferAccounts(sides, accounts);
        expect(sides).toEqual({ sourceAccountId: 'bank', destinationAccountId: 'card' });
    });

    it('moves money from any other account to another one', () => {
        const sides = { sourceAccountId: 'bank', destinationAccountId: 'bank' };
        separateTransferAccounts(sides, accounts);
        expect(sides).toEqual({ sourceAccountId: 'bank', destinationAccountId: 'card' });
    });

    it('leaves the destination empty when there is only one account', () => {
        const sides = { sourceAccountId: 'bank', destinationAccountId: 'bank' };
        separateTransferAccounts(sides, accounts.slice(1));
        expect(sides).toEqual({ sourceAccountId: 'bank', destinationAccountId: '' });
    });

    it('leaves different accounts alone', () => {
        const sides = { sourceAccountId: 'card', destinationAccountId: 'bank' };
        separateTransferAccounts(sides, accounts);
        expect(sides).toEqual({ sourceAccountId: 'card', destinationAccountId: 'bank' });
    });
});
