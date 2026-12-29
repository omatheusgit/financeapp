import { describe, expect, test } from 'vitest';

import { AccountCategory } from '@/core/account.ts';

import { getAccountGroup } from '../account_group.ts';
import { transferSource } from '../funds.ts';
import { isSpendableCategory } from '../save.ts';

const VOUCHER = AccountCategory.MealVoucher.type;

describe('meal and food vouchers', () => {
    test('are not money to spend and have their own group', () => {
        expect(isSpendableCategory(VOUCHER)).toBe(false);
        expect(getAccountGroup({ id: '1', category: VOUCHER }, [], [])).toBe('Voucher');
    });

    test('are not part of the net worth', () => {
        expect(AccountCategory.countsInNetWorth(VOUCHER)).toBe(false);
        expect(AccountCategory.countsInNetWorth(AccountCategory.CheckingAccount.type)).toBe(true);
    });

    test('are never the source of a transfer', () => {
        const accounts = [{ id: 'v', category: VOUCHER, currency: 'BRL', balance: '90000', isAsset: true }];

        expect(transferSource(accounts, { id: 'd', category: AccountCategory.Cash.type, currency: 'BRL', balance: '0' })).toBe('');
    });
});
