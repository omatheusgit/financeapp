import { describe, expect, it } from 'vitest';

import { summarizeMonth, getDayBars } from '@/lib/finance/month.ts';

describe('month summary', () => {
    const brl = (amount: number, currency: string) => currency === 'BRL' ? amount : null;

    it('adds income and expense by day', () => {
        const totals = summarizeMonth([
            { date: '2026-12-01', amounts: [{ currency: 'BRL', incomeAmount: '1000', expenseAmount: '200' }] },
            { date: '2026-12-03', amounts: [{ currency: 'BRL', incomeAmount: '0', expenseAmount: '50' }, { currency: 'XXX', incomeAmount: '9', expenseAmount: '9' }] }
        ], 4, brl);

        expect(totals).toEqual({ income: 1000, expense: 250, days: [200, 0, 50, 0], incomplete: true });
    });

    it('scales the bars to the largest day and leaves empty days flat', () => {
        expect(getDayBars([50, 0, 100]).map(bar => [bar.height, bar.cut])).toEqual([[50, false], [0, false], [100, false]]);
    });

    it('cuts a bar far above the others and marks it', () => {
        const bars = getDayBars([100, 1000, 50]);
        expect(bars.map(bar => [bar.height, bar.cut])).toEqual([[100, false], [100, true], [50, false]]);
    });
});
