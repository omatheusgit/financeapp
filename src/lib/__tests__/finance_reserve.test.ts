import { describe, expect, test } from 'vitest';

import { getReserveCoverage } from '@/lib/finance_reserve.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const box = (balance: number, assetClass = 'reserve', currency = 'BRL', pendingYield = 0): SavingsBoxResponse =>
    ({ balance, assetClass, currency, pendingYield, expected: balance + pendingYield }) as SavingsBoxResponse;

describe('getReserveCoverage', () => {
    test('counts only reserve boxes in the default currency and rounds down', () => {
        const coverage = getReserveCoverage([box(500000), box(99999), box(900000, 'variable_income'), box(900000, 'reserve', 'USD')], 200000, 'BRL');

        expect(coverage).toEqual({ estimated: false, total: 599999, averageExpense: 200000, months: 2.9, progress: 49 });
    });

    test('counts the estimated yield, like the boxes show', () => {
        const coverage = getReserveCoverage([box(100000, 'reserve', 'BRL', 1300)], 100000, 'BRL');

        expect(coverage?.total).toBe(101300);
        expect(coverage?.estimated).toBe(true);
    });

    test('caps the bar at the target', () => {
        expect(getReserveCoverage([box(2000000)], 100000, 'BRL')?.progress).toBe(100);
    });

    test('is empty without a reserve or without history', () => {
        expect(getReserveCoverage([], 100000, 'BRL')).toBeNull();
        expect(getReserveCoverage([box(1000)], 0, 'BRL')).toBeNull();
    });
});
