// Rules of the "Fiado" screen (ADR-0037). The preview repeats what pkg/finance/loans computes, so
// the person sees the same numbers before saving.
import type { ErrorResponse } from '@/core/api.ts';
import type { Loan, LoanInstallment, LoanInterestMode, LoanReminder, UnlinkedExpense } from '@/models/finance_loans.ts';
import { parseDateTimeFromString, parseDateTimeFromUnixTime, getCurrentUnixTime, getTimezoneOffsetMinutes } from '@/lib/datetime.ts';
import { getEntryTimeForDay, isSameEntryDay } from '@/lib/entry_date.ts';

export const LOAN_MAX_COUNT = 60;

// Simple interest in centavos, rounded half up: per month over count months, or per year over
// count/12 years. BigInt because the product passes what a number holds exactly.
export function getLoanInterest(mode: LoanInterestMode, principal: number, rateBp: number, total: number, count: number): number {
    if (mode === 'total') {
        return Math.max(total - principal, 0);
    }

    if (mode === 'none' || principal <= 0 || rateBp <= 0) {
        return 0;
    }

    const divisor = BigInt(mode === 'yearly' ? 120000 : 10000);

    return Number((BigInt(principal) * BigInt(rateBp) * BigInt(Math.max(count, 1)) + divisor / BigInt(2)) / divisor);
}

// The largest installment: leftover centavos go to the first ones.
export function getInstallmentAmount(total: number, count: number): number {
    return Math.ceil(total / Math.max(count, 1));
}

// "10", "2,5" or "0.75" percent as basis points; undefined when it is not a rate the server takes.
export function parseRateToBp(text: string): number | undefined {
    const match = /^(\d{1,4})(?:[.,](\d{1,2}))?$/.exec(text.trim());

    if (!match) {
        return undefined;
    }

    const bp = Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'));

    return bp <= 100000 ? bp : undefined;
}

export function formatRateBp(bp: number): string {
    return bp ? String(bp / 100).replace('.', ',') : '';
}

export function getUnpaidInstallments(loan: Pick<Loan, 'installments'>): LoanInstallment[] {
    return loan.installments.filter(item => item.paidAmount < item.amount);
}

export function getNextInstallment(loan: Pick<Loan, 'installments'>): LoanInstallment | undefined {
    return getUnpaidInstallments(loan)[0];
}

export interface LoanReminderItem extends LoanReminder {
    readonly loan: Loan;
}

// One line per loan, with its oldest installment due: that is the one "Recebi" and "Cobrar" take.
// The most urgent loan comes first.
export function getReminderItems(loans: readonly Loan[], reminders: readonly LoanReminder[]): LoanReminderItem[] {
    const items = new Map<string, LoanReminderItem>();

    for (const reminder of [...reminders].sort((a, b) => a.dueDate.localeCompare(b.dueDate) || a.number - b.number)) {
        const loan = loans.find(item => item.id === reminder.loanId);

        if (loan && !items.has(reminder.loanId)) {
            items.set(reminder.loanId, { ...reminder, loan });
        }
    }

    return [...items.values()];
}

// What pays every installment up to number.
export function getAmountUpTo(loan: Pick<Loan, 'installments'>, number: number): number {
    return getUnpaidInstallments(loan)
        .filter(item => item.number <= number)
        .reduce((sum, item) => sum + item.amount - item.paidAmount, 0);
}

export function isLoanClosed(loan: Pick<Loan, 'state'>): boolean {
    return loan.state === 'received' || loan.state === 'written_off';
}

const STATE_ORDER: Record<Loan['state'], number> = { late: 0, due_today: 1, open: 2, received: 3, written_off: 3 };

// Open ones: late first, then the nearest due date (no date last). Closed ones: newest first.
export function sortLoans(loans: Loan[]): Loan[] {
    const due = (loan: Loan) => getNextInstallment(loan)?.dueDate || '9999';

    return [...loans].sort((a, b) => STATE_ORDER[a.state] - STATE_ORDER[b.state]
        || (isLoanClosed(a) ? 0 : due(a).localeCompare(due(b)))
        || b.createdUnixTime - a.createdUnixTime);
}

// Month after the given day, as <input type="month"> takes it.
export function getNextMonth(today: Date): string {
    const next = new Date(today.getFullYear(), today.getMonth() + 1, 1);

    return `${next.getFullYear()}-${String(next.getMonth() + 1).padStart(2, '0')}`;
}

export function parseMonth(value: string): { year: number, month: number } | undefined {
    const match = /^(\d{4})-(\d{2})$/.exec(value);

    return match ? { year: Number(match[1]), month: Number(match[2]) } : undefined;
}

// An installment of a purchase stands for the whole purchase; anything else for its own value.
export function getUnlinkedValue(entry: UnlinkedExpense, plans: readonly { id: string, totalAmount: number }[]): number {
    return plans.find(plan => plan.id === entry.planId)?.totalAmount ?? entry.amount;
}

// Today as <input type="date"> takes it, in the time zone of the app, not of the browser.
export function getTodayDate(now: number = getCurrentUnixTime()): string {
    return parseDateTimeFromUnixTime(now).getGregorianCalendarYearDashMonthDashDay();
}

// The time to send for the chosen day (ADR-0035): 0 lets the server use the current time.
export function getPaymentTime(date: string, now: number = getCurrentUnixTime()): number {
    const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');

    if (!parsed) {
        return 0;
    }

    const noon = parsed.getUnixTime() + 12 * 3600;
    const offset = getTimezoneOffsetMinutes(noon);

    return isSameEntryDay(noon, now, offset) ? 0 : getEntryTimeForDay(noon, offset, now);
}

// The value once the installment purchases arrive: it only replaces what was filled in by itself.
export function refreshUnlinkedPrincipal(current: number, filled: number, entry: UnlinkedExpense,
                                         plans: readonly { id: string, totalAmount: number }[]): number {
    return current === filled ? getUnlinkedValue(entry, plans) : current;
}

// The amount lent out of a purchase, when the server refused a total below it.
export function getLentAboveTotal(error: unknown): number | null {
    const data = (error as { response?: { data?: Partial<ErrorResponse> } } | undefined)?.response?.data;

    return data?.errorMessage === 'purchase total is below the amount lent' ? data.context?.lentAmount ?? null : null;
}
