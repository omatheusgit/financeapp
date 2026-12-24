// Informing the statement total of every card at once (bills pages, desktop and mobile).
// The rules of one total live in pkg/finance/cards (declared.go); this only decides what to send.

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { CardResponse, CardSettingsSaveRequest, CardStatementSetTotalRequest } from '@/models/finance_bills.ts';
import { canSaveCardForm, isIntegerBetween } from '@/lib/bill_form.ts';

export interface CardTotalRow {
    readonly accountId: string;
    readonly name: string;
    readonly currency: string;
    readonly paid: boolean;
    /** What the statement of the month holds now; 0 for a card without days. */
    readonly amount: number;
    configured: boolean;
    /** The total already saved, 0 when none. */
    declared: number;
    /** What the user typed, in centavos; null when it is not a valid amount. */
    total: number | null;
    /** Only used while the card has no days; 0 is an empty field. */
    closingDay: number;
    dueDay: number;
    openingDebt: number;
    readonly openingTransactionId: string;
}

export function toCardTotalRows(cards: CardResponse[]): CardTotalRow[] {
    return cards.map(card => ({
        accountId: card.accountId,
        name: card.name,
        currency: card.currency,
        paid: card.statement?.status === 'paid',
        amount: card.statement?.amount ?? 0,
        configured: card.configured,
        declared: card.statement?.declaredTotal ?? 0,
        total: card.statement?.declaredTotal ?? 0,
        closingDay: 0,
        dueDay: 0,
        openingDebt: card.openingDebt,
        openingTransactionId: card.openingTransactionId
    }));
}

function hasDays(row: CardTotalRow): boolean {
    return canSaveCardForm({ accountId: row.accountId, name: row.name, configured: false, closingDay: row.closingDay, dueDay: row.dueDay });
}

export function needsDays(row: CardTotalRow): boolean {
    return !row.configured && !hasDays(row) && (row.total !== 0 || row.closingDay !== 0 || row.dueDay !== 0);
}

function totalChanged(row: CardTotalRow): boolean {
    return !row.paid && row.total !== null && row.total !== row.declared;
}

function daysChanged(row: CardTotalRow): boolean {
    return !row.configured && hasDays(row);
}

export function isCardTotalRowValid(row: CardTotalRow): boolean {
    if (row.paid) {
        return true;
    }

    return row.total !== null && isIntegerBetween(row.total, 0, TRANSACTION_MAX_AMOUNT) && !needsDays(row);
}

export function canSaveCardTotals(rows: CardTotalRow[]): boolean {
    return rows.every(isCardTotalRowValid) && rows.some(row => totalChanged(row) || daysChanged(row));
}

export interface CardTotalsApi {
    saveFinanceCardSettings(req: CardSettingsSaveRequest): Promise<unknown>;
    setFinanceCardStatementTotal(req: CardStatementSetTotalRequest): Promise<unknown>;
}

// Saves one card at a time and marks each saved row, so saving again after an error only sends
// what is still missing.
export async function saveCardTotals(rows: CardTotalRow[], year: number, month: number, api: CardTotalsApi): Promise<void> {
    for (const row of rows) {
        if (daysChanged(row)) {
            await api.saveFinanceCardSettings({ accountId: row.accountId, closingDay: row.closingDay, dueDay: row.dueDay });
            row.configured = true;
        }

        if (row.total !== null && totalChanged(row)) {
            await api.setFinanceCardStatementTotal({ accountId: row.accountId, year, month, total: row.total });
            row.declared = row.total;
        }
    }
}

// A forced store load rejects when nothing changed, which is not an error here.
export async function ignoreUpToDate(loads: Promise<unknown>[]): Promise<void> {
    await Promise.all(loads.map(load => load.catch((error: { isUpToDate?: boolean }) => {
        if (!error?.isUpToDate) {
            throw error;
        }
    })));
}
