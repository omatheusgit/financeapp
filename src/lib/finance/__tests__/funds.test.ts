import { describe, expect, it } from 'vitest';

import { AccountCategory } from '@/core/account.ts';
import { missingAmount, isNegativeAsset, transferSource } from '@/lib/finance/funds.ts';

describe('missingAmount', () => {
    it('is what the account lacks', () => {
        expect(missingAmount('1000', 1500)).toBe(500);
        expect(missingAmount('1000', 1000)).toBe(0);
        expect(missingAmount('-200', 100)).toBe(300);
    });
});

describe('isNegativeAsset', () => {
    it('flags only assets below zero', () => {
        expect(isNegativeAsset({ isAsset: true, balance: '-1' })).toBe(true);
        expect(isNegativeAsset({ isAsset: false, balance: '-1' })).toBe(false);
        expect(isNegativeAsset({ isAsset: true, balance: '0' })).toBe(false);
    });
});

describe('transferSource', () => {
    const account = (id: string, balance: string, category = 2, isAsset = true) => ({ id, balance, category, isAsset, currency: 'BRL' });
    const short = account('short', '100');

    it('takes the account with most money', () => {
        expect(transferSource([short, account('a', '10'), account('b', '500')], short)).toBe('b');
    });

    it('offers nothing when only empty accounts, boxes or cards are left', () => {
        const box = account('box', '900', AccountCategory.SavingsBox.type);
        const card = account('card', '900', AccountCategory.CreditCard.type, false);

        expect(transferSource([short, account('empty', '0'), box, card], short)).toBe('');
    });
});

describe('saving nothing', () => {
    it('is never short, even from an account below zero', () => {
        expect(missingAmount('-1000', 0)).toBe(0);
        expect(missingAmount('-1000', 100)).toBe(1100);
    });
});
