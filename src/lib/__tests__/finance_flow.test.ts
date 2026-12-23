import { describe, expect, it } from 'vitest';

import {
    FLOW_LEFT_OVER_ID,
    FLOW_UNCOVERED_ID,
    type FlowEntry,
    allocateBalanced,
    allocateProportionally,
    buildMonthFlow,
    compareFlowTargets,
    getComparisonEndDay,
    resolveFlowClick,
    toFlowEntries,
    toSankeyItems
} from '@/lib/finance_flow.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';

const income = (categoryId: string, cents: number): FlowEntry => ({ categoryId, kind: 'income', cents });
const expense = (categoryId: string, cents: number): FlowEntry => ({ categoryId, kind: 'expense', cents });
const sum = (values: number[]): number => values.reduce((total, value) => total + value, 0);

describe('allocateProportionally', () => {
    it('always adds up to the amount', () => {
        expect(allocateProportionally(100, [ 1, 1, 1 ])).toEqual([ 34, 33, 33 ]);
        expect(sum(allocateProportionally(1001, [ 7, 3, 11 ]))).toBe(1001);
    });

    it('returns zeros for no amount or no weight', () => {
        expect(allocateProportionally(0, [ 1, 2 ])).toEqual([ 0, 0 ]);
        expect(allocateProportionally(50, [ 0, 0 ])).toEqual([ 0, 0 ]);
    });
});

describe('buildMonthFlow', () => {
    it('leaves the unspent income in a left over node', () => {
        const flow = buildMonthFlow([ income('salary', 500000), expense('rent', 150000), expense('food', 100000) ]);

        expect(flow.incomeTotal).toBe(500000);
        expect(flow.expenseTotal).toBe(250000);
        expect(flow.targets.map(node => node.id)).toEqual([ 'rent', 'food', FLOW_LEFT_OVER_ID ]);
        expect(flow.targets.find(node => node.id === FLOW_LEFT_OVER_ID)).toMatchObject({ cents: 250000, synthetic: true, percent: 50 });
        expect(sum(flow.links.map(link => link.cents))).toBe(500000);
    });

    it('covers spending above the income with an uncovered source', () => {
        const flow = buildMonthFlow([ income('salary', 100000), expense('rent', 150000) ]);

        expect(flow.sources.map(node => node.id)).toEqual([ 'salary', FLOW_UNCOVERED_ID ]);
        expect(flow.links).toEqual([
            { sourceId: 'salary', targetId: 'rent', cents: 100000 },
            { sourceId: FLOW_UNCOVERED_ID, targetId: 'rent', cents: 50000 }
        ]);
    });

    it('splits each expense across the incomes in proportion, keeping every expense exact', () => {
        const flow = buildMonthFlow([ income('a', 300), income('b', 100), expense('x', 101), expense('y', 99), expense('z', 200) ]);

        for (const target of flow.targets) {
            expect(sum(flow.links.filter(link => link.targetId === target.id).map(link => link.cents))).toBe(target.cents);
        }

        expect(flow.links.find(link => link.sourceId === 'a' && link.targetId === 'z')?.cents).toBe(150);
    });

    it('merges entries of the same category and sorts biggest first', () => {
        const flow = buildMonthFlow([ income('s', 10000), expense('a', 100), expense('b', 700), expense('a', 300) ]);

        expect(flow.targets.slice(0, 2).map(node => [ node.id, node.cents ])).toEqual([ [ 'b', 700 ], [ 'a', 400 ] ]);
    });

    it('ignores zero and negative category totals', () => {
        const flow = buildMonthFlow([ income('s', 1000), expense('refund', -50), expense('zero', 0) ]);

        expect(flow.expenseTotal).toBe(0);
        expect(flow.targets.map(node => node.id)).toEqual([ FLOW_LEFT_OVER_ID ]);
    });

    it('is empty when the month has no entries', () => {
        expect(buildMonthFlow([])).toEqual({ incomeTotal: 0, expenseTotal: 0, sources: [], targets: [], links: [] });
    });
});

describe('toFlowEntries', () => {
    const lookup = {
        getPrimaryCategory: (id: string) => id === 'rent-sub' ? { id: 'rent', kind: 'expense' as const } : id === 'pay' ? { id: 'pay', kind: 'income' as const } : null,
        getAccountCurrency: (id: string) => id === 'usd' ? 'USD' : id === 'brl' ? 'BRL' : null
    };
    const exchange = (amount: ReturnType<typeof parseBigDecimal>) => amount.multiply(parseBigDecimal(5));

    it('groups by top-level category, converts currencies and skips unknown items', () => {
        const entries = toFlowEntries([
            { categoryId: 'rent-sub', accountId: 'brl', amount: '1000' },
            { categoryId: 'rent-sub', accountId: 'usd', amount: '100' },
            { categoryId: 'pay', accountId: 'brl', amount: '9000' },
            { categoryId: 'transfer', accountId: 'brl', amount: '5' },
            { categoryId: 'pay', accountId: 'missing', amount: '5' }
        ], lookup, 'BRL', exchange);

        expect(entries).toEqual([ expense('rent', 1500), income('pay', 9000) ]);
    });
});

describe('resolveFlowClick', () => {
    const flow = buildMonthFlow([ income('salary', 1000), expense('rent', 300) ]);

    it('opens the expense category for a flow or an expense node', () => {
        expect(resolveFlowClick(flow, 'salary', 'rent')).toEqual({ transactionType: 3, categoryId: 'rent' });
        expect(resolveFlowClick(flow, 'rent')).toEqual({ transactionType: 3, categoryId: 'rent' });
    });

    it('opens the income category for an income node or a flow to left over', () => {
        expect(resolveFlowClick(flow, 'salary')).toEqual({ transactionType: 2, categoryId: 'salary' });
        expect(resolveFlowClick(flow, 'salary', FLOW_LEFT_OVER_ID)).toEqual({ transactionType: 2, categoryId: 'salary' });
    });

    it('does nothing for synthetic nodes', () => {
        expect(resolveFlowClick(flow, FLOW_LEFT_OVER_ID)).toBeNull();
    });
});

describe('toSankeyItems', () => {
    it('links income items to expense items with the allocated amounts', () => {
        const flow = buildMonthFlow([ income('salary', 1000), expense('rent', 300) ]);
        const items = toSankeyItems(flow, id => id.toUpperCase());
        const salary = items.find(item => item.id === 'salary')!;

        expect(items.map(item => item.name)).toEqual([ 'SALARY', 'RENT', FLOW_LEFT_OVER_ID.toUpperCase() ]);
        expect(salary.outflows.map(outflow => [ outflow.relatedItem.id, outflow.amount.toSafeIntegerNumber() ])).toEqual([ [ 'rent', 300 ], [ FLOW_LEFT_OVER_ID, 700 ] ]);
    });
});

describe('allocateBalanced', () => {
    it('keeps rows and columns exact for the reported case', () => {
        const matrix = allocateBalanced([ 101, 101, 198 ], [ 300, 100 ]);

        expect(matrix.map(sum)).toEqual([ 101, 101, 198 ]);
        expect([ 0, 1 ].map(column => sum(matrix.map(row => row[column]!)))).toEqual([ 300, 100 ]);
    });

    it('keeps rows and columns exact for random tables', () => {
        let seed = 12345;
        const next = (max: number): number => {
            seed = (seed * 1103515245 + 12345) % 2147483648;
            return seed % (max + 1);
        };

        for (let round = 0; round < 200; round++) {
            const columns = Array.from({ length: 1 + next(5) }, () => next(100000));
            const total = sum(columns);
            const rows: number[] = [];
            let left = total;

            for (let i = 0, count = 1 + next(6); i < count; i++) {
                const part = i === count - 1 ? left : next(left);
                rows.push(part);
                left -= part;
            }

            const matrix = allocateBalanced(rows, columns);

            expect(matrix.map(sum)).toEqual(rows);
            columns.forEach((value, column) => expect(sum(matrix.map(row => row[column]!))).toBe(value));
            expect(matrix.every(row => row.every(cents => Number.isInteger(cents) && cents >= 0))).toBe(true);
        }
    });
});

describe('buildMonthFlow link balance', () => {
    it('makes outgoing links add up to each source and incoming links to each target', () => {
        const flow = buildMonthFlow([ income('a', 300), income('b', 100), expense('x', 101), expense('y', 101), expense('z', 198) ]);

        for (const source of flow.sources) {
            expect(sum(flow.links.filter(link => link.sourceId === source.id).map(link => link.cents))).toBe(source.cents);
        }

        for (const target of flow.targets) {
            expect(sum(flow.links.filter(link => link.targetId === target.id).map(link => link.cents))).toBe(target.cents);
        }
    });
});

describe('spending compared with the month before', () => {
    it('lists the categories biggest first with the change', () => {
        const current = buildMonthFlow([
            { categoryId: 'food', kind: 'expense', cents: 30000 },
            { categoryId: 'home', kind: 'expense', cents: 90000 },
            { categoryId: 'pet', kind: 'expense', cents: 5000 },
            { categoryId: 'salary', kind: 'income', cents: 200000 }
        ]);
        const previous = buildMonthFlow([
            { categoryId: 'food', kind: 'expense', cents: 20000 },
            { categoryId: 'home', kind: 'expense', cents: 100000 }
        ]);

        expect(compareFlowTargets(current, previous).map(row => [ row.id, row.previousCents, row.changePercent ])).toEqual([
            [ 'home', 100000, -10 ],
            [ 'food', 20000, 50 ],
            [ 'pet', 0, null ]
        ]);
        expect(compareFlowTargets(current, previous).map(row => row.percent)).toEqual([ 72, 24, 4 ]);
    });

    it('compares a running month with the same days of the previous one', () => {
        expect(getComparisonEndDay('2026-12', '2026-12-23')).toBe(23);
        expect(getComparisonEndDay('2027-03', '2027-03-31')).toBe(28);
        expect(getComparisonEndDay('2026-11', '2026-12-23')).toBeNull();
    });
});
