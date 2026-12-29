import { describe, expect, test } from 'vitest';

import type { BigDecimal } from '@/core/numeral.ts';
import type { TransactionDailyAmountsResponseItem } from '@/models/transaction.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import {
    type DayTotals,
    addDays,
    addMonths,
    compareCategories,
    compareWeekdays,
    getChangePercent,
    getDailyTotals,
    getDayTotals,
    getExpenseByPrimaryCategory,
    getFirstEntryDate,
    getLastWeekdayDates,
    getMonthlyTotals,
    getWeekday,
    isValidDate,
    trimLeadingEmptyMonths
} from '@/lib/finance_reports.ts';
import { toPersonalItems, toScopedItems } from '@/lib/finance_reports.ts';
import { TransactionRelatedAccountType } from '@/core/transaction.ts';
import { groupWithdrawals } from '@/lib/finance_business.ts';

// Fictitious data only. Amounts are centavos.
const USD_TO_BRL = 5;

function exchange(amount: BigDecimal, from: string, to: string): BigDecimal | null {
    if (from === 'USD' && to === 'BRL') {
        return amount.multiply(USD_TO_BRL);
    }

    return null;
}

function day(date: string, income: number, expense: number): [string, DayTotals] {
    return [date, { income: parseBigDecimal(income), expense: parseBigDecimal(expense), incomplete: false }];
}

describe('date helpers', () => {
    test.each([
        ['2026-12-15', 2], // Tuesday
        ['2026-12-13', 0], // Sunday
        ['2026-12-19', 6], // Saturday
        ['2024-02-29', 4]  // Thursday, leap day
    ])('getWeekday(%s) = %i', (date, weekday) => {
        expect(getWeekday(date)).toBe(weekday);
    });

    test.each([
        ['2026-12-31', 1, '2027-01-01'],
        ['2026-03-01', -1, '2026-02-28'],
        ['2024-03-01', -1, '2024-02-29'],
        ['2026-12-15', -91, '2026-09-15']
    ])('addDays(%s, %i) = %s', (date, days, expected) => {
        expect(addDays(date, days)).toBe(expected);
    });

    test.each([
        ['2026-12', 1, '2027-01'],
        ['2026-01', -1, '2025-12'],
        ['2026-12', -11, '2026-01'],
        ['2026-05', -24, '2024-05']
    ])('addMonths(%s, %i) = %s', (month, months, expected) => {
        expect(addMonths(month, months)).toBe(expected);
    });

    test.each([
        ['2026-12-17', true],
        ['2026-02-29', false],
        ['2026-13-01', false],
        ['17/12/2026', false]
    ])('isValidDate(%s) = %s', (date, expected) => {
        expect(isValidDate(date)).toBe(expected);
    });
});

describe('getChangePercent', () => {
    test.each([
        [150, 100, 50],
        [50, 100, -50],
        [100, 100, 0],
        [1, 3, -66.7],
        [100, 0, null]
    ])('from %i to %i', (current, previous, expected) => {
        expect(getChangePercent(parseBigDecimal(current), parseBigDecimal(previous))).toBe(expected);
    });
});

describe('getDailyTotals', () => {
    test('sums currencies into the default currency and flags missing rates', () => {
        const items: TransactionDailyAmountsResponseItem[] = [
            { date: '2026-12-15', amounts: [
                { currency: 'BRL', incomeAmount: '0', expenseAmount: '4590' },
                { currency: 'USD', incomeAmount: '0', expenseAmount: '1000' }
            ] },
            { date: '2026-12-16', amounts: [
                { currency: 'BRL', incomeAmount: '500000', expenseAmount: '0' },
                { currency: 'EUR', incomeAmount: '0', expenseAmount: '700' }
            ] }
        ];

        const totals = getDailyTotals(items, 'BRL', exchange);

        expect(totals.get('2026-12-15')?.expense.toString()).toBe('9590');
        expect(totals.get('2026-12-15')?.incomplete).toBe(false);
        expect(totals.get('2026-12-16')?.income.toString()).toBe('500000');
        expect(totals.get('2026-12-16')?.expense.toString()).toBe('0');
        expect(totals.get('2026-12-16')?.incomplete).toBe(true);
    });
});

describe('getLastWeekdayDates', () => {
    test('ends on the end date when it is the weekday', () => {
        expect(getLastWeekdayDates('2026-12-15', 2, 3)).toEqual(['2026-12-01', '2026-12-08', '2026-12-15']);
    });

    test('goes back to the previous weekday otherwise', () => {
        expect(getLastWeekdayDates('2026-12-17', 2, 2)).toEqual(['2026-12-08', '2026-12-15']);
        expect(getLastWeekdayDates('2026-12-17', 5, 2)).toEqual(['2026-12-04', '2026-12-11']);
    });
});

describe('compareWeekdays', () => {
    const totals = new Map<string, DayTotals>([
        day('2026-11-24', 0, 3000),
        day('2026-12-01', 0, 0),
        day('2026-12-08', 0, 6000),
        day('2026-12-15', 0, 4500),
        day('2026-12-16', 0, 99999) // Wednesday, must be ignored
    ]);

    test('every Tuesday of the last 4 weeks, days without entries count as zero', () => {
        const result = compareWeekdays(totals, '2026-12-17', 2, 4);

        expect(result.days.map(d => d.date)).toEqual(['2026-11-24', '2026-12-01', '2026-12-08', '2026-12-15']);
        expect(result.days.map(d => d.expense.toString())).toEqual(['3000', '0', '6000', '4500']);
        expect(result.averageExpense.toString()).toBe('3375');
        expect(result.highestExpenseDate).toBe('2026-12-08');
        expect(result.lowestExpenseDate).toBe('2026-12-01');
        expect(result.daysWithoutExpense).toBe(1);
        // latest 4500 against the average of the 3 previous Tuesdays (3000)
        expect(result.latestVsAverageExpensePercent).toBe(50);
    });

    test('average truncates leftover centavos', () => {
        const result = compareWeekdays(new Map([day('2026-12-15', 0, 100)]), '2026-12-15', 2, 3);

        expect(result.averageExpense.toString()).toBe('33');
    });

    test('no spending at all gives no highest day and no change percent', () => {
        const result = compareWeekdays(new Map(), '2026-12-15', 2, 2);

        expect(result.highestExpenseDate).toBeNull();
        expect(result.latestVsAverageExpensePercent).toBeNull();
        expect(result.daysWithoutExpense).toBe(2);
    });
});

describe('getDayTotals', () => {
    test('returns zero for a day without entries', () => {
        const result = getDayTotals(new Map(), '2026-09-15');

        expect(result.date).toBe('2026-09-15');
        expect(result.expense.isZero()).toBe(true);
    });
});

describe('getMonthlyTotals', () => {
    test('groups by month, fills empty months and compares with the previous month', () => {
        const totals = new Map<string, DayTotals>([
            day('2026-09-30', 1000, 1000), // outside the 3-month window
            day('2026-10-05', 500000, 120000),
            day('2026-10-20', 0, 30000),
            day('2026-12-01', 500000, 225000),
            day('2026-12-18', 0, 7000) // after the end date
        ]);

        const result = getMonthlyTotals(totals, '2026-12-17', 3);

        expect(result.map(m => m.month)).toEqual(['2026-10', '2026-11', '2026-12']);
        expect(result.map(m => m.expense.toString())).toEqual(['150000', '0', '225000']);
        expect(result.map(m => m.net.toString())).toEqual(['350000', '0', '275000']);
        expect(result.map(m => m.expenseChangePercent)).toEqual([null, -100, null]);
    });
});

describe('trimLeadingEmptyMonths', () => {
    test('keeps months from the first one with entries, including empty months after it', () => {
        const totals = new Map<string, DayTotals>([day('2026-10-05', 0, 100), day('2026-12-01', 0, 100)]);
        const result = trimLeadingEmptyMonths(getMonthlyTotals(totals, '2026-12-17', 6));

        expect(result.map(m => m.month)).toEqual(['2026-10', '2026-11', '2026-12']);
    });

    test('keeps only the current month when there is no entry at all', () => {
        const result = trimLeadingEmptyMonths(getMonthlyTotals(new Map(), '2026-12-17', 12));

        expect(result.map(m => m.month)).toEqual(['2026-12']);
    });
});

describe('category breakdown', () => {
    // Fictitious categories: 10 Food (expense) > 11 Groceries, 12 Delivery; 20 Transport; 30 Salary (income)
    const parents: Record<string, string> = { '10': '10', '11': '10', '12': '10', '20': '20' };
    const currencies: Record<string, string> = { a1: 'BRL', a2: 'USD', a3: 'EUR' };
    const lookup = {
        getPrimaryExpenseCategoryId: (id: string) => parents[id] ?? null,
        getAccountCurrency: (id: string) => currencies[id] ?? null
    };

    test('groups subcategories under the top-level category and converts currencies', () => {
        const result = getExpenseByPrimaryCategory([
            { categoryId: '11', accountId: 'a1', amount: '4590' },
            { categoryId: '12', accountId: 'a2', amount: '1000' },
            { categoryId: '20', accountId: 'a1', amount: '2500' },
            { categoryId: '30', accountId: 'a1', amount: '500000' },
            { categoryId: '20', accountId: 'a3', amount: '700' },
            { categoryId: '11', accountId: 'unknown', amount: '100' }
        ], lookup, 'BRL', exchange);

        expect(result.get('10')?.toString()).toBe('9590');
        expect(result.get('20')?.toString()).toBe('2500');
        expect(result.has('30')).toBe(false);
    });

    test('compares two days, biggest spending first', () => {
        const first = new Map<string, BigDecimal>([[ '10', parseBigDecimal(1800) ], [ '20', parseBigDecimal(0) ]]);
        const second = new Map<string, BigDecimal>([[ '10', parseBigDecimal(9000) ], [ '40', parseBigDecimal(12000) ]]);
        const rows = compareCategories(first, second);

        expect(rows.map(r => r.categoryId)).toEqual(['40', '10']);
        expect(rows.map(r => r.difference.toString())).toEqual(['-12000', '-7200']);
    });
});

describe('weeks before the first entry', () => {
    test('are not counted as days without spending', () => {
        // first entry ever on 2026-12-01: the Tuesdays before it are not habits
        const totals = new Map<string, DayTotals>([day('2026-12-08', 0, 6000), day('2026-12-01', 0, 2000)]);
        const result = compareWeekdays(totals, '2026-12-17', 2, 13, getFirstEntryDate(totals));

        expect(result.days.map(d => d.date)).toEqual(['2026-12-01', '2026-12-08', '2026-12-15']);
        expect(result.averageExpense.toString()).toBe('2666');
        expect(result.daysWithoutExpense).toBe(1);
    });

    test('keeps the latest day when the first entry is after it', () => {
        const totals = new Map<string, DayTotals>([day('2026-12-16', 0, 100)]);

        expect(compareWeekdays(totals, '2026-12-17', 2, 4, getFirstEntryDate(totals)).days.map(d => d.date)).toEqual(['2026-12-15']);
    });
});

describe('running month against the previous one', () => {
    const totals = new Map<string, DayTotals>([
        day('2026-10-05', 0, 50000),
        day('2026-10-25', 0, 50000),
        day('2026-11-05', 0, 40000),
        day('2026-11-25', 0, 60000),
        day('2026-12-05', 0, 60000)
    ]);

    test('compares the running month with the same days only', () => {
        const result = getMonthlyTotals(totals, '2026-12-17', 3);

        // November is complete (same total as October); December 1-17 against November 1-17
        expect(result.map(m => m.expenseChangePercent)).toEqual([null, 0, 50]);
        expect(result.map(m => m.expense.toString())).toEqual(['100000', '100000', '60000']);
    });
});

describe('personal view of the statistics', () => {
    test('drops the company entries and keeps what it paid the user', () => {
        const items = [
            { categoryId: '1', accountId: 'company', amount: '500' },
            { categoryId: '2', accountId: 'mine', amount: '300' },
            { categoryId: '3', accountId: 'mine', amount: '200', relatedAccountId: 'company', relatedAccountType: TransactionRelatedAccountType.TransferFrom }
        ];
        const { own, pay } = toPersonalItems(items, id => id === 'company');

        expect(own.map(item => item.categoryId)).toEqual([ '2', '3' ]);
        expect(pay.map(item => item.categoryId)).toEqual([ '3' ]);
    });
});

describe('groupWithdrawals', () => {
    test('adds what left the company per transfer category, biggest first', () => {
        const items = [
            { categoryId: 'proLabore', accountId: 'checking', amount: '100000' },
            { categoryId: 'profit', accountId: 'checking', amount: '300000' },
            { categoryId: 'profit', accountId: 'savings', amount: '50000' },
            { categoryId: 'profit', accountId: 'unknown', amount: '1' }
        ];

        expect(groupWithdrawals(items, id => id === 'unknown' ? null : 'BRL', 'BRL', () => null)).toEqual([
            { categoryId: 'profit', cents: 350000 },
            { categoryId: 'proLabore', cents: 100000 }
        ]);
    });
});

describe('toScopedItems', () => {
    const isCompany = (id: string): boolean => id === 'company';
    const expense = { categoryId: 'health', accountId: 'company', amount: '20000' };
    const own = { categoryId: 'food', accountId: 'checking', amount: '3000' };
    const pay = { categoryId: 'transfer', accountId: 'checking', amount: '500000', relatedAccountId: 'company', relatedAccountType: TransactionRelatedAccountType.TransferFrom };
    const items = [ expense, own, pay ];

    test('keeps the company out of the personal scope and counts its pay', () => {
        expect(toScopedItems(items, isCompany, 'personal')).toEqual({ own: [ own, pay ], pay: [ pay ], transferred: [] });
    });

    test('keeps only the company account in the company scope and only informs what it transferred', () => {
        expect(toScopedItems(items, isCompany, 'company')).toEqual({ own: [ expense ], pay: [], transferred: [ pay ] });
    });

    test('adds both sides without counting the pay as income', () => {
        expect(toScopedItems(items, isCompany, 'all')).toEqual({ own: items, pay: [], transferred: [] });
    });
});
