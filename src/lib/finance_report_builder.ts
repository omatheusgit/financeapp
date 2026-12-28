// Calculations of the guided "Build your own" report block (desktop now, phone later).
// Kept directly under src/lib so vite.config.ts puts it in the shared 'common' chunk with views/base.
// Amounts are BigDecimal values in centavos, dates are 'YYYY-MM-DD' strings.

import type { BigDecimal } from '@/core/numeral.ts';

import { BIG_DECIMAL_ZERO } from '@/lib/numeral.ts';
import { type DayTotals, addDays, addMonths, getWeekday } from '@/lib/finance_reports.ts';

export type BuilderView = 'month' | 'weekday' | 'total';
export type BuilderMonths = 1 | 3 | 6 | 12;

export interface BuilderQuery {
    /** Id of a top-level expense category, or '' for everything. */
    readonly categoryId: string;
    readonly months: BuilderMonths;
    /** 0 = Sunday ... 6 = Saturday; empty means every day. */
    readonly weekdays: number[];
    readonly view: BuilderView;
    readonly withoutFixed: boolean;
}

export const DEFAULT_BUILDER_QUERY: BuilderQuery = { categoryId: '', months: 3, weekdays: [], view: 'month', withoutFixed: false };

/** Fewer days with spending than this cannot be called a habit. */
export const LOW_DATA_DAYS = 8;

export interface ExpenseCategoryNode {
    readonly id: string;
    readonly subCategoryIds: string[];
}

/**
 * Category ids to leave out of the daily amounts so only the asked spending remains.
 * The fixed bills filter applies to "everything" only: a category chosen by name is shown whole.
 */
export function getExcludedCategoryIds(categories: ExpenseCategoryNode[], query: Pick<BuilderQuery, 'categoryId' | 'withoutFixed'>, fixedCategoryIds: ReadonlySet<string>): string[] {
    const excluded: string[] = [];

    for (const category of categories) {
        for (const id of [ category.id, ...category.subCategoryIds ]) {
            const outsideChoice = !!query.categoryId && category.id !== query.categoryId;
            const fixed = !query.categoryId && query.withoutFixed && fixedCategoryIds.has(id);

            if (outsideChoice || fixed) {
                excluded.push(id);
            }
        }
    }

    return excluded.sort();
}

/** Adds or removes a weekday; all seven is the same as no filter. */
export function toggleWeekday(weekdays: number[], weekday: number): number[] {
    const next = weekdays.includes(weekday) ? weekdays.filter(value => value !== weekday) : [ ...weekdays, weekday ];
    return next.length >= 7 ? [] : next.sort((a, b) => a - b);
}

export interface BuilderMonthTotal {
    readonly month: string;
    readonly total: BigDecimal;
    readonly running: boolean;
}

export interface BuilderWeekdayAverage {
    readonly weekday: number;
    readonly average: BigDecimal;
}

export interface BuilderResult {
    readonly total: BigDecimal;
    readonly daysWithSpending: number;
    readonly incomplete: boolean;
    readonly months: BuilderMonthTotal[];
    /** Average of the months already over, null when there is none. */
    readonly closedMonthsAverage: BigDecimal | null;
    readonly weekdays: BuilderWeekdayAverage[];
    /** The weekday with the highest average, null when there is no spending before today. */
    readonly topWeekday: BuilderWeekdayAverage | null;
    /** Share of all spending of the period (without fixed bills when asked), null when the selection is everything. */
    readonly sharePercent: number | null;
}

/**
 * Answers one query. `selected` holds the daily totals of the chosen categories, `base` the ones the share is
 * measured against. Days before `historyStart` (the first entry) do not exist: nothing was being recorded.
 * Weekday averages are per calendar day and leave today out, because it is not over.
 */
export function buildReport(selected: Map<string, DayTotals>, base: Map<string, DayTotals>, query: BuilderQuery, today: string, historyStart: string | undefined): BuilderResult {
    const currentMonth = today.substring(0, 7);
    const periodStart = `${addMonths(currentMonth, -(query.months - 1))}-01`;
    const start = historyStart && historyStart > periodStart ? historyStart : periodStart;
    const wanted = (date: string): boolean => !query.weekdays.length || query.weekdays.includes(getWeekday(date));
    const monthSums = new Map<string, BigDecimal>();

    for (let month = start.substring(0, 7); month <= currentMonth; month = addMonths(month, 1)) {
        monthSums.set(month, BIG_DECIMAL_ZERO);
    }

    const counts = [ 0, 0, 0, 0, 0, 0, 0 ];
    const sums: BigDecimal[] = counts.map(() => BIG_DECIMAL_ZERO);
    let total = BIG_DECIMAL_ZERO;
    let baseTotal = BIG_DECIMAL_ZERO;
    let daysWithSpending = 0;
    let incomplete = false;

    for (let date = start; date <= today; date = addDays(date, 1)) {
        baseTotal = baseTotal.add(base.get(date)?.expense ?? BIG_DECIMAL_ZERO);

        if (!wanted(date)) {
            continue;
        }

        const day = selected.get(date);
        const expense = day?.expense ?? BIG_DECIMAL_ZERO;
        const month = date.substring(0, 7);
        total = total.add(expense);
        incomplete = incomplete || !!day?.incomplete;
        monthSums.set(month, (monthSums.get(month) as BigDecimal).add(expense));

        // the weekday view does not count today, neither in its sums nor in its sample
        if (query.view === 'weekday' && date === today) {
            continue;
        }

        if (!expense.isZero()) {
            daysWithSpending++;
        }

        if (date < today) {
            const weekday = getWeekday(date);
            counts[weekday] = (counts[weekday] as number) + 1;
            sums[weekday] = (sums[weekday] as BigDecimal).add(expense);
        }
    }

    const months = [ ...monthSums ].map(([month, sum]) => ({ month, total: sum, running: month === currentMonth }));
    const closed = months.filter(month => !month.running);
    const closedMonthsAverage = closed.length
        ? closed.reduce((sum, month) => sum.add(month.total), BIG_DECIMAL_ZERO).divide(closed.length).truncate()
        : null;

    const weekdays = [ 0, 1, 2, 3, 4, 5, 6 ]
        .filter(weekday => !query.weekdays.length || query.weekdays.includes(weekday))
        .map(weekday => ({
            weekday,
            average: counts[weekday] ? (sums[weekday] as BigDecimal).divide(counts[weekday] as number).truncate() : BIG_DECIMAL_ZERO
        }));

    let topWeekday: BuilderWeekdayAverage | null = null;

    for (const item of weekdays) {
        if (!item.average.isZero() && (!topWeekday || item.average.greaterThan(topWeekday.average))) {
            topWeekday = item;
        }
    }

    const narrowed = !!query.categoryId || query.weekdays.length > 0;
    const sharePercent = narrowed && !baseTotal.isZero()
        ? Math.round(total.divide(baseTotal).multiply(100).toDoubleNumber())
        : null;

    return { total, daysWithSpending, incomplete, months, closedMonthsAverage, weekdays, topWeekday, sharePercent };
}

export type ReadyQuestionKind = 'category' | 'weekday' | 'weekend' | 'year';

export interface ReadyQuestion {
    readonly kind: ReadyQuestionKind;
    readonly query: BuilderQuery;
}

/** The ready questions, about the user's own categories only (`topCategoryIds`, biggest spending first). */
export function getReadyQuestions(topCategoryIds: string[], hasFixedBills: boolean): ReadyQuestion[] {
    const [ first, second, third ] = topCategoryIds;
    const questions: ReadyQuestion[] = [];

    if (first) {
        questions.push({ kind: 'category', query: { ...DEFAULT_BUILDER_QUERY, categoryId: first, months: 6 } });
    }

    questions.push({ kind: 'weekday', query: { ...DEFAULT_BUILDER_QUERY, view: 'weekday', withoutFixed: hasFixedBills } });

    if (second) {
        questions.push({ kind: 'weekend', query: { ...DEFAULT_BUILDER_QUERY, categoryId: second, weekdays: [ 0, 5, 6 ] } });
    }

    if (third) {
        questions.push({ kind: 'year', query: { ...DEFAULT_BUILDER_QUERY, categoryId: third, months: 12, view: 'total' } });
    }

    return questions;
}

export interface SpendingChange {
    readonly kind: 'more' | 'less' | 'same' | 'none';
    readonly percent: number;
}

/** How spending moved against the previous period, in whole percent; 'none' when there was nothing before. */
export function getSpendingChange(currentCents: number, previousCents: number): SpendingChange {
    if (!previousCents) {
        return { kind: 'none', percent: 0 };
    }

    if (currentCents === previousCents) {
        return { kind: 'same', percent: 0 };
    }

    // a small difference is still a difference: never round it down to "the same"
    const percent = Math.max(1, Math.round(Math.abs(currentCents - previousCents) / previousCents * 100));
    return { kind: currentCents > previousCents ? 'more' : 'less', percent };
}
