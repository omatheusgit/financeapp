// Pure helpers of the category breakdown shown when a category is tapped in a chart or ranking (issue #185).
// Kept directly under src/lib so vite.config.ts puts it in the shared 'common' chunk with views/base.
// Amounts are integer centavos (never floats).

import { DateRange } from '@/core/datetime.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import { addMonths } from '@/lib/finance_reports.ts';

/** Entries listed in the breakdown. */
export const DRILL_TOP_COUNT = 5;

/** Transaction type of an expense, as in the transaction list `type` query parameter. */
const EXPENSE_TYPE = 3;

export interface DrillEntry {
    readonly id: string;
    /** Unix time in seconds. */
    readonly time: number;
    /** UTC offset in minutes of the timezone the transaction was recorded in. */
    readonly utcOffset: number;
    readonly description: string;
    /** Amount in centavos of the default currency. */
    readonly cents: number;
}

export interface DrillSummary {
    readonly entries: DrillEntry[];
    /** Entries that were considered, which can be more than the ones listed. */
    readonly count: number;
    /** Share of the category in the spending of the period, with one decimal, above 100 when a limit was exceeded. */
    readonly sharePercent: number;
}

/** The biggest entries first; entries of the same amount show the most recent first. Never mutates the input. */
export function pickTopEntries(entries: DrillEntry[], limit: number = DRILL_TOP_COUNT): DrillEntry[] {
    return entries
        .filter(entry => entry.cents > 0)
        .sort((a, b) => b.cents - a.cents || b.time - a.time || a.id.localeCompare(b.id))
        .slice(0, Math.max(0, limit));
}

/** Share of `part` in `total`, in percent with one decimal; 0 when there is no total. */
export function getSharePercent(part: number, total: number): number {
    if (total <= 0 || part <= 0) {
        return 0;
    }

    // not clamped: a limit that was exceeded shows above 100 (the progress bar clamps its own width)
    return Math.round(part / total * 1000) / 10;
}

/** Currency of a transaction: the one the service sent, else the one of its source account (the list service trims it). */
export function resolveCurrency(embedded: string | undefined, accountCurrency: string | undefined): string | undefined {
    return embedded || accountCurrency || undefined;
}

/**
 * Amount in the default currency, or null when no rate is known. `convert` returns the converted amount or null/undefined.
 * A missing currency is read as already being the default currency.
 */
export function convertToDefaultCurrency<T>(amount: T, currency: string | undefined, defaultCurrency: string, convert: (amount: T, from: string, to: string) => T | null | undefined): T | null {
    if (!currency || currency === defaultCurrency) {
        return amount;
    }

    return convert(amount, currency, defaultCurrency) ?? null;
}

export function summarizeDrill(entries: DrillEntry[], categoryCents: number, periodCents: number, limit: number = DRILL_TOP_COUNT): DrillSummary {
    return {
        entries: pickTopEntries(entries, limit),
        count: entries.length,
        sharePercent: getSharePercent(categoryCents, periodCents)
    };
}

/**
 * Route of the transaction list filtered by the spending of some categories in a period. Same query contract as the
 * Reports flow card; built directly so the list does not apply the home page filters.
 */
export function buildCategoryListRoute(categoryIds: string[], minTime: number, maxTime: number): string {
    return `/transaction/list?type=${EXPENSE_TYPE}&categoryIds=${categoryIds.join(',')}&dateType=${DateRange.Custom.type}&minTime=${minTime}&maxTime=${maxTime}`;
}

/** Month moved by `delta`, or null when it leaves the range [oldest, newest] ("YYYY-MM"). */
export function shiftMonthWithin(month: string, delta: number, oldest: string, newest: string): string | null {
    const shifted = addMonths(month, delta);
    return shifted >= oldest && shifted <= newest ? shifted : null;
}

/** A swipe to the right goes back in time, a swipe to the left goes forward (like turning calendar pages). */
export function getMonthDeltaOfSwipe(decision: 'confirm' | 'edit'): -1 | 1 {
    return decision === 'confirm' ? -1 : 1;
}

/** Arrow keys that change the period; anything else is ignored. */
export function getMonthDeltaOfKey(key: string): -1 | 1 | 0 {
    if (key === 'ArrowLeft') {
        return -1;
    }

    return key === 'ArrowRight' ? 1 : 0;
}

/** Date of an entry in the timezone it was recorded in, so it matches the transaction list and the edit screen. */
export function getEntryDateTime(entry: Pick<DrillEntry, 'time' | 'utcOffset'>) {
    return parseDateTimeFromUnixTimeWithTimezoneOffset(entry.time, entry.utcOffset);
}

/** True when the home page hides some accounts or categories (a map of id to excluded flag). */
export function hasHomePageExclusions(...filters: Record<string, boolean>[]): boolean {
    return filters.some(filter => Object.values(filter).some(Boolean));
}
