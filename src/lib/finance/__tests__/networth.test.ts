import { describe, expect, test } from 'vitest';

import { buildNetWorthRows } from '@/lib/finance/networth.ts';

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
