import { describe, expect, test } from 'vitest';

import { parseBigDecimal } from '@/lib/numeral.ts';
import type { DayTotals } from '@/lib/finance_reports.ts';
import {
    type BuilderQuery,
    DEFAULT_BUILDER_QUERY,
    buildReport,
    getExcludedCategoryIds,
    getReadyQuestions,
    getSpendingChange,
    toggleWeekday
} from '@/lib/finance_report_builder.ts';

// 2026-12-28 is a Monday
const TODAY = '2026-12-28';

function days(entries: Record<string, number>): Map<string, DayTotals> {
    return new Map(Object.entries(entries).map(([date, cents]) => [date, { income: parseBigDecimal(0), expense: parseBigDecimal(cents), incomplete: false }]));
}

const query = (change: Partial<BuilderQuery>): BuilderQuery => ({ ...DEFAULT_BUILDER_QUERY, ...change });

describe('getExcludedCategoryIds', () => {
    const categories = [ { id: '1', subCategoryIds: [ '11', '12' ] }, { id: '2', subCategoryIds: [ '21' ] } ];

    test('keeps only the chosen category, fixed bills included', () => {
        expect(getExcludedCategoryIds(categories, { categoryId: '1', withoutFixed: true }, new Set([ '11' ]))).toEqual([ '2', '21' ]);
    });

    test('leaves the fixed bill categories out of everything', () => {
        expect(getExcludedCategoryIds(categories, { categoryId: '', withoutFixed: true }, new Set([ '11' ]))).toEqual([ '11' ]);
        expect(getExcludedCategoryIds(categories, { categoryId: '', withoutFixed: false }, new Set([ '11' ]))).toEqual([]);
    });
});

describe('buildReport', () => {
    const spending = days({ '2026-10-05': 3000, '2026-11-09': 5000, '2026-12-07': 1000, '2026-12-28': 9000 });

    test('totals by month, without the running month in the average', () => {
        const result = buildReport(spending, spending, query({}), TODAY, '2026-10-05');
        expect(result.months.map(m => [ m.month, m.total.toString(), m.running ])).toEqual([
            [ '2026-10', '3000', false ], [ '2026-11', '5000', false ], [ '2026-12', '10000', true ]
        ]);
        expect(result.total.toString()).toBe('18000');
        expect(result.closedMonthsAverage?.toString()).toBe('4000');
        expect(result.daysWithSpending).toBe(4);
        expect(result.sharePercent).toBeNull();
    });

    test('starts at the first entry, not at the beginning of the period', () => {
        const result = buildReport(spending, spending, query({ months: 12 }), TODAY, '2026-11-09');
        expect(result.months.map(m => m.month)).toEqual([ '2026-11', '2026-12' ]);
        expect(result.closedMonthsAverage?.toString()).toBe('5000');
    });

    test('averages per calendar day and leaves today out', () => {
        // Mondays from 2026-12-07 to 2026-12-21: 07, 14, 21; today is a Monday and does not count
        const result = buildReport(spending, spending, query({ view: 'weekday', months: 1 }), TODAY, '2026-10-05');
        const monday = result.weekdays.find(item => item.weekday === 1);
        expect(monday?.average.toString()).toBe('333');
        expect(result.topWeekday?.weekday).toBe(1);
        expect(result.daysWithSpending).toBe(1);
    });

    test('filters by weekday and gives the share of the period', () => {
        const all = days({ '2026-12-07': 1000, '2026-12-08': 3000 });
        const result = buildReport(all, all, query({ weekdays: [ 1 ], view: 'total', months: 1 }), TODAY, '2026-12-01');
        expect(result.total.toString()).toBe('1000');
        expect(result.sharePercent).toBe(25);
    });

    test('has no top weekday when the only spending is today', () => {
        const only = days({ '2026-12-28': 500 });
        const result = buildReport(only, only, query({ view: 'weekday' }), TODAY, '2026-12-28');
        expect(result.topWeekday).toBeNull();
        expect(result.total.toString()).toBe('500');
    });
});

describe('getReadyQuestions', () => {
    test('asks only about categories that exist', () => {
        expect(getReadyQuestions([], false).map(q => q.kind)).toEqual([ 'weekday' ]);
        expect(getReadyQuestions([ 'a', 'b', 'c' ], true).map(q => [ q.kind, q.query.categoryId ])).toEqual([
            [ 'category', 'a' ], [ 'weekday', '' ], [ 'weekend', 'b' ], [ 'year', 'c' ]
        ]);
    });
});

test('toggleWeekday treats all seven days as no filter', () => {
    expect(toggleWeekday([ 0, 1, 2, 3, 4, 5 ], 6)).toEqual([]);
    expect(toggleWeekday([ 5 ], 1)).toEqual([ 1, 5 ]);
});

test('getSpendingChange', () => {
    expect(getSpendingChange(112, 100)).toEqual({ kind: 'more', percent: 12 });
    expect(getSpendingChange(50, 100)).toEqual({ kind: 'less', percent: 50 });
    expect(getSpendingChange(100, 100)).toEqual({ kind: 'same', percent: 0 });
    expect(getSpendingChange(9999, 10000)).toEqual({ kind: 'less', percent: 1 });
    expect(getSpendingChange(100, 0).kind).toBe('none');
});
