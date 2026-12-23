// Date and grid helpers for the bills calendar (#184). Pure functions: the pages pass the
// data in, so everything here can be tested without a store or a server.
// Money is int64 centavos. Days are grouped in the app's time zone (parseDateTimeFromUnixTime).

import type { DateTime } from '@/core/datetime.ts';
import type { CardResponse, RecurringBillOccurrenceResponse } from '@/models/finance_bills.ts';
import type { InstallmentPlanResponse } from '@/models/finance_installment.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';

export type BillsCalendarItemKind = 'bill' | 'statement' | 'installment';

export type BillsViewMode = 'list' | 'calendar';

export const BILLS_VIEW_MODE_KEY = 'financeapp.bills.viewMode';

export interface BillsCalendarItem {
    readonly key: string;
    readonly kind: BillsCalendarItemKind;
    readonly name: string;
    readonly accountId: string;
    readonly currency: string;
    readonly amount: number;
    readonly dueUnixTime: number;
    readonly paid: boolean;
    readonly overdue: boolean;
    // bill occurrence id (kind bill) or account id (kind statement); empty for installments
    readonly refId: string;
}

export interface BillsCalendarCell {
    readonly year: number;
    readonly month: number;
    readonly day: number;
    readonly inMonth: boolean;
}

export interface BillsSummary {
    // centavos still to pay, per currency
    readonly toPayByCurrency: Record<string, number>;
    readonly openCount: number;
    readonly overdueCount: number;
}

export type DateTimeResolver = (unixTime: number) => DateTime;

/** Weekday indexes (0 = Sunday) in display order for the given first day of the week. */
export function getWeekdayOrder(firstDayOfWeek: number): number[] {
    const first = Number.isInteger(firstDayOfWeek) && firstDayOfWeek >= 0 && firstDayOfWeek <= 6 ? firstDayOfWeek : 0;
    return Array.from({ length: 7 }, (_, i) => (first + i) % 7);
}

/** Weekday (0 = Sunday) of the first day of a 1-based month. */
export function getFirstWeekdayOfMonth(year: number, month: number): number {
    return new Date(Date.UTC(year, month - 1, 1)).getUTCDay();
}

export function getDaysInMonth(year: number, month: number): number {
    return new Date(Date.UTC(year, month, 0)).getUTCDate();
}

/**
 * Month grid as full weeks (always 7 cells per row). Days of the neighbour months fill the
 * first and last row and have inMonth = false.
 */
export function buildMonthGrid(year: number, month: number, firstDayOfWeek: number): BillsCalendarCell[][] {
    const offset = (getFirstWeekdayOfMonth(year, month) - getWeekdayOrder(firstDayOfWeek)[0]! + 7) % 7;
    const total = Math.ceil((offset + getDaysInMonth(year, month)) / 7) * 7;
    const cells: BillsCalendarCell[] = [];

    for (let i = 0; i < total; i++) {
        const date = new Date(Date.UTC(year, month - 1, 1 - offset + i));

        cells.push({
            year: date.getUTCFullYear(),
            month: date.getUTCMonth() + 1,
            day: date.getUTCDate(),
            inMonth: date.getUTCMonth() === month - 1 && date.getUTCFullYear() === year
        });
    }

    const weeks: BillsCalendarCell[][] = [];

    for (let i = 0; i < cells.length; i += 7) {
        weeks.push(cells.slice(i, i + 7));
    }

    return weeks;
}

export function shiftYearMonth(year: number, month: number, delta: number): { year: number, month: number } {
    const date = new Date(Date.UTC(year, month - 1 + delta, 1));
    return { year: date.getUTCFullYear(), month: date.getUTCMonth() + 1 };
}

/** Year, month (1-based) and day of an instant in the app's time zone. */
export function getItemDate(unixTime: number, resolver: DateTimeResolver = parseDateTimeFromUnixTime): { year: number, month: number, day: number } {
    const dateTime = resolver(unixTime);

    return {
        year: dateTime.getGregorianCalendarYear(),
        month: dateTime.getGregorianCalendarMonth(),
        day: dateTime.getGregorianCalendarDay()
    };
}

/** Items due in the month, keyed by day of month. Items of other months are dropped. */
export function groupItemsByDay(items: readonly BillsCalendarItem[], year: number, month: number, resolver: DateTimeResolver = parseDateTimeFromUnixTime): Record<number, BillsCalendarItem[]> {
    const result: Record<number, BillsCalendarItem[]> = {};

    for (const item of items) {
        const date = getItemDate(item.dueUnixTime, resolver);

        if (date.year !== year || date.month !== month) {
            continue;
        }

        (result[date.day] ??= []).push(item);
    }

    for (const day of Object.keys(result)) {
        result[Number(day)]!.sort((a, b) => a.dueUnixTime - b.dueUnixTime || a.name.localeCompare(b.name));
    }

    return result;
}

/** Distinct item kinds of a day, in a stable order, for the dots. */
export function getDayKinds(items: readonly BillsCalendarItem[] | undefined): BillsCalendarItemKind[] {
    const order: BillsCalendarItemKind[] = ['bill', 'statement', 'installment'];
    return order.filter(kind => items?.some(item => item.kind === kind));
}

/** Fixed bills, card statements and the next installment of each plan as one list. */
export function buildCalendarItems(
    occurrences: readonly RecurringBillOccurrenceResponse[],
    cards: readonly CardResponse[],
    plans: readonly InstallmentPlanResponse[],
    getCurrency: (accountId: string) => string,
    getStatementName: (card: CardResponse) => string = card => card.name
): BillsCalendarItem[] {
    const items: BillsCalendarItem[] = [];

    for (const occ of occurrences) {
        items.push({
            key: `bill-${occ.id}`,
            kind: 'bill',
            name: occ.name,
            accountId: occ.accountId,
            currency: getCurrency(occ.accountId),
            amount: occ.paid ? occ.paidAmount : occ.expectedAmount,
            dueUnixTime: occ.dueUnixTime,
            paid: occ.paid,
            overdue: !occ.paid && occ.overdue,
            refId: occ.id
        });
    }

    for (const card of cards) {
        const statement = card.statement;

        if (!card.configured || !statement) {
            continue;
        }

        items.push({
            key: `statement-${card.accountId}-${statement.year}-${statement.month}`,
            kind: 'statement',
            name: getStatementName(card),
            accountId: card.accountId,
            currency: card.currency,
            amount: statement.status === 'paid' ? statement.paidAmount : Math.max(statement.amount, 0),
            dueUnixTime: statement.dueUnixTime,
            paid: statement.status === 'paid',
            overdue: statement.status !== 'paid' && statement.overdue,
            refId: card.accountId
        });
    }

    for (const plan of plans) {
        const progress = plan.progress;

        if (!progress?.nextDueUnixTime || !progress.nextAmount) {
            continue;
        }

        const accountId = plan.accountId;

        items.push({
            key: `installment-${plan.id}-${progress.nextNumber ?? 0}`,
            kind: 'installment',
            name: `${plan.description} ${progress.nextNumber ?? ''}/${plan.count}`.replace(/\s+\//, '/'),
            accountId,
            currency: getCurrency(accountId),
            amount: progress.nextAmount,
            dueUnixTime: progress.nextDueUnixTime,
            paid: false,
            overdue: false,
            refId: ''
        });
    }

    return items;
}

/**
 * Total still to pay and overdue count. Installments are left out: they are charged on the
 * card or posted as transactions, so adding them would count the same money twice.
 */
export function summarizeBills(items: readonly BillsCalendarItem[], year: number, month: number, resolver: DateTimeResolver = parseDateTimeFromUnixTime, carriesLate = false): BillsSummary {
    const toPayByCurrency: Record<string, number> = {};
    let openCount = 0;
    let overdueCount = 0;

    for (const item of items) {
        // A statement with nothing to charge has nothing to pay, even when its due date passed.
        if (item.kind === 'installment' || item.paid || item.amount <= 0 && item.kind === 'statement') {
            continue;
        }

        const date = getItemDate(item.dueUnixTime, resolver);

        // With carriesLate, the late bills of earlier months listed with this one are still to be paid.
        const fromBefore = date.year * 12 + date.month < year * 12 + month;

        if ((date.year !== year || date.month !== month) && !(carriesLate && fromBefore && item.overdue)) {
            continue;
        }

        toPayByCurrency[item.currency] = (toPayByCurrency[item.currency] ?? 0) + item.amount;
        openCount++;

        if (item.overdue) {
            overdueCount++;
        }
    }

    return { toPayByCurrency, openCount, overdueCount };
}

export interface CardLimitUsage {
    readonly limit: number;
    readonly used: number;
    readonly available: number;
    // 0..1, clamped
    readonly ratio: number;
    readonly level: 'ok' | 'warning' | 'over';
}

/**
 * Limit usage of a credit card account. balance is the account balance in centavos (negative
 * when money is owed). Returns null when the account has no credit limit.
 */
export function getCardLimitUsage(creditLimit: number, balance: number): CardLimitUsage | null {
    if (!Number.isFinite(creditLimit) || creditLimit <= 0) {
        return null;
    }

    const used = Math.max(-balance, 0);
    const ratio = Math.min(used / creditLimit, 1);

    return {
        limit: creditLimit,
        used,
        available: creditLimit - used,
        ratio,
        level: used > creditLimit ? 'over' : used / creditLimit >= 0.8 ? 'warning' : 'ok'
    };
}

export function readBillsViewMode(storage: Pick<Storage, 'getItem'> | null = safeStorage()): BillsViewMode {
    try {
        return storage?.getItem(BILLS_VIEW_MODE_KEY) === 'calendar' ? 'calendar' : 'list';
    } catch {
        return 'list';
    }
}

export function saveBillsViewMode(mode: BillsViewMode, storage: Pick<Storage, 'setItem'> | null = safeStorage()): void {
    try {
        storage?.setItem(BILLS_VIEW_MODE_KEY, mode);
    } catch {
        // storage unavailable: the choice is just not remembered
    }
}

function safeStorage(): Storage | null {
    try {
        return typeof localStorage !== 'undefined' ? localStorage : null;
    } catch {
        return null;
    }
}
