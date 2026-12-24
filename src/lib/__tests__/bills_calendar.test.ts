import { describe, expect, test } from 'vitest';

import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import type { CardResponse, RecurringBillOccurrenceResponse } from '@/models/finance_bills.ts';
import type { InstallmentPlanResponse } from '@/models/finance_installment.ts';
import {
    buildCalendarItems,
    buildMonthGrid,
    getCardLimitUsage,
    getDayKinds,
    getFirstWeekdayOfMonth,
    getItemDate,
    getWeekdayOrder,
    groupItemsByDay,
    readBillsViewMode,
    saveBillsViewMode,
    shiftYearMonth,
    summarizeBills,
    type BillsCalendarItem
} from '@/lib/bills_calendar.ts';

const ZONES: Record<string, number> = { 'UTC': 0, 'America/Sao_Paulo': -180 };
const inZone = (zone: string) => (unixTime: number) => parseDateTimeFromUnixTimeWithTimezoneOffset(unixTime, ZONES[zone]!);

function item(partial: Partial<BillsCalendarItem>): BillsCalendarItem {
    return {
        key: 'k', kind: 'bill', name: 'Rent', accountId: '1', currency: 'BRL', amount: 1000,
        dueUnixTime: 0, paid: false, overdue: false, refId: 'r', ...partial
    };
}

describe('getWeekdayOrder', () => {
    test.each([
        [0, [0, 1, 2, 3, 4, 5, 6]],
        [1, [1, 2, 3, 4, 5, 6, 0]],
        [6, [6, 0, 1, 2, 3, 4, 5]],
        [9, [0, 1, 2, 3, 4, 5, 6]]
    ])('first day %i', (first, want) => {
        expect(getWeekdayOrder(first)).toEqual(want);
    });
});

describe('getFirstWeekdayOfMonth', () => {
    test.each([
        [2026, 12, 2], // Tuesday
        [2026, 11, 0], // Sunday
        [2024, 2, 4] // Thursday
    ])('%i-%i', (year, month, want) => {
        expect(getFirstWeekdayOfMonth(year, month)).toBe(want);
    });
});

describe('buildMonthGrid', () => {
    test('December 2026 starting on Sunday', () => {
        const grid = buildMonthGrid(2026, 12, 0);
        expect(grid).toHaveLength(5);
        expect(grid.every(week => week.length === 7)).toBe(true);
        expect(grid[0]![0]).toEqual({ year: 2026, month: 11, day: 29, inMonth: false });
        expect(grid[0]![2]).toEqual({ year: 2026, month: 12, day: 1, inMonth: true });
        expect(grid[4]![4]).toEqual({ year: 2026, month: 12, day: 31, inMonth: true });
        expect(grid[4]![5]).toEqual({ year: 2027, month: 1, day: 1, inMonth: false });
    });

    test('December 2026 starting on Monday', () => {
        const grid = buildMonthGrid(2026, 12, 1);
        expect(grid[0]![0]).toEqual({ year: 2026, month: 11, day: 30, inMonth: false });
        expect(grid[0]![1]!.day).toBe(1);
    });

    test('a month that starts on the first day of the week has no leading days', () => {
        const grid = buildMonthGrid(2026, 11, 0);
        expect(grid[0]![0]).toEqual({ year: 2026, month: 11, day: 1, inMonth: true });
        expect(grid).toHaveLength(5);
    });

    test('February 2026 fits four weeks when it starts on the first day', () => {
        expect(buildMonthGrid(2026, 2, 0)).toHaveLength(4);
    });

    test('a month can need six weeks', () => {
        expect(buildMonthGrid(2026, 8, 0)).toHaveLength(6);
    });

    test.each([[2024, 2, 29], [2026, 2, 28], [2026, 12, 31], [2026, 4, 30]])('%i-%i has %i days', (year, month, days) => {
        const inMonth = buildMonthGrid(year, month, 1).flat().filter(cell => cell.inMonth);
        expect(inMonth).toHaveLength(days);
    });
});

describe('shiftYearMonth', () => {
    test.each([
        [2026, 12, 1, { year: 2027, month: 1 }],
        [2026, 1, -1, { year: 2025, month: 12 }],
        [2026, 5, 0, { year: 2026, month: 5 }]
    ])('%i-%i by %i', (year, month, delta, want) => {
        expect(shiftYearMonth(year, month, delta)).toEqual(want);
    });
});

describe('time zone grouping', () => {
    // 2026-12-10 02:30 UTC is still December 9 in São Paulo (UTC-3).
    const unix = Date.UTC(2026, 11, 10, 2, 30) / 1000;

    test('getItemDate follows the given zone', () => {
        expect(getItemDate(unix, inZone('UTC'))).toEqual({ year: 2026, month: 12, day: 10 });
        expect(getItemDate(unix, inZone('America/Sao_Paulo'))).toEqual({ year: 2026, month: 12, day: 9 });
    });

    test('groupItemsByDay keeps items by local day and drops other months', () => {
        const items = [
            item({ key: 'a', dueUnixTime: unix }),
            item({ key: 'b', dueUnixTime: unix + 3600 * 20 }),
            item({ key: 'c', dueUnixTime: Date.UTC(2027, 0, 5, 12) / 1000 }),
            item({ key: 'd', dueUnixTime: unix - 600, name: 'Aluguel' })
        ];
        const grouped = groupItemsByDay(items, 2026, 12, inZone('America/Sao_Paulo'));
        expect(Object.keys(grouped).sort()).toEqual(['10', '9']);
        expect(grouped[9]!.map(i => i.key)).toEqual(['d', 'a']);
        expect(grouped[10]!.map(i => i.key)).toEqual(['b']);
    });

    test('an item near midnight moves across the month boundary with the zone', () => {
        const items = [item({ dueUnixTime: Date.UTC(2026, 11, 1, 1, 0) / 1000 })];
        expect(groupItemsByDay(items, 2026, 12, inZone('UTC'))[1]).toHaveLength(1);
        expect(groupItemsByDay(items, 2026, 12, inZone('America/Sao_Paulo'))).toEqual({});
        expect(groupItemsByDay(items, 2026, 11, inZone('America/Sao_Paulo'))[30]).toHaveLength(1);
    });
});

describe('getDayKinds', () => {
    test('distinct kinds in a stable order', () => {
        const items = [item({ kind: 'installment' }), item({ kind: 'bill' }), item({ kind: 'installment' })];
        expect(getDayKinds(items)).toEqual(['bill', 'installment']);
        expect(getDayKinds(undefined)).toEqual([]);
    });
});

const noon = (day: number) => Date.UTC(2026, 11, day, 15) / 1000;

const occurrences = [
    { id: 'o1', billId: 'b1', name: 'Aluguel', accountId: '0', categoryId: '0', year: 2026, month: 12, dueUnixTime: noon(5), expectedAmount: 150000, paid: false, paidAmount: 0, paidUnixTime: 0, overdue: true },
    { id: 'o2', billId: 'b2', name: 'Internet', accountId: '0', categoryId: '0', year: 2026, month: 12, dueUnixTime: noon(20), expectedAmount: 9990, paid: true, paidAmount: 10000, paidUnixTime: noon(19), overdue: false }
] as RecurringBillOccurrenceResponse[];

const statement = (over: Partial<NonNullable<CardResponse['statement']>>) => ({
    year: 2026, month: 12, periodStartUnixTime: 0, closingUnixTime: noon(1), dueUnixTime: noon(10), amount: 50000,
    status: 'closed', overdue: false, paidAmount: 0, paidUnixTime: 0, paymentTransactionId: '0', paymentTransferCreated: false, ...over
}) as NonNullable<CardResponse['statement']>;

const cards = [
    { accountId: 'c1', name: 'Cartão A', currency: 'BRL', configured: true, closingDay: 1, dueDay: 10, statement: statement({}) },
    { accountId: 'c2', name: 'Cartão B', currency: 'BRL', configured: false, closingDay: 0, dueDay: 0 },
    { accountId: 'c3', name: 'Cartão C', currency: 'BRL', configured: true, closingDay: 1, dueDay: 15, statement: statement({ status: 'paid', paidAmount: 7000, amount: 7000, dueUnixTime: noon(15) }) }
] as CardResponse[];

const plans = [
    { id: 'p1', description: 'Notebook', count: 12, accountId: 'c1', progress: { nextNumber: 3, nextAmount: 20000, nextDueUnixTime: noon(25) } },
    { id: 'p2', description: 'Done', count: 2, accountId: 'c1', progress: { paid: 2, count: 2 } }
] as unknown as InstallmentPlanResponse[];

describe('buildCalendarItems and summarizeBills', () => {
    const items = buildCalendarItems(occurrences, cards, plans, () => 'BRL');

    test('merges bills, configured statements and next installments', () => {
        expect(items.map(i => i.key)).toEqual([
            'bill-o1', 'bill-o2', 'statement-c1-2026-12', 'statement-c3-2026-12', 'installment-p1-3'
        ]);
        expect(items.find(i => i.kind === 'installment')?.name).toBe('Notebook 3/12');
        expect(items.find(i => i.key === 'bill-o2')?.amount).toBe(10000);
        expect(items.find(i => i.key === 'statement-c3-2026-12')?.paid).toBe(true);
    });

    test('summary counts unpaid bills and statements, not installments or paid items', () => {
        const summary = summarizeBills(items, 2026, 12, inZone('UTC'));
        expect(summary.toPayByCurrency).toEqual({ BRL: 200000 });
        expect(summary.openCount).toBe(2);
        expect(summary.overdueCount).toBe(1);
    });

    test('a statement with nothing to charge is not counted as to pay', () => {
        const empty = [item({ kind: 'statement', amount: 0, overdue: true, dueUnixTime: Date.UTC(2026, 11, 10) / 1000 })];
        expect(summarizeBills(empty, 2026, 12, inZone('UTC'))).toEqual({ toPayByCurrency: {}, openCount: 0, overdueCount: 0 });
    });

    test('summary ignores items due in other months', () => {
        expect(summarizeBills(items, 2027, 1, inZone('UTC'))).toEqual({ toPayByCurrency: {}, openCount: 0, overdueCount: 0 });
    });

    test('a paid statement is never overdue and a negative statement counts as zero', () => {
        const list = buildCalendarItems([], [
            { ...cards[0]!, statement: statement({ amount: -500, overdue: true }) },
            { ...cards[0]!, accountId: 'c9', statement: statement({ status: 'paid', overdue: true, paidAmount: 1 }) }
        ], [], () => 'BRL');
        expect(list[0]!.amount).toBe(0);
        expect(list[1]!.overdue).toBe(false);
    });
});

describe('getCardLimitUsage', () => {
    test.each([
        [100000, -20000, 20000, 80000, 0.2, 'ok'],
        [100000, -80000, 80000, 20000, 0.8, 'warning'],
        [100000, -130000, 130000, -30000, 1, 'over'],
        [100000, 5000, 0, 100000, 0, 'ok']
    ] as const)('limit %i balance %i', (limit, balance, used, available, ratio, level) => {
        expect(getCardLimitUsage(limit, balance)).toEqual({ limit, used, available, ratio, level });
    });

    test.each([[0], [-1], [NaN]])('no usage without a limit (%f)', limit => {
        expect(getCardLimitUsage(limit, -100)).toBeNull();
    });
});

describe('view mode storage', () => {
    test('defaults to list and remembers calendar', () => {
        const data: Record<string, string> = {};
        const storage = { getItem: (k: string) => data[k] ?? null, setItem: (k: string, v: string) => { data[k] = v; } };
        expect(readBillsViewMode(storage)).toBe('list');
        saveBillsViewMode('calendar', storage);
        expect(readBillsViewMode(storage)).toBe('calendar');
        saveBillsViewMode('list', storage);
        expect(readBillsViewMode(storage)).toBe('list');
    });

    test('survives a storage that throws', () => {
        const broken = { getItem: () => { throw new Error('x'); }, setItem: () => { throw new Error('x'); } };
        expect(readBillsViewMode(broken)).toBe('list');
        expect(() => saveBillsViewMode('calendar', broken)).not.toThrow();
    });
});

describe('summarizeBills with a late bill of an earlier month', () => {
    test('counts it as to pay and overdue in the current month', () => {
        const late = item({ overdue: true, amount: 9990, currency: 'BRL', dueUnixTime: Date.UTC(2026, 11, 20, 15) / 1000 });
        const summary = summarizeBills([late], 2027, 1, undefined, true);

        expect(summary.toPayByCurrency).toEqual({ BRL: 9990 });
        expect(summary.overdueCount).toBe(1);
    });
});
