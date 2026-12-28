import { describe, expect, it } from 'vitest';

import { AccountCategory } from '@/core/account.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { Account } from '@/models/account.ts';
import { getEntryAccountBalance, getEntryAccountLabel } from '@/lib/finance_entry_account.ts';

function account(category: AccountCategory, balance: string): Account {
    return { category: category.type, balance } as unknown as Account;
}

const bank = account(AccountCategory.CheckingAccount, '200000');
const card = account(AccountCategory.CreditCard, '-30000');

describe('account of a quick entry', () => {
    it('says where the money left, entered or went', () => {
        expect(getEntryAccountLabel(TransactionType.Expense, false, bank)).toBe('Leaves');
        expect(getEntryAccountLabel(TransactionType.Income, false, bank)).toBe('Enters');
        expect(getEntryAccountLabel(TransactionType.Transfer, false, bank)).toBe('Leaves');
        expect(getEntryAccountLabel(TransactionType.Transfer, true, bank)).toBe('Goes to');
    });

    it('does not say a card expense left the bank', () => {
        expect(getEntryAccountLabel(TransactionType.Expense, false, card)).toBe('On card');
        expect(getEntryAccountLabel(TransactionType.Income, false, card)).toBe('Refunded to card');
        expect(getEntryAccountLabel(TransactionType.Transfer, true, card)).toBe('Pays the card');
    });

    it('shows a card as what is owed, and a bank as its balance', () => {
        expect(getEntryAccountBalance(bank).textKey).toBeUndefined();
        expect(getEntryAccountBalance(bank).amount.toString()).toBe('200000');
        expect(getEntryAccountBalance(card).textKey).toBe('format.misc.entryCardOwed');
        expect(getEntryAccountBalance(card).amount.toString()).toBe('30000');
        expect(getEntryAccountBalance(account(AccountCategory.CreditCard, '500')).textKey).toBe('format.misc.entryCardCredit');
    });
});
