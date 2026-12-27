import { describe, expect, it } from 'vitest';

import { basisPointsToPercent, buildYieldByClass, formatRatePercent, percentToBasisPoints, isRateStale, sumEstimatedYield } from '@/lib/finance/savings.ts';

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

describe('buildYieldByClass', () => {
    const boxes = [
        { accountId: '1', assetClass: 'reserve', monthYield: 700 },
        { accountId: '2', assetClass: 'fixed_income', monthYield: 100 }
    ];

    it('groups closed months by the class of each box and adds the running month', () => {
        const result = buildYieldByClass([
            { accountId: '1', month: '2027-02', confirmed: 1000, estimated: 0 },
            { accountId: '1', month: '2027-01', confirmed: 500, estimated: 100 },
            { accountId: '2', month: '2027-01', confirmed: 300, estimated: 0 }
        ], boxes, '2027-03');

        expect(result.months).toEqual(['2027-01', '2027-02', '2027-03']);
        expect(result.series.reserve).toEqual([600, 1000, 700]);
        expect(result.series.fixed_income).toEqual([300, 0, 100]);
        expect(result.series.variable_income).toEqual([0, 0, 0]);
    });

    it('does not duplicate a closed month, skips empty months and treats an unknown class as reserve', () => {
        const closed = [{ accountId: '1', month: '2027-03', confirmed: 50, estimated: 0 }];
        expect(buildYieldByClass(closed, boxes, '2027-03').series.reserve).toEqual([50]);
        expect(buildYieldByClass([], [{ accountId: '1', assetClass: 'weird', monthYield: 0 }], '2027-03').months).toEqual([]);
        expect(buildYieldByClass([], [{ accountId: '1', assetClass: 'weird', monthYield: 9 }], '2027-03').series.reserve).toEqual([9]);
    });
});

describe('isRateStale', () => {
    it('accepts holidays and flags a rate older than a week', () => {
        expect(isRateStale('2026-12-23', new Date(2026, 11, 27))).toBe(false);
        expect(isRateStale('2026-12-20', new Date(2026, 11, 27))).toBe(false);
        expect(isRateStale('2026-12-19', new Date(2026, 11, 27))).toBe(true);
        expect(isRateStale('', new Date(2026, 11, 27))).toBe(false);
    });
});

describe('sumEstimatedYield', () => {
    it('counts only listed accounts in the currency', () => {
        const boxes = [
            { accountId: '1', currency: 'BRL', pendingYield: 1300 },
            { accountId: '2', currency: 'BRL', pendingYield: 200 },
            { accountId: '3', currency: 'USD', pendingYield: 500 }
        ];

        expect(sumEstimatedYield(boxes, 'BRL', new Set(['1', '3']))).toBe(1300);
    });
});
