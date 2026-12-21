import { describe, expect, it } from 'vitest';

import { basisPointsToPercent, formatRatePercent, percentToBasisPoints } from '@/lib/finance/savings.ts';

describe('percentToBasisPoints', () => {
    it.each([
        ['100', 10000],
        ['102', 10200],
        ['12,5', 1250],
        ['12.75', 1275],
        [' 0,01 ', 1],
        ['0', 0]
    ])('reads %s as %d', (text, bp) => {
        expect(percentToBasisPoints(text)).toBe(bp);
    });

    it.each(['', 'abc', '1,234', '-5', '12,5%', '10000'])('rejects %s', text => {
        expect(percentToBasisPoints(text)).toBe(-1);
    });
});

describe('basisPointsToPercent', () => {
    it.each([
        [10000, '100'],
        [10200, '102'],
        [1250, '12,5'],
        [1275, '12,75'],
        [1, '0,01'],
        [0, '0']
    ])('formats %d as %s', (bp, text) => {
        expect(basisPointsToPercent(bp)).toBe(text);
        expect(percentToBasisPoints(text)).toBe(bp);
    });
});

describe('formatRatePercent', () => {
    it('uses two decimals and a comma', () => {
        expect(formatRatePercent(0.5234)).toBe('0,52');
        expect(formatRatePercent(14)).toBe('14,00');
        expect(formatRatePercent(-0.29)).toBe('-0,29');
    });
});
