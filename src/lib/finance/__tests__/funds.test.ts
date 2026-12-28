import { describe, expect, it } from 'vitest';

import { missingAmount, isNegativeAsset } from '@/lib/finance/funds.ts';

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
