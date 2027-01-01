import { describe, expect, test } from 'vitest';

import { AccountCategory } from '@/core/account.ts';
import { TransactionType } from '@/core/transaction.ts';
import { getJarEntry, getJarWithdrawal } from '@/lib/finance/save.ts';

const box = { accountId: 'box', currency: 'BRL' };
const card = { id: 'card', currency: 'BRL', category: AccountCategory.CreditCard.type, isAsset: false };
const voucher = { id: 'voucher', currency: 'BRL', category: AccountCategory.MealVoucher.type, isAsset: true };
const checking = { id: 'checking', currency: 'BRL', category: AccountCategory.CheckingAccount.type, isAsset: true };

describe('the other side of a savings box entry', () => {
    test('is never a credit card or a meal voucher', () => {
        expect(getJarEntry(box, [card, voucher, checking])).toStrictEqual({ type: TransactionType.Transfer, accountId: 'checking', destinationAccountId: 'box' });
        expect(getJarWithdrawal(box, [card, voucher, checking])).toStrictEqual({ type: TransactionType.Transfer, accountId: 'box', destinationAccountId: 'checking' });
    });

    test('falls back to income or expense when no account can be it', () => {
        expect(getJarEntry(box, [card, voucher])).toStrictEqual({ type: TransactionType.Income, accountId: 'box' });
        expect(getJarWithdrawal(box, [card])).toStrictEqual({ type: TransactionType.Expense, accountId: 'box' });
    });
});
