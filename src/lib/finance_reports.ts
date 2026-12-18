// Pure helpers for the reports page (compare weekdays, month by month).
// Kept directly under src/lib so vite.config.ts puts it in the shared 'common' chunk with views/base.
// Amounts are BigDecimal values in the smallest currency unit (centavos), as returned by the API.
// Dates are plain 'YYYY-MM-DD' strings so the logic does not depend on the browser time zone.

import type { BigDecimal } from '@/core/numeral.ts';
import type { TransactionDailyAmountsResponseItem } from '@/models/transaction.ts';

import { BIG_DECIMAL_ZERO, parseBigDecimal } from '@/lib/numeral.ts';

export type ExchangeAmountFunction = (amount: BigDecimal, fromCurrency: string, toCurrency: string) => BigDecimal | null;

export interface DayTotals {
    readonly income: BigDecimal;
    readonly expense: BigDecimal;
    readonly incomplete: boolean;
}

export interface DatedTotals extends DayTotals {
    readonly date: string;
}

export interface WeekdayComparison {
    readonly weekday: number;
    readonly days: DatedTotals[];
    readonly averageExpense: BigDecimal;
    readonly averageIncome: BigDecimal;
    readonly highestExpenseDate: string | null;
    readonly lowestExpenseDate: string | null;
    readonly daysWithoutExpense: number;
    readonly latestVsAverageExpensePercent: number | null;
}

export interface MonthTotals extends DayTotals {
    readonly month: string;
    readonly net: BigDecimal;
    readonly expenseChangePercent: number | null;
}

const EMPTY_TOTALS: DayTotals = { income: BIG_DECIMAL_ZERO, expense: BIG_DECIMAL_ZERO, incomplete: false };

function pad(value: number, length: number): string {
    return value.toString().padStart(length, '0');
}

function toUtcDate(date: string): Date {
    const [year, month, day] = date.split('-').map(part => parseInt(part, 10));
    return new Date(Date.UTC(year as number, (month as number) - 1, day as number));
}

function fromUtcDate(date: Date): string {
    return `${pad(date.getUTCFullYear(), 4)}-${pad(date.getUTCMonth() + 1, 2)}-${pad(date.getUTCDate(), 2)}`;
}

export function isValidDate(date: string): boolean {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) {
        return false;
    }

    return fromUtcDate(toUtcDate(date)) === date;
}

/** Day of week of a 'YYYY-MM-DD' date: 0 = Sunday ... 6 = Saturday. */
export function getWeekday(date: string): number {
    return toUtcDate(date).getUTCDay();
}

export function addDays(date: string, days: number): string {
    const result = toUtcDate(date);
    result.setUTCDate(result.getUTCDate() + days);
    return fromUtcDate(result);
}

/** Month key 'YYYY-MM' moved by the given number of months. */
export function addMonths(month: string, months: number): string {
    const [year, monthNumber] = month.split('-').map(part => parseInt(part, 10));
    const index = (year as number) * 12 + ((monthNumber as number) - 1) + months;
    return `${pad(Math.floor(index / 12), 4)}-${pad((index % 12) + 1, 2)}`;
}

/** Percent change from previous to current, or null when there is no base to compare. */
export function getChangePercent(current: BigDecimal, previous: BigDecimal): number | null {
    if (previous.isZero()) {
        return null;
    }

    return Math.round(current.subtract(previous).divide(previous.abs()).multiply(1000).toDoubleNumber()) / 10;
}

/**
 * Sums the daily amounts of every currency into the default currency.
 * An amount whose currency has no exchange rate is skipped and the day is marked incomplete.
 */
export function getDailyTotals(items: TransactionDailyAmountsResponseItem[], defaultCurrency: string, exchange: ExchangeAmountFunction): Map<string, DayTotals> {
    const result = new Map<string, DayTotals>();

    for (const item of items) {
        let income = BIG_DECIMAL_ZERO;
        let expense = BIG_DECIMAL_ZERO;
        let incomplete = false;

        for (const amountItem of item.amounts) {
            let itemIncome = parseBigDecimal(amountItem.incomeAmount || '0');
            let itemExpense = parseBigDecimal(amountItem.expenseAmount || '0');

            if (amountItem.currency !== defaultCurrency) {
                const exchangedIncome = itemIncome.isZero() ? BIG_DECIMAL_ZERO : exchange(itemIncome, amountItem.currency, defaultCurrency);
                const exchangedExpense = itemExpense.isZero() ? BIG_DECIMAL_ZERO : exchange(itemExpense, amountItem.currency, defaultCurrency);

                if (!exchangedIncome || !exchangedExpense) {
                    incomplete = true;
                }

                itemIncome = exchangedIncome ? exchangedIncome.truncate() : BIG_DECIMAL_ZERO;
                itemExpense = exchangedExpense ? exchangedExpense.truncate() : BIG_DECIMAL_ZERO;
            }

            income = income.add(itemIncome);
            expense = expense.add(itemExpense);
        }

        result.set(item.date, { income, expense, incomplete });
    }

    return result;
}

/** The last `count` dates that fall on `weekday`, up to and including `endDate`, oldest first. */
export function getLastWeekdayDates(endDate: string, weekday: number, count: number): string[] {
    const offset = (getWeekday(endDate) - weekday + 7) % 7;
    const latest = addDays(endDate, -offset);
    const dates: string[] = [];

    for (let i = count - 1; i >= 0; i--) {
        dates.push(addDays(latest, -7 * i));
    }

    return dates;
}

/**
 * Compares the same weekday across the last `count` weeks (for example, every Tuesday of the last 3 months).
 * Days without any entry count as zero, so the average reflects real habits.
 */
export function compareWeekdays(dailyTotals: Map<string, DayTotals>, endDate: string, weekday: number, count: number): WeekdayComparison {
    const days: DatedTotals[] = getLastWeekdayDates(endDate, weekday, Math.max(1, count))
        .map(date => ({ date, ...(dailyTotals.get(date) ?? EMPTY_TOTALS) }));

    let totalExpense = BIG_DECIMAL_ZERO;
    let totalIncome = BIG_DECIMAL_ZERO;
    let highest: DatedTotals | null = null;
    let lowest: DatedTotals | null = null;
    let daysWithoutExpense = 0;

    for (const day of days) {
        totalExpense = totalExpense.add(day.expense);
        totalIncome = totalIncome.add(day.income);

        if (day.expense.isZero()) {
            daysWithoutExpense++;
        }

        if (!highest || day.expense.greaterThan(highest.expense)) {
            highest = day;
        }

        if (!lowest || day.expense.lessThan(lowest.expense)) {
            lowest = day;
        }
    }

    const averageExpense = totalExpense.divide(days.length).truncate();
    const averageIncome = totalIncome.divide(days.length).truncate();
    const latest = days[days.length - 1] as DatedTotals;

    let previousAverage = BIG_DECIMAL_ZERO;

    if (days.length > 1) {
        previousAverage = totalExpense.subtract(latest.expense).divide(days.length - 1);
    }

    return {
        weekday,
        days,
        averageExpense,
        averageIncome,
        highestExpenseDate: highest && !highest.expense.isZero() ? highest.date : null,
        lowestExpenseDate: lowest ? lowest.date : null,
        daysWithoutExpense,
        latestVsAverageExpensePercent: getChangePercent(latest.expense, previousAverage)
    };
}

/** Totals of a single day, zero when nothing was recorded. */
export function getDayTotals(dailyTotals: Map<string, DayTotals>, date: string): DatedTotals {
    return { date, ...(dailyTotals.get(date) ?? EMPTY_TOTALS) };
}

/** Month by month totals for the `count` months ending in the month of `endDate`, oldest first. */
export function getMonthlyTotals(dailyTotals: Map<string, DayTotals>, endDate: string, count: number): MonthTotals[] {
    const lastMonth = endDate.substring(0, 7);
    const firstMonth = addMonths(lastMonth, -(Math.max(1, count) - 1));
    const sums = new Map<string, { income: BigDecimal, expense: BigDecimal, incomplete: boolean }>();

    for (let month = firstMonth; month <= lastMonth; month = addMonths(month, 1)) {
        sums.set(month, { income: BIG_DECIMAL_ZERO, expense: BIG_DECIMAL_ZERO, incomplete: false });
    }

    for (const [date, totals] of dailyTotals) {
        const sum = sums.get(date.substring(0, 7));

        if (!sum || date > endDate) {
            continue;
        }

        sum.income = sum.income.add(totals.income);
        sum.expense = sum.expense.add(totals.expense);
        sum.incomplete = sum.incomplete || totals.incomplete;
    }

    const result: MonthTotals[] = [];
    let previousExpense: BigDecimal | null = null;

    for (const [month, sum] of sums) {
        result.push({
            month,
            income: sum.income,
            expense: sum.expense,
            incomplete: sum.incomplete,
            net: sum.income.subtract(sum.expense),
            expenseChangePercent: previousExpense ? getChangePercent(sum.expense, previousExpense) : null
        });

        previousExpense = sum.expense;
    }

    return result;
}

export interface CardUsage {
    readonly used: BigDecimal;
    readonly available: BigDecimal | null;
    readonly usedPercent: number | null;
}

/**
 * Credit card usage from the account balance and limit.
 * A card balance is negative while there is something to pay; a positive balance means credit, so nothing is used.
 */
export function getCardUsage(balance: BigDecimal, limit: BigDecimal): CardUsage {
    const used = balance.isNegative() ? balance.negate() : BIG_DECIMAL_ZERO;

    if (!limit.isPositive()) {
        return { used, available: null, usedPercent: null };
    }

    return {
        used,
        available: limit.subtract(used),
        usedPercent: Math.round(used.divide(limit).multiply(1000).toDoubleNumber()) / 10
    };
}

/** Drops the months before the first one with any entry, keeping at least the last month. */
export function trimLeadingEmptyMonths(months: MonthTotals[]): MonthTotals[] {
    const first = months.findIndex(month => !month.income.isZero() || !month.expense.isZero());

    if (first < 0) {
        return months.slice(-1);
    }

    return months.slice(first);
}

export interface CategoryStatisticItem {
    readonly categoryId: string;
    readonly accountId: string;
    readonly amount: string;
}

export interface CategoryLookup {
    /** Id of the top-level category, or null when the category is unknown or is not an expense category. */
    getPrimaryExpenseCategoryId(categoryId: string): string | null;
    getAccountCurrency(accountId: string): string | null;
}

export interface CategoryComparisonRow {
    readonly categoryId: string;
    readonly first: BigDecimal;
    readonly second: BigDecimal;
    readonly difference: BigDecimal;
}

/** Sums expense statistic items per top-level category, in the default currency. */
export function getExpenseByPrimaryCategory(items: CategoryStatisticItem[], lookup: CategoryLookup, defaultCurrency: string, exchange: ExchangeAmountFunction): Map<string, BigDecimal> {
    const result = new Map<string, BigDecimal>();

    for (const item of items) {
        const primaryId = lookup.getPrimaryExpenseCategoryId(item.categoryId);
        const currency = lookup.getAccountCurrency(item.accountId);

        if (!primaryId || !currency) {
            continue;
        }

        let amount: BigDecimal | null = parseBigDecimal(item.amount || '0');

        if (currency !== defaultCurrency) {
            amount = exchange(amount, currency, defaultCurrency);
        }

        if (!amount) {
            continue;
        }

        result.set(primaryId, (result.get(primaryId) ?? BIG_DECIMAL_ZERO).add(amount.truncate()));
    }

    return result;
}

/** One row per category spent on either day, biggest spending first. Difference is first minus second. */
export function compareCategories(first: Map<string, BigDecimal>, second: Map<string, BigDecimal>): CategoryComparisonRow[] {
    const ids = new Set<string>([ ...first.keys(), ...second.keys() ]);
    const rows: CategoryComparisonRow[] = [];

    for (const categoryId of ids) {
        const a = first.get(categoryId) ?? BIG_DECIMAL_ZERO;
        const b = second.get(categoryId) ?? BIG_DECIMAL_ZERO;

        if (a.isZero() && b.isZero()) {
            continue;
        }

        rows.push({ categoryId, first: a, second: b, difference: a.subtract(b) });
    }

    rows.sort((x, y) => {
        const maxX = x.first.greaterThan(x.second) ? x.first : x.second;
        const maxY = y.first.greaterThan(y.second) ? y.first : y.second;
        return maxY.compareTo(maxX) || x.categoryId.localeCompare(y.categoryId);
    });

    return rows;
}

export interface StatementLike {
    readonly accountId: string;
    readonly year: number;
    readonly month: number;
    readonly amount: number;
    readonly status: 'open' | 'closed' | 'paid';
    readonly overdue: boolean;
}

export interface CardBillSummary<T extends StatementLike> {
    readonly accountId: string;
    /** Oldest first, without empty closed bills before the first purchase. */
    readonly statements: T[];
    /** The earliest statement still open, which is the one collecting purchases now. */
    readonly open: T | null;
    /** The most recent statement that already closed (paid or not). */
    readonly lastClosed: T | null;
    /** Average of closed statements, in centavos, truncated. Null without closed statements. */
    readonly averageClosed: number | null;
    /** Last closed statement against the one before it, in percent. */
    readonly lastClosedChangePercent: number | null;
    readonly overdueCount: number;
}

/** Groups card statements by card and summarizes each card's bills. Amounts stay integer centavos. */
export function summarizeCardBills<T extends StatementLike>(items: T[]): CardBillSummary<T>[] {
    const byCard = new Map<string, T[]>();

    for (const item of items) {
        const list = byCard.get(item.accountId) ?? [];
        list.push(item);
        byCard.set(item.accountId, list);
    }

    const result: CardBillSummary<T>[] = [];

    for (const [ accountId, list ] of byCard) {
        const sorted = [ ...list ].sort((a, b) => a.year * 12 + a.month - (b.year * 12 + b.month));
        // empty closed bills before the first purchase only add noise
        const firstUsed = sorted.findIndex(statement => statement.amount !== 0 || statement.status === 'open');
        const trimmed = firstUsed < 0 ? sorted : sorted.slice(firstUsed);
        // future months after the current open bill stay out until they have purchases
        const firstOpen = trimmed.findIndex(statement => statement.status === 'open');
        const statements = firstOpen < 0 ? trimmed : trimmed.filter((statement, index) => index <= firstOpen || statement.amount !== 0);
        const closed = statements.filter(statement => statement.status !== 'open');
        // the bill collecting purchases now is the earliest open one; later ones are future months
        const open = statements.find(statement => statement.status === 'open') ?? null;
        const lastClosed = closed[closed.length - 1] ?? null;
        const previousClosed = closed[closed.length - 2] ?? null;
        const totalClosed = closed.reduce((sum, statement) => sum + statement.amount, 0);

        result.push({
            accountId,
            statements,
            open,
            lastClosed,
            averageClosed: closed.length ? Math.trunc(totalClosed / closed.length) : null,
            lastClosedChangePercent: lastClosed && previousClosed
                ? getChangePercent(parseBigDecimal(lastClosed.amount), parseBigDecimal(previousClosed.amount))
                : null,
            overdueCount: statements.filter(statement => statement.overdue).length
        });
    }

    return result;
}

/**
 * Merges the statements of several accounts (the sub-accounts of one card) into one statement per due month.
 * Amounts add up; the month is open if any part is open, paid only if every part is paid, overdue if any part is.
 */
export function mergeStatementsByMonth<T extends StatementLike>(items: T[], accountId: string): T[] {
    const byMonth = new Map<number, T>();

    for (const item of items) {
        const key = item.year * 12 + item.month;
        const current = byMonth.get(key);

        if (!current) {
            byMonth.set(key, { ...item, accountId });
            continue;
        }

        let status: StatementLike['status'] = 'closed';

        if (current.status === 'open' || item.status === 'open') {
            status = 'open';
        } else if (current.status === 'paid' && item.status === 'paid') {
            status = 'paid';
        }

        byMonth.set(key, {
            ...current,
            amount: current.amount + item.amount,
            status,
            overdue: current.overdue || item.overdue
        });
    }

    return [ ...byMonth.entries() ].sort((a, b) => a[0] - b[0]).map(entry => entry[1]);
}
