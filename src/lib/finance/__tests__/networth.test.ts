import { describe, expect, test } from 'vitest';

import { buildNetWorthRows, getNetWorthSplit, sumLockedAmount } from '@/lib/finance/networth.ts';

describe('buildNetWorthRows', () => {
    test('lists newest first with change and relative bars', () => {
        const rows = buildNetWorthRows([
            { year: 2026, month: 10, netWorth: 50000 },
            { year: 2026, month: 11, netWorth: -100000 },
            { year: 2026, month: 12, netWorth: 100000 }
        ]);

        expect(rows.map(r => r.month)).toEqual([12, 11, 10]);
        expect(rows.map(r => r.change)).toEqual([200000, -150000, null]);
        expect(rows.map(r => r.barPercent)).toEqual([100, 100, 50]);
    });

    test('months before the first entry are left out', () => {
        const rows = buildNetWorthRows([
            { year: 2026, month: 10, netWorth: 0 },
            { year: 2026, month: 11, netWorth: 0 },
            { year: 2026, month: 12, netWorth: 100 }
        ]);

        expect(rows.map(r => r.month)).toEqual([12]);
        expect(rows[0]!.change).toBe(100);
    });

    test('an empty or all-zero history has no bars', () => {
        expect(buildNetWorthRows([])).toEqual([]);
        expect(buildNetWorthRows([{ year: 2026, month: 12, netWorth: 0 }])[0]!.barPercent).toBe(0);
    });
});

describe('getNetWorthSplit', () => {
    const data = { currency: 'BRL', netWorth: 100000, assets: 130000, liabilities: -30000, groups: [], history: [], skippedCurrencies: [] };

    test('splits the total, which stays the sum of both parts', () => {
        expect(getNetWorthSplit({ ...data, available: 60000, locked: 40000 })).toEqual({ available: 60000, locked: 40000 });
        // debts come out of the available part, which can go below zero
        expect(getNetWorthSplit({ ...data, locked: 120000 })).toEqual({ available: -20000, locked: 120000 });
    });

    test('shows nothing without locked money', () => {
        expect(getNetWorthSplit({ ...data, available: 100000, locked: 0 })).toBeNull();
        expect(getNetWorthSplit(data)).toBeNull(); // answer cached before the split existed
        expect(getNetWorthSplit(null)).toBeNull();
    });
});

describe('sumLockedAmount', () => {
    const locked = [
        { accountId: '1', currency: 'BRL', amount: 5000 },
        { accountId: '2', currency: 'BRL', amount: 3000 },
        { accountId: '3', currency: 'USD', amount: 100 },
        { accountId: '4', currency: 'EUR', amount: 100 }
    ];
    const convert = (amount: number, currency: string): number | null => currency === 'BRL' ? amount : currency === 'USD' ? amount * 5 : null;

    test('adds only the accounts of the total, in its currency', () => {
        const balances: Record<string, number> = { '1': 5000, '3': 100, '4': 100 };

        // account 2 is left out of the total, account 4 has no exchange rate
        expect(sumLockedAmount(locked, id => balances[id] ?? null, convert)).toBe(5500);
    });

    test('never locks more than the balance on screen', () => {
        expect(sumLockedAmount(locked.slice(0, 2), id => id === '1' ? 2000 : -10, convert)).toBe(2000);
    });
});
