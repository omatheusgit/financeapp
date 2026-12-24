// Pure helpers of the fixed bill, bill payment and card days forms, shared by the desktop and
// the mobile bills pages. The rules live in pkg/finance/bills and pkg/finance/cards.

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { RecurringBillResponse, RecurringBillSaveRequest } from '@/models/finance_bills.ts';

export interface BillForm {
    id: string;
    name: string;
    expectedAmount: number;
    dueDay: number;
    accountId: string | null;
    categoryId: string | null;
    startMonth: string;
    endMonth: string | null;
    active: boolean;
}

export interface CardForm {
    accountId: string;
    name: string;
    configured: boolean;
    closingDay: number;
    dueDay: number;
}

export function isIntegerBetween(value: unknown, min: number, max: number): boolean {
    return typeof value === 'number' && Number.isInteger(value) && value >= min && value <= max;
}

// A yyyy-mm value of a month input.
export function parseMonth(value: string | null): { year: number, month: number } | null {
    const match = /^(\d{4})-(\d{2})$/.exec(value ?? '');

    if (!match) {
        return null;
    }

    const year = Number(match[1]);
    const month = Number(match[2]);

    return year >= 2000 && month >= 1 && month <= 12 ? { year, month } : null;
}

export function toMonthValue(year: number, month: number): string {
    return `${year}-${String(month).padStart(2, '0')}`;
}

export function emptyBillForm(year: number, month: number): BillForm {
    return { id: '', name: '', expectedAmount: 0, dueDay: 10, accountId: null, categoryId: null, startMonth: toMonthValue(year, month), endMonth: null, active: true };
}

export function billFormFrom(bill: RecurringBillResponse): BillForm {
    return {
        id: bill.id,
        name: bill.name,
        expectedAmount: bill.expectedAmount,
        dueDay: bill.dueDay,
        accountId: bill.accountId && bill.accountId !== '0' ? bill.accountId : null,
        categoryId: bill.categoryId && bill.categoryId !== '0' ? bill.categoryId : null,
        startMonth: toMonthValue(bill.startYear, bill.startMonth),
        endMonth: bill.endYear ? toMonthValue(bill.endYear, bill.endMonth) : null,
        active: bill.active
    };
}

export function canSaveBillForm(form: BillForm): boolean {
    const start = parseMonth(form.startMonth);
    const end = form.endMonth ? parseMonth(form.endMonth) : null;

    if (!form.name.trim() || form.name.length > 255 || !start) {
        return false;
    }

    if (form.endMonth && (!end || end.year * 12 + end.month < start.year * 12 + start.month)) {
        return false;
    }

    return isIntegerBetween(form.expectedAmount, 0, TRANSACTION_MAX_AMOUNT) && isIntegerBetween(form.dueDay, 1, 31);
}

// Only for a form that canSaveBillForm accepts.
export function toBillSaveRequest(form: BillForm): RecurringBillSaveRequest {
    const start = parseMonth(form.startMonth);
    const end = form.endMonth ? parseMonth(form.endMonth) : null;

    return {
        id: form.id || undefined,
        name: form.name.trim(),
        expectedAmount: form.expectedAmount,
        dueDay: form.dueDay,
        accountId: form.accountId || '0',
        categoryId: form.categoryId || '0',
        startYear: start?.year ?? 0,
        startMonth: start?.month ?? 0,
        endYear: end?.year ?? 0,
        endMonth: end?.month ?? 0,
        active: form.active
    };
}

export function canSaveCardForm(form: CardForm): boolean {
    return isIntegerBetween(form.closingDay, 1, 31) && isIntegerBetween(form.dueDay, 1, 31) && form.closingDay !== form.dueDay;
}

// The text key that explains the chosen card days ('' while there is nothing to say).
export function cardDaysHintKey(form: CardForm): string {
    if (!canSaveCardForm(form)) {
        return form.closingDay > 0 && form.closingDay === form.dueDay ? 'Closing day and due day must be different' : '';
    }

    return form.closingDay < form.dueDay ? 'The statement closes and is due in the same month' : 'The statement closes in one month and is due in the next';
}

// The account a bill is paid from: the bill's own one, else the last used, else the first.
export function pickBillPaymentAccount(accountIds: string[], billAccountId: string, lastUsedId: string | null): string {
    for (const id of [billAccountId, lastUsedId]) {
        if (id && accountIds.includes(id)) {
            return id;
        }
    }

    return accountIds[0] ?? '';
}
