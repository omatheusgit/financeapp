import { describe, expect, test, vi } from 'vitest';

import type { EvolutionAccount, EvolutionPoint } from '@/models/finance_investment.ts';
// services.ts needs a browser
vi.mock('@/lib/services.ts', () => ({ default: {} }));

const {
    compareEvolutionToday,
    evolutionGapRanges,
    evolutionSentenceKey,
    firstSince,
    formatEvolutionMonth,
    toEvolutionBars,
    toEvolutionMonths
} = await import('@/views/base/finance/investments/evolution.ts');

// Fictitious data only, with fixed dates: nothing here depends on the current day.
function point(date: string, value: number | null, invested: number, cdiValue: number | null = invested, ipcaValue: number | null = invested): EvolutionPoint {
    return { year: Number(date.substring(0, 4)), month: Number(date.substring(5, 7)), date, value, invested, cdiValue, ipcaValue, ipcaPartial: false, missing: [] };
}

const account = (since: string): EvolutionAccount => ({ accountId: '1', name: 'Caixinha de teste', kind: 'box', since, investedKnown: true });

describe('evolution months', () => {
    const points = [point('2029-11-30', 0, 0), point('2029-12-31', 1000, 1000), point('2030-01-31', null, 1000), point('2030-02-15', 1100, 1000)];

    test('a month before the first record, or without a value, is a gap and never zero', () => {
        const months = toEvolutionMonths(points, '2029-12-10');

        expect(months.map(month => [month.value, month.invested, month.gap])).toEqual([
            [null, null, 'before'], [1000, 1000, ''], [null, 1000, 'value'], [1100, 1000, '']
        ]);
        expect(evolutionGapRanges(months)).toEqual([
            { from: '2029-11', to: '2029-11', gap: 'before' }, { from: '2030-01', to: '2030-01', gap: 'value' }
        ]);
        expect(formatEvolutionMonth('2029-11')).toBe('11/29');
    });

    test('joins months in a row and has nothing without a record', () => {
        expect(evolutionGapRanges(toEvolutionMonths(points, ''))).toEqual([{ from: '2029-11', to: '2030-02', gap: 'before' }]);
        expect(firstSince([account(''), account('2030-02-01'), account('2029-12-10')])).toBe('2029-12-10');
        expect(firstSince([account('')])).toBe('');
        expect(compareEvolutionToday(points, '')).toBeNull();
        expect(compareEvolutionToday([point('2030-02-15', 0, 0)], '2029-12-10')).toBeNull();
    });
});

describe('evolution bars', () => {
    test('are a share of the highest amount, empty in a gap, with every third month named', () => {
        const points = [point('2029-11-30', 0, 0), point('2029-12-31', 500, 1000), point('2030-01-31', null, 2000), point('2030-02-15', 2000, -100)];
        const { highest, bars } = toEvolutionBars(toEvolutionMonths(points, '2029-12-10'));

        expect(highest).toBe(2000);
        expect(bars.map(bar => [bar.value, bar.invested, bar.labelled])).toEqual([
            [null, null, true], [25, 50, false], [null, 100, false], [100, 0, true]
        ]);
        expect(toEvolutionBars([]).highest).toBe(0);
    });
});

describe('comparison of today', () => {
    const today = (value: number, cdi: number | null, ipca: number | null, since = '2029-06-01') =>
        compareEvolutionToday([point('2030-02-15', value, 1000, cdi, ipca)], since)!;
    const sentence = (...args: Parameters<typeof today>) => evolutionSentenceKey(today(...args)).replace('investments.evolution.sentence.', '');

    test('gives the differences and one sentence', () => {
        expect(today(1100, 1150, 1040).cdi).toEqual({ amount: 1150, difference: -50, reason: '' });
        expect(today(1100, 1150, 1040).ipca.difference).toBe(60);
        expect(sentence(1100, 1150, 1040)).toBe('aboveIpcaBelowCdi');
        expect(sentence(1200, 1150, 1040)).toBe('aboveBoth');
        expect(sentence(1000, 1150, 1040)).toBe('belowIpca');
        expect(sentence(1040, 1150, 1040)).toBe('sameIpca');
        expect(sentence(1100, null, 1040)).toBe('aboveIpca');
        expect(sentence(1100, 1150, null)).toBe('belowCdi');
        expect(sentence(1100, null, null)).toBe('');
    });

    test('does not compare with the inflation before a whole month has passed', () => {
        // money of the month before: the current month never counts, so nothing was corrected yet
        expect(today(1100, 1050, 1000, '2030-01-20').ipca).toEqual({ amount: null, difference: null, reason: 'tooSoon' });
        expect(sentence(1100, 1050, 1000, '2030-01-20')).toBe('aboveCdi');
        expect(today(1100, 1050, 1000, '2029-12-20').ipca.difference).toBe(100);
        expect(today(1100, null, 1000).cdi.reason).toBe('missing');
    });
});
