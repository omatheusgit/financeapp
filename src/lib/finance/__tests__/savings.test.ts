import { describe, expect, it } from 'vitest';

import { basisPointsToPercent, buildYieldByMonth, formatRatePercent, percentToBasisPoints } from '@/lib/finance/savings.ts';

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

describe('buildYieldByMonth', () => {
    it('sums boxes by month, oldest first, and adds the running month', () => {
        const result = buildYieldByMonth([
            { month: '2027-02', confirmed: 1000, estimated: 0 },
            { month: '2027-01', confirmed: 500, estimated: 100 },
            { month: '2027-01', confirmed: 300, estimated: 0 }
        ], [
            { monthYield: 700, monthYieldEstimated: 200 },
            { monthYield: 100, monthYieldEstimated: 0 }
        ], '2027-03');

        expect(result).toEqual([
            { month: '2027-01', confirmed: 800, estimated: 100 },
            { month: '2027-02', confirmed: 1000, estimated: 0 },
            { month: '2027-03', confirmed: 600, estimated: 200 }
        ]);
    });

    it('does not duplicate a month that is already closed and skips an empty running month', () => {
        expect(buildYieldByMonth([{ month: '2027-03', confirmed: 50, estimated: 0 }], [{ monthYield: 999, monthYieldEstimated: 0 }], '2027-03'))
            .toEqual([{ month: '2027-03', confirmed: 50, estimated: 0 }]);
        expect(buildYieldByMonth([], [{ monthYield: 0, monthYieldEstimated: 0 }], '2027-03')).toEqual([]);
    });
});
