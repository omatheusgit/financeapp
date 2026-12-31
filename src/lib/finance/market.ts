// Rules of the official rates and of the net yield calculator, computer and phone. The calculator
// only works on what was typed: it never ranks or recommends a product (ADR-0041).
import type { CompareRequest, ComparisonResponse, OfficialRateKey } from '@/models/finance_market.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { percentToBasisPoints } from '@/lib/finance/savings.ts';

// The same limits as the server.
export const MAX_COMPARE_DAYS = 3650;
export const MAX_CDI_PERCENT_BP = 30000;

export interface CompareFields {
    amountText: string;
    daysText: string;
    cdbText: string;
    lciText: string;
}

export function emptyCompareFields(): CompareFields {
    return { amountText: '', daysText: '', cdbText: '', lciText: '' };
}

export function parseCompareAmount(text: string): number | null {
    const cents = parseAmountTextToCents(text);
    return cents !== null && cents > 0 && cents <= TRANSACTION_MAX_AMOUNT ? cents : null;
}

export function parseCompareDays(text: string): number | null {
    const value = text.trim();
    const days = /^\d{1,4}$/.test(value) ? Number(value) : 0;
    return days >= 1 && days <= MAX_COMPARE_DAYS ? days : null;
}

export function parseCdiPercent(text: string): number | null {
    const bp = percentToBasisPoints(text.replace('%', ''));
    return bp >= 1 && bp <= MAX_CDI_PERCENT_BP ? bp : null;
}

export function toCompareRequest(fields: CompareFields): CompareRequest | null {
    const amount = parseCompareAmount(fields.amountText);
    const days = parseCompareDays(fields.daysText);
    const cdbBp = parseCdiPercent(fields.cdbText);
    const lciBp = parseCdiPercent(fields.lciText);

    return amount && days && cdbBp && lciBp ? { amount, days, cdbBp, lciBp } : null;
}

// "13,65" from percent * 10^8, two decimals.
export function formatRatePercent(valueE8: number): string {
    return (valueE8 / 100000000).toFixed(2).replace('.', ',');
}

// "2026-11-01" is "11/2026".
export function formatMonth(date: string): string {
    const [year, month] = date.split('-');
    return `${month}/${year}`;
}

export function rateNameKey(key: OfficialRateKey): string {
    return `market.rate.${key}`;
}

export function rateValueKey(key: OfficialRateKey): string {
    return `market.unit.${key}`;
}

export interface CompareVerdict {
    readonly winner: 'cdb' | 'lci' | 'tie';
    // how much more the winner leaves, in centavos
    readonly difference: number;
}

export function compareVerdict(comparison: ComparisonResponse): CompareVerdict {
    const difference = comparison.cdb.total - comparison.lci.total;

    return { winner: difference > 0 ? 'cdb' : difference < 0 ? 'lci' : 'tie', difference: Math.abs(difference) };
}
