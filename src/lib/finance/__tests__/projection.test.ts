import { describe, expect, test } from 'vitest';

import { applyWhatIfs, getFirstNegativeMonthIndex, getLowestBalance } from '@/lib/finance/projection.ts';

const months = [
    { year: 2026, month: 12, income: 0, bills: 0, statements: 0, installments: 0, variable: 0, net: 10000, endBalance: 110000 },
    { year: 2027, month: 1, income: 0, bills: 0, statements: 0, installments: 0, variable: 0, net: -20000, endBalance: 90000 },
    { year: 2027, month: 2, income: 0, bills: 0, statements: 0, installments: 0, variable: 0, net: -20000, endBalance: 70000 }
];

describe('applyWhatIfs', () => {
    test('without what-ifs it reproduces the projected balances', () => {
        expect(applyWhatIfs(months, 100000, []).map(r => r.adjustedEndBalance)).toEqual([110000, 90000, 70000]);
    });

    test('a one-off entry only hits its month, a recurring one hits every month from it on', () => {
        const rows = applyWhatIfs(months, 100000, [
            { id: 1, label: 'Viagem', amount: -50000, monthIndex: 1, recurring: false },
            { id: 2, label: 'Aluguel novo', amount: -10000, monthIndex: 1, recurring: true }
        ]);

        expect(rows.map(r => r.extra)).toEqual([0, -60000, -10000]);
        expect(rows.map(r => r.adjustedEndBalance)).toEqual([110000, 30000, 0]);
    });
});

describe('balance checks', () => {
    test('finds the first negative month and the lowest balance', () => {
        const rows = applyWhatIfs(months, 100000, [{ id: 1, label: 'Carro', amount: -100000, monthIndex: 1, recurring: false }]);

        expect(getFirstNegativeMonthIndex(rows)).toBe(1);
        expect(getLowestBalance(rows, 100000)).toBe(-30000);
        expect(getFirstNegativeMonthIndex(applyWhatIfs(months, 100000, []))).toBe(-1);
        expect(getLowestBalance([], 5)).toBe(5);
    });
});
