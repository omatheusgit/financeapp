// Pure helpers for the "Fluxo" report: income sources on the left, expense categories on the right (issue #187).
// Kept directly under src/lib so vite.config.ts puts it in the shared 'common' chunk with views/base.
// Amounts are integer centavos (never floats); only the final conversion to BigDecimal for the chart touches decimals.

import type { BigDecimal } from '@/core/numeral.ts';
import {
    type TransactionCategoricalOverviewAnalysisDataItem,
    type TransactionCategoricalOverviewAnalysisDataItemOutflowItem,
    TransactionCategoricalOverviewAnalysisDataItemType
} from '@/models/transaction.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import type { ExchangeAmountFunction, CategoryStatisticItem } from '@/lib/finance_reports.ts';

export type FlowKind = 'income' | 'expense';

/** Ids of the two synthetic nodes, they never match a real category id. */
export const FLOW_UNCOVERED_ID = 'flow:uncovered';
export const FLOW_LEFT_OVER_ID = 'flow:left-over';

export interface FlowEntry {
    readonly categoryId: string;
    readonly kind: FlowKind;
    readonly cents: number;
}

export interface FlowNode {
    readonly id: string;
    readonly cents: number;
    /** Share of the column total, 0-100 with one decimal. */
    readonly percent: number;
    readonly synthetic: boolean;
}

export interface FlowLink {
    readonly sourceId: string;
    readonly targetId: string;
    readonly cents: number;
}

export interface MonthFlow {
    readonly incomeTotal: number;
    readonly expenseTotal: number;
    readonly sources: FlowNode[];
    readonly targets: FlowNode[];
    readonly links: FlowLink[];
}

export interface FlowCategoryLookup {
    /** Top-level category of the given category and its kind, or null when it is not an income or expense category. */
    getPrimaryCategory(categoryId: string): { id: string, kind: FlowKind } | null;
    getAccountCurrency(accountId: string): string | null;
}

/** Statistic items of one period to per-category entries in the default currency, grouped by top-level category. */
export function toFlowEntries(items: CategoryStatisticItem[], lookup: FlowCategoryLookup, defaultCurrency: string, exchange: ExchangeAmountFunction): FlowEntry[] {
    const totals = new Map<string, FlowEntry>();

    for (const item of items) {
        const primary = lookup.getPrimaryCategory(item.categoryId);
        const currency = lookup.getAccountCurrency(item.accountId);

        if (!primary || !currency) {
            continue;
        }

        let amount: BigDecimal | null = parseBigDecimal(item.amount || '0');

        if (currency !== defaultCurrency) {
            amount = exchange(amount, currency, defaultCurrency);
        }

        if (!amount) {
            continue;
        }

        const key = `${primary.kind}:${primary.id}`;
        const previous = totals.get(key);
        totals.set(key, { categoryId: primary.id, kind: primary.kind, cents: (previous?.cents ?? 0) + amount.truncate().toSafeIntegerNumber() });
    }

    return [ ...totals.values() ];
}

function sumByCategory(entries: FlowEntry[], kind: FlowKind): { id: string, cents: number }[] {
    const totals = new Map<string, number>();

    for (const entry of entries) {
        if (entry.kind === kind) {
            totals.set(entry.categoryId, (totals.get(entry.categoryId) ?? 0) + entry.cents);
        }
    }

    // zero and negative totals (refunds bigger than the spending) draw no flow
    return [ ...totals.entries() ]
        .filter(([ , cents ]) => cents > 0)
        .map(([ id, cents ]) => ({ id, cents }))
        .sort((a, b) => b.cents - a.cents || a.id.localeCompare(b.id));
}

function toPercent(cents: number, total: number): number {
    return total > 0 ? Math.round(cents / total * 1000) / 10 : 0;
}

/**
 * Splits `amount` across weights in proportion, in whole centavos, so the parts always add up to `amount`
 * (largest remainder method; ties go to the earlier weight).
 */
export function allocateProportionally(amount: number, weights: number[]): number[] {
    const total = weights.reduce((sum, weight) => sum + weight, 0);

    if (amount <= 0 || total <= 0) {
        return weights.map(() => 0);
    }

    const parts = weights.map(weight => Math.floor(amount * weight / total));
    let remaining = amount - parts.reduce((sum, part) => sum + part, 0);

    const order = weights
        .map((weight, index) => ({ index, remainder: (amount * weight) % total }))
        .sort((a, b) => b.remainder - a.remainder || a.index - b.index);

    for (const { index } of order) {
        if (remaining <= 0) {
            break;
        }

        parts[index]!++;
        remaining--;
    }

    return parts;
}

/**
 * Splits a table in whole centavos so that every row adds up to its `rowTotals` entry and every column to its
 * `columnTotals` entry (both must have the same sum). Each cell starts at its proportional share rounded down; the
 * leftover centavos go to the cells with the largest fractions that still have room in both their row and column, and
 * whatever is still open after that is paired directly, which always works because the open totals match.
 */
export function allocateBalanced(rowTotals: number[], columnTotals: number[]): number[][] {
    const grand = columnTotals.reduce((sum, value) => sum + value, 0);
    const matrix = rowTotals.map(() => columnTotals.map(() => 0));

    if (grand <= 0 || rowTotals.reduce((sum, value) => sum + value, 0) !== grand) {
        return matrix;
    }

    const rowOpen = [ ...rowTotals ];
    const columnOpen = [ ...columnTotals ];
    const cells: { row: number; column: number; remainder: number }[] = [];

    rowTotals.forEach((rowTotal, row) => {
        columnTotals.forEach((columnTotal, column) => {
            const share = Math.floor(rowTotal * columnTotal / grand);
            matrix[row]![column] = share;
            rowOpen[row]! -= share;
            columnOpen[column]! -= share;
            cells.push({ row, column, remainder: (rowTotal * columnTotal) % grand });
        });
    });

    cells.sort((a, b) => b.remainder - a.remainder || a.row - b.row || a.column - b.column);

    for (const { row, column } of cells) {
        if (rowOpen[row]! > 0 && columnOpen[column]! > 0) {
            matrix[row]![column]!++;
            rowOpen[row]!--;
            columnOpen[column]!--;
        }
    }

    let column = 0;

    for (let row = 0; row < rowOpen.length; row++) {
        while (rowOpen[row]! > 0) {
            while (columnOpen[column]! <= 0) {
                column++;
            }

            const moved = Math.min(rowOpen[row]!, columnOpen[column]!);
            matrix[row]![column]! += moved;
            rowOpen[row]! -= moved;
            columnOpen[column]! -= moved;
        }
    }

    return matrix;
}

/**
 * Builds the flow of one month. The data has no link between a given income and a given expense, so every expense
 * category is paid by the income sources in proportion to what each one brought in, and each source's links add up to
 * exactly its own amount. Spending above the income comes
 * from the synthetic "uncovered" source; income not spent goes to the synthetic "left over" target, so both columns
 * always have the same total.
 */
export function buildMonthFlow(entries: FlowEntry[]): MonthFlow {
    const income = sumByCategory(entries, 'income');
    const expense = sumByCategory(entries, 'expense');
    const incomeTotal = income.reduce((sum, item) => sum + item.cents, 0);
    const expenseTotal = expense.reduce((sum, item) => sum + item.cents, 0);
    const columnTotal = Math.max(incomeTotal, expenseTotal);

    const sourceItems = income.map(item => ({ ...item, synthetic: false }));
    const targetItems = expense.map(item => ({ ...item, synthetic: false }));

    if (expenseTotal > incomeTotal) {
        sourceItems.push({ id: FLOW_UNCOVERED_ID, cents: expenseTotal - incomeTotal, synthetic: true });
    } else if (incomeTotal > expenseTotal) {
        targetItems.push({ id: FLOW_LEFT_OVER_ID, cents: incomeTotal - expenseTotal, synthetic: true });
    }

    const matrix = allocateBalanced(targetItems.map(item => item.cents), sourceItems.map(item => item.cents));
    const links: FlowLink[] = [];

    targetItems.forEach((target, row) => {
        matrix[row]!.forEach((cents, column) => {
            if (cents > 0) {
                links.push({ sourceId: sourceItems[column]!.id, targetId: target.id, cents });
            }
        });
    });

    return {
        incomeTotal,
        expenseTotal,
        sources: sourceItems.map(item => ({ id: item.id, cents: item.cents, percent: toPercent(item.cents, columnTotal), synthetic: item.synthetic })),
        targets: targetItems.map(item => ({ id: item.id, cents: item.cents, percent: toPercent(item.cents, columnTotal), synthetic: item.synthetic })),
        links
    };
}

/** Where a click on a node (or on a flow between two nodes) leads: the entries of one category. */
export interface FlowClickTarget {
    /** 2 = income, 3 = expense, as in the transaction list `type` query parameter. */
    readonly transactionType: 2 | 3;
    readonly categoryId: string;
}

export function resolveFlowClick(flow: MonthFlow, sourceId: string, targetId?: string): FlowClickTarget | null {
    const isRealTarget = (id: string | undefined): id is string => !!id && flow.targets.some(node => node.id === id && !node.synthetic);
    const isRealSource = (id: string | undefined): id is string => !!id && flow.sources.some(node => node.id === id && !node.synthetic);

    // a flow opens the spending of the category it pays; a flow to "left over" opens the income instead
    if (isRealTarget(targetId)) {
        return { transactionType: 3, categoryId: targetId };
    }

    if (isRealTarget(sourceId)) {
        return { transactionType: 3, categoryId: sourceId };
    }

    if (isRealSource(sourceId)) {
        return { transactionType: 2, categoryId: sourceId };
    }

    return null;
}

/** Shapes the flow as the overview items drawn by AccountAndCategorySankeyChart. */
export function toSankeyItems(flow: MonthFlow, getName: (nodeId: string) => string): TransactionCategoricalOverviewAnalysisDataItem[] {
    const targets = new Map<string, TransactionCategoricalOverviewAnalysisDataItem>();

    for (const node of flow.targets) {
        targets.set(node.id, {
            id: node.id,
            name: getName(node.id),
            type: TransactionCategoricalOverviewAnalysisDataItemType.ExpenseByPrimaryCategory,
            displayOrders: [ 0 ],
            hidden: false,
            inflows: [],
            outflows: [],
            value: parseBigDecimal(node.cents),
            totalNonNegativeAmount: parseBigDecimal(node.cents),
            percent: node.percent
        });
    }

    const sources = flow.sources.map<TransactionCategoricalOverviewAnalysisDataItem>(node => {
        const outflows: TransactionCategoricalOverviewAnalysisDataItemOutflowItem[] = flow.links
            .filter(link => link.sourceId === node.id && targets.has(link.targetId))
            .map(link => ({ relatedItem: targets.get(link.targetId)!, amount: parseBigDecimal(link.cents) }));

        return {
            id: node.id,
            name: getName(node.id),
            type: TransactionCategoricalOverviewAnalysisDataItemType.IncomeByPrimaryCategory,
            displayOrders: [ 0 ],
            hidden: false,
            inflows: [],
            outflows,
            value: parseBigDecimal(node.cents),
            totalNonNegativeAmount: parseBigDecimal(node.cents),
            percent: node.percent
        };
    });

    return [ ...sources, ...targets.values() ];
}

export interface SpendingRow extends FlowNode {
    readonly previousCents: number;
    /** Change against the previous period, or null when the category had no spending then. */
    readonly changePercent: number | null;
}

/** Spending categories of a month, biggest first, each with what it had in the previous period. */
export function compareFlowTargets(current: MonthFlow, previous: MonthFlow): SpendingRow[] {
    const before = new Map(previous.targets.filter(node => !node.synthetic).map(node => [ node.id, node.cents ]));

    return current.targets.filter(node => !node.synthetic).map(node => {
        const previousCents = before.get(node.id) ?? 0;

        return {
            ...node,
            // share of the spending, not of the income the flow is drawn from
            percent: toPercent(node.cents, current.expenseTotal),
            previousCents,
            changePercent: previousCents > 0 ? Math.round((node.cents - previousCents) / previousCents * 1000) / 10 : null
        };
    });
}

/**
 * When `month` ('YYYY-MM') is the month of `today` ('YYYY-MM-DD'), the last day of the previous
 * month that compares with it (today's day, or the last day of a shorter month); otherwise null.
 */
export function getComparisonEndDay(month: string, today: string): number | null {
    if (!today.startsWith(month + '-')) {
        return null;
    }

    const [ year, monthNumber ] = month.split('-').map(part => parseInt(part, 10));
    const previousLength = new Date(Date.UTC(year as number, (monthNumber as number) - 1, 0)).getUTCDate();

    return Math.min(parseInt(today.substring(8), 10), previousLength);
}
