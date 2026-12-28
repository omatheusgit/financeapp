import { describe, expect, it } from 'vitest';

import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';
import { moveIncomeOffCard, separateTransferAccounts, transferSourceFor } from '@/lib/transfer_accounts.ts';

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

describe('moveIncomeOffCard', () => {
    it('moves a new income off the card', () => {
        const entry = { sourceAccountId: 'card' };
        moveIncomeOffCard(entry, accounts);
        expect(entry.sourceAccountId).toBe('bank');
    });

    it('leaves a bank account alone', () => {
        const entry = { sourceAccountId: 'bank' };
        moveIncomeOffCard(entry, accounts);
        expect(entry.sourceAccountId).toBe('bank');
    });

    it('keeps the card when there is no other account', () => {
        const entry = { sourceAccountId: 'card' };
        moveIncomeOffCard(entry, accounts.slice(0, 1));
        expect(entry.sourceAccountId).toBe('card');
    });
});

describe('transferSourceFor', () => {
    it('leaves the destination alone and takes another account that is not a card', () => {
        const others = [{ id: 'checking', category: 2 }, { id: 'card', category: 3 }, { id: 'savings', category: 8 }] as never[];

        expect(transferSourceFor('checking', others, 'checking')).toBe('savings');
        expect(transferSourceFor('savings', others, 'checking')).toBe('checking');
        expect(transferSourceFor('checking', [others[0]!, others[1]!])).toBe('');
    });
});
